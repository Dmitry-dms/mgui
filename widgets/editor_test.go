package widgets

import (
	"testing"

	"github.com/Dmitry-dms/mgui/utils"
)

func rectEqual(a, b utils.Rect) bool {
	return a.Min == b.Min && a.Max == b.Max
}

func TestGetTextSelectionSingleLine(t *testing.T) {
	e := &Editor{
		CharsInfo: []Character{
			{Rune: 'a', Xpos: 0, Width: 10, absoluteYpos: 0},
			{Rune: 'b', Xpos: 10, Width: 10, absoluteYpos: 0},
			{Rune: 'c', Xpos: 20, Width: 10, absoluteYpos: 0},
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

func TestGetTextSelectionReversed(t *testing.T) {
	e := &Editor{
		CharsInfo: []Character{
			{Rune: 'a', Xpos: 0, Width: 10, absoluteYpos: 0},
			{Rune: 'b', Xpos: 10, Width: 10, absoluteYpos: 0},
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
			{Rune: 'a', Xpos: 0, Width: 10, absoluteYpos: 0},
			{Rune: '\n', Xpos: 10, Width: 0, absoluteYpos: 0},
			{Rune: 'b', Xpos: 0, Width: 10, absoluteYpos: 20},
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

func TestGetTextSelectionEmpty(t *testing.T) {
	e := &Editor{}
	if text, regions := e.GetTextSelection(0, 0); text != "" || len(regions) != 0 {
		t.Fatalf("empty editor returned %q, %+v", text, regions)
	}
}
