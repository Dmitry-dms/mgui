package render

// ClipStack tracks nested clipping rectangles for the current widget space.
//
// The zero value is ready to use and means "no clipping". Push intersects the
// new rect with the current one, so Current always returns the effective clip.
// Pop restores the previous intersection.
type ClipStack struct {
	rects   []Rect
	current Rect
	bounded bool
}

// Reset removes every pushed rect and returns the stack to the unbounded state.
// The underlying storage is reused.
func (s *ClipStack) Reset() {
	s.rects = s.rects[:0]
	s.current = Rect{}
	s.bounded = false
}

// Push intersect r with the current clip and makes it active.
func (s *ClipStack) Push(r Rect) {
	if !s.bounded {
		s.current = r
		s.bounded = true
	} else {
		s.current = s.current.Intersect(r)
	}
	s.rects = append(s.rects, s.current)
}

// Pop removes the last pushed rect. Popping an empty stack is a no-op.
func (s *ClipStack) Pop() {
	if len(s.rects) == 0 {
		return
	}
	s.rects = s.rects[:len(s.rects)-1]
	if len(s.rects) == 0 {
		s.current = Rect{}
		s.bounded = false
		return
	}
	s.current = s.rects[len(s.rects)-1]
}

// Current returns the effective clipping rectangle.
func (s *ClipStack) Current() Rect {
	if !s.bounded {
		return InfiniteRect
	}
	return s.current
}

// Bounded reports whether any clip has been pushed.
func (s *ClipStack) Bounded() bool {
	return s.bounded
}

// Depth returns the number of pushed rectangles.
func (s *ClipStack) Depth() int {
	return len(s.rects)
}
