//go:build js && wasm

package main

import (
	"github.com/Dmitry-dms/mgui/draw"
	"github.com/Dmitry-dms/mgui/examples/wasm/gltypes"
	"image"
	"io/ioutil"
	"strings"
	"syscall/js"
	"unsafe"
)

const (
	// pos     color       texCoords    texId
	// f,f     f,f,f,f     f,f          f
	posSize       = 2
	colorSize     = 4
	texCoordsSize = 2
	//texIdSize     = 1

	vertexSize = posSize + colorSize + texCoordsSize

	posOffset       = 0
	colorOffset     = posOffset + posSize
	texCoordsOffset = colorOffset + colorSize
	//texIdOffset     = texCoordsOffset + texCoordsSize
)

// TODO:(@Dmitry-dms): Make this more readable, maybe like https://github.com/goxjs/gl?

type WebGLRenderer struct {
	programID, vbo, ebo js.Value
	gl                  *Context
	renderFrame         js.Func
}

func CreateShader(source string, gl *Context, typ js.Value) js.Value {
	shaderId := gl.CreateShader(typ)
	gl.ShaderSource(shaderId, source)
	gl.CompileShader(shaderId)
	js.Global().Get("console").Call("log", "shaderId", shaderId)
	js.Global().Get("console").Call("log", gl.GetShaderInfoLog(shaderId))
	return shaderId
}

const vertSrcOrig = `# version 300 es
layout (location=0) in vec3 aPos;
layout (location=1) in vec4 aColor;
layout (location=2) in vec2 aTexCoords;

uniform mat4 uProjection;

out vec4 fColor;
out vec2 fTexCoords;
out float fTexId;

void main()
{
    fColor = aColor;
    fTexCoords = aTexCoords;
    gl_Position = uProjection * vec4(aPos,1.0);
}`

const fragSrcOrig = `# version 300 es
precision mediump float;
in vec4 fColor;
in vec2 fTexCoords;
out vec4 color;

uniform sampler2D Texture;
uniform int textureType;

float median(float r, float g, float b) {
    return max(min(r, g), min(max(r, g), b));
}

float screenPxRange() {
    return 4.5;
}

void main()
{
	if (textureType == 1) {
        vec3 msd = texture(Texture, fTexCoords).rgb;
        float sd = median(msd.r, msd.g, msd.b);
        float screenPxDistance = screenPxRange()*(sd - 0.5);
        float opacity = clamp(screenPxDistance + 0.5, 0.0, 1.0);
        color = fColor * opacity;
    } else if (textureType == 2) {
        vec4 tex = texture(Texture, fTexCoords);
        color = fColor * tex;
    } else {
        color = fColor;
    }

}`

func LoadShaders(path string, gl *Context) (js.Value, js.Value) {
	file, err := ioutil.ReadFile(path)
	if err != nil {
		js.Global().Get("console").Call("log", "Hello world Go/wasm!")
	}

	shaders := string(file)
	spl := strings.Split(shaders, "#type")
	//var vertexSource, fragmentSource string

	for i := 1; i < len(spl); i++ {
		tmp := strings.Split(spl[i], "\r\n")
		shaderTypeStr := strings.TrimSpace(tmp[0])
		switch shaderTypeStr {
		case "vertex":
			//vertexSource = spl[i][len(tmp[0]):]
		case "fragment":
			//fragmentSource = spl[i][len(tmp[0]):]
		}
	}

	js.Global().Get("console").Call("log", "creating shaders")
	vertId := CreateShader(vertSrcOrig, gl, gl.VERTEX_SHADER)
	fragId := CreateShader(fragSrcOrig, gl, gl.FRAGMENT_SHADER)

	return vertId, fragId
}

func CreateProgram(path string, gl *Context) js.Value {

	vert, frag := LoadShaders(path, gl)

	shaderProgram := gl.CreateProgram()
	gl.AttachShader(shaderProgram, vert)
	gl.AttachShader(shaderProgram, frag)
	gl.LinkProgram(shaderProgram)

	js.Global().Get("console").Call("log", "program log", gl.GetProgramInfoLog(shaderProgram))
	gl.DeleteShader(vert)
	gl.DeleteShader(frag)

	return shaderProgram
}

func NewWebGLRenderer(gl *Context) *WebGLRenderer {
	renderer := WebGLRenderer{}
	s := CreateProgram("C:/Users/dmitry/go/src/github.com/Dmitry-dms/mgui/examples/gui.glsl", gl)
	renderer.programID = s
	vertexBuffer := gl.CreateBuffer()
	indexBuffer := gl.CreateBuffer()

	renderer.vbo = vertexBuffer
	renderer.ebo = indexBuffer
	renderer.gl = gl

	return &renderer
}

func (w *WebGLRenderer) NewFrame() {

}

func (w *WebGLRenderer) UploadRGBATextureFromMemory(data image.Image) *Texture {
	width := data.Bounds().Max.X
	height := data.Bounds().Max.Y
	pixels := make([]byte, width*height*4)
	bIndex := 0

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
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
	gl := w.gl
	texture := gl.CreateTexture()
	gl.BindTexture(gl.TEXTURE_2D, texture)

	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)

	js.Global().Get("console").Call("log", "TEXTURE_ID", texture)

	//gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, gltypes.SliceToTypedArray(pixels))
	gl.Call("texImage2D", gl.TEXTURE_2D, 0, gl.RGBA, width, height, 0, gl.RGBA, gl.UNSIGNED_BYTE, gltypes.SliceToTypedArray(pixels))

	textureStruct := Texture{
		TextureId: texture,
		width:     width,
		height:    height,
	}
	pixels = nil
	return &textureStruct
}

type Texture struct {
	Filepath  string   `json:"filepath"`
	TextureId js.Value `json:"texture_id"`
	width     int      `json:"texture_width"`
	height    int      `json:"texture_height"`
	TexCoords [4]float32
}

func (t *Texture) Width() int {
	return width
}

func (t *Texture) Height() int {
	return height
}

func (t *Texture) Bind(i int) {
	glCtx.BindTexture(glCtx.TEXTURE_2D, t.TextureId)
}

func (t *Texture) Unbind() {
}

func (t *Texture) IsValid() bool {
	return t.width != 0 && t.height != 0
}

func (t *Texture) OpenglId() uint32 {
	return 2000
}

func (t *Texture) UV() [4]float32 {
	return t.TexCoords
}

func (t *Texture) Activate(i int) {
	//js.Global().Get("console").Call("log", "!!!!!!!!!!", glCtx)
	//glCtx.ActiveTexture(i)
}

var locations map[string]js.Value = make(map[string]js.Value, 10)

func getLocation(gl *Context, programId js.Value, name string) js.Value {
	val, ok := locations[name]

	if ok {
		return val
	}
	loc := gl.GetUniformLocation(programId, name)
	locations[name] = loc
	return loc
}

func (w *WebGLRenderer) SetVertexAttribPointer(index int, size int, xtype js.Value, stride, offset int) {
	var memSize int = 4

	w.gl.VertexAttribPointer(index, size, xtype, false, stride, offset*memSize)
	w.gl.EnableVertexAttribArray(index)
}

func (renderer *WebGLRenderer) Draw(displaySize [2]float32, buffer draw.CmdBuffer) {
	displayWidth := displaySize[0]
	displayHeight := displaySize[1]

	//js.Global().Get("console").Call("log", displayWidth, displayHeight)

	gl := renderer.gl

	gl.UseProgram(renderer.programID)

	vaoId := gl.CreateVertexArray()
	gl.BindVertexArray(vaoId)

	gl.BindBuffer(gl.ARRAY_BUFFER, renderer.vbo)

	renderer.SetVertexAttribPointer(0, posSize, gl.FLOAT, vertexSize*4, posOffset)
	renderer.SetVertexAttribPointer(1, colorSize, gl.FLOAT, vertexSize*4, colorOffset)
	renderer.SetVertexAttribPointer(2, texCoordsSize, gl.FLOAT, vertexSize*4, texCoordsOffset)
	//renderer.SetVertexAttribPointer(3, texIdSize, gl.FLOAT, vertexSize*4, texIdOffset)

	gl.Enable(gl.SCISSOR_TEST)

	gl.BindBuffer(gl.ARRAY_BUFFER, renderer.vbo)
	gl.BufferData(gl.ARRAY_BUFFER, gltypes.SliceToTypedArray(buffer.Vertices), gl.STREAM_DRAW)

	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, renderer.ebo)
	gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, gltypes.SliceToTypedArray(buffer.Indices), gl.STREAM_DRAW)

	orthoProjection := [16]float32{
		2.0 / displayWidth, 0.0, 0.0, 0.0,
		0.0, 2.0 / displayHeight, 0.0, 0.0,
		0.0, 0.0, -2.0, 0.0,
		-1.0, -1.0, -1.0, 1.0,
	}
	ProjectionMatrix := getLocation(gl, renderer.programID, "uProjection")
	gl.UseProgram(renderer.programID)

	var projMatrixBuffer *[16]float32
	projMatrixBuffer = (*[16]float32)(unsafe.Pointer(&orthoProjection))
	typedProjMatrixBuffer := gltypes.SliceToTypedArray([]float32((*projMatrixBuffer)[:]))
	gl.UniformMatrix4fv(ProjectionMatrix, false, typedProjMatrixBuffer)

	for _, cmd := range buffer.DrawCalls {

		clipRect := cmd.ClipRect

		x := int(clipRect[0])
		y := int(clipRect[1])
		w := int(clipRect[2])
		h := int(clipRect[3])

		y = int(displayHeight) - (y + h)

		if cmd.Texture.IsValid() {

			//gl.ActiveTexture(gl.TEXTURE0 + cmd.Texture)
			cmd.Texture.Activate(0)
			cmd.Texture.Bind(0)
			//gl.BindTexture(gl.TEXTURE_2D, cmd.Texture)
			gl.Uniform1i(getLocation(gl, renderer.programID, "Texture"), 0)
			switch cmd.Type {
			case "msdf":
				gl.Uniform1i(getLocation(gl, renderer.programID, "textureType"), 1)
			case "bitmap":
				gl.Uniform1i(getLocation(gl, renderer.programID, "textureType"), 2)
			default:
				gl.Uniform1i(getLocation(gl, renderer.programID, "textureType"), 2)
			}

		} else {
			gl.Uniform1i(getLocation(gl, renderer.programID, "textureType"), 0)
		}

		gl.Scissor(x, y, w, h)

		gl.DrawElements(gl.TRIANGLES, int32(cmd.Elems), gl.UNSIGNED_INT, cmd.IndexOffset*4)
	}

	//js.Global().Call("requestAnimationFrame", renderer.renderFrame)

	gl.UseProgram(js.Null())
	gl.DeleteVertexArray(vaoId)
	gl.Disable(gl.SCISSOR_TEST)
}
