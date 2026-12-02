package scene

import (
	"encoding/json"
	"math"
	"testing"

	engmath "github.com/Dmitry-dms/mgui/engine/math"
)

func TestTilemapCellsAndBounds(t *testing.T) {
	tm := NewTilemap("atlas", 16, 16, 4, 3, 2, 2)
	if len(tm.Tiles) != 12 {
		t.Fatalf("tiles = %d, want 12", len(tm.Tiles))
	}
	if tm.TileAt(0, 0) != -1 {
		t.Fatalf("new cell = %d, want -1", tm.TileAt(0, 0))
	}
	if !tm.SetTile(2, 1, 3) || tm.TileAt(2, 1) != 3 {
		t.Fatalf("set/tile round-trip failed: %d", tm.TileAt(2, 1))
	}
	if tm.SetTile(-1, 0, 1) || tm.SetTile(0, 3, 1) {
		t.Fatal("out-of-bounds write was accepted")
	}
	if !tm.InBounds(3, 2) || tm.InBounds(4, 0) || tm.InBounds(0, -1) {
		t.Fatal("InBounds is wrong")
	}

	tm.X, tm.Y = 8, 4
	min, size := tm.CellRect(2, 1)
	if min != (engmath.Vec2{8 + 32, 4 + 16}) || size != (engmath.Vec2{16, 16}) {
		t.Fatalf("cell rect = %v %v", min, size)
	}
	min, max := tm.WorldBounds()
	if min != (engmath.Vec2{8, 4}) || max != (engmath.Vec2{8 + 64, 4 + 48}) {
		t.Fatalf("world bounds = %v..%v", min, max)
	}
}

func TestTilemapAlphaAndSerialization(t *testing.T) {
	tm := NewTilemap("atlas", 16, 16, 2, 2, 2, 2)
	if tm.Alpha() != 1 {
		t.Fatalf("new layer alpha = %v, want 1", tm.Alpha())
	}
	tm.Opacity = 0.4
	if got := tm.Alpha(); math.Abs(float64(got-0.4)) > 1e-6 {
		t.Fatalf("alpha = %v, want 0.4", got)
	}
	tm.Opacity = 2
	if tm.Alpha() != 1 {
		t.Fatalf("clamped alpha = %v, want 1", tm.Alpha())
	}

	// Old scenes have no opacity field; zero must mean fully opaque.
	var old Tilemap
	if err := json.Unmarshal([]byte(`{"texture":"atlas","tile_w":16,"tile_h":16,"cols":1,"rows":1,"atlas_cols":1,"atlas_rows":1}`), &old); err != nil {
		t.Fatal(err)
	}
	if old.Alpha() != 1 {
		t.Fatalf("legacy layer alpha = %v, want 1", old.Alpha())
	}

	tm.Opacity = 0.25
	data, err := json.Marshal(tm)
	if err != nil {
		t.Fatal(err)
	}
	var round Tilemap
	if err := json.Unmarshal(data, &round); err != nil {
		t.Fatal(err)
	}
	if math.Abs(float64(round.Alpha()-0.25)) > 1e-6 {
		t.Fatalf("round-tripped alpha = %v, want 0.25", round.Alpha())
	}
}

func TestTilemapAtlasUV(t *testing.T) {
	tm := NewTilemap("atlas", 16, 16, 2, 2, 4, 2)
	uv := tm.AtlasUV(5) // row 1, col 1 in a 4x2 atlas
	want := [4]float32{0.25, 1, 0.5, 0.5}
	for i := range uv {
		if math.Abs(float64(uv[i]-want[i])) > 1e-6 {
			t.Fatalf("uv = %v, want %v", uv, want)
		}
	}
	if got := tm.AtlasUV(-1); got != ([4]float32{}) {
		t.Fatalf("empty uv = %v", got)
	}
	if got := tm.AtlasUV(8); got != ([4]float32{}) {
		t.Fatalf("out-of-atlas uv = %v", got)
	}
	if tm.AtlasTileCount() != 8 {
		t.Fatalf("atlas tile count = %d, want 8", tm.AtlasTileCount())
	}
}

func TestAutotile3x3Masks(t *testing.T) {
	cases := []struct {
		name                     string
		north, south, west, east bool
		want                     int
	}{
		{"single cell", true, true, true, true, 63},
		{"interior", false, false, false, false, 71},
		{"top edge", true, false, false, false, 64},
		{"bottom edge", false, true, false, false, 78},
		{"left edge", false, false, true, false, 70},
		{"right edge", false, false, false, true, 72},
		{"top right corner", true, false, false, true, 65},
		{"bottom left corner", false, true, true, false, 77},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Autotile3x3(71, 7, tc.north, tc.south, tc.west, tc.east); got != tc.want {
				t.Fatalf("tile = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestAutotile3x3AtFillsRectangle(t *testing.T) {
	tm := NewTilemap("atlas", 16, 16, 10, 10, 7, 12)
	const center = 71
	for row := 3; row <= 4; row++ {
		for col := 2; col <= 5; col++ {
			tm.SetTile(col, row, center)
		}
	}
	for row := 3; row <= 4; row++ {
		for col := 2; col <= 5; col++ {
			if !tm.Autotile3x3At(col, row, center) {
				t.Fatalf("autotile failed at %d,%d", col, row)
			}
		}
	}
	want := map[[2]int]int{
		{2, 4}: 63, {3, 4}: 64, {5, 4}: 65,
		{2, 3}: 77, {3, 3}: 78, {5, 3}: 79,
	}
	for cell, tile := range want {
		if got := tm.TileAt(cell[0], cell[1]); got != tile {
			t.Fatalf("cell %v = %d, want %d", cell, got, tile)
		}
	}
	if tm.Autotile3x3At(0, 0, 0) {
		t.Fatal("autotile accepted a center without a 3x3 block")
	}
}

func TestTilemapCloneAndResize(t *testing.T) {
	tm := NewTilemap("atlas", 16, 16, 3, 2, 2, 2)
	tm.SetTile(0, 0, 1)
	tm.SetTile(2, 1, 7)

	cp := tm.Clone()
	cp.SetTile(0, 0, 9)
	if tm.TileAt(0, 0) != 1 {
		t.Fatal("clone shares the tile slice")
	}
	if cp.TileAt(2, 1) != 7 {
		t.Fatal("clone lost a cell")
	}

	cp.Resize(4, 3)
	if cp.Cols != 4 || cp.Rows != 3 || len(cp.Tiles) != 12 {
		t.Fatalf("resize = %dx%d (%d tiles)", cp.Cols, cp.Rows, len(cp.Tiles))
	}
	if cp.TileAt(2, 1) != 7 || cp.TileAt(0, 0) != 9 {
		t.Fatal("resize lost existing cells")
	}
	if cp.TileAt(3, 2) != -1 {
		t.Fatal("resize did not fill new cells with -1")
	}
}
