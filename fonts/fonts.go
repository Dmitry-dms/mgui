package fonts

import (
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"io"
	"math"
	"os"

	"github.com/Dmitry-dms/mgui/render"
	"github.com/Dmitry-dms/mgui/utils"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/text/encoding/charmap"
)

// Weight selects a font file within a family.
type Weight string

const (
	WeightRegular Weight = "regular"
	WeightMedium  Weight = "medium"
	WeightBold    Weight = "bold"
)

// Options describes a bitmap atlas to load.
//
// SizePx is the target size in device pixels. The atlas is rasterized at
// exactly this size and is meant to be drawn 1:1: there is no downscaling.
type Options struct {
	// Path is a TTF/OTF file. An empty path uses the built-in Go font.
	Path string
	// SizePx is the rasterization size in device pixels.
	SizePx int
	// Hinting is applied while rasterizing. Use font.HintingFull for UI text.
	Hinting font.Hinting
	// Runes is the set of runes to pre-rasterize. Nil means DefaultRunes.
	Runes []rune
	// Padding is the transparent border around every glyph in the atlas.
	// Values below zero are treated as zero; zero still packs glyphs 1:1.
	Padding int
	// Filter is stored on the font so texture upload code can pick a sampler.
	Filter render.TextureFilter
	// Mono makes every advance equal to one cell, so columns line up exactly.
	Mono bool
	// Family and Weight are informational (used by the font manager).
	Family string
	Weight Weight
}

// Metrics are the font-wide integers used by layout. All values are in device
// pixels. LineHeight already includes the font's line gap.
type Metrics struct {
	Ascent     int
	Descent    int
	LineGap    int
	LineHeight int
	CapHeight  int
	XHeight    int
	// CellWidth is the monospace cell width, or 0 for proportional fonts.
	CellWidth int
}

// Font is a rasterized bitmap atlas plus its metrics.
type Font struct {
	Filepath  string
	FontSize  int // line height in device px (kept for compatibility)
	CharMap   map[int]*CharInfo
	CharSlice []*CharInfo
	Texture   render.Texture
	Face      font.Face
	Image     *image.RGBA
	Type      string

	// MSDF metadata (from the atlas JSON).
	DistanceRange float32
	AtlasEmSize   float32

	Metrics     Metrics
	Mono        bool
	Family      string
	Weight      Weight
	Padding     int
	Filter      render.TextureFilter
	AtlasWidth  int
	AtlasHeight int

	// Fallbacks are searched for runes this font does not have. It is a flat
	// chain ordered by preference, normally filled by fonts.Manager.
	Fallbacks []*Font
}

// Load rasterizes a bitmap atlas at Options.SizePx device pixels.
func Load(opts Options) (*Font, error) {
	if opts.SizePx <= 0 {
		opts.SizePx = 16
	}
	if opts.Padding < 0 {
		opts.Padding = 0
	}
	runes := opts.Runes
	if len(runes) == 0 {
		runes = DefaultRunes()
	}

	var data []byte
	var err error
	if opts.Path == "" {
		data = goregular.TTF
	} else {
		data, err = os.ReadFile(opts.Path)
		if err != nil {
			return nil, fmt.Errorf("fonts: read %s: %w", opts.Path, err)
		}
	}
	parsed, err := opentype.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("fonts: parse %s: %w", opts.Path, err)
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{
		Size:    float64(opts.SizePx),
		DPI:     72,
		Hinting: opts.Hinting,
	})
	if err != nil {
		return nil, fmt.Errorf("fonts: face %s: %w", opts.Path, err)
	}

	f := &Font{
		Filepath: opts.Path,
		CharMap:  make(map[int]*CharInfo, len(runes)),
		Face:     face,
		Mono:     opts.Mono,
		Family:   opts.Family,
		Weight:   opts.Weight,
		Padding:  opts.Padding,
		Filter:   opts.Filter,
		Type:     "bitmap",
	}
	f.readMetrics(face)
	img := f.buildAtlas(face, runes, opts.Padding, opts.Mono)
	f.Image = img
	f.AtlasWidth = img.Bounds().Dx()
	f.AtlasHeight = img.Bounds().Dy()
	f.FontSize = f.Metrics.LineHeight
	return f, nil
}

// Close releases the font face. The atlas image stays valid.
func (f *Font) Close() error {
	if f == nil || f.Face == nil {
		return nil
	}
	return f.Face.Close()
}

func (f *Font) readMetrics(face font.Face) {
	m := face.Metrics()
	ascent := m.Ascent.Ceil()
	descent := m.Descent.Ceil()
	lineGap := m.Height.Ceil() - ascent - descent
	if lineGap < 0 {
		lineGap = 0
	}
	f.Metrics = Metrics{
		Ascent:     ascent,
		Descent:    descent,
		LineGap:    lineGap,
		LineHeight: ascent + descent + lineGap,
	}
	f.Metrics.CapHeight = glyphTop(face, 'H')
	f.Metrics.XHeight = glyphTop(face, 'x')
	if f.Metrics.CapHeight == 0 {
		f.Metrics.CapHeight = f.Metrics.LineHeight * 2 / 3
	}
	if f.Metrics.XHeight == 0 {
		f.Metrics.XHeight = f.Metrics.CapHeight * 3 / 4
	}
}

// glyphTop returns the distance from the baseline to the top of a glyph.
func glyphTop(face font.Face, r rune) int {
	b, _, ok := face.GlyphBounds(r)
	if !ok {
		return 0
	}
	return -b.Min.Y.Floor()
}

type atlasGlyph struct {
	r    rune
	adv  int
	dr   image.Rectangle
	mask *image.Alpha
	x    int
	y    int
}

// buildAtlas packs glyphs into a single-row-wrapped atlas with integer
// coordinates. Glyphs are rasterized first so packing uses the exact mask
// bounds; this keeps the padding border intact even when hinting grows a glyph.
// The returned image is top-down; CharInfo stores the top edge and calcTexCoords
// flips it for the renderer.
func (f *Font) buildAtlas(face font.Face, runes []rune, padding int, mono bool) *image.RGBA {
	const atlasWidth = 1024

	glyphs := make([]atlasGlyph, 0, len(runes))
	seen := make(map[rune]bool, len(runes))
	maxAscend, maxDescend := 0, 0
	cell := 0
	for _, r := range runes {
		if seen[r] {
			continue
		}
		seen[r] = true
		_, adv, ok := face.GlyphBounds(r)
		if !ok {
			continue
		}
		advance := int(math.Round(float64(adv) / 64))
		dr, mask, maskp, _, ok := face.Glyph(fixed.P(0, 0), r)
		if !ok {
			dr = image.Rectangle{}
		}
		// Font faces reuse one rasterization buffer between Glyph calls, so a
		// mask kept for a later second pass would alias the last glyph. Copy it
		// into an independent bitmap that starts at the origin.
		var bitmap *image.Alpha
		if dr.Dx() > 0 && dr.Dy() > 0 && mask != nil {
			bitmap = image.NewAlpha(image.Rect(0, 0, dr.Dx(), dr.Dy()))
			draw.Draw(bitmap, bitmap.Bounds(), mask, maskp, draw.Src)
		}
		glyphs = append(glyphs, atlasGlyph{r: r, adv: advance, dr: dr, mask: bitmap})
		if top := -dr.Min.Y; top > maxAscend {
			maxAscend = top
		}
		if bottom := dr.Max.Y; bottom > maxDescend {
			maxDescend = bottom
		}
		if cell == 0 && (r == '0' || r == 'M') && advance > 0 {
			cell = advance
		}
	}
	if cell == 0 {
		for _, g := range glyphs {
			if g.adv > 0 {
				cell = g.adv
				break
			}
		}
	}
	if mono {
		f.Metrics.CellWidth = cell
		for i := range glyphs {
			if cell > 0 {
				glyphs[i].adv = cell
			}
		}
	}

	rowHeight := maxAscend + maxDescend + 2*padding
	if rowHeight <= 0 {
		rowHeight = f.Metrics.LineHeight + 2*padding
	}
	x, rowTop := 0, 0
	for i := range glyphs {
		g := &glyphs[i]
		cellWidth := g.dr.Dx() + 2*padding
		if cellWidth < 2*padding {
			cellWidth = 2 * padding
		}
		if x > 0 && x+cellWidth > atlasWidth {
			x = 0
			rowTop += rowHeight
		}
		g.x = x
		g.y = rowTop
		x += cellWidth
	}
	atlasHeight := rowTop + rowHeight
	if atlasHeight <= 0 {
		atlasHeight = 1
	}

	dst := image.NewRGBA(image.Rect(0, 0, atlasWidth, atlasHeight))
	f.CharSlice = make([]*CharInfo, len(glyphs))
	for i, g := range glyphs {
		width := g.dr.Dx()
		height := g.dr.Dy()
		ascend := -g.dr.Min.Y
		descend := g.dr.Max.Y
		srcX := g.x + padding
		srcY := g.y + padding + maxAscend - ascend

		ch := &CharInfo{
			Rune:         g.r,
			SrcX:         srcX,
			SrcY:         srcY,
			Width:        width,
			Height:       height,
			Advance:      g.adv,
			Ascend:       ascend,
			Descend:      descend,
			LeftBearing:  g.dr.Min.X,
			RightBearing: g.adv - g.dr.Max.X,
		}
		if width > 0 && height > 0 && g.mask != nil {
			target := image.Rect(srcX, srcY, srcX+width, srcY+height)
			draw.DrawMask(dst, target, image.White, image.Point{}, g.mask, image.Point{}, draw.Over)
		}
		ch.Font = f
		ch.calcTexCoords(atlasWidth, atlasHeight)
		f.CharSlice[i] = ch
		if g.r == '\u007f' {
			f.CharMap[CharNotFound] = ch
		} else {
			f.CharMap[int(g.r)] = ch
		}
	}
	// Missing runes fall back to a visible tofu glyph instead of a gap.
	for _, r := range tofuRunes {
		if ch, ok := f.CharMap[int(r)]; ok {
			f.CharMap[CharNotFound] = ch
			break
		}
	}
	return dst
}

// tofuRunes are drawn for runes that the font does not have.
var tofuRunes = []rune{'\u25a1', '\ufffd', '\u007f'}

// NewFont is kept for older callers. It converts the point size and DPI to a
// device-pixel size and rasterizes at 1:1 with the old (unhinted) look.
//
// Deprecated: use Load with Options.SizePx and an explicit hinting mode.
func NewFont(filepath string, fontSize int, dpi float32, from, to int) *Font {
	return NewFontWithRunes(filepath, fontSize, dpi, windows1251Runes(from, to))
}

// NewFontWithRunes builds a bitmap atlas for an explicit set of runes.
//
// Deprecated: use Load.
func NewFontWithRunes(filepath string, fontSize int, dpi float32, runes []rune) *Font {
	f, err := Load(Options{
		Path:    filepath,
		SizePx:  legacySizePx(fontSize, dpi),
		Hinting: font.HintingNone,
		Runes:   runes,
		Padding: 1,
	})
	if err != nil {
		panic(err)
	}
	return f
}

// NewEmpty is NewFont using the built-in Go font.
//
// Deprecated: use Load with an empty Path.
func NewEmpty(dpi float32, fontSize, from, to int) *Font {
	return NewEmptyWithRunes(dpi, fontSize, windows1251Runes(from, to))
}

// NewEmptyWithRunes is NewFontWithRunes using the built-in Go font.
//
// Deprecated: use Load with an empty Path.
func NewEmptyWithRunes(dpi float32, fontSize int, runes []rune) *Font {
	f, err := Load(Options{
		SizePx:  legacySizePx(fontSize, dpi),
		Hinting: font.HintingNone,
		Runes:   runes,
		Padding: 1,
	})
	if err != nil {
		panic(err)
	}
	return f
}

func legacySizePx(fontSize int, dpi float32) int {
	if fontSize <= 0 {
		return 16
	}
	if dpi <= 0 {
		dpi = 72
	}
	return int(math.Round(float64(fontSize) * float64(dpi) / 72))
}

func windows1251Runes(from, to int) []rune {
	cp := charmap.Windows1251
	runes := make([]rune, 0, to-from)
	for i := from; i < to; i++ {
		runes = append(runes, cp.DecodeByte(byte(i)))
	}
	return runes
}

// DefaultRunes returns a compact Unicode set: printable ASCII, Latin-1,
// Cyrillic and common typographic punctuation.
func DefaultRunes() []rune {
	runes := make([]rune, 0, 512)
	for r := rune(0x20); r <= 0x7e; r++ {
		runes = append(runes, r)
	}
	for r := rune(0xa0); r <= 0xff; r++ {
		runes = append(runes, r)
	}
	for r := rune(0x0400); r <= 0x04ff; r++ {
		runes = append(runes, r)
	}
	runes = append(runes, '«', '»', '“', '”', '„', '‘', '’', '–', '—', '…', '№')
	// Tofu glyphs for missing runes.
	runes = append(runes, '\u25a1', '\ufffd')
	return runes
}

// ReadInfoJson decodes MSDF/atlas metadata into ptrToStruct.
func (f *Font) ReadInfoJson(filepath io.Reader, ptrToStruct any) error {
	dec := json.NewDecoder(filepath)
	return dec.Decode(&ptrToStruct)
}

var AtlasWidth = 1024

// XHeight returns the cap height in pixels.
func (f *Font) XHeight() float32 {
	if f.Metrics.CapHeight > 0 {
		return float32(f.Metrics.CapHeight)
	}
	if c := f.GetCharacter('X'); c != nil {
		return float32(c.Height)
	}
	return 0
}

// XCharAdvance returns one monospace cell or the advance of 'X'.
func (f *Font) XCharAdvance() float32 {
	if f.Metrics.CellWidth > 0 {
		return float32(f.Metrics.CellWidth)
	}
	if c := f.GetCharacter('X'); c != nil {
		return float32(c.Advance)
	}
	return 0
}

// LineHeight returns the line height in device pixels.
func (f *Font) LineHeight() float32 { return float32(f.Metrics.LineHeight) }

// Ascent returns the baseline offset from the top of a line.
func (f *Font) Ascent() float32 { return float32(f.Metrics.Ascent) }

// CellWidth returns the monospace cell width, or 0 for proportional fonts.
func (f *Font) CellWidth() float32 { return float32(f.Metrics.CellWidth) }

// TruncateEllipsis shortens text so that it fits into width, appending an
// ellipsis when it has to cut. It reports whether the text was cut. The cut
// never splits a rune, and trailing spaces before the ellipsis are removed.
func (f *Font) TruncateEllipsis(text string, width float32) (string, bool) {
	if f == nil || width <= 0 {
		return "", false
	}
	if w, _ := f.Measure(text); w <= width {
		return text, false
	}
	ell := "…"
	if c := f.GetCharacter('…'); c == nil || c.Advance <= 0 {
		ell = "..."
	}
	ellWidth, _ := f.Measure(ell)
	if ellWidth > width {
		return "", true
	}

	runes := []rune(text)
	cut := len(runes)
	var used float32
	prev := rune(-1)
	for i, r := range runes {
		if r == '\n' {
			cut = i
			break
		}
		ch := f.GetCharacter(r)
		if ch == nil {
			continue
		}
		advance := float32(ch.Advance)
		if prev >= 0 {
			advance += float32(f.KernChars(prev, r))
		}
		if used+advance+ellWidth > width {
			cut = i
			break
		}
		used += advance
		prev = r
	}
	for cut > 0 && runes[cut-1] == ' ' {
		cut--
	}
	return string(runes[:cut]) + ell, true
}

// Kern returns the integer kerning adjustment between two runes. Monospace
// fonts never kern so that the cell grid stays exact.
func (f *Font) Kern(prev, next rune) int {
	if f == nil || f.Face == nil || f.Mono || prev < 0 {
		return 0
	}
	return int(math.Round(float64(f.Face.Kern(prev, next)) / 64))
}

// KernChars returns kerning between two consecutive runes taking the fallback
// fonts into account. Glyphs from different fonts are never kerned.
func (f *Font) KernChars(prev, next rune) int {
	if f == nil || prev < 0 {
		return 0
	}
	p := f.GetCharacter(prev)
	n := f.GetCharacter(next)
	if p == nil || n == nil || p.Font != n.Font {
		return 0
	}
	owner := p.Font
	if owner == nil {
		owner = f
	}
	return owner.Kern(prev, next)
}

// ScreenPxRange returns the MSDF screen-space range for the current font size.
// It is 0 when the font has no MSDF metadata.
func (f *Font) ScreenPxRange() float32 {
	if f.DistanceRange <= 0 || f.AtlasEmSize <= 0 {
		return 0
	}
	return f.DistanceRange * float32(f.FontSize) / f.AtlasEmSize
}

// Measure returns the width and height of text in pixels at the font's size.
// An empty string measures as zero. Lines are separated by '\n'. The result
// uses the same advances and line height as the layout in widgets.Editor.
func (f *Font) Measure(text string) (width, height float32) {
	if text == "" {
		return 0, 0
	}
	lineHeight := f.Metrics.LineHeight
	if lineHeight <= 0 {
		lineHeight = f.FontSize
	}
	if lineHeight <= 0 {
		lineHeight = f.Metrics.CapHeight
	}

	lines := 1
	var lineWidth, maxWidth float32
	var prev rune = -1
	for _, r := range text {
		if r == '\n' {
			if lineWidth > maxWidth {
				maxWidth = lineWidth
			}
			lineWidth = 0
			prev = -1
			lines++
			continue
		}
		c := f.GetCharacter(r)
		if c == nil {
			continue
		}
		if prev >= 0 {
			lineWidth += float32(f.KernChars(prev, r))
		}
		lineWidth += float32(c.Advance)
		prev = r
	}
	if lineWidth > maxWidth {
		maxWidth = lineWidth
	}
	return maxWidth, float32(lines * lineHeight)
}

type CombinedCharInfo struct {
	Char  CharInfo
	Pos   utils.Vec2
	Width float32
}

type TextLine struct {
	Text                          []CombinedCharInfo
	StartX, Height, StartY, Width float32
	Msg                           string
}

type Text struct {
	Data          string
	Lines         []TextLine
	Width, Height float32
}
