package render

import "testing"

func TestClipStackZeroValueIsUnbounded(t *testing.T) {
	var s ClipStack
	if s.Bounded() {
		t.Fatal("zero value must be unbounded")
	}
	if got := s.Current(); got != InfiniteRect {
		t.Fatalf("Current() = %v, want InfiniteRect", got)
	}
	if s.Depth() != 0 {
		t.Fatalf("Depth() = %d, want 0", s.Depth())
	}
}

func TestClipStackNestedIntersection(t *testing.T) {
	var s ClipStack

	window := NewRect(0, 0, 800, 600)
	s.Push(window)
	if got := s.Current(); got != window {
		t.Fatalf("after first push Current() = %v, want %v", got, window)
	}

	panel := NewRect(100, 100, 300, 200)
	s.Push(panel)
	if got, want := s.Current(), panel.Intersect(window); got != want {
		t.Fatalf("after nested push Current() = %v, want %v", got, want)
	}

	row := NewRect(50, 150, 500, 50)
	s.Push(row)
	want := panel.Intersect(window).Intersect(row)
	if got := s.Current(); got != want {
		t.Fatalf("after deep push Current() = %v, want %v", got, want)
	}

	s.Pop()
	if got := s.Current(); got != panel.Intersect(window) {
		t.Fatalf("after pop Current() = %v, want %v", got, panel.Intersect(window))
	}
	s.Pop()
	if got := s.Current(); got != window {
		t.Fatalf("after second pop Current() = %v, want %v", got, window)
	}
	s.Pop()
	if s.Bounded() || s.Current() != InfiniteRect {
		t.Fatalf("after final pop stack must be unbounded, got %v", s.Current())
	}
}

func TestClipStackEmptyClipStaysEmpty(t *testing.T) {
	var s ClipStack
	s.Push(NewRect(0, 0, 100, 100))
	s.Push(NewRect(200, 200, 10, 10))
	if !s.Current().Empty() {
		t.Fatalf("disjoint clip must be empty, got %v", s.Current())
	}
	s.Push(NewRect(0, 0, 50, 50))
	if !s.Current().Empty() {
		t.Fatalf("empty clip must stay empty, got %v", s.Current())
	}
}

func TestClipStackPopEmptyIsNoop(t *testing.T) {
	var s ClipStack
	s.Pop()
	if s.Bounded() {
		t.Fatal("pop on empty stack must not bound the stack")
	}
}

func TestClipStackReset(t *testing.T) {
	var s ClipStack
	for i := 0; i < 10; i++ {
		s.Push(NewRect(0, 0, 100, 100))
	}
	capacity := cap(s.rects)

	s.Reset()
	if s.Bounded() || s.Depth() != 0 || s.Current() != InfiniteRect {
		t.Fatalf("Reset must clear the stack, got bounded=%v depth=%d current=%v", s.Bounded(), s.Depth(), s.Current())
	}
	if cap(s.rects) != capacity {
		t.Fatalf("Reset must keep capacity: got %d, want %d", cap(s.rects), capacity)
	}
	s.Push(NewRect(0, 0, 10, 10))
	if got := s.Current(); got != NewRect(0, 0, 10, 10) {
		t.Fatalf("stack must work after Reset, got %v", got)
	}
}
