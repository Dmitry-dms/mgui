package physics2d

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestOverlapSeparatesAlongLeastPenetration(t *testing.T) {
	a := NewBody(mgl32.Vec2{0, 0}, mgl32.Vec2{10, 10})
	b := NewBody(mgl32.Vec2{8, 1}, mgl32.Vec2{10, 10})

	mtv, ok := Overlap(a, b)
	if !ok {
		t.Fatal("boxes must overlap")
	}
	if mtv != (mgl32.Vec2{-2, 0}) {
		t.Fatalf("mtv = %v, want (-2,0)", mtv)
	}

	// Touching boxes are not overlapping.
	c := NewBody(mgl32.Vec2{10, 0}, mgl32.Vec2{10, 10})
	if _, ok := Overlap(a, c); ok {
		t.Fatal("touching boxes must not overlap")
	}
}

func TestResolvePushesApartAndReflectsVelocity(t *testing.T) {
	a := NewBody(mgl32.Vec2{0, 0}, mgl32.Vec2{10, 10})
	b := NewBody(mgl32.Vec2{8, 0}, mgl32.Vec2{10, 10})
	a.Velocity = mgl32.Vec2{5, 0}
	b.Velocity = mgl32.Vec2{-5, 0}

	if !Resolve(a, b, 1) {
		t.Fatal("resolve returned false")
	}
	if _, ok := Overlap(a, b); ok {
		t.Fatalf("bodies still overlap: a=%v b=%v", a.Min(), b.Min())
	}
	if a.Velocity.X() >= 0 || b.Velocity.X() <= 0 {
		t.Fatalf("velocities were not reflected: %v %v", a.Velocity, b.Velocity)
	}
}

func TestStaticBodyDoesNotMove(t *testing.T) {
	wall := NewBody(mgl32.Vec2{0, 0}, mgl32.Vec2{10, 40})
	wall.InvMass = 0
	ball := NewBody(mgl32.Vec2{8, 10}, mgl32.Vec2{10, 10})
	ball.Velocity = mgl32.Vec2{-5, 0}

	before := wall.Position
	Resolve(ball, wall, 0.5)

	if wall.Position != before {
		t.Fatalf("static body moved: %v -> %v", before, wall.Position)
	}
	if ball.Min().X() < wall.Max().X() {
		t.Fatalf("ball was not pushed out: %v", ball.Min())
	}
	if ball.Velocity.X() <= 0 {
		t.Fatalf("ball velocity = %v, want positive", ball.Velocity)
	}
}
