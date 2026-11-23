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
