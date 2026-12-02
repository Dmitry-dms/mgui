// Package render2d draws a scene.World into an offscreen color target.
// It is the game-side counterpart of the UI renderer: sprites are batched by
// texture and rendered into an FBO that the editor can display as an image.
package render2d

import (
	_ "embed"
	"fmt"
	"sort"
	"strings"

	"github.com/Dmitry-dms/mgui/engine/assets"
	engmath "github.com/Dmitry-dms/mgui/engine/math"
	"github.com/Dmitry-dms/mgui/engine/scene"
	"github.com/Dmitry-dms/mgui/render"
	"github.com/go-gl/gl/v4.2-core/gl"
)

//go:embed sprite.vert
var vertexSource string

//go:embed sprite.frag
var fragmentSource string

// Camera is a 2D orthographic camera in world pixels.
type Camera struct {
	Position engmath.Vec2
	Zoom     float32
}

// NewCamera creates a camera at the origin with zoom 1.
func NewCamera() *Camera {
	return &Camera{Zoom: 1}
}

func (c *Camera) viewProjection(width, height int) engmath.Mat4 {
	zoom := c.Zoom
	if zoom <= 0 {
		zoom = 1
	}
	projection := engmath.Ortho(0, float32(width), 0, float32(height), -1, 1)
	translate := engmath.Translate3D(-c.Position.X(), -c.Position.Y(), 0)
	view := engmath.Scale3D(zoom, zoom, 1).Mul4(translate)
	return projection.Mul4(view)
}

// ScreenToWorld converts a point in viewport pixels (top-left origin) to world
// coordinates.
func (c *Camera) ScreenToWorld(x, y float32, width, height int) engmath.Vec2 {
	zoom := c.Zoom
	if zoom <= 0 {
		zoom = 1
	}
	return engmath.Vec2{
		c.Position.X() + x/zoom,
		c.Position.Y() + (float32(height)-y)/zoom,
	}
}

// ViewBounds returns the world-space rectangle currently visible in a
// width×height viewport.
func (c *Camera) ViewBounds(width, height int) (min, max engmath.Vec2) {
	zoom := c.Zoom
	if zoom <= 0 {
		zoom = 1
	}
	return c.Position, c.Position.Add(engmath.Vec2{float32(width) / zoom, float32(height) / zoom})
}

// FitRect centers the camera on a world-space rectangle and chooses a zoom
// that shows it with the given padding in pixels.
func (c *Camera) FitRect(min, size engmath.Vec2, width, height int, padding float32) {
	if size.X() <= 0 || size.Y() <= 0 || width <= 0 || height <= 0 {
		return
	}
	availW := float32(width) - padding*2
	availH := float32(height) - padding*2
	if availW <= 0 || availH <= 0 {
		availW, availH = float32(width), float32(height)
	}
	zoom := availW / size.X()
	if z := availH / size.Y(); z < zoom {
		zoom = z
	}
	if zoom < 0.1 {
		zoom = 0.1
	}
	if zoom > 8 {
		zoom = 8
	}
	c.Zoom = zoom
	center := min.Add(size.Mul(0.5))
	c.Position = engmath.Vec2{
		center.X() - float32(width)/(2*zoom),
		center.Y() - float32(height)/(2*zoom),
	}
}

// FitToBounds fits a rectangle whose origin is (0,0).
func (c *Camera) FitToBounds(size engmath.Vec2, width, height int, padding float32) {
	c.FitRect(engmath.Vec2{}, size, width, height, padding)
}

// Pan moves the camera by a mouse delta in screen pixels.
func (c *Camera) Pan(dx, dy float32) {
	zoom := c.Zoom
	if zoom <= 0 {
		zoom = 1
	}
	c.Position[0] -= dx / zoom
	c.Position[1] += dy / zoom
}

// ZoomAt zooms keeping the world point under the given screen position fixed.
func (c *Camera) ZoomAt(x, y float32, width, height int, factor float32) {
	before := c.ScreenToWorld(x, y, width, height)
	c.Zoom *= factor
	if c.Zoom < 0.1 {
		c.Zoom = 0.1
	}
	if c.Zoom > 8 {
		c.Zoom = 8
	}
	after := c.ScreenToWorld(x, y, width, height)
	c.Position = c.Position.Add(before.Sub(after))
}

// Target is an offscreen color framebuffer that can be shown by the UI.
type Target struct {
	fbo    uint32
	tex    uint32
	width  int
	height int
}

// NewTarget creates an sRGB8 color target.
func NewTarget(width, height int) (*Target, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("render2d: invalid target size %dx%d", width, height)
	}
	t := &Target{width: width, height: height}

	gl.GenFramebuffers(1, &t.fbo)
	gl.GenTextures(1, &t.tex)
	gl.BindTexture(gl.TEXTURE_2D, t.tex)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.SRGB8_ALPHA8, int32(width), int32(height), 0, gl.RGBA, gl.UNSIGNED_BYTE, nil)
	gl.BindTexture(gl.TEXTURE_2D, 0)

	gl.BindFramebuffer(gl.FRAMEBUFFER, t.fbo)
	gl.FramebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, t.tex, 0)
	status := gl.CheckFramebufferStatus(gl.FRAMEBUFFER)
	gl.BindFramebuffer(gl.FRAMEBUFFER, 0)
	if status != gl.FRAMEBUFFER_COMPLETE {
		t.Dispose()
		return nil, fmt.Errorf("render2d: framebuffer is incomplete (0x%X)", status)
	}
	return t, nil
}

// Texture returns a UI-compatible handle for the color attachment.
func (t *Target) Texture() render.Texture {
	return render.NewTexture(render.TextureID(t.tex), t.width, t.height, [4]float32{0, 0, 1, 1})
}

// Size returns the target size in pixels.
func (t *Target) Size() (int, int) { return t.width, t.height }

// Dispose releases the framebuffer and its texture.
func (t *Target) Dispose() {
	if t.fbo != 0 {
		gl.DeleteFramebuffers(1, &t.fbo)
		t.fbo = 0
	}
	if t.tex != 0 {
		gl.DeleteTextures(1, &t.tex)
		t.tex = 0
	}
}

type batch struct {
	texture    uint32
	indexStart int
	indexCount int
}

// SceneRenderer is the rendering surface used by the editor. *Renderer is the
// GL implementation; headless or alternative backends can implement it too.
type SceneRenderer interface {
	Begin(target *Target)
	Draw(world *scene.World, camera *Camera, textures assets.Source)
	DrawGrid(camera *Camera, step float32, clr engmath.Vec4)
	DrawAxes(camera *Camera, xColor, yColor engmath.Vec4)
	DrawOutline(min, size engmath.Vec2, thickness float32, clr engmath.Vec4)
	DrawLine(a, b engmath.Vec2, thickness float32, clr engmath.Vec4)
	DrawFill(min, size engmath.Vec2, clr engmath.Vec4)
	Flush(camera *Camera)
	End()
}

// Renderer draws sprites with a single shader and dynamic buffers.
type Renderer struct {
	program     uint32
	vao, vbo    uint32
	ebo         uint32
	uProjection int32
	uTexture    int32
	white       uint32
	whiteHandle render.Texture
	width       int
	height      int

	scratchVerts   []float32
	scratchIndices []uint32
}

// NewRenderer compiles the sprite shader and creates GPU resources.
func NewRenderer() (*Renderer, error) {
	r := &Renderer{}
	program, err := createProgram(vertexSource, fragmentSource)
	if err != nil {
		return nil, err
	}
	r.program = program
	r.uProjection = gl.GetUniformLocation(program, gl.Str("uProjection\x00"))
	r.uTexture = gl.GetUniformLocation(program, gl.Str("uTexture\x00"))

	gl.GenVertexArrays(1, &r.vao)
	gl.BindVertexArray(r.vao)
	gl.GenBuffers(1, &r.vbo)
	gl.GenBuffers(1, &r.ebo)
	gl.BindBuffer(gl.ARRAY_BUFFER, r.vbo)
	const stride = 8 * 4
	setAttrib(0, 2, stride, 0)
	setAttrib(1, 4, stride, 2*4)
	setAttrib(2, 2, stride, 6*4)
	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, r.ebo)
	gl.BindVertexArray(0)

	gl.GenTextures(1, &r.white)
	gl.BindTexture(gl.TEXTURE_2D, r.white)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	pixel := []uint8{255, 255, 255, 255}
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA, 1, 1, 0, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pixel))
	gl.BindTexture(gl.TEXTURE_2D, 0)
	r.whiteHandle = render.NewTexture(render.TextureID(r.white), 1, 1, [4]float32{0, 0, 1, 1})

	return r, nil
}

// Begin binds the target and prepares the game pass.
func (r *Renderer) Begin(target *Target) {
	r.width, r.height = target.width, target.height
	gl.BindFramebuffer(gl.FRAMEBUFFER, target.fbo)
	gl.Viewport(0, 0, int32(target.width), int32(target.height))
	gl.Disable(gl.SCISSOR_TEST)
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
	gl.ClearColor(0.07, 0.08, 0.10, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
}

// spriteUV returns the sprite's source rectangle, mirrored horizontally when
// FlipX is set.
func spriteUV(sprite *scene.Sprite) [4]float32 {
	uv := sprite.UV
	if sprite.FlipX {
		uv[0], uv[2] = uv[2], uv[0]
	}
	return uv
}

// Draw renders all sprites in world order, batching consecutive textures.
func (r *Renderer) Draw(world *scene.World, camera *Camera, textures assets.Source) {
	objects := append([]*scene.GameObject(nil), world.Objects()...)
	sort.SliceStable(objects, func(i, j int) bool {
		zi, zj := 0, 0
		if objects[i].Sprite != nil {
			zi = objects[i].Sprite.Z
		}
		if objects[j].Sprite != nil {
			zj = objects[j].Sprite.Z
		}
		return zi < zj
	})

	var vertices []float32
	var indices []uint32
	var batches []batch

	emitSprite := func(obj *scene.GameObject) {
		if obj.Sprite == nil || obj.Hidden {
			return
		}
		texture := r.whiteHandle
		if obj.Sprite.Texture != "" && textures != nil {
			if tex, ok := textures.Get(obj.Sprite.Texture); ok {
				texture = tex
			}
		}
		if len(batches) == 0 || batches[len(batches)-1].texture != uint32(texture.TextureID()) {
			batches = append(batches, batch{
				texture:    uint32(texture.TextureID()),
				indexStart: len(indices),
			})
		}

		corners := obj.Transform.Corners()
		uv := spriteUV(obj.Sprite)
		clr := obj.Sprite.Color
		if clr == (engmath.Vec4{}) {
			clr = engmath.Vec4{1, 1, 1, 1}
		}

		base := uint32(len(vertices) / 8)
		vertices = append(vertices,
			corners[0].X(), corners[0].Y(), clr.X(), clr.Y(), clr.Z(), clr.W(), uv[0], uv[1],
			corners[1].X(), corners[1].Y(), clr.X(), clr.Y(), clr.Z(), clr.W(), uv[2], uv[1],
			corners[2].X(), corners[2].Y(), clr.X(), clr.Y(), clr.Z(), clr.W(), uv[2], uv[3],
			corners[3].X(), corners[3].Y(), clr.X(), clr.Y(), clr.Z(), clr.W(), uv[0], uv[3],
		)
		indices = append(indices, base, base+1, base+2, base, base+2, base+3)
		batches[len(batches)-1].indexCount += 6
	}

	// Negative Z sprites are backgrounds: emit them before tile layers so
	// ground, decorations and platforms draw on top.
	for _, obj := range objects {
		if obj.Sprite != nil && !obj.Hidden && obj.Sprite.Z < 0 {
			emitSprite(obj)
		}
	}

	// Tile layers are emitted back-to-front before the remaining objects.
	for _, tm := range world.Tilemaps {
		if tm == nil || tm.Hidden || len(tm.Tiles) == 0 {
			continue
		}
		texture := r.whiteHandle
		if tm.Texture != "" && textures != nil {
			if tex, ok := textures.Get(tm.Texture); ok {
				texture = tex
			}
		}
		started := false
		clr := engmath.Vec4{1, 1, 1, tm.Alpha()}
		for row := 0; row < tm.Rows; row++ {
			for col := 0; col < tm.Cols; col++ {
				tile := tm.TileAt(col, row)
				if tile < 0 {
					continue
				}
				uv := tm.AtlasUV(tile)
				if uv == ([4]float32{}) {
					continue
				}
				if !started || batches[len(batches)-1].texture != uint32(texture.TextureID()) {
					batches = append(batches, batch{
						texture:    uint32(texture.TextureID()),
						indexStart: len(indices),
					})
					started = true
				}
				min, size := tm.CellRect(col, row)
				max := min.Add(size)
				base := uint32(len(vertices) / 8)
				if tm.Slope != 0 {
					// A sheared quad: diagonal top edge, full tile of thickness
					// below it, so adjacent slope tiles form a solid ramp.
					leftTop, rightTop := min.Y(), max.Y()
					if tm.Slope < 0 {
						leftTop, rightTop = max.Y(), min.Y()
					}
					leftBottom := leftTop - float32(tm.TileH)
					rightBottom := rightTop - float32(tm.TileH)
					vertices = append(vertices,
						min.X(), leftBottom, clr.X(), clr.Y(), clr.Z(), clr.W(), uv[0], uv[1],
						max.X(), rightBottom, clr.X(), clr.Y(), clr.Z(), clr.W(), uv[2], uv[1],
						max.X(), rightTop, clr.X(), clr.Y(), clr.Z(), clr.W(), uv[2], uv[3],
						min.X(), leftTop, clr.X(), clr.Y(), clr.Z(), clr.W(), uv[0], uv[3],
					)
					indices = append(indices, base, base+1, base+2, base, base+2, base+3)
					batches[len(batches)-1].indexCount += 6
					continue
				}
				vertices = append(vertices,
					min.X(), min.Y(), clr.X(), clr.Y(), clr.Z(), clr.W(), uv[0], uv[1],
					max.X(), min.Y(), clr.X(), clr.Y(), clr.Z(), clr.W(), uv[2], uv[1],
					max.X(), max.Y(), clr.X(), clr.Y(), clr.Z(), clr.W(), uv[2], uv[3],
					min.X(), max.Y(), clr.X(), clr.Y(), clr.Z(), clr.W(), uv[0], uv[3],
				)
				indices = append(indices, base, base+1, base+2, base, base+2, base+3)
				batches[len(batches)-1].indexCount += 6
			}
		}
	}

	// Remaining sprites keep the stable Z order; Z=0 draws in insertion order.
	for _, obj := range objects {
		if obj.Sprite != nil && !obj.Hidden && obj.Sprite.Z >= 0 {
			emitSprite(obj)
		}
	}

	if len(indices) == 0 {
		return
	}

	gl.UseProgram(r.program)
	mvp := camera.viewProjection(r.width, r.height)
	gl.UniformMatrix4fv(r.uProjection, 1, false, &mvp[0])
	gl.Uniform1i(r.uTexture, 0)

	gl.BindVertexArray(r.vao)
	gl.BindBuffer(gl.ARRAY_BUFFER, r.vbo)
	gl.BufferData(gl.ARRAY_BUFFER, len(vertices)*4, gl.Ptr(vertices), gl.STREAM_DRAW)
	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, r.ebo)
	gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, len(indices)*4, gl.Ptr(indices), gl.STREAM_DRAW)

	gl.ActiveTexture(gl.TEXTURE0)
	for _, b := range batches {
		gl.BindTexture(gl.TEXTURE_2D, b.texture)
		gl.DrawElements(gl.TRIANGLES, int32(b.indexCount), gl.UNSIGNED_INT,
			gl.PtrOffset(b.indexStart*4))
	}
}

// End restores the default framebuffer and neutral GL state.
func (r *Renderer) End() {
	gl.BindFramebuffer(gl.FRAMEBUFFER, 0)
	gl.BindVertexArray(0)
	gl.UseProgram(0)
	gl.Disable(gl.SCISSOR_TEST)
}

// Dispose releases renderer resources.
func (r *Renderer) Dispose() {
	if r.vao != 0 {
		gl.DeleteVertexArrays(1, &r.vao)
	}
	if r.vbo != 0 {
		gl.DeleteBuffers(1, &r.vbo)
	}
	if r.ebo != 0 {
		gl.DeleteBuffers(1, &r.ebo)
	}
	if r.white != 0 {
		gl.DeleteTextures(1, &r.white)
	}
	if r.program != 0 {
		gl.DeleteProgram(r.program)
	}
}

func setAttrib(index uint32, size int32, stride, offset int) {
	gl.VertexAttribPointer(index, size, gl.FLOAT, false, int32(stride), gl.PtrOffset(offset))
	gl.EnableVertexAttribArray(index)
}

func createProgram(vertSource, fragSource string) (uint32, error) {
	vert, err := compileShader(vertSource, gl.VERTEX_SHADER)
	if err != nil {
		return 0, err
	}
	frag, err := compileShader(fragSource, gl.FRAGMENT_SHADER)
	if err != nil {
		return 0, err
	}
	program := gl.CreateProgram()
	gl.AttachShader(program, vert)
	gl.AttachShader(program, frag)
	gl.LinkProgram(program)
	var status int32
	gl.GetProgramiv(program, gl.LINK_STATUS, &status)
	if status == gl.FALSE {
		var n int32
		gl.GetProgramiv(program, gl.INFO_LOG_LENGTH, &n)
		log := strings.Repeat("\x00", int(n)+1)
		gl.GetProgramInfoLog(program, n, nil, gl.Str(log))
		return 0, fmt.Errorf("render2d: link failed: %s", log)
	}
	gl.DeleteShader(vert)
	gl.DeleteShader(frag)
	return program, nil
}

func compileShader(source string, kind uint32) (uint32, error) {
	shader := gl.CreateShader(kind)
	csource, free := gl.Strs(source, "\x00")
	gl.ShaderSource(shader, 1, csource, nil)
	free()
	gl.CompileShader(shader)
	var status int32
	gl.GetShaderiv(shader, gl.COMPILE_STATUS, &status)
	if status == gl.FALSE {
		var n int32
		gl.GetShaderiv(shader, gl.INFO_LOG_LENGTH, &n)
		log := strings.Repeat("\x00", int(n)+1)
		gl.GetShaderInfoLog(shader, n, nil, gl.Str(log))
		return 0, fmt.Errorf("render2d: shader compile failed: %s", log)
	}
	return shader, nil
}
