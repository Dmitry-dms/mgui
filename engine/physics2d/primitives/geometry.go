package primitives

import (
	"math"

	mgl "github.com/Dmitry-dms/mgui/engine/math"
)

// Line2D is a line segment used by the intersection queries.
type Line2D struct {
	from, to mgl.Vec2
}

// NewLine2D builds a line segment from two points.
func NewLine2D(from, to mgl.Vec2) *Line2D {
	return &Line2D{from: from, to: to}
}

// From returns the start point.
func (l *Line2D) From() mgl.Vec2 { return l.from }

// To returns the end point.
func (l *Line2D) To() mgl.Vec2 { return l.to }

// LenSqr returns the squared segment length.
func (l *Line2D) LenSqr() float32 { return l.to.Sub(l.from).LenSqr() }

const compareEpsilon float64 = 10e-6

// compareFloat32 compares floats with a mixed absolute/relative epsilon.
func compareFloat32(x, y float32) bool {
	return math.Abs(float64(x-y)) <= compareEpsilon*math.Max(1, math.Max(math.Abs(float64(x)), math.Abs(float64(y))))
}

// rotateVec rotates vec around origin by angleDeg degrees.
func rotateVec(vec *mgl.Vec2, angleDeg float32, origin mgl.Vec2) {
	x := vec.X() - origin.X()
	y := vec.Y() - origin.Y()

	rad := float64(angleDeg * math.Pi / 180)
	cos := float32(math.Cos(rad))
	sin := float32(math.Sin(rad))

	vec[0] = x*cos - y*sin + origin.X()
	vec[1] = x*sin + y*cos + origin.Y()
}

// mulVec multiplies two vectors component-wise.
func mulVec(a, b mgl.Vec2) mgl.Vec2 {
	return mgl.Vec2{a.X() * b.X(), a.Y() * b.Y()}
}
