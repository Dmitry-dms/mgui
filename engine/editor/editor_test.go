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
