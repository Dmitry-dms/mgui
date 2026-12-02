package scene

import engmath "github.com/Dmitry-dms/mgui/engine/math"

// Tilemap is a grid of tiles sampled from one texture atlas. Cell (0,0) is at
// (X,Y) in world space and rows grow upward. Tiles are a visual layer for now:
// they are drawn behind objects and do not take part in physics.
type Tilemap struct {
	Texture string `json:"texture,omitempty"`
	TileW   int    `json:"tile_w"`
	TileH   int    `json:"tile_h"`
	Cols    int    `json:"cols"`
	Rows    int    `json:"rows"`
	// AtlasCols/AtlasRows describe the texture grid (tiles per row/column).
	AtlasCols int `json:"atlas_cols,omitempty"`
	AtlasRows int `json:"atlas_rows,omitempty"`
	// X/Y is the world position of cell (0,0)'s bottom-left corner.
	X float32 `json:"x,omitempty"`
	Y float32 `json:"y,omitempty"`
	// Hidden keeps the grid in the scene but skips rendering.
	Hidden bool `json:"hidden,omitempty"`
	// Opacity scales the layer alpha. Old scenes without the field load as
	// zero, which Alpha treats as fully opaque.
	Opacity float32 `json:"opacity,omitempty"`
	// Solid makes every non-empty tile collide with solid dynamic objects.
	Solid bool `json:"solid,omitempty"`
	// OneWay makes a solid layer collide only from above, like a platform.
	OneWay bool `json:"one_way,omitempty"`
	// Slope makes the layer a 45-degree slope surface: 1 rises to the right,
	// -1 rises to the left. Slope tiles collide only from above and are drawn
	// as triangles.
	Slope int `json:"slope,omitempty"`
	// Locked prevents painting, clearing and removing the layer. Its visual
	// and collision properties stay editable.
	Locked bool `json:"locked,omitempty"`
	// Tiles stores Cols*Rows atlas indices in row-major order; -1 is empty.
	Tiles []int `json:"tiles,omitempty"`
}

// NewTilemap creates an empty grid filled with -1.
func NewTilemap(texture string, tileW, tileH, cols, rows, atlasCols, atlasRows int) *Tilemap {
	if tileW < 1 {
		tileW = 1
	}
	if tileH < 1 {
		tileH = 1
	}
	if cols < 0 {
		cols = 0
	}
	if rows < 0 {
		rows = 0
	}
	tm := &Tilemap{
		Texture:   texture,
		TileW:     tileW,
		TileH:     tileH,
		Cols:      cols,
		Rows:      rows,
		AtlasCols: atlasCols,
		AtlasRows: atlasRows,
		Opacity:   1,
		Tiles:     make([]int, cols*rows),
	}
	for i := range tm.Tiles {
		tm.Tiles[i] = -1
	}
	return tm
}

// InBounds reports whether a cell is inside the grid.
func (t *Tilemap) InBounds(col, row int) bool {
	return t != nil && col >= 0 && row >= 0 && col < t.Cols && row < t.Rows
}

// TileAt returns the atlas index of a cell, or -1 when it is empty or outside
// the grid.
func (t *Tilemap) TileAt(col, row int) int {
	if !t.InBounds(col, row) {
		return -1
	}
	index := row*t.Cols + col
	if index < 0 || index >= len(t.Tiles) {
		return -1
	}
	return t.Tiles[index]
}

// SetTile writes an atlas index into a cell. Out-of-bounds writes are ignored.
func (t *Tilemap) SetTile(col, row, tile int) bool {
	if !t.InBounds(col, row) {
		return false
	}
	index := row*t.Cols + col
	if index < 0 || index >= len(t.Tiles) {
		return false
	}
	t.Tiles[index] = tile
	return true
}

// Fill sets every cell to the same atlas index.
func (t *Tilemap) Fill(tile int) {
	if t == nil {
		return
	}
	for i := range t.Tiles {
		t.Tiles[i] = tile
	}
}

// Alpha returns the layer opacity clamped to 0..1. A zero value means fully
// opaque so scenes written before the field existed keep their look.
func (t *Tilemap) Alpha() float32 {
	if t == nil || t.Opacity <= 0 {
		return 1
	}
	if t.Opacity >= 1 {
		return 1
	}
	return t.Opacity
}

// CellRect returns the world rectangle of a cell.
func (t *Tilemap) CellRect(col, row int) (min, size engmath.Vec2) {
	if t == nil {
		return engmath.Vec2{}, engmath.Vec2{}
	}
	min = engmath.Vec2{t.X + float32(col*t.TileW), t.Y + float32(row*t.TileH)}
	return min, engmath.Vec2{float32(t.TileW), float32(t.TileH)}
}

// AtlasUV returns the sprite UV rectangle of an atlas tile. The layout matches
// Sprite.UV: {u0, vBottom, u1, vTop}, with v=0 at the top of the texture.
func (t *Tilemap) AtlasUV(tile int) [4]float32 {
	if t == nil || t.AtlasCols <= 0 || t.AtlasRows <= 0 || tile < 0 {
		return [4]float32{}
	}
	col := tile % t.AtlasCols
	row := tile / t.AtlasCols
	if row >= t.AtlasRows {
		return [4]float32{}
	}
	u0 := float32(col) / float32(t.AtlasCols)
	u1 := float32(col+1) / float32(t.AtlasCols)
	vTop := float32(row) / float32(t.AtlasRows)
	vBottom := float32(row+1) / float32(t.AtlasRows)
	return [4]float32{u0, vBottom, u1, vTop}
}

// SlopeSurfaceAt returns the world Y of a 45-degree slope tile at world x.
// It reports false when the cell is empty or the layer is not a slope.
func (t *Tilemap) SlopeSurfaceAt(col, row int, x float32) (float32, bool) {
	if t == nil || t.Slope == 0 || t.TileW <= 0 || t.TileH <= 0 ||
		!t.InBounds(col, row) || t.TileAt(col, row) < 0 {
		return 0, false
	}
	base := t.Y + float32(row*t.TileH)
	local := (x - (t.X + float32(col*t.TileW))) / float32(t.TileW)
	if local < 0 {
		local = 0
	} else if local > 1 {
		local = 1
	}
	if t.Slope > 0 {
		return base + local*float32(t.TileH), true
	}
	return base + (1-local)*float32(t.TileH), true
}

// Autotile3x3 selects a tile from a 3x3 border block whose center is center.
// Open sides select the matching row/column; corners follow from both axes.
// When both sides of an axis are open the first one wins, so a 1-cell-wide
// strip cannot show two opposite borders.
func Autotile3x3(center, atlasCols int, northOpen, southOpen, westOpen, eastOpen bool) int {
	if atlasCols < 3 {
		return center
	}
	row := 1
	if northOpen {
		row = 0
	} else if southOpen {
		row = 2
	}
	col := 1
	if westOpen {
		col = 0
	} else if eastOpen {
		col = 2
	}
	base := center - atlasCols - 1
	return base + row*atlasCols + col
}

// Autotile3x3At re-tiles one cell from the current map occupancy using the
// 3x3 block centered on center. Out-of-bounds neighbors count as empty.
func (t *Tilemap) Autotile3x3At(col, row, center int) bool {
	if t == nil || t.AtlasCols < 3 || t.AtlasRows < 3 || !t.InBounds(col, row) {
		return false
	}
	centerCol, centerRow := center%t.AtlasCols, center/t.AtlasCols
	if centerCol < 1 || centerCol >= t.AtlasCols-1 || centerRow < 1 || centerRow >= t.AtlasRows-1 {
		return false
	}
	north := t.TileAt(col, row+1) < 0
	south := t.TileAt(col, row-1) < 0
	west := t.TileAt(col-1, row) < 0
	east := t.TileAt(col+1, row) < 0
	t.SetTile(col, row, Autotile3x3(center, t.AtlasCols, north, south, west, east))
	return true
}

// AtlasTileCount returns how many tiles the atlas grid holds.
func (t *Tilemap) AtlasTileCount() int {
	if t == nil || t.AtlasCols <= 0 || t.AtlasRows <= 0 {
		return 0
	}
	return t.AtlasCols * t.AtlasRows
}

// WorldBounds returns the rectangle covered by the whole grid.
func (t *Tilemap) WorldBounds() (min, max engmath.Vec2) {
	if t == nil {
		return engmath.Vec2{}, engmath.Vec2{}
	}
	min = engmath.Vec2{t.X, t.Y}
	return min, min.Add(engmath.Vec2{float32(t.Cols * t.TileW), float32(t.Rows * t.TileH)})
}

// cloneTilemaps deep-copies a slice of tile layers.
func cloneTilemaps(in []*Tilemap) []*Tilemap {
	if len(in) == 0 {
		return nil
	}
	out := make([]*Tilemap, len(in))
	for i, t := range in {
		out[i] = t.Clone()
	}
	return out
}

// Clone returns an independent copy of the tilemap.
func (t *Tilemap) Clone() *Tilemap {
	if t == nil {
		return nil
	}
	cp := *t
	cp.Tiles = append([]int(nil), t.Tiles...)
	return &cp
}

// Resize changes the grid size, preserving cells that still fit.
func (t *Tilemap) Resize(cols, rows int) {
	if t == nil || cols < 0 || rows < 0 || (cols == t.Cols && rows == t.Rows) {
		return
	}
	tiles := make([]int, cols*rows)
	for i := range tiles {
		tiles[i] = -1
	}
	for row := 0; row < rows && row < t.Rows; row++ {
		for col := 0; col < cols && col < t.Cols; col++ {
			tiles[row*cols+col] = t.TileAt(col, row)
		}
	}
	t.Cols, t.Rows, t.Tiles = cols, rows, tiles
}
