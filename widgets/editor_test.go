package widgets

import (
	"testing"

	"github.com/Dmitry-dms/mgui/utils"
)

func rectEqual(a, b utils.Rect) bool {
	return a.Min == b.Min && a.Max == b.Max
}

func TestEditorStringRoundTrip(t *testing.T) {
	e := &Editor{Buff: &Buffer{Data: []rune("привет, мир")}}
	if got := e.String(); got != "привет, мир" {
		t.Fatalf("String() = %q", got)
	}
}

func TestGetTextSelectionSingleLine(t *testing.T) {
	e := &Editor{
		CharsInfo: []Character{
			{Rune: 'a', Xpos: 0, PenX: 0, Width: 10, absoluteYpos: 0},
			{Rune: 'b', Xpos: 10, PenX: 10, Width: 10, absoluteYpos: 0},
			{Rune: 'c', Xpos: 20, PenX: 20, Width: 10, absoluteYpos: 0},
		},
		Lines:          []Line{{Height: 20}},
		SelectionBegin: 1,
		SelectionEnd:   2,
	}

	text, regions := e.GetTextSelection(100, 200)
	if text != "bc" {
		t.Fatalf("text = %q, want bc", text)
	}
	want := utils.Rect{
		Min: utils.Vec2{X: 110, Y: 200},
		Max: utils.Vec2{X: 130, Y: 220},
	}
	if len(regions) != 1 || !rectEqual(regions[0], want) {
		t.Fatalf("regions = %+v, want [%+v]", regions, want)
	}
}

func TestGetTextSelectionBackwardKeepsRightEdge(t *testing.T) {
	e := &Editor{
		CharsInfo: []Character{
			{Rune: 'a', Xpos: 2, PenX: 0, Width: 12, absoluteYpos: 0},
			{Rune: 'b', Xpos: 14, PenX: 12, Width: 10, absoluteYpos: 0},
			{Rune: 'c', Xpos: 24, PenX: 22, Width: 9, absoluteYpos: 0},
		},
		Lines:          []Line{{Height: 20}},
		SelectionBegin: 2, // anchor on the right
	}

	e.SelectionEnd = 0
	_, left := e.GetTextSelection(100, 200)
	e.SelectionEnd = 1
	_, right := e.GetTextSelection(100, 200)

	if left[0].Max.X != 131 || right[0].Max.X != 131 {
		t.Fatalf("right edge jitters: %v vs %v, want 131", left[0].Max.X, right[0].Max.X)
	}
	if left[0].Min.X != 100 || right[0].Min.X != 112 {
		t.Fatalf("left edges = %v, %v; want 100, 112", left[0].Min.X, right[0].Min.X)
	}
}

func TestGetTextSelectionReversed(t *testing.T) {
	e := &Editor{
		CharsInfo: []Character{
			{Rune: 'a', Xpos: 0, PenX: 0, Width: 10, absoluteYpos: 0},
			{Rune: 'b', Xpos: 10, PenX: 10, Width: 10, absoluteYpos: 0},
		},
		Lines:          []Line{{Height: 20}},
		SelectionBegin: 1,
		SelectionEnd:   0,
	}

	text, regions := e.GetTextSelection(100, 200)
	if text != "ab" {
		t.Fatalf("text = %q, want ab", text)
	}
	if len(regions) != 1 {
		t.Fatalf("regions = %+v, want one line", regions)
	}
	if regions[0].Min.X >= regions[0].Max.X || regions[0].Min.Y >= regions[0].Max.Y {
		t.Fatalf("region must be a valid rectangle: %+v", regions[0])
	}
}

func TestGetTextSelectionMultiLine(t *testing.T) {
	e := &Editor{
		CharsInfo: []Character{
			{Rune: 'a', Xpos: 0, PenX: 0, Width: 10, absoluteYpos: 0},
			{Rune: '\n', Xpos: 10, PenX: 10, Width: 0, absoluteYpos: 0},
			{Rune: 'b', Xpos: 0, PenX: 0, Width: 10, absoluteYpos: 20},
		},
		Lines:          []Line{{Height: 20}, {Height: 20}},
		SelectionBegin: 0,
		SelectionEnd:   2,
	}

	text, regions := e.GetTextSelection(100, 200)
	if text != "a\nb" {
		t.Fatalf("text = %q, want a\\nb", text)
	}
	if len(regions) != 2 {
		t.Fatalf("regions = %+v, want two lines", regions)
	}
	first := utils.Rect{Min: utils.Vec2{X: 100, Y: 200}, Max: utils.Vec2{X: 110, Y: 220}}
	second := utils.Rect{Min: utils.Vec2{X: 100, Y: 220}, Max: utils.Vec2{X: 110, Y: 240}}
	if !rectEqual(regions[0], first) || !rectEqual(regions[1], second) {
		t.Fatalf("regions = %+v, want [%+v %+v]", regions, first, second)
	}
}

func TestStartSelectionDoesNotLeakPreviousEndpoint(t *testing.T) {
	e := &Editor{
		CharsInfo: []Character{
			{Rune: 'a', Xpos: 0, PenX: 0, Width: 10, absoluteYpos: 0},
			{Rune: 'b', Xpos: 10, PenX: 10, Width: 10, absoluteYpos: 0},
			{Rune: '\n', Xpos: 20, PenX: 20, Width: 0, absoluteYpos: 0},
			{Rune: 'c', Xpos: 0, PenX: 0, Width: 10, absoluteYpos: 20},
			{Rune: 'd', Xpos: 10, PenX: 10, Width: 10, absoluteYpos: 20},
		},
		Lines: []Line{{Height: 20}, {Height: 20}},
		// Previous selection ended on the second line.
		SelectionBegin: 3,
		SelectionEnd:   4,
		SelectionPoint: 3,
	}

	// A new press on the first line must not reuse the old endpoint for a frame.
	e.StartSelection(0)
	text, regions := e.GetTextSelection(100, 200)
	if text != "a" {
		t.Fatalf("text = %q, want a", text)
	}
	if len(regions) != 1 || regions[0].Min.Y != 200 || regions[0].Max.Y != 220 {
		t.Fatalf("regions = %+v, want a single first-line rect", regions)
	}
}

func TestIndexAtClampsToLine(t *testing.T) {
	e := &Editor{
		CharsInfo: []Character{
			{Rune: 'a', Xpos: 0, PenX: 0, Width: 10, absoluteYpos: 0},
			{Rune: 'b', Xpos: 10, PenX: 10, Width: 10, absoluteYpos: 0},
			{Rune: '\n', Xpos: 20, PenX: 20, Width: 0, absoluteYpos: 0},
			{Rune: 'c', Xpos: 0, PenX: 0, Width: 10, absoluteYpos: 20},
			{Rune: 'd', Xpos: 10, PenX: 10, Width: 10, absoluteYpos: 20},
		},
		Lines: []Line{
			{Begin: 0, End: 2, Ypos: 0, Height: 20},
			{Begin: 3, End: 5, Ypos: 20, Height: 20},
		},
	}

	cases := []struct {
		name string
		x, y float32
		want int
	}{
		{"before first char", -10, 5, 0},
		{"first char", 5, 5, 0},
		{"second char", 15, 5, 1},
		{"past line end", 500, 5, 1},
		{"second line", 5, 25, 3},
		{"second line past end", 500, 25, 4},
		{"below last line clamps", 5, 500, 3},
	}
	for _, c := range cases {
		if got := e.IndexAt(c.x, c.y); got != c.want {
			t.Errorf("%s: IndexAt(%v,%v) = %d, want %d", c.name, c.x, c.y, got, c.want)
		}
	}
}

func TestGetTextSelectionEmpty(t *testing.T) {
	e := &Editor{}
	if text, regions := e.GetTextSelection(0, 0); text != "" || len(regions) != 0 {
		t.Fatalf("empty editor returned %q, %+v", text, regions)
	}
}
