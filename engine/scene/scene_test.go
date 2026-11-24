package scene

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestWorldAddAssignsIDs(t *testing.T) {
	w := NewWorld()
	a := w.Add(NewGameObject("a", mgl32.Vec2{10, 20}, mgl32.Vec2{32, 32}))
	b := w.Add(NewGameObject("b", mgl32.Vec2{0, 0}, mgl32.Vec2{8, 8}))

	if a.ID != 1 || b.ID != 2 {
		t.Fatalf("ids = %d, %d; want 1, 2", a.ID, b.ID)
	}
	if len(w.Objects()) != 2 || w.Objects()[1] != b {
		t.Fatalf("objects = %+v", w.Objects())
	}
}

func TestSpriteDefaults(t *testing.T) {
	s := NewSprite("mario")
	if s.Texture != "mario" {
		t.Fatalf("texture = %q", s.Texture)
	}
	if s.UV != [4]float32{0, 1, 1, 0} {
		t.Fatalf("uv = %v", s.UV)
	}
	if s.Color != (mgl32.Vec4{1, 1, 1, 1}) {
		t.Fatalf("color = %v", s.Color)
	}
}
