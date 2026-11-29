package render2d

import (
	"math"
	"testing"

	engmath "github.com/Dmitry-dms/mgui/engine/math"
)

func TestCameraScreenToWorld(t *testing.T) {
	c := NewCamera()
	c.Position = engmath.Vec2{100, 50}
	c.Zoom = 2

	if got := c.ScreenToWorld(0, 450, 800, 450); got != (engmath.Vec2{100, 50}) {
		t.Fatalf("bottom-left = %v, want (100,50)", got)
	}
	if got := c.ScreenToWorld(800, 0, 800, 450); got != (engmath.Vec2{500, 275}) {
		t.Fatalf("top-right = %v, want (500,275)", got)
	}
}

func TestCameraZoomAtKeepsPointFixed(t *testing.T) {
	c := NewCamera()
	c.Position = engmath.Vec2{100, 50}
	c.Zoom = 1

	before := c.ScreenToWorld(400, 200, 800, 450)
	c.ZoomAt(400, 200, 800, 450, 2)
	after := c.ScreenToWorld(400, 200, 800, 450)

	if math.Abs(float64(before.X()-after.X())) > 1e-4 || math.Abs(float64(before.Y()-after.Y())) > 1e-4 {
		t.Fatalf("zoom moved the screen point: before=%v after=%v", before, after)
	}
	if c.Zoom != 2 {
		t.Fatalf("zoom = %v, want 2", c.Zoom)
	}
}
