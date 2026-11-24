package scene

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	w := NewWorld()
	w.SetBounds(800, 450)
	obj := NewGameObject("Mario", mgl32.Vec2{12, 34}, mgl32.Vec2{56, 78})
	obj.Sprite = NewSprite("mario")
	obj.Sprite.Color = mgl32.Vec4{1, 0.5, 0.25, 0.75}
	obj.Sprite.Z = 3
	obj.Transform.Rotation = 45
	obj.Velocity = mgl32.Vec2{80, 60}
	obj.Solid = true
	obj.Hidden = true
	obj.Locked = true
	w.Add(obj)

	path := filepath.Join(t.TempDir(), "scene.json")
	if err := w.Save(path); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Bounds != (mgl32.Vec2{800, 450}) {
		t.Fatalf("bounds = %v", got.Bounds)
	}
	objs := got.Objects()
	if len(objs) != 1 {
		t.Fatalf("objects = %d", len(objs))
	}
	o := objs[0]
	if o.ID != obj.ID || o.Name != obj.Name {
		t.Fatalf("identity lost: id=%d name=%q", o.ID, o.Name)
	}
	if o.Transform.Position != obj.Transform.Position || o.Transform.Scale != obj.Transform.Scale ||
		o.Transform.Rotation != obj.Transform.Rotation {
		t.Fatalf("transform = %+v", o.Transform)
	}
	if o.Velocity != obj.Velocity || o.Solid != obj.Solid || o.Hidden != obj.Hidden || o.Locked != obj.Locked {
		t.Fatalf("flags = velocity %v solid %v hidden %v locked %v",
			o.Velocity, o.Solid, o.Hidden, o.Locked)
	}
	if o.Sprite == nil || o.Sprite.Texture != "mario" || o.Sprite.Z != 3 || o.Sprite.Color != obj.Sprite.Color {
		t.Fatalf("sprite = %+v", o.Sprite)
	}

	next := NewGameObject("next", mgl32.Vec2{}, mgl32.Vec2{1, 1})
	got.Add(next)
	if next.ID <= obj.ID {
		t.Fatalf("id counter did not continue: %d", next.ID)
	}
}

func TestParseLegacyArray(t *testing.T) {
	data := []byte(`[
	  {
	    "name": "Old Mario",
	    "transform": {"position": [10, 20], "scale": [32, 48]},
	    "z_index": 2,
	    "uid": 7,
	    "sprite_renderer": {
	      "color": [1, 1, 1, 1],
	      "sprite": {"texture": {"filepath": "assets/images/mario.png"}}
	    }
	  }
	]`)
	w, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	objs := w.Objects()
	if len(objs) != 1 {
		t.Fatalf("objects = %d", len(objs))
	}
	o := objs[0]
	if o.ID != 7 || o.Name != "Old Mario" {
		t.Fatalf("legacy identity = %d %q", o.ID, o.Name)
	}
	if o.Transform.Position != (mgl32.Vec2{10, 20}) || o.Transform.Scale != (mgl32.Vec2{32, 48}) {
		t.Fatalf("legacy transform = %+v", o.Transform)
	}
	if o.Sprite == nil || o.Sprite.Texture != "mario" || o.Sprite.Z != 2 {
		t.Fatalf("legacy sprite = %+v", o.Sprite)
	}
}

func TestParseEmptyLegacySaves(t *testing.T) {
	w, err := Parse([]byte("[\n]"))
	if err != nil {
		t.Fatal(err)
	}
	if len(w.Objects()) != 0 {
		t.Fatalf("objects = %d, want 0", len(w.Objects()))
	}
}

func TestParseRejectsNewerVersion(t *testing.T) {
	_, err := Parse([]byte(`{"version": 99, "objects": []}`))
	if err == nil {
		t.Fatal("expected an error for a newer document version")
	}
}

func TestSaveWritesVersionedDocument(t *testing.T) {
	w := NewWorld()
	path := filepath.Join(t.TempDir(), "scene.json")
	if err := w.Save(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc Document
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Version != SerialVersion {
		t.Fatalf("version = %d", doc.Version)
	}
	if doc.Objects == nil {
		t.Fatal("objects must be an empty array, not null")
	}
}
