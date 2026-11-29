package ui

import (
	"testing"

	"github.com/Dmitry-dms/mgui/utils"
)

func TestOnlyLeftButtonStartsUIDrag(t *testing.T) {
	io := NewIo()
	io.MousePosCallback(100, 100)
	io.MouseBtnCallback(MouseBtnRight, Press)
	io.MousePosCallback(150, 150)

	if io.IsDragging {
		t.Fatal("right mouse button started a UI drag")
	}
	if io.DragStarted(utils.NewRect(120, 120, 100, 100)) {
		t.Fatal("right mouse button registered a drag start")
	}
	io.MouseBtnCallback(MouseBtnRight, Release)
	io.MousePosCallback(200, 200)

	io.MouseBtnCallback(MouseBtnLeft, Press)
	io.MousePosCallback(220, 220)
	if !io.IsDragging {
		t.Fatal("left mouse button did not start a UI drag")
	}
	if !io.DragStarted(utils.NewRect(190, 190, 50, 50)) {
		t.Fatal("left mouse button did not register the drag origin")
	}
	io.MouseBtnCallback(MouseBtnLeft, Release)
	if io.IsDragging {
		t.Fatal("left release did not stop the UI drag")
	}
}
