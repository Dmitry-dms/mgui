package fonts

import "testing"

func TestMeasure(t *testing.T) {
	f := NewEmptyWithRunes(72, 20, []rune("Hello\nWorld"))

	width, height := f.Measure("Hello")
	if width <= 0 {
		t.Fatalf("width = %v, want > 0", width)
	}
	if height != float32(f.FontSize) {
		t.Fatalf("height = %v, want line height %v", height, f.FontSize)
	}

	_, twoLines := f.Measure("Hello\nWorld")
	if twoLines != 2*float32(f.FontSize) {
		t.Fatalf("two lines height = %v, want %v", twoLines, 2*float32(f.FontSize))
	}

	if w, h := f.Measure(""); w != 0 || h != 0 {
		t.Fatalf("empty text = %vx%v, want 0x0", w, h)
	}
}

func TestDefaultRunesContainUnicode(t *testing.T) {
	f := NewEmptyWithRunes(72, 16, DefaultRunes())
	for _, r := range []rune{'A', 'z', 'Ж', 'я', '№', '—', '…'} {
		if f.GetCharacter(r) == nil {
			t.Fatalf("rune %q is missing from the default set", r)
		}
	}
}

func TestGetCharacterMissing(t *testing.T) {
	f := NewEmptyWithRunes(72, 16, []rune("abc"))
	if f.GetCharacter('Ж') != nil {
		t.Fatal("unexpected fallback for a missing rune")
	}
}

func TestScreenPxRange(t *testing.T) {
	f := Font{FontSize: 40, DistanceRange: 4, AtlasEmSize: 32}
	if got, want := f.ScreenPxRange(), float32(5); got != want {
		t.Fatalf("ScreenPxRange = %v, want %v", got, want)
	}

	noMSDF := Font{FontSize: 40}
	if got := noMSDF.ScreenPxRange(); got != 0 {
		t.Fatalf("ScreenPxRange without metadata = %v, want 0", got)
	}
}

func TestAtlasGlyphsFitAndDoNotOverlap(t *testing.T) {
	f, err := Load(Options{SizePx: 16, Runes: []rune("Hamburgefonstiv 0123456789")})
	if err != nil {
		t.Fatal(err)
	}
	bounds := f.Image.Bounds()
	var rects []CharInfo
	for _, c := range f.CharSlice {
		if c.Width == 0 || c.Height == 0 {
			continue
		}
		if c.SrcX < bounds.Min.X || c.SrcY < bounds.Min.Y ||
			c.SrcX+c.Width > bounds.Max.X || c.SrcY+c.Height > bounds.Max.Y {
			t.Fatalf("glyph %q at %d,%d %dx%d is outside the %v atlas",
				c.Rune, c.SrcX, c.SrcY, c.Width, c.Height, bounds)
		}
		rects = append(rects, *c)
	}
	for i := range rects {
		for j := i + 1; j < len(rects); j++ {
			a, b := rects[i], rects[j]
			if a.SrcX < b.SrcX+b.Width && b.SrcX < a.SrcX+a.Width &&
				a.SrcY < b.SrcY+b.Height && b.SrcY < a.SrcY+a.Height {
				t.Fatalf("glyphs %q and %q overlap", a.Rune, b.Rune)
			}
		}
	}
}

// TestAtlasGlyphsAreDistinct guards against font faces that reuse one
// rasterization buffer: keeping Mask images across Glyph calls would make every
// atlas cell contain the last rasterized glyph.
func TestAtlasGlyphsAreDistinct(t *testing.T) {
	f, err := Load(Options{SizePx: 16, Runes: []rune("Hieol0123456789")})
	if err != nil {
		t.Fatal(err)
	}
	blocks := make(map[string]rune)
	for _, c := range f.CharSlice {
		if c.Width < 3 || c.Height < 3 {
			continue
		}
		var key []byte
		for y := c.SrcY; y < c.SrcY+c.Height; y++ {
			for x := c.SrcX; x < c.SrcX+c.Width; x++ {
				_, _, _, a := f.Image.At(x, y).RGBA()
				key = append(key, byte(a>>8))
			}
		}
		prev, ok := blocks[string(key)]
		if ok {
			t.Fatalf("glyphs %q and %q share the same atlas bitmap", prev, c.Rune)
		}
		blocks[string(key)] = c.Rune
	}
	if len(blocks) < 8 {
		t.Fatalf("only %d distinct glyph bitmaps, want at least 8", len(blocks))
	}
}

func TestMonoAdvancesAreUniform(t *testing.T) {
	f, err := Load(Options{SizePx: 16, Runes: []rune("iWM0 "), Mono: true})
	if err != nil {
		t.Fatal(err)
	}
	if f.Metrics.CellWidth <= 0 {
		t.Fatalf("cell width = %d, want > 0", f.Metrics.CellWidth)
	}
	for _, c := range f.CharSlice {
		if c.Advance != f.Metrics.CellWidth {
			t.Fatalf("glyph %q advance = %d, want cell width %d", c.Rune, c.Advance, f.Metrics.CellWidth)
		}
	}
	if got := f.Kern('A', 'V'); got != 0 {
		t.Fatalf("mono kern = %d, want 0", got)
	}
}

func TestMeasureMatchesAdvances(t *testing.T) {
	f, err := Load(Options{SizePx: 16, Runes: DefaultRunes()})
	if err != nil {
		t.Fatal(err)
	}
	const text = "Hello, мир!"
	var want float32
	prev := rune(-1)
	for _, r := range text {
		c := f.GetCharacter(r)
		if c == nil {
			continue
		}
		if prev >= 0 {
			want += float32(f.Kern(prev, r))
		}
		want += float32(c.Advance)
		prev = r
	}
	w, h := f.Measure(text)
	if w != want {
		t.Fatalf("Measure width = %v, want %v from advances", w, want)
	}
	if h != f.LineHeight() {
		t.Fatalf("Measure height = %v, want line height %v", h, f.LineHeight())
	}
}
