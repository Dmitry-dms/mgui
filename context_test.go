package ui

import (
	"testing"
	"time"

	"github.com/Dmitry-dms/mgui/render"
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
