package scene

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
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
	if min != (mgl32.Vec2{8 + 32, 4 + 16}) || size != (mgl32.Vec2{16, 16}) {
		t.Fatalf("cell rect = %v %v", min, size)
	}
	min, max := tm.WorldBounds()
	if min != (mgl32.Vec2{8, 4}) || max != (mgl32.Vec2{8 + 64, 4 + 48}) {
		t.Fatalf("world bounds = %v..%v", min, max)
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
