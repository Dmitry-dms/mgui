package render

import "testing"

func TestRectIntersect(t *testing.T) {
	tests := []struct {
		name string
		a    Rect
		b    Rect
		want Rect
	}{
		{
			name: "fully nested",
			a:    NewRect(0, 0, 100, 100),
			b:    NewRect(10, 10, 20, 20),
			want: NewRect(10, 10, 20, 20),
		},
		{
			name: "partially overlapping",
			a:    NewRect(0, 0, 100, 100),
			b:    NewRect(50, 50, 100, 100),
			want: NewRect(50, 50, 50, 50),
		},
		{
			name: "disjoint",
			a:    NewRect(0, 0, 10, 10),
			b:    NewRect(20, 20, 10, 10),
			want: Rect{},
		},
		{
			name: "touching edges do not overlap",
			a:    NewRect(0, 0, 10, 10),
			b:    NewRect(10, 0, 10, 10),
			want: Rect{},
		},
		{
			name: "zero width is empty",
			a:    NewRect(0, 0, 0, 10),
			b:    NewRect(0, 0, 10, 10),
			want: Rect{},
		},
		{
			name: "infinite with finite returns finite",
			a:    InfiniteRect,
			b:    NewRect(1, 2, 3, 4),
			want: NewRect(1, 2, 3, 4),
		},
		{
			name: "infinite with infinite stays infinite",
			a:    InfiniteRect,
			b:    InfiniteRect,
			want: InfiniteRect,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.Intersect(tt.b); got != tt.want {
				t.Fatalf("Intersect(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
			// Intersection must be commutative.
			if got := tt.b.Intersect(tt.a); got != tt.want {
				t.Fatalf("reverse Intersect(%v, %v) = %v, want %v", tt.b, tt.a, got, tt.want)
			}
		})
	}
}

func TestRectEmpty(t *testing.T) {
	tests := []struct {
		r    Rect
		want bool
	}{
		{Rect{}, true},
		{NewRect(0, 0, 0, 10), true},
		{NewRect(0, 0, 10, 0), true},
		{NewRect(0, 0, 1, 1), false},
		{InfiniteRect, false},
	}
	for _, tt := range tests {
		if got := tt.r.Empty(); got != tt.want {
			t.Fatalf("%v.Empty() = %v, want %v", tt.r, got, tt.want)
		}
	}
}

func TestRectContains(t *testing.T) {
	r := NewRect(10, 20, 30, 40)
	tests := []struct {
		x, y float32
		want bool
	}{
		{10, 20, true},
		{39.9, 59.9, true},
		{40, 30, false}, // right edge
		{20, 60, false}, // bottom edge
		{9.9, 30, false},
		{20, 19.9, false},
	}
	for _, tt := range tests {
		if got := r.Contains(tt.x, tt.y); got != tt.want {
			t.Fatalf("Contains(%v, %v) = %v, want %v", tt.x, tt.y, got, tt.want)
		}
	}
	if NewRect(0, 0, 0, 0).Contains(0, 0) {
		t.Fatal("empty rect must not contain points")
	}
}
