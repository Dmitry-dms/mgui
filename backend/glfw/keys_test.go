package platformglfw

import (
	"testing"

	ui "github.com/Dmitry-dms/mgui"
	"github.com/Dmitry-dms/mgui/platform"
	"github.com/go-gl/glfw/v3.3/glfw"
)

func TestKeyMapping(t *testing.T) {
	cases := []struct {
		in   glfw.Key
		want ui.GuiKey
	}{
		{glfw.KeyA, ui.GuiKey_A},
		{glfw.KeyEscape, ui.GuiKey_Escape},
		{glfw.KeyEnter, ui.GuiKey_Enter},
		{glfw.KeyHome, ui.GuiKey_Home},
		{glfw.KeyEnd, ui.GuiKey_End},
		{glfw.KeyDelete, ui.GuiKey_Delete},
		{glfw.KeyF12, ui.GuiKey_F12},
		{glfw.KeyUnknown, ui.GuiKey_None},
	}
	for _, c := range cases {
		if got := KeyToGuiKey(c.in); got != c.want {
			t.Errorf("KeyToGuiKey(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestMouseAndModifierMapping(t *testing.T) {
	if got := MouseKey(glfw.MouseButtonLeft); got != ui.MouseBtnLeft {
		t.Errorf("left mouse = %v", got)
	}
	if got := MouseKey(glfw.MouseButtonRight); got != ui.MouseBtnRight {
		t.Errorf("right mouse = %v", got)
	}
	if got := ModKey(glfw.ModShift); got != ui.ModShift {
		t.Errorf("shift = %v", got)
	}
	if got := ModKey(glfw.ModControl); got != ui.ModCtrl {
		t.Errorf("ctrl = %v", got)
	}
	if got := ModKey(glfw.ModAlt); got != ui.ModAlt {
		t.Errorf("alt = %v", got)
	}
}

func TestActionMapping(t *testing.T) {
	cases := []struct {
		in   glfw.Action
		want ui.Action
	}{
		{glfw.Press, ui.Press},
		{glfw.Release, ui.Release},
		{glfw.Repeat, ui.Repeat},
	}
	for _, c := range cases {
		if got := Action(c.in); got != c.want {
			t.Errorf("Action(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestCursorMapping(t *testing.T) {
	cases := []struct {
		in   ui.CursorType
		want platform.Cursor
	}{
		{ui.ArrowCursor, platform.Arrow},
		{ui.EditCursor, platform.IBeam},
		{ui.HResizeCursor, platform.HorizontalResize},
		{ui.VResizeCursor, platform.VerticalResize},
	}
	for _, c := range cases {
		if got := CursorFromUI(c.in); got != c.want {
			t.Errorf("CursorFromUI(%v) = %v, want %v", c.in, got, c.want)
		}
	}

	if platformCursor(platform.HorizontalResize) != glfw.HResizeCursor {
		t.Error("horizontal resize cursor mapping is wrong")
	}
	if platformCursor(platform.VerticalResize) != glfw.VResizeCursor {
		t.Error("vertical resize cursor mapping is wrong")
	}
}
