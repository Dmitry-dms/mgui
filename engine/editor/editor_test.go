package editor

import (
	"path/filepath"
	"testing"

	"github.com/Dmitry-dms/mgui/engine/render2d"
	"github.com/Dmitry-dms/mgui/engine/scene"
	"github.com/go-gl/mathgl/mgl32"
)

func newTestEditor(t *testing.T) *Editor {
	t.Helper()
	world := scene.NewWorld()
	world.SetBounds(800, 450)
	obj := scene.NewGameObject("Mario", mgl32.Vec2{100, 100}, mgl32.Vec2{128, 128})
	obj.Sprite = scene.NewSprite("mario")
	obj.Solid = true
	world.Add(obj)

	e := New(world, nil, nil, render2d.NewCamera(), nil)
	e.ScenePath = filepath.Join(t.TempDir(), "scene.json")
	e.Selected = obj
	return e
}

func TestEditorSaveLoadAndDelete(t *testing.T) {
	e := newTestEditor(t)
	if err := e.SaveScene(); err != nil {
		t.Fatal(err)
	}
	if e.Status != "saved" {
		t.Fatalf("status = %q", e.Status)
	}

	if !e.DeleteSelected() {
		t.Fatal("selected object was not deleted")
	}
	if len(e.World.Objects()) != 0 || e.Selected != nil {
		t.Fatalf("world after delete: %d objects, selected=%v", len(e.World.Objects()), e.Selected)
	}

	if err := e.LoadScene(); err != nil {
		t.Fatal(err)
	}
	if len(e.World.Objects()) != 1 {
		t.Fatalf("loaded objects = %d", len(e.World.Objects()))
	}
	obj := e.World.Objects()[0]
	if obj.Name != "Mario" || !obj.Solid {
		t.Fatalf("loaded object = %+v", obj)
	}
	if e.Selected != nil {
		t.Fatal("selection must be cleared after load")
	}
	if e.Status != "loaded" {
		t.Fatalf("status = %q", e.Status)
	}
}

func TestEditorDeleteIsDisabledDuringPlay(t *testing.T) {
	e := newTestEditor(t)
	e.SetPlaying(true)
	if e.DeleteSelected() {
		t.Fatal("delete must not modify the editor world during play")
	}
	if len(e.World.Objects()) != 1 {
		t.Fatalf("editor world changed: %d objects", len(e.World.Objects()))
	}
}

func TestEditorUndoRedo(t *testing.T) {
	e := newTestEditor(t)
	obj := e.Selected
	start := obj.Transform.Position

	e.captureUndo()
	obj.Transform.Position = start.Add(mgl32.Vec2{40, 20})
	if !e.Undo() {
		t.Fatal("undo returned false")
	}
	if got := e.Selected.Transform.Position; got != start {
		t.Fatalf("after undo position = %v, want %v", got, start)
	}
	if !e.Redo() {
		t.Fatal("redo returned false")
	}
	if got := e.Selected.Transform.Position; got != start.Add(mgl32.Vec2{40, 20}) {
		t.Fatalf("after redo position = %v", got)
	}
}

func TestEditorUndoRestoresDeletedObject(t *testing.T) {
	e := newTestEditor(t)
	e.captureUndo()
	e.DeleteSelected()
	if len(e.World.Objects()) != 0 {
		t.Fatal("object was not deleted")
	}
	if !e.Undo() {
		t.Fatal("undo returned false")
	}
	if len(e.World.Objects()) != 1 || e.Selected == nil {
		t.Fatalf("undo did not restore the object: %d selected=%v",
			len(e.World.Objects()), e.Selected)
	}
	if e.Selected.ID != 1 {
		t.Fatalf("restored selection ID = %d", e.Selected.ID)
	}
}

func TestEditorDuplicateSelected(t *testing.T) {
	e := newTestEditor(t)
	orig := e.Selected
	if !e.DuplicateSelected() {
		t.Fatal("duplicate returned false")
	}
	if len(e.World.Objects()) != 2 {
		t.Fatalf("objects = %d", len(e.World.Objects()))
	}
	cp := e.Selected
	if cp == orig || cp.ID == orig.ID {
		t.Fatal("duplicate must be a new object")
	}
	if cp.Name != orig.Name+" copy" {
		t.Fatalf("name = %q", cp.Name)
	}
	if cp.Transform.Position != orig.Transform.Position.Add(mgl32.Vec2{16, 16}) {
		t.Fatalf("position = %v", cp.Transform.Position)
	}
	if !cp.Solid || cp.Sprite == nil || cp.Sprite.Texture != orig.Sprite.Texture {
		t.Fatalf("duplicate lost components: %+v", cp)
	}
}

func TestResizeFromAnchor(t *testing.T) {
	pos, size := resizeFromAnchor(mgl32.Vec2{100, 100}, mgl32.Vec2{140, 160}, 8)
	if pos != (mgl32.Vec2{100, 100}) || size != (mgl32.Vec2{40, 60}) {
		t.Fatalf("resize = %v %v", pos, size)
	}

	pos, size = resizeFromAnchor(mgl32.Vec2{100, 100}, mgl32.Vec2{60, 40}, 8)
	if pos != (mgl32.Vec2{60, 40}) || size != (mgl32.Vec2{40, 60}) {
		t.Fatalf("reverse resize = %v %v", pos, size)
	}

	_, size = resizeFromAnchor(mgl32.Vec2{100, 100}, mgl32.Vec2{101, 102}, 8)
	if size != (mgl32.Vec2{8, 8}) {
		t.Fatalf("minimum size = %v", size)
	}
}

func TestHandleAtCorners(t *testing.T) {
	obj := scene.NewGameObject("box", mgl32.Vec2{10, 20}, mgl32.Vec2{40, 30})
	corners := objectCorners(obj.Transform.Position, obj.Transform.Scale)
	want := [4]mgl32.Vec2{{10, 20}, {50, 20}, {50, 50}, {10, 50}}
	if corners != want {
		t.Fatalf("corners = %v", corners)
	}
	handle, ok := handleAt(obj, mgl32.Vec2{50, 50}, 2)
	if !ok || handle != 2 {
		t.Fatalf("handle = %d %v, want 2", handle, ok)
	}
	if _, ok := handleAt(obj, mgl32.Vec2{30, 35}, 2); ok {
		t.Fatal("center must not hit a corner handle")
	}
}

func TestEditorTogglePlay(t *testing.T) {
	e := newTestEditor(t)
	e.TogglePlay()
	if !e.Playing || e.Runtime == nil {
		t.Fatal("toggle did not start play")
	}
	e.Update(1.0 / 60.0)
	if e.Frames != 1 {
		t.Fatalf("frames = %d", e.Frames)
	}
	e.TogglePlay()
	if e.Playing || e.Runtime != nil {
		t.Fatal("toggle did not stop play")
	}
}
