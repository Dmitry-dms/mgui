package uitest

import (
	"math"
	"strings"
	"testing"

	ui "github.com/Dmitry-dms/mgui"
	"github.com/Dmitry-dms/mgui/fonts"
	"github.com/Dmitry-dms/mgui/render"
	"github.com/Dmitry-dms/mgui/styles"
	"github.com/Dmitry-dms/mgui/widgets"
	"golang.org/x/image/font"
)

func newHarness(t *testing.T) *Harness {
	t.Helper()
	h, err := New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	return h
}

func pinWindow(c *ui.UiContext) {
	c.SetWindowPosition("test", 10, 10)
	c.SetWindowSize("test", 500, 300)
}

func drawText(c *ui.UiContext, open *bool, id, msg string) {
	c.BeginWindow("test", open)
	c.Text(id, msg, ui.Selectable)
	c.EndWindow()
}

// TestFallbackGlyphsUseTheirOwnAtlas checks that a rune missing from the
// primary font is laid out with the fallback font and rendered in its own run,
// so it samples the right atlas.
func TestFallbackGlyphsUseTheirOwnAtlas(t *testing.T) {
	path, ok := findFont()
	if !ok {
		t.Skip("no TTF font found")
	}
	load := func(runes []rune) *fonts.Font {
		f, err := fonts.Load(fonts.Options{
			Path:    path,
			SizePx:  16,
			Hinting: font.HintingFull,
			Padding: 1,
			Filter:  render.FilterNearest,
			Runes:   runes,
		})
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	primary := load([]rune("abc "))
	secondary := load([]rune("Ж"))
	primary.Fallbacks = []*fonts.Font{secondary}

	r := &Renderer{}
	c := ui.NewContext(r)
	c.AddFont(primary)
	h := &Harness{Ctx: c, Renderer: r, Width: 400, Height: 200}
	open := true
	h.Frame(func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.Text("t", "aЖ", ui.DefaultTextFlag)
		c.EndWindow()
	})

	widget, ok := h.Ctx.GetWidget("t")
	if !ok {
		t.Fatal("text widget is missing")
	}
	txt := widget.(*widgets.Text)
	if len(txt.Editor.CharsInfo) != 2 {
		t.Fatalf("chars = %d, want 2", len(txt.Editor.CharsInfo))
	}
	info := txt.Editor.CharsInfo[1].Info
	if info == nil || info.Font != secondary {
		t.Fatalf("fallback glyph owner = %p, want %p", info.Font, secondary)
	}
	if len(txt.Runs) != 2 {
		t.Fatalf("runs = %d, want 2 (primary and fallback)", len(txt.Runs))
	}
	if txt.Runs[0].Font != primary || txt.Runs[1].Font != secondary {
		t.Fatalf("run fonts = %p, %p; want %p, %p",
			txt.Runs[0].Font, txt.Runs[1].Font, primary, secondary)
	}
	if len(txt.Runs[1].Vertices) == 0 {
		t.Fatal("the fallback run has no vertices")
	}
}

// TestControlMetricsFollowFont guards the rule that button and field sizes are
// derived from the text metrics and Style.ControlPadding, not hardcoded.
// TestPressActivatesTopWindow checks that the first press on an overlapping
// floating window reaches its widgets, even when the click point is inside the
// currently active window.
func TestPressActivatesTopWindow(t *testing.T) {
	h := newHarness(t)
	open := true
	var frontClicks int
	showFront := false
	draw := func(c *ui.UiContext) {
		c.BeginWindow("back", &open)
		c.Button("back-btn", ui.Label("Back"), ui.Size(120, 30))
		c.EndWindow()
		if !showFront {
			return
		}
		c.BeginWindow("front", &open)
		if c.Button("front-btn", ui.Label("Front"), ui.Size(120, 30)) {
			frontClicks++
		}
		c.EndWindow()
	}

	h.Frame(nil) // warm up input durations
	h.Ctx.SetWindowPosition("back", 10, 10)
	h.Ctx.SetWindowSize("back", 420, 300)
	h.Ctx.SetWindowPosition("front", 60, 60)
	h.Ctx.SetWindowSize("front", 240, 160)
	h.Frame(draw)

	// Activate the back window by clicking a point that only it covers.
	h.Click(20, 200)
	h.Frame(draw)
	h.Release()
	h.Frame(draw)
	if h.Ctx.ActiveWindow == nil || h.Ctx.ActiveWindow.Id != "back" {
		t.Fatalf("active window = %v, want back", h.Ctx.ActiveWindow)
	}

	// A new window is created on top but stays inactive; its button must react
	// to the very first press.
	showFront = true
	h.Frame(draw)
	w, ok := h.Ctx.GetWidget("front-btn")
	if !ok {
		t.Fatal("front button is missing")
	}
	b := w.BoundingBox()
	h.Click(b[0]+b[2]/2, b[1]+b[3]/2)
	h.Frame(draw)
	if frontClicks != 1 {
		t.Fatalf("front clicks = %d, want 1: the press activated the window but was not delivered", frontClicks)
	}
	if h.Ctx.ActiveWindow == nil || h.Ctx.ActiveWindow.Id != "front" {
		t.Fatalf("active window = %v, want front", h.Ctx.ActiveWindow)
	}
}

// TestTextInputTypesPrintableKeys guards that punctuation, digits and shifted
// symbols reach the editor instead of being mistaken for command keys.
func TestTextInputTypesPrintableKeys(t *testing.T) {
	h := newHarness(t)
	open := true
	value := ""
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.TextInput("inp", 320, 30, &value)
		c.EndWindow()
	}
	h.Frame(nil)
	h.Frame(draw)

	w, ok := h.Ctx.GetWidget("inp")
	if !ok {
		t.Fatal("text input is missing")
	}
	b := w.BoundingBox()
	h.Click(b[0]+10, b[1]+8)
	h.Frame(draw)
	h.Release()
	h.Frame(draw)
	h.KeyDown(ui.GuiKey_End)
	h.Frame(draw)
	h.KeyUp(ui.GuiKey_End)

	type stroke struct {
		key   ui.GuiKey
		shift bool
	}
	strokes := []stroke{
		{ui.GuiKey_A, false},
		{ui.GuiKey_1, false},
		{ui.GuiKey_0, false},
		{ui.GuiKey_Equal, false},
		{ui.GuiKey_Comma, false},
		{ui.GuiKey_Period, false},
		{ui.GuiKey_Minus, false},
		{ui.GuiKey_Equal, true},
		{ui.GuiKey_1, true},
		{ui.GuiKey_Space, false},
	}
	for _, st := range strokes {
		if st.shift {
			h.KeyDownMod(ui.GuiKey_LeftShift, ui.ModShift)
		}
		h.KeyDownMod(st.key, ui.UnknownMod)
		h.Frame(draw)
		h.KeyUpMod(st.key, ui.UnknownMod)
		if st.shift {
			h.KeyUpMod(ui.GuiKey_LeftShift, ui.ModShift)
		}
	}
	if want := "a10=,.-+! "; value != want {
		t.Fatalf("typed text = %q, want %q", value, want)
	}
}

// TestDragFloatIgnoresPressDelta checks that moving the pointer onto a field and
// pressing in the same frame does not apply the approach motion as a drag.
func TestDragFloatIgnoresPressDelta(t *testing.T) {
	h := newHarness(t)
	open := true
	value := float32(10)
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.DragFloat("num", &value, 1, 0, 100)
		c.EndWindow()
	}
	h.Frame(nil)
	h.Frame(draw)

	w, ok := h.Ctx.GetWidget("num")
	if !ok {
		t.Fatal("drag field is missing")
	}
	b := w.BoundingBox()
	h.Move(700, 500)
	h.Frame(draw)
	h.Click(b[0]+b[2]/2, b[1]+b[3]/2)
	h.Frame(draw)
	if value != 10 {
		t.Fatalf("value jumped to %v on press", value)
	}
	h.Move(b[0]+b[2]/2+20, b[1]+b[3]/2)
	h.Frame(draw)
	if value <= 10 {
		t.Fatalf("drag did not change the value: %v", value)
	}
	h.Release()
	h.Frame(draw)
}

func TestControlMetricsFollowFont(t *testing.T) {
	h := newHarness(t)
	pad := h.Ctx.CurrentStyle.ControlPadding

	_, lineH := h.Ctx.MeasureText("Ag")
	wantH := float32(math.Round(float64(lineH + pad.Top + pad.Bottom)))
	if got := h.Ctx.ControlHeight(); got != wantH {
		t.Fatalf("ControlHeight = %v, want %v", got, wantH)
	}

	textW, _ := h.Ctx.MeasureText("Play")
	wantW := float32(math.Round(float64(textW + pad.Left + pad.Right)))
	if got := h.Ctx.ControlWidth("Play"); got != wantW {
		t.Fatalf("ControlWidth = %v, want %v", got, wantW)
	}
	if short, long := h.Ctx.ControlWidth("i"), h.Ctx.ControlWidth("Play"); short >= long {
		t.Fatalf("narrow label is not narrower: %v >= %v", short, long)
	}
}

// TestButtonLabelEllipsized checks that a label wider than its button is cut
// with an ellipsis instead of overflowing.
func TestButtonLabelEllipsized(t *testing.T) {
	h := newHarness(t)
	open := true
	long := strings.Repeat("Wide label ", 6)
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.Button("b", ui.Label(long), ui.Size(90, 28))
		c.EndWindow()
	}
	h.Frame(draw)

	btn, ok := h.Ctx.GetWidget("b")
	if !ok {
		t.Fatal("button widget is missing")
	}
	widget, ok := h.Ctx.GetWidget("b-label")
	if !ok {
		t.Fatal("button label widget is missing")
	}
	label := widget.(*widgets.Text)
	if label.BoundingBox()[2] > btn.BoundingBox()[2] {
		t.Fatalf("label width %v exceeds button width %v", label.BoundingBox()[2], btn.BoundingBox()[2])
	}
	if !strings.HasSuffix(label.Message, "…") {
		t.Fatalf("label %q is not ellipsized", label.Message)
	}
}

func TestScriptedClickStartsSelection(t *testing.T) {
	h := newHarness(t)
	open := true
	draw := func(c *ui.UiContext) { drawText(c, &open, "txt", "hello world") }
	pinWindow(h.Ctx)

	h.Frame(draw)
	w, ok := h.Ctx.GetWidget("txt")
	if !ok {
		t.Fatal("text widget was not created")
	}
	b := w.BoundingBox()

	// Press in the middle of the first word and drag to the end.
	h.Click(b[0]+20, b[1]+8)
	h.Frame(draw)
	h.Move(b[0]+80, b[1]+8)
	h.Frame(draw)

	got := strings.TrimSpace(h.Ctx.SelectedText)
	if got == "" {
		t.Fatal("drag did not select anything")
	}
	if !strings.Contains("hello world", got) {
		t.Fatalf("selection %q is not part of the text", got)
	}
}

func TestNewPressClearsPreviousSelection(t *testing.T) {
	h := newHarness(t)
	open := true
	draw := func(c *ui.UiContext) { drawText(c, &open, "txt", "hello\nworld") }
	pinWindow(h.Ctx)

	h.Frame(draw)
	w, ok := h.Ctx.GetWidget("txt")
	if !ok {
		t.Fatal("text widget was not created")
	}
	b := w.BoundingBox()

	// Select the second line.
	h.Click(b[0]+5, b[1]+b[3]-6)
	h.Frame(draw)
	h.Move(b[0]+b[2]-5, b[1]+b[3]-6)
	h.Frame(draw)
	h.Release()
	h.Frame(draw)

	if !strings.Contains(h.Ctx.SelectedText, "world") {
		t.Fatalf("second line was not selected: %q", h.Ctx.SelectedText)
	}

	// A new press on the first line clears the old endpoint immediately.
	h.Click(b[0]+5, b[1]+6)
	h.Frame(draw)
	if h.Ctx.SelectedText != "" {
		t.Fatalf("new press kept the previous selection: %q", h.Ctx.SelectedText)
	}

	// Dragging on the first line must not span to the second one.
	h.Move(b[0]+b[2]-5, b[1]+6)
	h.Frame(draw)
	got := strings.TrimSpace(h.Ctx.SelectedText)
	if got == "" {
		t.Fatal("drag on the first line selected nothing")
	}
	if strings.Contains(got, "\n") || strings.Contains(got, "world") {
		t.Fatalf("first-line selection leaked to the second line: %q", got)
	}
}

func TestHoverHighlightOnlyForSelectableText(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.Text("label", "label", ui.DefaultTextFlag)
		c.Text("sel", "selectable", ui.Selectable)
		c.EndWindow()
	}

	h.Frame(draw)
	labelWidget, _ := h.Ctx.GetWidget("label")
	selWidget, _ := h.Ctx.GetWidget("sel")
	label := labelWidget.(*widgets.Text)
	sel := selWidget.(*widgets.Text)
	defaultColor := styles.DefaultStyle.TextColor

	b := label.BoundingBox()
	h.Move(b[0]+5, b[1]+5)
	h.Frame(draw)
	if label.CurrentColor != defaultColor {
		t.Fatalf("non-selectable text changed color on hover")
	}

	b = sel.BoundingBox()
	h.Move(b[0]+5, b[1]+5)
	h.Frame(draw)
	if sel.CurrentColor == defaultColor {
		t.Fatalf("selectable text did not highlight on hover")
	}
}

func TestScrollbarDragMovesContent(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.SubWidgetSpace("scroll", 200, 100, ui.Scrollable|ui.ShowScrollbar, func() {
			c.Text("long", strings.Repeat("line\n", 30), ui.DefaultTextFlag)
		})
		c.EndWindow()
	}

	h.Frame(draw)
	h.Frame(draw)
	w, _ := h.Ctx.GetWidget("long")
	b := w.BoundingBox()
	win := h.Ctx.Windows[len(h.Ctx.Windows)-1]
	x0, y0 := win.Position()
	before := b[1]

	// Press the thumb at the right edge of the sub-space and drag down.
	h.Click(b[0]+195, b[1]+3)
	h.Frame(draw)
	h.Move(b[0]+195, b[1]+43)
	h.Frame(draw)

	after := w.BoundingBox()[1]
	if after >= before {
		t.Fatalf("scrollbar drag did not scroll: y %v -> %v", before, after)
	}
	if x, y := win.Position(); x != x0 || y != y0 {
		t.Fatalf("scrollbar drag moved the window: (%v,%v) -> (%v,%v)", x0, y0, x, y)
	}
}

func TestTextInputHomeEnd(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	value := "abc"
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.TextInput("inp", 300, 100, &value)
		c.EndWindow()
	}

	h.Frame(draw)
	w, _ := h.Ctx.GetWidget("inp")
	b := w.BoundingBox()
	tw := w.(*widgets.Text)
	h.Click(b[0]+10, b[1]+8)
	h.Frame(draw)
	h.Release()
	h.Frame(draw)
	tw.Editor.SetCursor(tw.Editor.Buff.Len())

	h.KeyDown(ui.GuiKey_Home)
	h.Frame(draw)
	h.KeyUp(ui.GuiKey_Home)
	h.Frame(draw)
	h.KeyDown(ui.GuiKey_X)
	h.Frame(draw)
	h.KeyUp(ui.GuiKey_X)
	h.Frame(draw)
	if value != "xabc" {
		t.Fatalf("after Home+type value = %q, want xabc", value)
	}

	h.KeyDown(ui.GuiKey_End)
	h.Frame(draw)
	h.KeyUp(ui.GuiKey_End)
	h.Frame(draw)
	h.KeyDown(ui.GuiKey_Y)
	h.Frame(draw)
	h.KeyUp(ui.GuiKey_Y)
	h.Frame(draw)
	if value != "xabcy" {
		t.Fatalf("after End+type value = %q, want xabcy", value)
	}
}

func TestTextInputSelectAllAndReplace(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	value := "abc"
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.TextInput("inp", 300, 100, &value)
		c.EndWindow()
	}

	h.Frame(draw)
	w, _ := h.Ctx.GetWidget("inp")
	b := w.BoundingBox()
	h.Click(b[0]+10, b[1]+8)
	h.Frame(draw)
	h.Release()
	h.Frame(draw)

	h.KeyDownMod(ui.GuiKey_A, ui.ModCtrl)
	h.Frame(draw)
	h.KeyUpMod(ui.GuiKey_A, ui.ModCtrl)
	h.Frame(draw)
	if got := strings.TrimSpace(h.Ctx.SelectedText); got != "abc" {
		t.Fatalf("Ctrl+A selected %q, want abc", got)
	}

	h.KeyDown(ui.GuiKey_Z)
	h.Frame(draw)
	h.KeyUp(ui.GuiKey_Z)
	h.Frame(draw)
	if value != "z" {
		t.Fatalf("typing over a selection gave %q, want z", value)
	}
}

func TestTextInputMultiline(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	value := "ab"
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.TextInput("inp", 300, 100, &value)
		c.EndWindow()
	}

	h.Frame(draw)
	w, _ := h.Ctx.GetWidget("inp")
	b := w.BoundingBox()
	tw := w.(*widgets.Text)
	h.Click(b[0]+10, b[1]+8)
	h.Frame(draw)
	h.Release()
	h.Frame(draw)
	tw.Editor.SetCursor(tw.Editor.Buff.Len())

	h.KeyDown(ui.GuiKey_Enter)
	h.Frame(draw)
	h.KeyUp(ui.GuiKey_Enter)
	h.Frame(draw)
	if value != "ab\n" {
		t.Fatalf("after Enter value = %q, want ab\\n", value)
	}

	h.KeyDown(ui.GuiKey_Z)
	h.Frame(draw)
	h.KeyUp(ui.GuiKey_Z)
	h.Frame(draw)
	if value != "ab\nz" {
		t.Fatalf("after multiline typing value = %q, want ab\\nz", value)
	}
}

func TestDragFloatChangesValueWithoutMovingWindow(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	value := float32(10)
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.DragFloat("df", &value, 0.5, 0, 100)
		c.EndWindow()
	}

	h.Frame(draw)
	w, ok := h.Ctx.GetWidget("df")
	if !ok {
		t.Fatal("drag float was not created")
	}
	b := w.BoundingBox()
	h.Click(b[0]+b[2]/2, b[1]+b[3]/2)
	h.Frame(draw)
	win := h.Ctx.Windows[len(h.Ctx.Windows)-1]
	x0, y0 := win.Position()

	h.Move(b[0]+b[2]/2+40, b[1]+b[3]/2)
	h.Frame(draw)

	if value <= 10 {
		t.Fatalf("drag float value did not grow: %v", value)
	}
	if x, y := win.Position(); x != x0 || y != y0 {
		t.Fatalf("drag float moved the window: (%v,%v) -> (%v,%v)", x0, y0, x, y)
	}
}

func TestSliderDragDoesNotMoveWindow(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	value := float32(0)
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.Slider("sld", &value, 0, 255)
		c.EndWindow()
	}

	h.Frame(draw)
	w, ok := h.Ctx.GetWidget("sld")
	if !ok {
		t.Fatal("slider was not created")
	}
	sl := w.(*widgets.Slider)
	btn := sl.BtnSliderPos()

	h.Click(btn[0]+btn[2]/2, btn[1]+btn[3]/2)
	h.Frame(draw)
	win := h.Ctx.Windows[len(h.Ctx.Windows)-1]
	x0, y0 := win.Position()

	h.Move(btn[0]+btn[2]/2+60, btn[1]+btn[3]/2)
	h.Frame(draw)

	if value <= 0 {
		t.Fatalf("slider value did not change: %v", value)
	}
	if x, y := win.Position(); x != x0 || y != y0 {
		t.Fatalf("slider drag moved the window: (%v,%v) -> (%v,%v)", x0, y0, x, y)
	}
}

func TestRowPlacesTextButtonsSideBySide(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	h.Ctx.SetWindowSize("test", 800, 84)
	open := true
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.Row("row", widgets.NoAlign, func() {
			c.TextButton("b1", "One")
			c.TextButton("b2", "Two")
			c.Text("mode", "Play: false frames: 0", ui.DefaultTextFlag)
		})
		c.EndWindow()
	}

	h.Frame(draw)
	w1, ok1 := h.Ctx.GetWidget("b1-btn")
	w2, ok2 := h.Ctx.GetWidget("b2-btn")
	if !ok1 || !ok2 {
		t.Fatalf("text buttons were not created: %v %v", ok1, ok2)
	}
	b1, b2 := w1.BoundingBox(), w2.BoundingBox()
	if b2[0] < b1[0]+b1[2] {
		t.Fatalf("row text buttons overlap: b1=%v b2=%v", b1, b2)
	}
	t1, ok1 := h.Ctx.GetWidget("b1-text")
	t2, ok2 := h.Ctx.GetWidget("b2-text")
	if !ok1 || !ok2 {
		t.Fatalf("button labels were not created")
	}
	tb1, tb2 := t1.BoundingBox(), t2.BoundingBox()
	if tb2[0] < tb1[0]+tb1[2] {
		t.Fatalf("row text button labels overlap: t1=%v t2=%v", tb1, tb2)
	}
}

func TestTabBarRowButtonsDoNotOverlap(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.TabBar("bar", 400, 300, func() {
			c.TabItem("First", func() {
				c.Row("actions", widgets.NoAlign, func() {
					c.Button("b1", ui.Size(120, 40), ui.Label("Primary"))
					c.Button("b2", ui.Size(120, 40), ui.Label("Secondary"))
				})
			})
		})
		c.EndWindow()
	}

	h.Frame(draw)
	h.Frame(draw)
	w1, ok1 := h.Ctx.GetWidget("b1")
	w2, ok2 := h.Ctx.GetWidget("b2")
	if !ok1 || !ok2 {
		t.Fatal("buttons in the tab content were not created")
	}
	b1, b2 := w1.BoundingBox(), w2.BoundingBox()
	if b2[0] < b1[0]+b1[2] {
		t.Fatalf("tab row buttons overlap: b1=%v b2=%v", b1, b2)
	}
}

func TestRowPlacesButtonsSideBySide(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.Row("row", widgets.NoAlign, func() {
			c.Button("b1", ui.Size(120, 40))
			c.Button("b2", ui.Size(120, 40))
		})
		c.EndWindow()
	}

	h.Frame(draw)
	w1, ok1 := h.Ctx.GetWidget("b1")
	w2, ok2 := h.Ctx.GetWidget("b2")
	if !ok1 || !ok2 {
		t.Fatal("buttons were not created")
	}
	b1, b2 := w1.BoundingBox(), w2.BoundingBox()
	if b2[0] < b1[0]+b1[2] {
		t.Fatalf("row buttons overlap: b1=%v b2=%v", b1, b2)
	}
}

func TestCancelPointerDragReleasesWindow(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.EndWindow()
	}

	h.Frame(draw)
	win := h.Ctx.Windows[len(h.Ctx.Windows)-1]
	x, y := win.Position()
	h.Click(x+50, y+10)
	h.Frame(draw)
	h.Move(x+70, y+10)
	h.Frame(draw)
	if !win.Dragging() {
		t.Fatal("window did not start dragging")
	}

	h.Ctx.CancelPointerDrag()
	if win.Dragging() {
		t.Fatal("window drag was not cancelled")
	}
	if h.Ctx.GetIo().MouseDown[0] {
		t.Fatal("mouse button stayed pressed after cancel")
	}
}

func TestHSpaceIndentsRowItems(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	indent := float32(40)
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.Row("row", widgets.NoAlign, func() {
			c.HSpace("indent", indent)
			c.Text("label", "x", ui.DefaultTextFlag)
		})
		c.EndWindow()
	}

	h.Frame(draw)
	txt, ok := h.Ctx.GetWidget("label")
	if !ok {
		t.Fatal("label was not created")
	}
	wide := txt.BoundingBox()[0]

	indent = 0
	h.Frame(draw)
	narrow := txt.BoundingBox()[0]
	if diff := wide - narrow; diff != 40 {
		t.Fatalf("indent shift = %v, want 40", diff)
	}
}

func TestImageResizesWhenRequested(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	width := float32(100)
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.Image("img", width, 80, render.Texture{})
		c.EndWindow()
	}

	h.Frame(draw)
	img, _ := h.Ctx.GetWidget("img")
	if b := img.BoundingBox(); b[2] != 100 {
		t.Fatalf("initial width = %v", b[2])
	}

	width = 220
	h.Frame(draw)
	if b := img.BoundingBox(); b[2] != 220 {
		t.Fatalf("resized width = %v, want 220", b[2])
	}
}

func TestOverlayRectDrawsAboveFrame(t *testing.T) {
	h := newHarness(t)
	h.Frame(func(c *ui.UiContext) {
		c.OverlayRect("overlay", 10, 10, 50, 50, [4]float32{255, 0, 0, 255})
	})
	if len(h.Renderer.Last.Vertices) < 4 || len(h.Renderer.Last.Indices) < 6 {
		t.Fatalf("overlay was not drawn: %d vertices", len(h.Renderer.Last.Vertices))
	}
}

func TestVerticalSpacingBetweenWidgets(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	h.Frame(func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.Text("first", "first", ui.DefaultTextFlag)
		c.Text("second", "second", ui.DefaultTextFlag)
		c.EndWindow()
	})
	first, ok := h.Ctx.GetWidget("first")
	if !ok {
		t.Fatal("first text is missing")
	}
	second, ok := h.Ctx.GetWidget("second")
	if !ok {
		t.Fatal("second text is missing")
	}
	a := first.BoundingBox()
	b := second.BoundingBox()
	if gap := b[1] - (a[1] + a[3]); gap < 3 {
		t.Fatalf("vertical gap = %v, want at least 3px", gap)
	}
}

func TestWindowMovesOnlyFromTitleBar(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.Text("body", "body", ui.DefaultTextFlag)
		c.EndWindow()
	}
	h.Frame(draw)
	wnd := h.Ctx.Windows[0]
	x0, y0 := wnd.Position()

	// A left drag inside the content must not move the window.
	h.Click(100, 200)
	h.Frame(draw)
	h.Move(160, 260)
	h.Frame(draw)
	h.Release()
	h.Frame(draw)
	if x, y := wnd.Position(); x != x0 || y != y0 {
		t.Fatalf("content drag moved the window: %v,%v -> %v,%v", x0, y0, x, y)
	}

	// A right drag inside the content must not move it either.
	h.Move(100, 200)
	h.Ctx.GetIo().MouseBtnCallback(ui.MouseBtnRight, ui.Press)
	h.Frame(draw)
	h.Move(160, 260)
	h.Frame(draw)
	h.Ctx.GetIo().MouseBtnCallback(ui.MouseBtnRight, ui.Release)
	h.Frame(draw)
	if x, y := wnd.Position(); x != x0 || y != y0 {
		t.Fatalf("right drag moved the window: %v,%v -> %v,%v", x0, y0, x, y)
	}

	// The title bar (30 px) moves the window.
	h.Click(100, 20)
	h.Frame(draw)
	h.Move(160, 80)
	h.Frame(draw)
	h.Release()
	h.Frame(draw)
	x, y := wnd.Position()
	if x <= x0 || y <= y0 {
		t.Fatalf("title drag did not move the window: %v,%v -> %v,%v", x0, y0, x, y)
	}
}

func TestGlobalWidgetSpaceDrawsWithoutWindow(t *testing.T) {
	h := newHarness(t)
	h.Frame(func(c *ui.UiContext) {
		c.GlobalWidgetSpace("hud", 10, 10, 200, 30, ui.Resizable|ui.IgnoreClipping, func() {
			c.Text("hud-text", "score", ui.DefaultTextFlag)
		})
	})
	if _, ok := h.Ctx.GetWidget("hud-text"); !ok {
		t.Fatal("HUD text was not created")
	}
	if h.Ctx.CurrentGlobalWidgetSpace != nil {
		t.Fatal("global widget space leaked after the frame")
	}
}

func TestGlobalWidgetSpaceRestoresWindowState(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	h.Frame(func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.Text("before", "before", ui.DefaultTextFlag)
		c.GlobalWidgetSpace("hud", 20, 20, 200, 30, ui.Resizable|ui.IgnoreClipping, func() {
			c.Text("hud-text", "hud", ui.DefaultTextFlag)
		})
		c.Text("after", "after", ui.DefaultTextFlag)
		c.EndWindow()
	})
	if h.Ctx.CurrentGlobalWidgetSpace != nil {
		t.Fatal("global widget space leaked into later window widgets")
	}
	for _, id := range []string{"before", "hud-text", "after"} {
		if _, ok := h.Ctx.GetWidget(id); !ok {
			t.Fatalf("widget %q is missing", id)
		}
	}
}

func TestBlockedWidgetDoesNotMarkWindowDragging(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.Image("img", 300, 200, render.Texture{})
		if w, ok := c.GetWidget("img"); ok {
			b := w.BoundingBox()
			c.BlockWindowDrag(b[0], b[1], b[2], b[3])
		}
		c.EndWindow()
	}

	h.Frame(draw)
	img, ok := h.Ctx.GetWidget("img")
	if !ok {
		t.Fatal("image was not created")
	}
	b := img.BoundingBox()
	win := h.Ctx.Windows[len(h.Ctx.Windows)-1]
	x0, y0 := win.Position()

	h.Click(b[0]+10, b[1]+10)
	h.Frame(draw)
	if win.Dragging() {
		t.Fatal("a drag blocked by a widget must not mark the window as dragging")
	}

	h.Move(b[0]+60, b[1]+40)
	h.Frame(draw)
	if win.Dragging() {
		t.Fatal("window reports dragging while the widget owns the drag")
	}
	if x, y := win.Position(); x != x0 || y != y0 {
		t.Fatalf("window moved during a blocked drag: (%v,%v) -> (%v,%v)", x0, y0, x, y)
	}
}

func TestSetWindowResizableLocksSize(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	h.Ctx.SetWindowResizable("test", false)
	open := true
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.EndWindow()
	}

	h.Frame(draw)
	win := h.Ctx.Windows[len(h.Ctx.Windows)-1]
	x, y := win.Position()
	w, ht := win.Size()

	h.Click(x+w-2, y+ht-2)
	h.Frame(draw)
	h.Move(x+w+40, y+ht+40)
	h.Frame(draw)
	h.Release()
	h.Frame(draw)

	if nw, nh := win.Size(); nw != w || nh != ht {
		t.Fatalf("resizable=false window changed size: %vx%v -> %vx%v", w, ht, nw, nh)
	}
}

func TestRowGapSpacesItems(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.Row("row", widgets.NoAlign, func() {
			c.Button("b1", ui.Size(100, 30))
			c.Button("b2", ui.Size(100, 30))
		}, ui.RowGap(12))
		c.EndWindow()
	}

	h.Frame(draw)
	w1, _ := h.Ctx.GetWidget("b1")
	w2, _ := h.Ctx.GetWidget("b2")
	b1, b2 := w1.BoundingBox(), w2.BoundingBox()
	if got := b2[0] - (b1[0] + b1[2]); got != 12 {
		t.Fatalf("row gap = %v, want 12 (b1=%v b2=%v)", got, b1, b2)
	}
}

func TestContentRectStartsBelowContent(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	var rect [4]float32
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.Text("title", "Game view", ui.DefaultTextFlag)
		rx, ry, rw, rh := c.ContentRect()
		rect = [4]float32{rx, ry, rw, rh}
		c.EndWindow()
	}

	h.Frame(draw)
	if rect[2] <= 0 || rect[3] <= 0 {
		t.Fatalf("content rect is empty: %v", rect)
	}
	title, ok := h.Ctx.GetWidget("title")
	if !ok {
		t.Fatal("title was not created")
	}
	tb := title.BoundingBox()
	if rect[0] < tb[0] || rect[1] < tb[1]+tb[3] {
		t.Fatalf("content rect %v starts above the cursor after title %v", rect, tb)
	}
}

func TestImageAspectReportsClicks(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	var clicked bool
	tex := render.NewTexture(render.TextureID(7), 16, 9, [4]float32{0, 0, 1, 1})
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		_, _, w, h := c.ContentRect()
		clicked = c.ImageAspect("aspect", w, h, tex)
		c.EndWindow()
	}

	h.Frame(draw)
	w, ok := h.Ctx.GetWidget("aspect")
	if !ok {
		t.Fatal("aspect image was not created")
	}
	b := w.BoundingBox()
	if b[2] <= 0 || b[3] <= 0 {
		t.Fatalf("aspect image box = %v", b)
	}

	h.Click(b[0]+b[2]/2, b[1]+b[3]/2)
	h.Frame(draw)
	if !clicked {
		t.Fatal("click inside the aspect image was not reported")
	}
}

func TestTextInputMouseSelectionReplacedByTyping(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	value := "abcdef"
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.TextInput("inp", 300, 100, &value)
		c.EndWindow()
	}

	h.Frame(draw)
	w, _ := h.Ctx.GetWidget("inp")
	b := w.BoundingBox()

	// Drag across the input to select, then type to replace the selection.
	// Click inside the first cell (before its midpoint) so the anchor is 0.
	h.Click(b[0]+1, b[1]+8)
	h.Frame(draw)
	h.Move(b[0]+b[2]-5, b[1]+8)
	h.Frame(draw)
	h.Release()
	h.Frame(draw)
	if strings.TrimSpace(h.Ctx.SelectedText) == "" {
		t.Fatal("mouse drag did not select text inside the input")
	}

	h.KeyDown(ui.GuiKey_Z)
	h.Frame(draw)
	h.KeyUp(ui.GuiKey_Z)
	h.Frame(draw)
	if value != "z" {
		t.Fatalf("typing over a mouse selection gave %q, want z", value)
	}
}

func TestTextDragDoesNotMoveWindow(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	draw := func(c *ui.UiContext) { drawText(c, &open, "txt", "the quick brown fox") }

	h.Frame(draw)
	w, _ := h.Ctx.GetWidget("txt")
	b := w.BoundingBox()
	win := h.Ctx.Windows[len(h.Ctx.Windows)-1]
	x0, y0 := win.Position()

	h.Click(b[0]+20, b[1]+8)
	h.Frame(draw)
	h.Move(b[0]+120, b[1]+8)
	h.Frame(draw)

	if x, y := win.Position(); x != x0 || y != y0 {
		t.Fatalf("text drag moved the window: (%v,%v) -> (%v,%v)", x0, y0, x, y)
	}
}

func TestTitleBarDragMovesWindow(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	draw := func(c *ui.UiContext) { drawText(c, &open, "txt", "hello") }

	h.Frame(draw)
	win := h.Ctx.Windows[len(h.Ctx.Windows)-1]
	x0, y0 := win.Position()

	h.Click(x0+40, y0+5)
	h.Frame(draw)
	h.Move(x0+90, y0+35)
	h.Frame(draw)

	x, y := win.Position()
	if x <= x0 || y <= y0 {
		t.Fatalf("title drag did not move the window: (%v,%v) -> (%v,%v)", x0, y0, x, y)
	}
}

func TestScrollWheelMovesContent(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.SubWidgetSpace("scroll", 200, 100, ui.Scrollable|ui.ShowScrollbar, func() {
			c.Text("long", strings.Repeat("line\n", 30), ui.DefaultTextFlag)
		})
		c.EndWindow()
	}

	h.Frame(draw)
	h.Frame(draw)
	w, ok := h.Ctx.GetWidget("long")
	if !ok {
		t.Fatal("scrolled text was not created")
	}
	b := w.BoundingBox()
	before := b[1]

	// Hover the scroll area so it becomes the scroll focus, then wheel down.
	h.Move(b[0]+10, b[1]+10)
	h.Frame(draw)
	h.Ctx.GetIo().ScrollY = -1
	h.Frame(draw)
	h.Ctx.GetIo().ScrollY = 0
	h.Frame(draw)

	after := w.BoundingBox()[1]
	if after >= before {
		t.Fatalf("wheel did not scroll: y %v -> %v", before, after)
	}
}

func TestTextInputEdgeKeys(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	value := "ab"
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.TextInput("inp", 300, 100, &value)
		c.EndWindow()
	}

	h.Frame(draw)
	w, _ := h.Ctx.GetWidget("inp")
	b := w.BoundingBox()
	tw := w.(*widgets.Text)

	h.Click(b[0]+10, b[1]+8)
	h.Frame(draw)
	h.Release()
	h.Frame(draw)
	tw.Editor.SetCursor(tw.Editor.Buff.Len())

	// Backspace removes the last character.
	h.KeyDown(ui.GuiKey_Backspace)
	h.Frame(draw)
	h.KeyUp(ui.GuiKey_Backspace)
	h.Frame(draw)
	if value != "a" {
		t.Fatalf("after backspace value = %q, want a", value)
	}

	// Left moves the caret before 'a'; typing inserts there.
	h.KeyDown(ui.GuiKey_LeftArrow)
	h.Frame(draw)
	h.KeyUp(ui.GuiKey_LeftArrow)
	h.Frame(draw)
	h.KeyDown(ui.GuiKey_X)
	h.Frame(draw)
	h.KeyUp(ui.GuiKey_X)
	h.Frame(draw)
	if value != "xa" {
		t.Fatalf("after left+type value = %q, want xa", value)
	}
}

func TestClickOutsideUnfocusesTextInput(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	value := "abc"
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.TextInput("inp", 300, 100, &value)
		c.EndWindow()
	}

	h.Frame(draw)
	w, _ := h.Ctx.GetWidget("inp")
	b := w.BoundingBox()

	h.Click(b[0]+10, b[1]+8)
	h.Frame(draw)
	if h.Ctx.FocusedTextInput == nil {
		t.Fatal("text input was not focused")
	}
	h.Release()
	h.Frame(draw)

	// Click far outside the input.
	h.Click(700, 550)
	h.Frame(draw)
	if h.Ctx.FocusedTextInput != nil {
		t.Fatal("click outside did not unfocus the input")
	}
}

func TestTabBarRendersActiveTabContent(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.TabBar("bar", 300, 200, func() {
			c.TabItem("First", func() {
				c.Button("tab-button")
				c.Text("tab-text", "tab content", ui.DefaultTextFlag)
			})
			c.TabItem("Second", func() {
				c.Button("other-tab-button")
			})
		})
		c.EndWindow()
	}

	h.Frame(draw)
	h.Frame(draw)

	if _, ok := h.Ctx.GetWidget("tab-button"); !ok {
		t.Fatal("active tab content was not rendered")
	}
	if _, ok := h.Ctx.GetWidget("other-tab-button"); ok {
		t.Fatal("inactive tab content must not be rendered")
	}
	if _, ok := h.Ctx.GetWidget("tab-text"); !ok {
		t.Fatal("active tab text was not rendered")
	}
}

func TestTextInputTypingUpdatesBinding(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	value := "ab"
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.TextInput("inp", 300, 100, &value)
		c.EndWindow()
	}

	h.Frame(draw)
	w, ok := h.Ctx.GetWidget("inp")
	if !ok {
		t.Fatal("text input widget was not created")
	}
	b := w.BoundingBox()

	// Focus the input and put the caret at the end.
	h.Click(b[0]+10, b[1]+8)
	h.Frame(draw)
	h.Release()
	h.Frame(draw)
	if h.Ctx.FocusedTextInput == nil {
		t.Fatal("click did not focus the text input")
	}
	tw := w.(*widgets.Text)
	tw.Editor.SetCursor(tw.Editor.Buff.Len())

	h.KeyDown(ui.GuiKey_C)
	h.Frame(draw)
	h.KeyUp(ui.GuiKey_C)
	h.Frame(draw)

	if value != "abc" {
		t.Fatalf("bound value = %q, want abc", value)
	}
}

func TestTextInputClickPlacesCaret(t *testing.T) {
	h := newHarness(t)
	pinWindow(h.Ctx)
	open := true
	value := "abcdef"
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		c.TextInput("inp", 300, 100, &value)
		c.EndWindow()
	}

	h.Frame(draw)
	w, _ := h.Ctx.GetWidget("inp")
	b := w.BoundingBox()
	tw := w.(*widgets.Text)

	h.Click(b[0]+b[2]*0.9, b[1]+8)
	h.Frame(draw)

	if got := tw.Editor.Cursor(); got != len(value)-1 && got != len(value) {
		t.Fatalf("cursor = %d, want near the end for a right-side click", got)
	}
}

func TestBackwardSelectionKeepsEndpoint(t *testing.T) {
	h := newHarness(t)
	open := true
	draw := func(c *ui.UiContext) { drawText(c, &open, "txt", "abcdef") }
	pinWindow(h.Ctx)

	h.Frame(draw)
	w, _ := h.Ctx.GetWidget("txt")
	b := w.BoundingBox()

	// Anchor near the end, then drag left.
	h.Click(b[0]+b[2]-2, b[1]+8)
	h.Frame(draw)
	h.Move(b[0]+10, b[1]+8)
	h.Frame(draw)
	h.Move(b[0]+25, b[1]+8)
	h.Frame(draw)

	got := strings.TrimSpace(h.Ctx.SelectedText)
	if got == "" {
		t.Fatal("backward drag did not select anything")
	}
	if !strings.Contains("abcdef", got) {
		t.Fatalf("backward selection %q is not part of the text", got)
	}
}
