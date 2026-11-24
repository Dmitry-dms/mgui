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

func TestTransformRotation(t *testing.T) {
	tr := Transform{
		Position: mgl32.Vec2{0, 0},
		Scale:    mgl32.Vec2{10, 20},
		Rotation: 90,
	}
	if got := tr.Center(); got != (mgl32.Vec2{5, 10}) {
		t.Fatalf("center = %v", got)
	}

	corners := tr.Corners()
	want := [4]mgl32.Vec2{{15, 5}, {15, 15}, {-5, 15}, {-5, 5}}
	for i := range corners {
		if delta := corners[i].Sub(want[i]).Len(); delta > 1e-4 {
			t.Fatalf("corner %d = %v, want %v", i, corners[i], want[i])
		}
	}

	min, max := tr.AABB()
	if min != (mgl32.Vec2{-5, 5}) || max != (mgl32.Vec2{15, 15}) {
		t.Fatalf("aabb = %v..%v", min, max)
	}
	if !tr.Contains(mgl32.Vec2{5, 10}) {
		t.Fatal("center must be inside")
	}
	if tr.Contains(mgl32.Vec2{0, 0}) {
		t.Fatal("unrotated corner must be outside after 90 degree rotation")
	}
}

func TestWorldCloneIsIndependent(t *testing.T) {
	w := NewWorld()
	w.SetBounds(320, 180)
	obj := NewGameObject("sprite", mgl32.Vec2{10, 20}, mgl32.Vec2{32, 32})
	obj.Sprite = NewSprite("mario")
	obj.Velocity = mgl32.Vec2{1, 2}
	w.Add(obj)

	clone := w.Clone()
	if len(clone.Objects()) != 1 {
		t.Fatalf("clone objects = %d", len(clone.Objects()))
	}
	co := clone.Objects()[0]
	co.Transform.Position[0] = 100
	co.Velocity[1] = 50
	co.Sprite.Color[0] = 0.5

	if obj.Transform.Position.X() == 100 || obj.Velocity.Y() == 50 || obj.Sprite.Color.X() == 0.5 {
		t.Fatal("clone shares mutable state with the original")
	}
	if clone.Bounds != w.Bounds || co.ID != obj.ID {
		t.Fatal("clone must keep bounds and IDs")
	}
}

func TestWorldResolvesSolidCollisions(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	a := NewGameObject("a", mgl32.Vec2{0, 0}, mgl32.Vec2{20, 20})
	b := NewGameObject("b", mgl32.Vec2{30, 0}, mgl32.Vec2{20, 20})
	a.Solid, b.Solid = true, true
	a.Velocity = mgl32.Vec2{100, 0}
	b.Velocity = mgl32.Vec2{-100, 0}
	w.Add(a)
	w.Add(b)

	w.Update(0.1)

	if a.Transform.Position.X()+a.Transform.Scale.X() > b.Transform.Position.X() {
		t.Fatalf("solid objects still overlap: a=%v b=%v", a.Transform.Position, b.Transform.Position)
	}
	if a.Velocity.X() >= 0 || b.Velocity.X() <= 0 {
		t.Fatalf("collision did not reflect velocities: %v %v", a.Velocity, b.Velocity)
	}
}

func TestWorldNonSolidObjectsPassThrough(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	a := NewGameObject("a", mgl32.Vec2{0, 0}, mgl32.Vec2{20, 20})
	b := NewGameObject("b", mgl32.Vec2{30, 0}, mgl32.Vec2{20, 20})
	a.Velocity = mgl32.Vec2{100, 0}
	b.Velocity = mgl32.Vec2{-100, 0}
	w.Add(a)
	w.Add(b)

	w.Update(0.1)

	if a.Velocity.X() != 100 || b.Velocity.X() != -100 {
		t.Fatalf("non-solid objects collided: %v %v", a.Velocity, b.Velocity)
	}
}

func TestWorldVelocityAndBounce(t *testing.T) {
	w := NewWorld()
	w.SetBounds(100, 100)
	obj := NewGameObject("box", mgl32.Vec2{0, 0}, mgl32.Vec2{10, 10})
	obj.Velocity = mgl32.Vec2{50, 10}
	w.Add(obj)

	w.Update(1)
	if obj.Transform.Position != (mgl32.Vec2{50, 10}) {
		t.Fatalf("position = %v, want (50,10)", obj.Transform.Position)
	}
	w.Update(2) // 50 + 100 -> clamp to 90, bounce
	if obj.Transform.Position.X() != 90 || obj.Velocity.X() >= 0 {
		t.Fatalf("after bounce position=%v velocity=%v", obj.Transform.Position, obj.Velocity)
	}
	if obj.Transform.Position.Y()+obj.Transform.Scale.Y() > 100 {
		t.Fatalf("object left the bounds: %v", obj.Transform.Position)
	}
}
