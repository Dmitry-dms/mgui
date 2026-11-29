package math

import (
	"math"
	"testing"
)

func TestVec2Operations(t *testing.T) {
	a := Vec2{3, 4}
	b := Vec2{1, -2}
	if got := a.Add(b); got != (Vec2{4, 2}) {
		t.Fatalf("Add = %v", got)
	}
	if got := a.Sub(b); got != (Vec2{2, 6}) {
		t.Fatalf("Sub = %v", got)
	}
	if got := a.Mul(2); got != (Vec2{6, 8}) {
		t.Fatalf("Mul = %v", got)
	}
	if got := a.Dot(b); got != -5 {
		t.Fatalf("Dot = %v", got)
	}
	if got := a.LenSqr(); got != 25 {
		t.Fatalf("LenSqr = %v", got)
	}
	if got := a.Len(); got != 5 {
		t.Fatalf("Len = %v", got)
	}
	n := a.Normalize()
	if math.Abs(float64(n.Len()-1)) > 1e-6 {
		t.Fatalf("Normalize length = %v", n.Len())
	}
	zero := Vec2{}
	if zero.Normalize() != (Vec2{}) {
		t.Fatal("zero vector normalizes to non-zero")
	}
}

func TestMat4OrthoAndMultiply(t *testing.T) {
	m := Ortho(0, 800, 0, 450, -1, 1)
	want := Mat4{
		2.0 / 800, 0, 0, 0,
		0, 2.0 / 450, 0, 0,
		0, 0, -1, 0,
		-1, -1, 0, 1,
	}
	for i := range m {
		if math.Abs(float64(m[i]-want[i])) > 1e-6 {
			t.Fatalf("Ortho[%d] = %v, want %v", i, m[i], want[i])
		}
	}

	identity := Mat4{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	if got := m.Mul4(identity); got != m {
		t.Fatalf("Mul4(identity) = %v", got)
	}

	scale := Scale3D(2, 3, 1)
	translate := Translate3D(10, 20, 0)
	combined := scale.Mul4(translate)
	// Column-major: scale on the diagonal; the translation column is scaled.
	if combined[0] != 2 || combined[5] != 3 || combined[12] != 20 || combined[13] != 60 || combined[15] != 1 {
		t.Fatalf("scale*translate = %v", combined)
	}
}
