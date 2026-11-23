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
	"os"
	"strings"
)

//go:embed gui.glsl
var guiShaderSource string

type Renderer struct {
	vaoId, vboId, ebo uint32
	shaderProgram     *ShaderProgram
	vertexData        []float32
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

// NewRenderer creates the OpenGL backend. A current GL context is required.
func NewRenderer() (*Renderer, error) {
	s, err := NewShaderProgramFromSource(guiShaderSource)
	if err != nil {
		return nil, err
	}
	r := &Renderer{shaderProgram: s}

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

	return r, nil
}

// Close releases the GPU resources owned by the renderer.
func (r *Renderer) Close() {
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

func (r *Renderer) NewFrame() {

}

func (b *Renderer) Draw(displaySize [2]float32, list render.DrawList) {

	displayWidth := displaySize[0]
	displayHeight := displaySize[1]

	b.shaderProgram.Use()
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
			if batch.Pipeline == render.PipelineMSDFText {
				b.shaderProgram.UploadInt("textureType", 1)
			} else {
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

type Texture struct {
	Filepath  string
	TextureId uint32
	width     int32
	height    int32
	TexCoords [4]float32
}

func (t *Texture) Width() int {
	return int(t.width)
}

func (t *Texture) Height() int {
	return int(t.height)
}

func (t *Texture) IsValid() bool {
	return t.width != 0 && t.height != 0
}

func (t *Texture) OpenglId() uint32 {
	return t.TextureId
}

func (t *Texture) UV() [4]float32 {
	return t.TexCoords
}

// SetSize updates the logical dimensions of a texture or a region inside an atlas.
func (t *Texture) SetSize(w, h int) {
	t.width = int32(w)
	t.height = int32(h)
}

func (t *Texture) GetFilepath() string {
	return t.Filepath
}

func genBindTexture() uint32 {
	var texId uint32
	gogl.GenTextures(1, &texId)
	gogl.BindTexture(gogl.TEXTURE_2D, texId)
	return texId
}

func (t *Texture) Bind(target int) {
	gogl.BindTexture(uint32(target), t.TextureId)
}

func (t *Texture) Activate(target int) {
	gogl.ActiveTexture(uint32(target) + t.TextureId)
}
func (t *Texture) BindActive(texture uint32) {
	gogl.ActiveTexture(texture)
	gogl.BindTexture(gogl.TEXTURE_2D, t.TextureId)
}
func (t *Texture) Unbind() {
	gogl.BindTexture(gogl.TEXTURE_2D, 0)
}

// TODO: Replace gogl.RGBA with gogl.RED (probably requires changing shaderProgram: separate font shaderProgram from general sahder gui.glsl)
func TextureFromImage(data image.Image) *Texture {
	w := data.Bounds().Max.X
	h := data.Bounds().Max.Y
	pixels := make([]byte, w*h*4)
	bIndex := 0

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			//r, _, _, _ := data.At(x, y).RGBA()
			r, g, b, a := data.At(x, y).RGBA()
			rb := byte(r)
			gb := byte(g)
			bb := byte(b)
			ab := byte(a)
			pixels[bIndex] = rb
			bIndex++
			pixels[bIndex] = gb
			bIndex++
			pixels[bIndex] = bb
			bIndex++
			//if rb == 0 && gb == 0 && bb == 0 {
			if ab == 0 {
				pixels[bIndex] = byte(0)
				//} else if rb <= 150 && gb <= 150 && bb <= 150 { // removes char outlining
				//	pixels[bIndex] = byte(0)
			} else {
				//fmt.Println(r, g, b)
				pixels[bIndex] = ab
			}
			bIndex++
		}
	}
	texture := genBindTexture()
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_WRAP_S, gogl.CLAMP_TO_EDGE)
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_WRAP_T, gogl.CLAMP_TO_EDGE)
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_MIN_FILTER, gogl.LINEAR)
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_MAG_FILTER, gogl.LINEAR)
	gogl.TexImage2D(gogl.TEXTURE_2D, 0, gogl.RGBA, int32(w), int32(h), 0, gogl.RGBA, gogl.UNSIGNED_BYTE, gogl.Ptr(pixels))

	textureStruct := Texture{
		TextureId: texture,
		width:     int32(w),
		height:    int32(h),
	}
	textureStruct.Unbind()
	pixels = nil
	return &textureStruct
}

func TextureFromPNG(filepath string) (*Texture, error) {
	infile, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer infile.Close()

	img, err := png.Decode(infile)
	if err != nil {
		return nil, err
	}

	w := img.Bounds().Max.X
	h := img.Bounds().Max.Y

	pixels := make([]byte, w*h*4)
	bIndex := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			pixels[bIndex] = byte(r / 256)
			bIndex++
			pixels[bIndex] = byte(g / 256)
			bIndex++
			pixels[bIndex] = byte(b / 256)
			bIndex++
			pixels[bIndex] = byte(a / 256)
			bIndex++
		}
	}

	texture := genBindTexture()

	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_WRAP_S, gogl.REPEAT)
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_WRAP_T, gogl.REPEAT)
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_MIN_FILTER, gogl.NEAREST)
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_MAG_FILTER, gogl.NEAREST)
	gogl.TexImage2D(gogl.TEXTURE_2D, 0, gogl.RGBA, int32(w), int32(h), 0, gogl.RGBA, gogl.UNSIGNED_BYTE, gogl.Ptr(pixels))
	//gl.GenerateMipmap(gogl.TEXTURE_2D)

	textureStruct := Texture{
		Filepath:  filepath,
		TextureId: texture,
		width:     int32(w),
		height:    int32(h),
	}
	textureStruct.Unbind()
	return &textureStruct, nil
}

func (t *Texture) Init(filepath string) (*Texture, error) {
	infile, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer infile.Close()

	img, _, err := image.Decode(infile)
	if err != nil {
		return nil, err
	}

	w := img.Bounds().Dx()
	h := img.Bounds().Dy()

	pixels := make([]byte, w*h*4)
	i := 0
	for y := h - 1; y >= 0; y-- {
		for x := 0; x < w; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			pixels[i] = c.R
			pixels[i+1] = c.G
			pixels[i+2] = c.B
			pixels[i+3] = c.A

			i += 4
		}
	}

	texture := genBindTexture()

	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_WRAP_S, gogl.REPEAT)
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_WRAP_T, gogl.REPEAT)
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_MIN_FILTER, gogl.NEAREST)
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_MAG_FILTER, gogl.LINEAR)

	gogl.TexImage2D(gogl.TEXTURE_2D, 0, gogl.RGBA, int32(w), int32(h), 0, gogl.RGBA, gogl.UNSIGNED_BYTE, gogl.Ptr(pixels))
	// gogl.GenerateMipmap(gogl.TEXTURE_2D)

	textureStruct := Texture{
		Filepath:  filepath,
		TextureId: texture,
		width:     int32(w),
		height:    int32(h),
	}
	textureStruct.Unbind()
	return &textureStruct, nil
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
