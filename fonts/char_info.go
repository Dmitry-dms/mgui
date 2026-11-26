package fonts

import (
	"github.com/Dmitry-dms/mgui/utils"
)

const (
	CharNotFound = -25
)

// CharInfo describes one rasterized glyph. All sizes are device pixels.
//
// SrcX/SrcY are the top-left corner of the glyph in the top-down atlas image.
// Width/Height are the bitmap size, while Advance is the full pen advance
// (left bearing + ink + right bearing) used by layout.
type CharInfo struct {
	SrcX, SrcY                int
	Width, Height, Advance    int
	TexCoords                 [2]utils.Vec2
	Ascend, Descend           int
	LeftBearing, RightBearing int
	Rune                      rune
	// Font is the font that owns the atlas this glyph lives in. Fallback
	// glyphs come from another font, so renderers group quads by it.
	Font *Font
}

// calcTexCoords stores UVs so that TexCoords[0] is the bottom edge and
// TexCoords[1] is the top edge in renderer space. The atlas image is top-down,
// which is why the vertical edges are swapped here.
func (c *CharInfo) calcTexCoords(atlasWidth, atlasHeight int) {
	if atlasWidth <= 0 || atlasHeight <= 0 {
		return
	}
	x0 := float32(c.SrcX) / float32(atlasWidth)
	x1 := float32(c.SrcX+c.Width) / float32(atlasWidth)
	vTop := float32(c.SrcY) / float32(atlasHeight)
	vBottom := float32(c.SrcY+c.Height) / float32(atlasHeight)

	c.TexCoords[0] = utils.Vec2{X: x0, Y: vBottom}
	c.TexCoords[1] = utils.Vec2{X: x1, Y: vTop}
}

// GetCharacter returns the glyph for chr. A missing rune is looked up in the
// fallback fonts (so the line can mix fonts), then in the tofu glyph.
func (f *Font) GetCharacter(chr rune) *CharInfo {
	if f == nil {
		return nil
	}
	if c, ok := f.CharMap[int(chr)]; ok {
		return c
	}
	for _, fallback := range f.Fallbacks {
		if fallback == nil || fallback == f {
			continue
		}
		if c, ok := fallback.CharMap[int(chr)]; ok {
			return c
		}
	}
	if c, ok := f.CharMap[CharNotFound]; ok {
		return c
	}
	return nil
}
