package uitest

import (
	"strings"
	"testing"

	ui "github.com/Dmitry-dms/mgui"
	"github.com/Dmitry-dms/mgui/styles"
	"github.com/Dmitry-dms/mgui/widgets"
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
