package ui

import (
	"testing"
	"time"

	"github.com/Dmitry-dms/mgui/render"
	"github.com/Dmitry-dms/mgui/styles"
)

type stubRenderer struct{}

func (stubRenderer) NewFrame()                        {}
func (stubRenderer) Draw([2]float32, render.DrawList) {}

func TestCurrentContextSwitching(t *testing.T) {
	prev := CurrentContext()
	defer SetCurrentContext(prev)

	c1 := NewContext(stubRenderer{})
	c2 := NewContext(stubRenderer{})

	SetCurrentContext(c1)
	if CurrentContext() != c1 {
		t.Fatal("CurrentContext must return the selected context")
	}
	SetCurrentContext(c2)
	if CurrentContext() != c2 {
		t.Fatal("context switch did not take effect")
	}
}

func TestDeltaTimeComesFromWallClock(t *testing.T) {
	prev := CurrentContext()
	defer SetCurrentContext(prev)

	c := NewContext(stubRenderer{})
	SetCurrentContext(c)

	NewFrame([2]float32{100, 100})
	time.Sleep(5 * time.Millisecond)
	NewFrame([2]float32{100, 100})

	if c.io.DeltaTime <= 0 {
		t.Fatalf("DeltaTime = %v, want > 0", c.io.DeltaTime)
	}
	if c.io.DeltaTime > 0.25 {
		t.Fatalf("DeltaTime = %v, want <= 0.25", c.io.DeltaTime)
	}
}

func TestDPIScalesMouseInput(t *testing.T) {
	prev := CurrentContext()
	defer SetCurrentContext(prev)

	c := NewContext(stubRenderer{})
	SetCurrentContext(c)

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
	prev := CurrentContext()
	defer SetCurrentContext(prev)
	c := NewContext(stubRenderer{})
	SetCurrentContext(c)

	if got := c.resolveID("a"); got != "a" {
		t.Fatalf("resolveID(a) = %q, want a", got)
	}
	PushID("p")
	if got := c.resolveID("a"); got != "p/a" {
		t.Fatalf("scoped id = %q, want p/a", got)
	}
	PushID("q")
	if got := c.resolveID("a"); got != "p/q/a" {
		t.Fatalf("nested id = %q, want p/q/a", got)
	}
	PopID()
	PopID()
	if got := c.resolveID("a"); got != "a" {
		t.Fatalf("id after pop = %q, want a", got)
	}
	if got := c.resolveID(""); got == "" {
		t.Fatal("empty id must be generated from the call site")
	}
}

func TestStyleStack(t *testing.T) {
	prev := CurrentContext()
	defer SetCurrentContext(prev)
	c := NewContext(stubRenderer{})
	SetCurrentContext(c)

	original := c.CurrentStyle.TextColor
	custom := [4]float32{1, 2, 3, 4}

	PushStyleVar4f(TextColor, custom)
	if c.CurrentStyle.TextColor != custom {
		t.Fatalf("pushed color = %v, want %v", c.CurrentStyle.TextColor, custom)
	}
	if c.CurrentStyle == &styles.DefaultStyle {
		t.Fatal("style changes must not mutate DefaultStyle")
	}
	PopStyleVar()
	if c.CurrentStyle.TextColor != original {
		t.Fatalf("restored color = %v, want %v", c.CurrentStyle.TextColor, original)
	}

	full := *c.CurrentStyle
	full.BtnColor = [4]float32{9, 9, 9, 1}
	PushStyle(full)
	if c.CurrentStyle.BtnColor != full.BtnColor {
		t.Fatal("PushStyle did not apply the style")
	}
	PopStyle()
	if c.CurrentStyle.BtnColor == full.BtnColor {
		t.Fatal("PopStyle did not restore the previous style")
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
	prev := CurrentContext()
	defer SetCurrentContext(prev)
	SetCurrentContext(NewContext(stubRenderer{}))

	defer func() {
		if recover() == nil {
			t.Fatal("drawing outside a widget space must panic")
		}
	}()
	Text("id", "hello", DefaultTextFlag)
}
