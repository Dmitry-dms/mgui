// Package physics2d provides a small axis-aligned 2D physics core: bodies,
// overlap queries and impulse-based separation. It depends only on engine/math so
// the runtime can use it without a graphics context.
package physics2d

import engmath "github.com/Dmitry-dms/mgui/engine/math"

// Body is an axis-aligned dynamic body. Position is the center of the box.
type Body struct {
	Position engmath.Vec2
	Size     engmath.Vec2
	Velocity engmath.Vec2
	// InvMass is 0 for static bodies, 1 for dynamic bodies.
	InvMass float32
}

// NewBody creates a dynamic body from its bottom-left corner and size.
func NewBody(min, size engmath.Vec2) *Body {
	return &Body{
		Position: min.Add(size.Mul(0.5)),
		Size:     size,
		InvMass:  1,
	}
}

// Min returns the bottom-left corner.
func (b *Body) Min() engmath.Vec2 {
	return b.Position.Sub(b.Size.Mul(0.5))
}

// Max returns the top-right corner.
func (b *Body) Max() engmath.Vec2 {
	return b.Position.Add(b.Size.Mul(0.5))
}

// MoveToMin places the body by its bottom-left corner.
func (b *Body) MoveToMin(min engmath.Vec2) {
	b.Position = min.Add(b.Size.Mul(0.5))
}

// Overlap returns the minimum translation vector that moves a out of b and
// reports whether the two boxes intersect. Touching boxes do not overlap.
func Overlap(a, b *Body) (engmath.Vec2, bool) {
	aMin, aMax := a.Min(), a.Max()
	bMin, bMax := b.Min(), b.Max()

	overlapX := min32(aMax.X(), bMax.X()) - max32(aMin.X(), bMin.X())
	if overlapX <= 0 {
		return engmath.Vec2{}, false
	}
	overlapY := min32(aMax.Y(), bMax.Y()) - max32(aMin.Y(), bMin.Y())
	if overlapY <= 0 {
		return engmath.Vec2{}, false
	}

	if overlapX < overlapY {
		if a.Position.X() < b.Position.X() {
			return engmath.Vec2{-overlapX, 0}, true
		}
		return engmath.Vec2{overlapX, 0}, true
	}
	if a.Position.Y() < b.Position.Y() {
		return engmath.Vec2{0, -overlapY}, true
	}
	return engmath.Vec2{0, overlapY}, true
}

// Resolve separates two overlapping bodies along the axis of least penetration
// and reflects their relative velocity. restitution is typically in [0,1].
func Resolve(a, b *Body, restitution float32) bool {
	mtv, ok := Overlap(a, b)
	if !ok {
		return false
	}
	totalInv := a.InvMass + b.InvMass
	if totalInv == 0 {
		return true
	}

	a.Position = a.Position.Add(mtv.Mul(a.InvMass / totalInv))
	b.Position = b.Position.Sub(mtv.Mul(b.InvMass / totalInv))

	depth := mtv.Len()
	if depth == 0 {
		return true
	}
	n := mtv.Mul(1 / depth)
	rv := a.Velocity.Sub(b.Velocity)
	velAlongNormal := rv.Dot(n)
	if velAlongNormal >= 0 {
		return true
	}

	j := -(1 + restitution) * velAlongNormal / totalInv
	impulse := n.Mul(j)
	a.Velocity = a.Velocity.Add(impulse.Mul(a.InvMass))
	b.Velocity = b.Velocity.Sub(impulse.Mul(b.InvMass))
	return true
}

func min32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func max32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
