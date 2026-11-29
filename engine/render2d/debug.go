package render2d

import (
	"math"

	engmath "github.com/Dmitry-dms/mgui/engine/math"
	"github.com/go-gl/gl/v4.2-core/gl"
)

// DrawGrid draws axis-aligned grid lines over the visible world area. step is
// the cell size in world units. Lines stay one pixel wide at any zoom.
func (r *Renderer) DrawGrid(camera *Camera, step float32, clr engmath.Vec4) {
	if step <= 0 {
		return
	}
	zoom := camera.Zoom
	if zoom <= 0 {
		zoom = 1
	}
	min, max := camera.ViewBounds(r.width, r.height)
	thickness := 1 / zoom

	startX := float32(math.Floor(float64(min.X()/step))) * step
	for x := startX; x <= max.X(); x += step {
		appendLine(&r.scratchVerts, &r.scratchIndices,
			engmath.Vec2{x, min.Y()}, engmath.Vec2{x, max.Y()}, thickness, clr)
	}
	startY := float32(math.Floor(float64(min.Y()/step))) * step
	for y := startY; y <= max.Y(); y += step {
		appendLine(&r.scratchVerts, &r.scratchIndices,
			engmath.Vec2{min.X(), y}, engmath.Vec2{max.X(), y}, thickness, clr)
	}
	r.drawSolid(camera)
}

// DrawAxes draws the world X (red) and Y (green) axes.
func (r *Renderer) DrawAxes(camera *Camera, xColor, yColor engmath.Vec4) {
	zoom := camera.Zoom
	if zoom <= 0 {
		zoom = 1
	}
	min, max := camera.ViewBounds(r.width, r.height)
	thickness := 1.5 / zoom
	if min.Y() <= 0 && max.Y() >= 0 {
		appendLine(&r.scratchVerts, &r.scratchIndices,
			engmath.Vec2{min.X(), 0}, engmath.Vec2{max.X(), 0}, thickness, xColor)
	}
	if min.X() <= 0 && max.X() >= 0 {
		appendLine(&r.scratchVerts, &r.scratchIndices,
			engmath.Vec2{0, min.Y()}, engmath.Vec2{0, max.Y()}, thickness, yColor)
	}
	r.drawSolid(camera)
}

// DrawOutline draws a world-space rectangle outline.
func (r *Renderer) DrawOutline(min, size engmath.Vec2, thickness float32, clr engmath.Vec4) {
	if size.X() < 0 || size.Y() < 0 {
		return
	}
	max := min.Add(size)
	a := min
	b := engmath.Vec2{max.X(), min.Y()}
	c := max
	d := engmath.Vec2{min.X(), max.Y()}
	appendLine(&r.scratchVerts, &r.scratchIndices, a, b, thickness, clr)
	appendLine(&r.scratchVerts, &r.scratchIndices, b, c, thickness, clr)
	appendLine(&r.scratchVerts, &r.scratchIndices, c, d, thickness, clr)
	appendLine(&r.scratchVerts, &r.scratchIndices, d, a, thickness, clr)
}

// DrawLine queues a world-space line segment.
func (r *Renderer) DrawLine(a, b engmath.Vec2, thickness float32, clr engmath.Vec4) {
	appendLine(&r.scratchVerts, &r.scratchIndices, a, b, thickness, clr)
}

// DrawFill queues a filled world-space rectangle, for example a gizmo handle.
func (r *Renderer) DrawFill(min, size engmath.Vec2, clr engmath.Vec4) {
	if size.X() <= 0 || size.Y() <= 0 {
		return
	}
	appendQuad(&r.scratchVerts, &r.scratchIndices,
		min.X(), min.Y(), min.X()+size.X(), min.Y()+size.Y(), clr)
}

// Flush draws geometry queued by DrawOutline/DrawFill or other immediate helpers.
func (r *Renderer) Flush(camera *Camera) {
	r.drawSolid(camera)
}

// drawSolid uploads the scratch geometry and renders it with the white texture.
func (r *Renderer) drawSolid(camera *Camera) {
	if len(r.scratchIndices) == 0 {
		r.scratchVerts = r.scratchVerts[:0]
		r.scratchIndices = r.scratchIndices[:0]
		return
	}

	gl.UseProgram(r.program)
	mvp := camera.viewProjection(r.width, r.height)
	gl.UniformMatrix4fv(r.uProjection, 1, false, &mvp[0])
	gl.Uniform1i(r.uTexture, 0)

	gl.BindVertexArray(r.vao)
	gl.BindBuffer(gl.ARRAY_BUFFER, r.vbo)
	gl.BufferData(gl.ARRAY_BUFFER, len(r.scratchVerts)*4, gl.Ptr(r.scratchVerts), gl.STREAM_DRAW)
	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, r.ebo)
	gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, len(r.scratchIndices)*4, gl.Ptr(r.scratchIndices), gl.STREAM_DRAW)

	gl.ActiveTexture(gl.TEXTURE0)
	gl.BindTexture(gl.TEXTURE_2D, r.white)
	gl.DrawElements(gl.TRIANGLES, int32(len(r.scratchIndices)), gl.UNSIGNED_INT, nil)

	r.scratchVerts = r.scratchVerts[:0]
	r.scratchIndices = r.scratchIndices[:0]
}

func appendLine(vertices *[]float32, indices *[]uint32, a, b engmath.Vec2, thickness float32, clr engmath.Vec4) {
	delta := b.Sub(a)
	length := delta.Len()
	if length == 0 || thickness <= 0 {
		return
	}
	half := thickness / 2
	n := engmath.Vec2{-delta.Y() / length * half, delta.X() / length * half}

	base := uint32(len(*vertices) / 8)
	add := func(p engmath.Vec2) {
		*vertices = append(*vertices,
			p.X(), p.Y(),
			clr.X(), clr.Y(), clr.Z(), clr.W(),
			0, 0)
	}
	add(a.Add(n))
	add(b.Add(n))
	add(b.Sub(n))
	add(a.Sub(n))
	*indices = append(*indices, base, base+1, base+2, base, base+2, base+3)
}

func appendQuad(vertices *[]float32, indices *[]uint32, x0, y0, x1, y1 float32, clr engmath.Vec4) {
	base := uint32(len(*vertices) / 8)
	add := func(x, y float32) {
		*vertices = append(*vertices,
			x, y,
			clr.X(), clr.Y(), clr.Z(), clr.W(),
			0, 0)
	}
	add(x0, y0)
	add(x1, y0)
	add(x1, y1)
	add(x0, y1)
	*indices = append(*indices, base, base+1, base+2, base, base+2, base+3)
}
