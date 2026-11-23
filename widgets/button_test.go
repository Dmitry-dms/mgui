package widgets

import "testing"

func TestNewButtonRequestsInitialGeometry(t *testing.T) {
	b := NewButton("id", 10, 20, 100, 30, [4]float32{1, 2, 3, 4})
	if !b.Updated {
		t.Fatal("a new button must request geometry on its first frame")
	}
}

func TestButtonRebuildsOnPositionOrColorChange(t *testing.T) {
	b := NewButton("id", 10, 20, 100, 30, [4]float32{1, 2, 3, 4})
	b.Updated = false

	b.UpdatePosition([4]float32{10, 20, 100, 30})
	if b.Updated {
		t.Fatal("same position must not rebuild geometry")
	}
	b.UpdatePosition([4]float32{11, 20, 100, 30})
	if !b.Updated {
		t.Fatal("position change must rebuild geometry")
	}

	b.Updated = false
	b.SetColor([4]float32{1, 2, 3, 4})
	if b.Updated {
		t.Fatal("same color must not rebuild geometry")
	}
	b.SetColor([4]float32{9, 9, 9, 1})
	if !b.Updated {
		t.Fatal("color change must rebuild geometry")
	}
}
