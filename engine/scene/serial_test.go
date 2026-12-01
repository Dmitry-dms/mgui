package scene

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	engmath "github.com/Dmitry-dms/mgui/engine/math"
)

func TestMultipleTileLayersRoundTrip(t *testing.T) {
	w := NewWorld()
	a := NewTilemap("a", 16, 16, 2, 2, 4, 4)
	a.SetTile(0, 0, 1)
	b := NewTilemap("b", 16, 16, 2, 2, 4, 4)
	b.Solid = true
	b.OneWay = true
	b.Locked = true
	b.SetTile(1, 1, 2)
	w.Tilemaps = []*Tilemap{a, b}

	path := filepath.Join(t.TempDir(), "layers.json")
	if err := w.Save(path); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tilemaps) != 2 {
		t.Fatalf("layers = %d, want 2", len(got.Tilemaps))
	}
	if got.Tilemaps[0].Texture != "a" || got.Tilemaps[0].TileAt(0, 0) != 1 {
		t.Fatalf("layer 0 = %+v", got.Tilemaps[0])
	}
	if got.Tilemaps[1].Texture != "b" || !got.Tilemaps[1].Solid || !got.Tilemaps[1].OneWay ||
		!got.Tilemaps[1].Locked || got.Tilemaps[1].TileAt(1, 1) != 2 {
		t.Fatalf("layer 1 = %+v", got.Tilemaps[1])
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	w := NewWorld()
	w.SetBounds(800, 450)
	w.Gravity = engmath.Vec2{0, 980}
	w.Game = GameSettings{CameraTarget: 7, PlayerSpeed: 300, JumpSpeed: 600}
	obj := NewGameObject("Mario", engmath.Vec2{12, 34}, engmath.Vec2{56, 78})
	obj.Player = true
	obj.Trigger = "coin"
	obj.Effect = "sl_item_feedback"
	obj.Ladder = true
	obj.Fly = true
	obj.OneWay = true
	obj.Patrol = &PatrolData{MinX: 10, MaxX: 90, Speed: 55, Dir: -1}
	obj.Collider = &Collider{OffsetX: 2, OffsetY: 3, W: 40, H: 50}
	obj.Animation = &Animation{
		Frames: 14, Rows: 2, Row: 1, First: 1, FPS: 9, Loop: true, States: true,
		Idle: Clip{Row: 0, First: 0, Count: 1},
		Run:  Clip{Row: 0, First: 1, Count: 6},
		Jump: Clip{Row: 1, First: 4, Count: 2},
		Fall: Clip{Row: 1, First: 6, Count: 1},
	}
	obj.Sprite = NewSprite("mario")
	obj.Sprite.Color = engmath.Vec4{1, 0.5, 0.25, 0.75}
	obj.Sprite.Z = 3
	obj.Sprite.FacesLeft = true
	obj.Sprite.FlipX = true
	obj.Transform.Rotation = 45
	obj.Velocity = engmath.Vec2{80, 60}
	obj.Solid = true
	obj.Static = true
	obj.Gravity = true
	obj.Hidden = true
	obj.Locked = true
	w.Add(obj)

	w.SetTilemap(NewTilemap("decorations", 16, 16, 4, 2, 7, 12))
	w.Tilemap().X, w.Tilemap().Y = 8, -32
	w.Tilemap().SetTile(0, 0, 5)
	w.Tilemap().SetTile(3, 1, 36)

	path := filepath.Join(t.TempDir(), "scene.json")
	if err := w.Save(path); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Bounds != (engmath.Vec2{800, 450}) {
		t.Fatalf("bounds = %v", got.Bounds)
	}
	if got.Gravity != (engmath.Vec2{0, 980}) {
		t.Fatalf("gravity = %v", got.Gravity)
	}
	if got.Game != w.Game {
		t.Fatalf("game settings = %+v, want %+v", got.Game, w.Game)
	}
	if got.Tilemap() == nil || got.Tilemap().Texture != "decorations" ||
		got.Tilemap().TileW != 16 || got.Tilemap().Cols != 4 || got.Tilemap().Rows != 2 ||
		got.Tilemap().AtlasCols != 7 || got.Tilemap().AtlasRows != 12 ||
		got.Tilemap().X != 8 || got.Tilemap().Y != -32 ||
		got.Tilemap().TileAt(0, 0) != 5 || got.Tilemap().TileAt(3, 1) != 36 ||
		got.Tilemap().TileAt(1, 0) != -1 {
		t.Fatalf("tilemap = %+v", got.Tilemap())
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
	if o.Velocity != obj.Velocity || o.Solid != obj.Solid || o.Static != obj.Static ||
		o.Gravity != obj.Gravity || o.Hidden != obj.Hidden || o.Locked != obj.Locked {
		t.Fatalf("flags = velocity %v solid %v static %v gravity %v hidden %v locked %v",
			o.Velocity, o.Solid, o.Static, o.Gravity, o.Hidden, o.Locked)
	}
	if !o.Player || o.Trigger != "coin" || o.Effect != "sl_item_feedback" ||
		!o.Ladder || !o.Fly || o.Patrol == nil || *o.Patrol != *obj.Patrol {
		t.Fatalf("gameplay = player %v trigger %q effect %q ladder %v fly %v patrol %+v",
			o.Player, o.Trigger, o.Effect, o.Ladder, o.Fly, o.Patrol)
	}
	if !o.OneWay || o.Collider == nil || *o.Collider != *obj.Collider {
		t.Fatalf("collider = one-way %v collider %+v", o.OneWay, o.Collider)
	}
	if o.Animation == nil || *o.Animation != *obj.Animation {
		t.Fatalf("animation = %+v", o.Animation)
	}
	if o.Sprite == nil || o.Sprite.Texture != "mario" || o.Sprite.Z != 3 ||
		o.Sprite.Color != obj.Sprite.Color || !o.Sprite.FacesLeft || !o.Sprite.FlipX {
		t.Fatalf("sprite = %+v", o.Sprite)
	}

	next := NewGameObject("next", engmath.Vec2{}, engmath.Vec2{1, 1})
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
	if o.Transform.Position != (engmath.Vec2{10, 20}) || o.Transform.Scale != (engmath.Vec2{32, 48}) {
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

func TestSaveLoadHierarchy(t *testing.T) {
	w := NewWorld()
	parent := w.Add(NewGameObject("group", engmath.Vec2{10, 20}, engmath.Vec2{64, 64}))
	child := w.Add(NewGameObject("child", engmath.Vec2{30, 40}, engmath.Vec2{16, 16}))
	grand := w.Add(NewGameObject("grand", engmath.Vec2{40, 50}, engmath.Vec2{8, 8}))
	w.SetParent(child, parent)
	w.SetParent(grand, child)

	path := filepath.Join(t.TempDir(), "scene.json")
	if err := w.Save(path); err != nil {
		t.Fatal(err)
	}
	doc := w.Document()
	if doc.Version != 3 {
		t.Fatalf("version = %d", doc.Version)
	}
	if doc.Objects[1].Parent != parent.ID || doc.Objects[2].Parent != child.ID {
		t.Fatalf("document parents = %d, %d", doc.Objects[1].Parent, doc.Objects[2].Parent)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	objs := got.Objects()
	if len(objs) != 3 {
		t.Fatalf("objects = %d", len(objs))
	}
	if objs[1].Parent() != objs[0] || objs[2].Parent() != objs[1] {
		t.Fatal("loaded hierarchy is wrong")
	}
	if len(objs[0].Children()) != 1 || objs[0].Children()[0] != objs[1] {
		t.Fatal("loaded children are wrong")
	}
}

func TestParseVersion2WithoutParent(t *testing.T) {
	data := []byte(`{"version":2,"bounds":[800,450],"next_id":2,"objects":[
	  {"id":1,"name":"a","position":[0,0],"scale":[10,10]},
	  {"id":2,"name":"b","position":[20,0],"scale":[10,10]}
	]}`)
	w, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, obj := range w.Objects() {
		if obj.Parent() != nil {
			t.Fatalf("version 2 object %q got a parent", obj.Name)
		}
	}
}

func TestParseSkipsDanglingParent(t *testing.T) {
	data := []byte(`{"version":3,"objects":[
	  {"id":1,"name":"a","position":[0,0],"scale":[10,10],"parent":99}
	]}`)
	w, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if w.Objects()[0].Parent() != nil {
		t.Fatal("dangling parent must be ignored")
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
