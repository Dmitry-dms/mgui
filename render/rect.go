package render

// InfiniteExtent is the half-side used by InfiniteRect.
//
// A large finite value is used instead of math.Inf so that X+W and Y+H stay
// finite and Intersect never produces NaN.
const InfiniteExtent float32 = 1e30

// Rect is an axis-aligned rectangle in logical pixels, Y-down.
//
// The rectangle is half-open along both axes: X and Y are inside, X+W and Y+H
// are outside. A rect with W <= 0 or H <= 0 is empty and clips everything.
type Rect struct {
	X, Y, W, H float32
}

// InfiniteRect is the "no clipping" rectangle. Intersecting it with a finite
// rect returns that rect unchanged.
var InfiniteRect = Rect{
	X: -InfiniteExtent,
	Y: -InfiniteExtent,
	W: 2 * InfiniteExtent,
	H: 2 * InfiniteExtent,
}

// NewRect returns a rectangle with the given origin and size.
func NewRect(x, y, w, h float32) Rect {
	return Rect{X: x, Y: y, W: w, H: h}
}

// Empty reports whether the rectangle has no area.
func (r Rect) Empty() bool {
	return r.W <= 0 || r.H <= 0
}

// Right returns X+W.
func (r Rect) Right() float32 { return r.X + r.W }

// Bottom returns Y+H.
func (r Rect) Bottom() float32 { return r.Y + r.H }

// Contains reports whether the point is inside the rectangle.
// Points on the right or bottom edge are outside.
func (r Rect) Contains(x, y float32) bool {
	if r.Empty() {
		return false
	}
	return x >= r.X && x < r.Right() && y >= r.Y && y < r.Bottom()
}

// Intersect returns the overlap of r and other.
// If the rectangles do not overlap, the result is the zero (empty) Rect.
func (r Rect) Intersect(other Rect) Rect {
	if r.Empty() || other.Empty() {
		return Rect{}
	}

	x0 := max(r.X, other.X)
	y0 := max(r.Y, other.Y)
	x1 := min(r.Right(), other.Right())
	y1 := min(r.Bottom(), other.Bottom())

	if x1 <= x0 || y1 <= y0 {
		return Rect{}
	}
	return Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// IsInfinite reports whether the rectangle is the unbounded sentinel.
func (r Rect) IsInfinite() bool {
	return r == InfiniteRect
}
