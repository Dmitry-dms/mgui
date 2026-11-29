package render2d

import (
	"testing"

	engmath "github.com/Dmitry-dms/mgui/engine/math"
)

func TestCameraFitToBounds(t *testing.T) {
	c := NewCamera()
	c.FitToBounds(engmath.Vec2{800, 450}, 800, 450, 0)
	if c.Zoom != 1 || c.Position != (engmath.Vec2{0, 0}) {
		t.Fatalf("fit = zoom %v pos %v, want zoom 1 pos (0,0)", c.Zoom, c.Position)
	}

	c.FitToBounds(engmath.Vec2{800, 450}, 1600, 900, 0)
	if c.Zoom != 2 {
		t.Fatalf("zoom = %v, want 2", c.Zoom)
	}
	min, max := c.ViewBounds(1600, 900)
	if min != (engmath.Vec2{0, 0}) || max != (engmath.Vec2{800, 450}) {
		t.Fatalf("view = %v..%v", min, max)
	}
}

func TestAppendLineBuildsQuad(t *testing.T) {
	var verts []float32
	var indices []uint32
	appendLine(&verts, &indices,
		engmath.Vec2{10, 20}, engmath.Vec2{110, 20}, 2, engmath.Vec4{1, 1, 1, 1})

	if len(verts) != 4*8 {
		t.Fatalf("vertices = %d, want %d", len(verts), 4*8)
	}
	if len(indices) != 6 {
		t.Fatalf("indices = %d, want 6", len(indices))
	}
	// The quad is 2 units tall and centered on y=20.
	for i := 0; i < len(verts); i += 8 {
		y := verts[i+1]
		if y != 19 && y != 21 {
			t.Fatalf("vertex %d y = %v, want 19 or 21", i/8, y)
		}
	}
}

func TestAppendQuadBuildsRect(t *testing.T) {
	var verts []float32
	var indices []uint32
	appendQuad(&verts, &indices, 10, 20, 30, 50, engmath.Vec4{1, 0, 0, 1})

	if len(verts) != 4*8 || len(indices) != 6 {
		t.Fatalf("verts=%d indices=%d", len(verts), len(indices))
	}
	if verts[0] != 10 || verts[1] != 20 || verts[16] != 30 || verts[17] != 50 {
		t.Fatalf("corners = %v", verts)
	}
}

func TestCameraViewBounds(t *testing.T) {
	c := NewCamera()
	c.Position = engmath.Vec2{100, 50}
	c.Zoom = 2

	min, max := c.ViewBounds(800, 450)
	if min != (engmath.Vec2{100, 50}) {
		t.Fatalf("min = %v", min)
	}
	if max != (engmath.Vec2{500, 275}) {
		t.Fatalf("max = %v", max)
	}
}
