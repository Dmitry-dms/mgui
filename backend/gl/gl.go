package gl

import (
	_ "embed"
	"errors"
	"fmt"
	"github.com/Dmitry-dms/mgui/render"
	gogl "github.com/go-gl/gl/v4.2-core/gl"
	"image"
	"image/color"
	idraw "image/draw"
	"image/png"
	"io/ioutil"
	"math"
	"os"
	"strings"
)

//go:embed gui.glsl
var guiShaderSource string

//go:embed resolve.glsl
var resolveShaderSource string

type Renderer struct {
	vaoId, vboId, ebo uint32
	shaderProgram     *ShaderProgram
	resolveProgram    *ShaderProgram
	vertexData        []float32

	// Offscreen target. UI geometry is blended in linear space into an
	// RGBA16F framebuffer and then encoded to sRGB by a resolve pass.
	fbo, colorTex, resolveVAO uint32
	targetW, targetH          int
	clearColor                [4]float32 // linear RGBA

	// srgb is true when the linear offscreen pipeline is active.
	srgb        bool
	textureSRGB map[render.TextureID]bool
}

const (
	// pos     color       texCoords    texId
	// f,f     f,f,f,f     f,f          f
	posSize       = 2
	colorSize     = 4
	texCoordsSize = 2

	vertexSize = posSize + colorSize + texCoordsSize

	posOffset       = 0
	colorOffset     = posOffset + posSize
	texCoordsOffset = colorOffset + colorSize
)

func boolToInt32(v bool) int32 {
	if v {
		return 1
	}
	return 0
}

// NewRenderer creates the OpenGL backend. A current GL context is required.
func NewRenderer() (*Renderer, error) {
	s, err := NewShaderProgramFromSource(guiShaderSource)
	if err != nil {
		return nil, err
	}
	resolve, err := NewShaderProgramFromSource(resolveShaderSource)
	if err != nil {
		return nil, err
	}
	r := &Renderer{
		shaderProgram:  s,
		resolveProgram: resolve,
		textureSRGB:    make(map[render.TextureID]bool),
	}

	gogl.GenVertexArrays(1, &r.vaoId)
	gogl.BindVertexArray(r.vaoId)
	gogl.GenBuffers(1, &r.vboId)
	gogl.GenBuffers(1, &r.ebo)

	gogl.BindBuffer(gogl.ARRAY_BUFFER, r.vboId)
	setVertexAttribPointer(0, posSize, gogl.FLOAT, vertexSize*4, posOffset)
	setVertexAttribPointer(1, colorSize, gogl.FLOAT, vertexSize*4, colorOffset)
	setVertexAttribPointer(2, texCoordsSize, gogl.FLOAT, vertexSize*4, texCoordsOffset)
	gogl.BindBuffer(gogl.ELEMENT_ARRAY_BUFFER, r.ebo)
	gogl.BindVertexArray(0)

	gogl.GenVertexArrays(1, &r.resolveVAO)

	r.srgb = r.initTarget()
	// Transparent by default so the UI composites over the application scene.
	r.SetClearColor([4]float32{0, 0, 0, 0})

	return r, nil
}

// Close releases the GPU resources owned by the renderer.
func (r *Renderer) Close() {
	if r.fbo != 0 {
		gogl.DeleteFramebuffers(1, &r.fbo)
		r.fbo = 0
	}
	if r.colorTex != 0 {
		gogl.DeleteTextures(1, &r.colorTex)
		r.colorTex = 0
	}
	if r.resolveVAO != 0 {
		gogl.DeleteVertexArrays(1, &r.resolveVAO)
		r.resolveVAO = 0
	}
	if r.vaoId != 0 {
		gogl.DeleteVertexArrays(1, &r.vaoId)
		r.vaoId = 0
	}
	if r.vboId != 0 {
		gogl.DeleteBuffers(1, &r.vboId)
		r.vboId = 0
	}
	if r.ebo != 0 {
		gogl.DeleteBuffers(1, &r.ebo)
		r.ebo = 0
	}
}

// SRGB reports whether the backend blends in linear space and encodes the
// final image to sRGB.
func (r *Renderer) SRGB() bool {
	return r.srgb
}

// SetClearColor sets the color the UI target is cleared with. RGB components
// use MGUI's 0..255 sRGB range; alpha is 0..1.
func (r *Renderer) SetClearColor(c [4]float32) {
	for i := 0; i < 3; i++ {
		v := c[i] / 255
		if v < 0 {
			v = 0
		}
		if v > 1 {
			v = 1
		}
		if r.srgb {
			v = srgbToLinear(v)
		}
		r.clearColor[i] = v
	}
	r.clearColor[3] = c[3]
}

func srgbToLinear(c float32) float32 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return float32(math.Pow(float64((c+0.055)/1.055), 2.4))
}

// initTarget creates the linear offscreen framebuffer used for sRGB output.
// It returns false when floating-point color attachments are unavailable, in
// which case the renderer falls back to direct, non-color-managed output.
func (r *Renderer) initTarget() bool {
	gogl.GenFramebuffers(1, &r.fbo)
	gogl.GenTextures(1, &r.colorTex)

	gogl.BindTexture(gogl.TEXTURE_2D, r.colorTex)
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_MIN_FILTER, gogl.LINEAR)
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_MAG_FILTER, gogl.LINEAR)
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_WRAP_S, gogl.CLAMP_TO_EDGE)
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_WRAP_T, gogl.CLAMP_TO_EDGE)
	gogl.TexImage2D(gogl.TEXTURE_2D, 0, gogl.RGBA16F, 1, 1, 0, gogl.RGBA, gogl.FLOAT, nil)
	gogl.BindTexture(gogl.TEXTURE_2D, 0)

	gogl.BindFramebuffer(gogl.FRAMEBUFFER, r.fbo)
	gogl.FramebufferTexture2D(gogl.FRAMEBUFFER, gogl.COLOR_ATTACHMENT0, gogl.TEXTURE_2D, r.colorTex, 0)
	status := gogl.CheckFramebufferStatus(gogl.FRAMEBUFFER)
	gogl.BindFramebuffer(gogl.FRAMEBUFFER, 0)
	return status == gogl.FRAMEBUFFER_COMPLETE
}

// ensureTarget reallocates the offscreen color buffer on resize.
func (r *Renderer) ensureTarget(width, height int) {
	if !r.srgb || width <= 0 || height <= 0 {
		return
	}
	if width == r.targetW && height == r.targetH {
		return
	}
	gogl.BindTexture(gogl.TEXTURE_2D, r.colorTex)
	gogl.TexImage2D(gogl.TEXTURE_2D, 0, gogl.RGBA16F, int32(width), int32(height), 0, gogl.RGBA, gogl.FLOAT, nil)
	gogl.BindTexture(gogl.TEXTURE_2D, 0)
	r.targetW, r.targetH = width, height
}

func (r *Renderer) NewFrame() {

}

func (b *Renderer) Draw(displaySize [2]float32, list render.DrawList) {
	width := int(displaySize[0])
	height := int(displaySize[1])

	if !b.srgb {
		b.renderList(displaySize, list, false)
		return
	}

	b.ensureTarget(width, height)
	gogl.BindFramebuffer(gogl.FRAMEBUFFER, b.fbo)
	gogl.Viewport(0, 0, int32(width), int32(height))
	gogl.Disable(gogl.SCISSOR_TEST)
	gogl.ClearColor(b.clearColor[0], b.clearColor[1], b.clearColor[2], b.clearColor[3])
	gogl.Clear(gogl.COLOR_BUFFER_BIT)

	b.renderList(displaySize, list, true)

	// Resolve: unpremultiply, encode the linear image to sRGB and composite it
	// over whatever the application already rendered.
	gogl.BindFramebuffer(gogl.FRAMEBUFFER, 0)
	gogl.Viewport(0, 0, int32(width), int32(height))
	gogl.Disable(gogl.SCISSOR_TEST)
	gogl.Enable(gogl.BLEND)
	gogl.BlendFuncSeparate(gogl.SRC_ALPHA, gogl.ONE_MINUS_SRC_ALPHA, gogl.ONE, gogl.ONE_MINUS_SRC_ALPHA)
	b.resolveProgram.Use()
	gogl.ActiveTexture(gogl.TEXTURE0)
	gogl.BindTexture(gogl.TEXTURE_2D, b.colorTex)
	b.resolveProgram.UploadTexture("uScene", 0)
	gogl.BindVertexArray(b.resolveVAO)
	gogl.DrawArrays(gogl.TRIANGLES, 0, 3)
	b.resolveProgram.Detach()
	gogl.BindVertexArray(0)
}

// renderList draws the batches into the currently bound framebuffer.
func (b *Renderer) renderList(displaySize [2]float32, list render.DrawList, srgb bool) {

	displayWidth := displaySize[0]
	displayHeight := displaySize[1]

	gogl.Enable(gogl.BLEND)
	gogl.BlendFuncSeparate(gogl.SRC_ALPHA, gogl.ONE_MINUS_SRC_ALPHA, gogl.ONE, gogl.ONE_MINUS_SRC_ALPHA)

	b.shaderProgram.Use()
	b.shaderProgram.UploadInt("uSRGB", boolToInt32(srgb))
	gogl.BindVertexArray(b.vaoId)
	gogl.BindBuffer(gogl.ARRAY_BUFFER, b.vboId)

	gogl.Enable(gogl.SCISSOR_TEST)

	b.vertexData = b.vertexData[:0]
	for _, v := range list.Vertices {
		b.vertexData = append(b.vertexData,
			v.Pos[0], v.Pos[1],
			float32(v.Color&0xff)/255,
			float32((v.Color>>8)&0xff)/255,
			float32((v.Color>>16)&0xff)/255,
			float32((v.Color>>24)&0xff)/255,
			v.UV[0], v.UV[1],
		)
	}

	gogl.BindBuffer(gogl.ARRAY_BUFFER, b.vboId)
	if len(b.vertexData) > 0 {
		gogl.BufferData(gogl.ARRAY_BUFFER, len(b.vertexData)*4, gogl.Ptr(b.vertexData), gogl.STREAM_DRAW)
	}

	gogl.BindBuffer(gogl.ELEMENT_ARRAY_BUFFER, b.ebo)
	if len(list.Indices) > 0 {
		gogl.BufferData(gogl.ELEMENT_ARRAY_BUFFER, len(list.Indices)*4, gogl.Ptr(list.Indices), gogl.STREAM_DRAW)
	}

	orthoProjection := [4][4]float32{
		{2.0 / displayWidth, 0.0, 0.0, 0.0},
		{0.0, 2.0 / displayHeight, 0.0, 0.0},
		{0.0, 0.0, -2.0, 0.0},
		{-1.0, -1.0, -1.0, 1.0},
	}

	b.shaderProgram.UploadMatslice("uProjection", orthoProjection)

	for _, batch := range list.Batches {
		clip := batch.Clip
		if clip.W <= 0 || clip.H <= 0 {
			continue
		}

		x := int32(clip.X)
		y := int32(clip.Y)
		w := int32(clip.W)
		h := int32(clip.H)
		y = int32(displayHeight) - (y + h)

		if batch.Texture != render.NoTexture {
			tex := uint32(batch.Texture)
			gogl.ActiveTexture(gogl.TEXTURE0 + tex)
			gogl.BindTexture(gogl.TEXTURE_2D, tex)
			b.shaderProgram.UploadTexture("Texture", int32(tex))
			switch batch.Pipeline {
			case render.PipelineMSDFText:
				b.shaderProgram.UploadInt("textureType", 1)
				b.shaderProgram.UploadFloat("uScreenPxRange", batch.ScreenPxRange)
			case render.PipelineCoverageText:
				b.shaderProgram.UploadInt("textureType", 3)
			default:
				b.shaderProgram.UploadInt("textureType", 2)
			}
		} else {
			b.shaderProgram.UploadInt("textureType", 0)
		}

		gogl.Scissor(x, y, w, h)
		if batch.Pipeline == render.PipelineLine {
			gogl.LineWidth(3)
			gogl.DrawElementsBaseVertexWithOffset(gogl.LINES, int32(batch.IndexCount), gogl.UNSIGNED_INT,
				uintptr(batch.IndexOffset*4), 0)
		} else {
			gogl.DrawElementsBaseVertexWithOffset(gogl.TRIANGLES, int32(batch.IndexCount), gogl.UNSIGNED_INT,
				uintptr(batch.IndexOffset*4), 0)
		}
	}

	b.shaderProgram.Detach()
	gogl.BindVertexArray(0)
	gogl.Disable(gogl.SCISSOR_TEST)
}

type ShaderProgram struct {
	ProgramId uint32
	path      string
	beingUsed bool
	uniforms  map[string]int32
}

func NewShaderProgram(path string) (*ShaderProgram, error) {
	source, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return NewShaderProgramFromSource(string(source))
}

func NewShaderProgramFromSource(source string) (*ShaderProgram, error) {
	id, err := CreateProgramFromSource(source)
	if err != nil {
		return nil, err
	}
	result := ShaderProgram{
		ProgramId: id,
		beingUsed: false,
		uniforms:  make(map[string]int32),
	}
	return &result, nil
}

// location returns a cached uniform location.
func (s *ShaderProgram) location(name string) int32 {
	if loc, ok := s.uniforms[name]; ok {
		return loc
	}
	loc := gogl.GetUniformLocation(s.ProgramId, gogl.Str(name+"\x00"))
	s.uniforms[name] = loc
	return loc
}

func (s *ShaderProgram) Use() {
	if !s.beingUsed {
		useProgram(s.ProgramId)
		s.beingUsed = true
	}
}
func (s *ShaderProgram) Detach() {
	useProgram(0)
	s.beingUsed = false
}

func (s *ShaderProgram) UploadFloat(name string, f float32) {
	s.Use()
	gogl.Uniform1f(s.location(name), f)
}
func (s *ShaderProgram) UploadTexture(name string, slot int32) {
	gogl.Uniform1i(s.location(name), slot)
}

func (s *ShaderProgram) UploadInt(name string, slot int32) {
	gogl.Uniform1i(s.location(name), slot)
}

func (s *ShaderProgram) UploadVec2(name string, vec []float32) {
	s.Use()
	gogl.Uniform2f(s.location(name), vec[0], vec[1])
}

//	func (s *ShaderProgram) UploadVec3(name string, vec mgl32.Vec3) {
//		name_cstr := gogl.Str(name + "\x00")
//		location := gogl.GetUniformLocation(s.ProgramId, name_cstr)
//		s.Use()
//		v3 := [3]float32(vec)
//		gogl.Uniform3fv(location, 1, &v3[0])
//	}
//
//	func (s *ShaderProgram) UploadVec4(name string, vec mgl32.Vec4) {
//		name_cstr := gogl.Str(name + "\x00")
//		location := gogl.GetUniformLocation(s.ProgramId, name_cstr)
//		s.Use()
//		v4 := [4]float32(vec)
//		gogl.Uniform4fv(location, 1, &v4[0])
//	}
func (s *ShaderProgram) UploadMatslice(name string, mat [4][4]float32) {
	s.Use()
	gogl.UniformMatrix4fv(s.location(name), 1, false, &mat[0][0])
}

//func (s *ShaderProgram) UploadMat4(name string, mat mgl32.Mat4) {
//	name_cstr := gogl.Str(name + "\x00")
//	location := gogl.GetUniformLocation(s.ProgramId, name_cstr)
//	s.Use()
//	m4 := [16]float32(mat)
//	gogl.UniformMatrix4fv(location, 1, false, &m4[0])
//}
//
//func (s *ShaderProgram) UploadIntArray(name string, array []int32) {
//	name_cstr := gogl.Str(name + "\x00")
//	location := gogl.GetUniformLocation(s.ProgramId, name_cstr)
//	s.Use()
//	gogl.Uniform1iv(location, int32(len(array)), &array[0])
//}

func LoadShaders(path string) (uint32, uint32, error) {
	file, err := ioutil.ReadFile(path)
	if err != nil {
		return 0, 0, err
	}
	return LoadShadersFromSource(string(file))
}

// LoadShadersFromSource parses a combined GLSL file with "#type vertex" and
// "#type fragment" sections. Works with both LF and CRLF line endings.
func LoadShadersFromSource(shaders string) (uint32, uint32, error) {
	spl := strings.Split(shaders, "#type")
	var vertexSource, fragmentSource string

	for i := 1; i < len(spl); i++ {
		section := spl[i]
		lineEnd := strings.IndexByte(section, '\n')
		if lineEnd < 0 {
			continue
		}
		shaderTypeStr := strings.TrimSpace(section[:lineEnd])
		body := section[lineEnd+1:]
		switch shaderTypeStr {
		case "vertex":
			vertexSource = body
		case "fragment":
			fragmentSource = body
		}
	}
	vertId, err := CreateShader(vertexSource, gogl.VERTEX_SHADER)
	if err != nil {
		return 0, 0, err
	}
	fragId, err := CreateShader(fragmentSource, gogl.FRAGMENT_SHADER)
	if err != nil {
		return 0, 0, err
	}
	return vertId, fragId, nil
}

func CreateShader(source string, shaderType uint32) (uint32, error) {
	shaderId := gogl.CreateShader(shaderType)
	vsource, free := gogl.Strs(source, "\x00")
	gogl.ShaderSource(shaderId, 1, vsource, nil)
	free()
	gogl.CompileShader(shaderId)
	var status int32
	gogl.GetShaderiv(shaderId, gogl.COMPILE_STATUS, &status) //logging
	if status == gogl.FALSE {
		var logLength int32
		gogl.GetShaderiv(shaderId, gogl.INFO_LOG_LENGTH, &logLength)
		log := strings.Repeat("\x00", int(logLength)+1)
		gogl.GetShaderInfoLog(shaderId, logLength, nil, gogl.Str(log))
		return 0, errors.New(log)
	}
	return shaderId, nil
}

func Str(src string) *uint8 {
	return gogl.Str(src + "\x00")
}

func CreateProgram(path string) (uint32, error) {
	source, err := ioutil.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return CreateProgramFromSource(string(source))
}

func CreateProgramFromSource(source string) (uint32, error) {
	vert, frag, err := LoadShadersFromSource(source)
	if err != nil {
		return 0, err
	}
	shaderProgram := gogl.CreateProgram()
	gogl.AttachShader(shaderProgram, vert)
	gogl.AttachShader(shaderProgram, frag)
	gogl.LinkProgram(shaderProgram)
	var status int32
	gogl.GetProgramiv(shaderProgram, gogl.LINK_STATUS, &status) //logging
	if status == gogl.FALSE {
		var logLength int32
		gogl.GetProgramiv(shaderProgram, gogl.INFO_LOG_LENGTH, &logLength)
		log := strings.Repeat("\x00", int(logLength)+1)
		gogl.GetProgramInfoLog(shaderProgram, logLength, nil, gogl.Str(log))
		return 0, fmt.Errorf("failed to link program: %s \n", log)
	}

	gogl.DeleteShader(vert)
	gogl.DeleteShader(frag)

	return shaderProgram, nil
}

func genBindVAO() uint32 {
	var VAO uint32
	gogl.GenVertexArrays(1, &VAO)
	gogl.BindVertexArray(VAO)
	return VAO
}

func useProgram(progId uint32) {
	gogl.UseProgram(progId)
}

func genBindTexture() uint32 {
	var texId uint32
	gogl.GenTextures(1, &texId)
	gogl.BindTexture(gogl.TEXTURE_2D, texId)
	return texId
}

func applyTextureParams(filter render.TextureFilter, wrap render.TextureWrap) {
	wrapMode := int32(gogl.CLAMP_TO_EDGE)
	if wrap == render.WrapRepeat {
		wrapMode = gogl.REPEAT
	}
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_WRAP_S, wrapMode)
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_WRAP_T, wrapMode)

	filterMode := int32(gogl.LINEAR)
	if filter == render.FilterNearest {
		filterMode = gogl.NEAREST
	}
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_MIN_FILTER, filterMode)
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_MAG_FILTER, filterMode)
}

func rgbaPixels(data image.Image) ([]byte, int, int) {
	w := data.Bounds().Dx()
	h := data.Bounds().Dy()
	pixels := make([]byte, w*h*4)
	bIndex := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b, a := data.At(x, y).RGBA()
			pixels[bIndex] = byte(r)
			pixels[bIndex+1] = byte(g)
			pixels[bIndex+2] = byte(b)
			if a == 0 {
				pixels[bIndex+3] = 0
			} else {
				pixels[bIndex+3] = byte(a)
			}
			bIndex += 4
		}
	}
	return pixels, w, h
}

// textureFromImage uploads pixels with the given internal format and sampler.
func textureFromImage(data image.Image, internalFormat int32, filter render.TextureFilter) render.Texture {
	pixels, w, h := rgbaPixels(data)
	id := genBindTexture()
	applyTextureParams(filter, render.WrapClamp)
	gogl.TexImage2D(gogl.TEXTURE_2D, 0, internalFormat, int32(w), int32(h), 0, gogl.RGBA, gogl.UNSIGNED_BYTE, gogl.Ptr(pixels))
	gogl.BindTexture(gogl.TEXTURE_2D, 0)
	return render.NewTexture(render.TextureID(id), w, h, [4]float32{0, 0, 1, 1})
}

// TextureFromImage uploads an image as a non-color-managed texture.
//
// Deprecated: use (*Renderer).TextureFromImage, which takes an explicit color
// space and enables hardware sRGB decoding when the framebuffer supports it.
func TextureFromImage(data image.Image) render.Texture {
	return textureFromImage(data, gogl.RGBA, render.FilterLinear)
}

// TextureFromImage uploads an image as a standalone texture. Color textures
// should pass render.ColorSpaceSRGB so that sampling returns linear values.
func (r *Renderer) TextureFromImage(data image.Image, space render.ColorSpace) render.Texture {
	return r.TextureFromImageFilter(data, space, render.FilterLinear)
}

// TextureFromImageFilter is TextureFromImage with an explicit sampler. Font
// atlases rasterized at their final size should use render.FilterNearest.
func (r *Renderer) TextureFromImageFilter(data image.Image, space render.ColorSpace, filter render.TextureFilter) render.Texture {
	internal := r.textureInternalFormat(space)
	tex := textureFromImage(data, internal, filter)
	r.textureSRGB[tex.TextureID()] = internal == int32(gogl.SRGB8_ALPHA8)
	return tex
}

// TextureFromImageCoverage uploads only the alpha channel of data as a
// single-channel R8 coverage texture. Font atlases use it to save memory and
// to sample the coverage mask once.
func (r *Renderer) TextureFromImageCoverage(data image.Image, filter render.TextureFilter) render.Texture {
	bounds := data.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return render.Texture{}
	}
	pixels := make([]byte, w*h)
	i := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, a := data.At(x, y).RGBA()
			pixels[i] = byte(a >> 8)
			i++
		}
	}
	id := genBindTexture()
	applyTextureParams(filter, render.WrapClamp)
	// Rows of an R8 texture may not be 4-byte aligned.
	gogl.PixelStorei(gogl.UNPACK_ALIGNMENT, 1)
	gogl.TexImage2D(gogl.TEXTURE_2D, 0, gogl.R8, int32(w), int32(h), 0, gogl.RED, gogl.UNSIGNED_BYTE, gogl.Ptr(pixels))
	gogl.PixelStorei(gogl.UNPACK_ALIGNMENT, 4)
	gogl.BindTexture(gogl.TEXTURE_2D, 0)
	return render.NewCoverageTexture(render.TextureID(id), w, h, [4]float32{0, 0, 1, 1})
}

// TextureFromPNG loads a PNG file and uploads it as a non-color-managed texture.
func TextureFromPNG(filepath string) (render.Texture, error) {
	infile, err := os.Open(filepath)
	if err != nil {
		return render.Texture{}, err
	}
	defer infile.Close()

	img, err := png.Decode(infile)
	if err != nil {
		return render.Texture{}, err
	}
	return TextureFromImage(img), nil
}

// textureInternalFormat maps a UI color space to a GL internal format. sRGB
// storage is only used when the framebuffer can encode on write.
func (r *Renderer) textureInternalFormat(space render.ColorSpace) int32 {
	if space == render.ColorSpaceSRGB && r.srgb {
		return gogl.SRGB8_ALPHA8
	}
	return gogl.RGBA
}

// CreateTexture implements render.TextureManager.
func (r *Renderer) CreateTexture(desc render.TextureDesc) (render.Texture, error) {
	if desc.Width <= 0 || desc.Height <= 0 {
		return render.Texture{}, fmt.Errorf("invalid texture size %dx%d", desc.Width, desc.Height)
	}
	internal := r.textureInternalFormat(desc.ColorSpace)
	id := genBindTexture()
	applyTextureParams(desc.Filter, desc.Wrap)
	gogl.TexImage2D(gogl.TEXTURE_2D, 0, internal, int32(desc.Width), int32(desc.Height), 0, gogl.RGBA, gogl.UNSIGNED_BYTE, nil)
	gogl.BindTexture(gogl.TEXTURE_2D, 0)
	tex := render.NewTexture(render.TextureID(id), desc.Width, desc.Height, [4]float32{0, 0, 1, 1})
	r.textureSRGB[tex.TextureID()] = internal == int32(gogl.SRGB8_ALPHA8)
	return tex, nil
}

// UpdateTexture implements render.TextureManager.
func (r *Renderer) UpdateTexture(tex render.Texture, img image.Image) error {
	if !tex.IsValid() {
		return fmt.Errorf("cannot update an invalid texture")
	}
	pixels, w, h := rgbaPixels(img)
	id := uint32(tex.TextureID())
	gogl.BindTexture(gogl.TEXTURE_2D, id)
	if w == tex.Width() && h == tex.Height() {
		// TexSubImage2D keeps the internal format (and thus sRGB decoding).
		gogl.TexSubImage2D(gogl.TEXTURE_2D, 0, 0, 0, int32(w), int32(h), gogl.RGBA, gogl.UNSIGNED_BYTE, gogl.Ptr(pixels))
	} else {
		internal := int32(gogl.RGBA)
		if r.textureSRGB[tex.TextureID()] {
			internal = gogl.SRGB8_ALPHA8
		}
		gogl.TexImage2D(gogl.TEXTURE_2D, 0, internal, int32(w), int32(h), 0, gogl.RGBA, gogl.UNSIGNED_BYTE, gogl.Ptr(pixels))
	}
	gogl.BindTexture(gogl.TEXTURE_2D, 0)
	return nil
}

// DestroyTexture implements render.TextureManager.
func (r *Renderer) DestroyTexture(tex render.Texture) {
	if !tex.IsValid() {
		return
	}
	delete(r.textureSRGB, tex.TextureID())
	id := uint32(tex.TextureID())
	gogl.DeleteTextures(1, &id)
}
func ImageToBytes(img image.Image) []byte {
	size := img.Bounds().Size()
	w, h := size.X, size.Y

	switch img := img.(type) {
	case *image.Paletted:
		bs := make([]byte, 4*w*h)

		b := img.Bounds()
		x0 := b.Min.X
		y0 := b.Min.Y
		x1 := b.Max.X
		y1 := b.Max.Y

		palette := make([]uint8, len(img.Palette)*4)
		for i, c := range img.Palette {
			rgba := color.RGBAModel.Convert(c).(color.RGBA)
			palette[4*i] = rgba.R
			palette[4*i+1] = rgba.G
			palette[4*i+2] = rgba.B
			palette[4*i+3] = rgba.A
		}
		// Even img is a subimage of another image, Pix starts with 0-th index.
		idx0 := 0
		idx1 := 0
		d := img.Stride - (x1 - x0)
		for j := 0; j < y1-y0; j++ {
			for i := 0; i < x1-x0; i++ {
				p := int(img.Pix[idx0])
				bs[idx1] = palette[4*p]
				bs[idx1+1] = palette[4*p+1]
				bs[idx1+2] = palette[4*p+2]
				bs[idx1+3] = palette[4*p+3]
				idx0++
				idx1 += 4
			}
			idx0 += d
		}
		return bs
	case *image.RGBA:
		if len(img.Pix) == 4*w*h {
			return img.Pix
		}
		return imageToBytesSlow(img)
	default:
		return imageToBytesSlow(img)
	}
}

func imageToBytesSlow(img image.Image) []byte {
	size := img.Bounds().Size()
	w, h := size.X, size.Y
	bs := make([]byte, 4*w*h)

	dstImg := &image.RGBA{
		Pix:    bs,
		Stride: 4 * w,
		Rect:   image.Rect(0, 0, w, h),
	}
	idraw.Draw(dstImg, image.Rect(0, 0, w, h), img, img.Bounds().Min, idraw.Src)
	return bs
}

func flipImageY(stride, height int, pixels []byte) {
	// Flip image in y-direction. OpenGL's origin is in the lower
	// left corner.
	row := make([]uint8, stride)
	for y := 0; y < height/2; y++ {
		y1 := height - y - 1
		dest := y1 * stride
		src := y * stride
		copy(row, pixels[dest:])
		copy(pixels[dest:], pixels[src:src+len(row)])
		copy(pixels[src:], row)
	}
}

func setVertexAttribPointer(index uint32, size int32, xtype uint32, stride, offset int) {
	var memSize int = 0
	switch xtype {
	case gogl.INT:
		fallthrough
	case gogl.FLOAT:
		memSize = 4
	}
	gogl.VertexAttribPointer(index, size, xtype, false, int32(stride), gogl.PtrOffset(offset*memSize))
	gogl.EnableVertexAttribArray(index)
}
