package uitest

import (
	"strings"
	"testing"

	ui "github.com/Dmitry-dms/mgui"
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
