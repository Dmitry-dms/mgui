package ui

import (
	"testing"
	"time"

	"github.com/Dmitry-dms/mgui/render"
	"github.com/Dmitry-dms/mgui/styles"
	"github.com/Dmitry-dms/mgui/utils"
	"github.com/Dmitry-dms/mgui/widgets"
)

type stubRenderer struct{}

func (stubRenderer) NewFrame()                        {}
func (stubRenderer) Draw([2]float32, render.DrawList) {}

func TestContextsAreIndependent(t *testing.T) {
	c1 := NewContext(stubRenderer{})
	c2 := NewContext(stubRenderer{})

	c1.SetDPI(2)
	c2.SetDPI(1)
	c1.GetIo().MousePosCallback(100, 50)
	c2.GetIo().MousePosCallback(100, 50)

	if c1.GetIo().MousePos.X != 50 || c1.GetIo().MousePos.Y != 25 {
		t.Fatalf("c1 mouse = %v, want (50,25)", c1.GetIo().MousePos)
	}
	if c2.GetIo().MousePos.X != 100 || c2.GetIo().MousePos.Y != 50 {
		t.Fatalf("c2 mouse = %v, want (100,50)", c2.GetIo().MousePos)
	}
	c1.PushID("scope")
	if got := c1.resolveID("a"); got != "scope/a" {
		t.Fatalf("c1 scoped id = %q", got)
	}
	if got := c2.resolveID("a"); got != "a" {
		t.Fatalf("c2 id leaked from c1: %q", got)
	}
}

func TestDeltaTimeComesFromWallClock(t *testing.T) {
	c := NewContext(stubRenderer{})

	c.NewFrame([2]float32{100, 100})
	time.Sleep(5 * time.Millisecond)
	c.NewFrame([2]float32{100, 100})

	if c.io.DeltaTime <= 0 {
		t.Fatalf("DeltaTime = %v, want > 0", c.io.DeltaTime)
	}
	if c.io.DeltaTime > 0.25 {
		t.Fatalf("DeltaTime = %v, want <= 0.25", c.io.DeltaTime)
	}
}

func TestDPIScalesMouseInput(t *testing.T) {
	c := NewContext(stubRenderer{})

	c.SetDPI(2)
	c.io.MousePosCallback(100, 50)
	if c.io.MousePos.X != 50 || c.io.MousePos.Y != 25 {
		t.Fatalf("mouse = %v, want (50,25)", c.io.MousePos)
	}

	c.SetDPI(1)
	c.io.MousePosCallback(100, 50)
	if c.io.MousePos.X != 100 || c.io.MousePos.Y != 50 {
		t.Fatalf("mouse after reset = %v, want (100,50)", c.io.MousePos)
	}
}

func TestResolveID(t *testing.T) {
	c := NewContext(stubRenderer{})

	if got := c.resolveID("a"); got != "a" {
		t.Fatalf("resolveID(a) = %q, want a", got)
	}
	c.PushID("p")
	if got := c.resolveID("a"); got != "p/a" {
		t.Fatalf("scoped id = %q, want p/a", got)
	}
	c.PushID("q")
	if got := c.resolveID("a"); got != "p/q/a" {
		t.Fatalf("nested id = %q, want p/q/a", got)
	}
	c.PopID()
	c.PopID()
	if got := c.resolveID("a"); got != "a" {
		t.Fatalf("id after pop = %q, want a", got)
	}
	if got := c.resolveID(""); got == "" {
		t.Fatal("empty id must be generated from the call site")
	}
}

func TestStyleStack(t *testing.T) {
	c := NewContext(stubRenderer{})

	original := c.CurrentStyle.TextColor
	custom := [4]float32{1, 2, 3, 4}

	c.PushStyleVar4f(TextColor, custom)
	if c.CurrentStyle.TextColor != custom {
		t.Fatalf("pushed color = %v, want %v", c.CurrentStyle.TextColor, custom)
	}
	if c.CurrentStyle == &styles.DefaultStyle {
		t.Fatal("style changes must not mutate DefaultStyle")
	}
	c.PopStyleVar()
	if c.CurrentStyle.TextColor != original {
		t.Fatalf("restored color = %v, want %v", c.CurrentStyle.TextColor, original)
	}

	full := *c.CurrentStyle
	full.BtnColor = [4]float32{9, 9, 9, 1}
	c.PushStyle(full)
	if c.CurrentStyle.BtnColor != full.BtnColor {
		t.Fatal("PushStyle did not apply the style")
	}
	c.PopStyle()
	if c.CurrentStyle.BtnColor == full.BtnColor {
		t.Fatal("PopStyle did not restore the previous style")
	}
}

func TestWindowIDsAreDeterministic(t *testing.T) {
	c1 := NewContext(stubRenderer{})
	c2 := NewContext(stubRenderer{})

	w1a := c1.NewWindow(0, 0, 100, 100)
	w1b := c1.NewWindow(0, 0, 100, 100)
	w2a := c2.NewWindow(0, 0, 100, 100)

	if w1a.Id == w1b.Id {
		t.Fatalf("window IDs must be unique within a context: %q", w1a.Id)
	}
	if w1a.Id != w2a.Id {
		t.Fatalf("window IDs must not depend on time: %q vs %q", w1a.Id, w2a.Id)
	}
}

func TestNewFrameClearsSelectionOnPress(t *testing.T) {
	c := NewContext(stubRenderer{})
	c.SelectedText = "old"
	c.SelectedTextStart = new(widgets.Text)
	c.SelectedTextEnd = new(widgets.Text)
	c.Windows = append(c.Windows, &Window{textRegions: []utils.Rect{utils.NewRect(0, 0, 10, 10)}})

	c.io.MouseDown[0] = true
	c.io.MouseDownDuration[0] = -1
	c.NewFrame([2]float32{100, 100})

	if !c.io.MouseClicked[0] {
		t.Fatal("expected a click to be registered")
	}
	if c.SelectedText != "" || c.SelectedTextStart != nil || c.SelectedTextEnd != nil {
		t.Fatal("a new press must clear the previous selection")
	}
	if len(c.Windows[0].textRegions) != 0 {
		t.Fatal("a new press must clear cached highlight regions")
	}
}

func TestHoverUsesTopmostWindowWithoutClick(t *testing.T) {
	c := NewContext(stubRenderer{})
	a := c.NewWindow(0, 0, 100, 100)
	b := c.NewWindow(0, 0, 100, 100)
	c.ActiveWindow = a
	c.HoveredWindow = b
	c.io.MousePos = utils.Vec2{X: 10, Y: 10}
	rect := utils.NewRect(0, 0, 100, 100)

	if !c.hoverBehavior(b, rect) {
		t.Fatal("hover must follow the topmost window without clicking it")
	}
	if c.hoverBehavior(a, rect) {
		t.Fatal("a covered window must not report hover")
	}
}

func TestDragStartedInSelectableText(t *testing.T) {
	c := NewContext(stubRenderer{})
	wnd := &Window{selectableRects: []utils.Rect{utils.NewRect(10, 20, 100, 30)}}

	c.io.dragStarted = utils.Vec2{X: 50, Y: 30}
	if !c.dragStartedInSelectableText(wnd) {
		t.Fatal("drag started inside a selectable text must suppress window dragging")
	}

	c.io.dragStarted = utils.Vec2{X: 200, Y: 30}
	if c.dragStartedInSelectableText(wnd) {
		t.Fatal("drag started outside selectable text must allow window dragging")
	}
}

func TestWidgetOptions(t *testing.T) {
	var o widgetOptions
	Label("Save")(&o)
	Size(120, 32)(&o)
	Color([4]float32{1, 2, 3, 4})(&o)

	if o.label != "Save" || o.width != 120 || o.height != 32 {
		t.Fatalf("options = %+v", o)
	}
	if !o.hasColor || o.color != [4]float32{1, 2, 3, 4} {
		t.Fatalf("color option = %+v", o)
	}
}

func TestMissingWidgetSpacePanics(t *testing.T) {
	c := NewContext(stubRenderer{})

	defer func() {
		if recover() == nil {
			t.Fatal("drawing outside a widget space must panic")
		}
	}()
	c.Text("id", "hello", DefaultTextFlag)
}
