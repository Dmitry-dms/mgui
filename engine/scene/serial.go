package scene

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	engmath "github.com/Dmitry-dms/mgui/engine/math"
)

// SerialVersion is the current scene document version. Version 1 was the
// legacy "array of game objects" written by the Moon editor; version 2 added
// rotation and flags. Version 3 adds the optional parent link.
const SerialVersion = 3

// Document is the versioned, human-readable scene format.
type Document struct {
	Version int        `json:"version"`
	Bounds  [2]float32 `json:"bounds"`
	// Gravity is the world acceleration for objects with Gravity enabled.
	Gravity [2]float32 `json:"gravity,omitempty"`
	// Game stores gameplay settings (camera target, run/jump speeds).
	Game GameSettings `json:"game,omitempty"`
	// Tilemap is the legacy single background layer; Tilemaps holds any
	// additional layers. Together they form the ordered tile stack.
	Tilemap  *Tilemap     `json:"tilemap,omitempty"`
	Tilemaps []*Tilemap   `json:"tilemaps,omitempty"`
	NextID   int          `json:"next_id"`
	Objects  []ObjectData `json:"objects"`
}

// ObjectData is the serialized form of a GameObject.
type ObjectData struct {
	ID        int         `json:"id"`
	Name      string      `json:"name"`
	Parent    int         `json:"parent,omitempty"`
	Position  [2]float32  `json:"position"`
	Scale     [2]float32  `json:"scale"`
	Rotation  float32     `json:"rotation,omitempty"`
	Velocity  [2]float32  `json:"velocity,omitempty"`
	Solid     bool        `json:"solid,omitempty"`
	Static    bool        `json:"static,omitempty"`
	Gravity   bool        `json:"gravity,omitempty"`
	Animation *Animation  `json:"animation,omitempty"`
	Collider  *Collider   `json:"collider,omitempty"`
	OneWay    bool        `json:"one_way,omitempty"`
	Player    bool        `json:"player,omitempty"`
	Ladder    bool        `json:"ladder,omitempty"`
	Fly       bool        `json:"fly,omitempty"`
	Patrol    *PatrolData `json:"patrol,omitempty"`
	Trigger   string      `json:"trigger,omitempty"`
	Effect    string      `json:"effect,omitempty"`
	Hidden    bool        `json:"hidden,omitempty"`
	Locked    bool        `json:"locked,omitempty"`
	Sprite    *SpriteData `json:"sprite,omitempty"`
}

// SpriteData is the serialized form of a Sprite.
type SpriteData struct {
	Texture   string     `json:"texture"`
	UV        [4]float32 `json:"uv"`
	Color     [4]float32 `json:"color"`
	Z         int        `json:"z"`
	FacesLeft bool       `json:"faces_left,omitempty"`
	FlipX     bool       `json:"flip_x,omitempty"`
}

// Document returns a snapshot of the world in the current format.
func (w *World) Document() Document {
	doc := Document{
		Version: SerialVersion,
		Bounds:  [2]float32{w.Bounds.X(), w.Bounds.Y()},
		Gravity: [2]float32{w.Gravity.X(), w.Gravity.Y()},
		Game:    w.Game,
		NextID:  w.nextID,
		Objects: make([]ObjectData, 0, len(w.objects)),
	}
	if len(w.Tilemaps) > 0 {
		doc.Tilemap = w.Tilemaps[0].Clone()
		if len(w.Tilemaps) > 1 {
			doc.Tilemaps = cloneTilemaps(w.Tilemaps[1:])
		}
	}
	for _, obj := range w.objects {
		od := ObjectData{
			ID:       obj.ID,
			Name:     obj.Name,
			Position: [2]float32{obj.Transform.Position.X(), obj.Transform.Position.Y()},
			Scale:    [2]float32{obj.Transform.Scale.X(), obj.Transform.Scale.Y()},
			Rotation: obj.Transform.Rotation,
			Velocity: [2]float32{obj.Velocity.X(), obj.Velocity.Y()},
			Solid:    obj.Solid,
			Static:   obj.Static,
			Gravity:  obj.Gravity,
			OneWay:   obj.OneWay,
			Player:   obj.Player,
			Ladder:   obj.Ladder,
			Fly:      obj.Fly,
			Trigger:  obj.Trigger,
			Effect:   obj.Effect,
			Hidden:   obj.Hidden,
			Locked:   obj.Locked,
		}
		if obj.Patrol != nil {
			p := *obj.Patrol
			od.Patrol = &p
		}
		if obj.Collider != nil {
			c := *obj.Collider
			od.Collider = &c
		}
		if obj.Animation != nil {
			a := *obj.Animation
			od.Animation = &a
		}
		if obj.parent != nil {
			od.Parent = obj.parent.ID
		}
		if obj.Sprite != nil {
			od.Sprite = &SpriteData{
				Texture:   obj.Sprite.Texture,
				UV:        obj.Sprite.UV,
				Color:     [4]float32{obj.Sprite.Color.X(), obj.Sprite.Color.Y(), obj.Sprite.Color.Z(), obj.Sprite.Color.W()},
				Z:         obj.Sprite.Z,
				FacesLeft: obj.Sprite.FacesLeft,
				FlipX:     obj.Sprite.FlipX,
			}
		}
		doc.Objects = append(doc.Objects, od)
	}
	return doc
}

// Save writes the world as a versioned JSON document.
func (w *World) Save(path string) error {
	data, err := json.MarshalIndent(w.Document(), "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, data, 0o644)
}

// Load reads a scene written by Save. Legacy version-1 files (a bare JSON
// array) are migrated on read.
func Load(path string) (*World, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// ListFiles returns the scene file names in dir, sorted alphabetically. Both
// the current .json format and legacy .txt saves are included.
func ListFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		switch strings.ToLower(filepath.Ext(entry.Name())) {
		case ".json", ".txt":
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

// Parse builds a world from serialized scene data.
func Parse(data []byte) (*World, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return NewWorld(), nil
	}
	if trimmed[0] == '[' {
		return parseLegacy(trimmed)
	}

	var doc Document
	if err := json.Unmarshal(trimmed, &doc); err != nil {
		return nil, fmt.Errorf("scene: parse: %w", err)
	}
	if doc.Version == 0 {
		doc.Version = SerialVersion
	}
	if doc.Version > SerialVersion {
		return nil, fmt.Errorf("scene: unsupported version %d (current %d)", doc.Version, SerialVersion)
	}
	return doc.World(), nil
}

// World builds a world from the document, preserving IDs, hierarchy and the ID
// counter.
func (d Document) World() *World {
	w := NewWorld()
	w.SetBounds(d.Bounds[0], d.Bounds[1])
	w.Gravity = engmath.Vec2{d.Gravity[0], d.Gravity[1]}
	w.Game = d.Game
	if d.Tilemap != nil {
		w.Tilemaps = append(w.Tilemaps, d.Tilemap.Clone())
	}
	for _, t := range d.Tilemaps {
		if t != nil {
			w.Tilemaps = append(w.Tilemaps, t.Clone())
		}
	}
	if w.Game.PlayerSpeed <= 0 {
		w.Game.PlayerSpeed = 260
	}
	if w.Game.JumpSpeed <= 0 {
		w.Game.JumpSpeed = 520
	}
	next := d.NextID
	byID := make(map[int]*GameObject, len(d.Objects))
	for i, od := range d.Objects {
		id := od.ID
		if id <= 0 {
			id = i + 1
		}
		obj := NewGameObject(od.Name, engmath.Vec2{od.Position[0], od.Position[1]},
			engmath.Vec2{od.Scale[0], od.Scale[1]})
		obj.Transform.Rotation = od.Rotation
		obj.Velocity = engmath.Vec2{od.Velocity[0], od.Velocity[1]}
		obj.Solid = od.Solid
		obj.Static = od.Static
		obj.Gravity = od.Gravity
		obj.OneWay = od.OneWay
		obj.Player = od.Player
		obj.Ladder = od.Ladder
		obj.Fly = od.Fly
		obj.Trigger = od.Trigger
		obj.Effect = od.Effect
		if od.Patrol != nil {
			p := *od.Patrol
			obj.Patrol = &p
		}
		if od.Collider != nil {
			c := *od.Collider
			obj.Collider = &c
		}
		if od.Animation != nil {
			a := *od.Animation
			obj.Animation = &a
		}
		obj.Hidden = od.Hidden
		obj.Locked = od.Locked
		if od.Sprite != nil {
			obj.Sprite = &Sprite{
				Texture:   od.Sprite.Texture,
				UV:        od.Sprite.UV,
				Color:     engmath.Vec4{od.Sprite.Color[0], od.Sprite.Color[1], od.Sprite.Color[2], od.Sprite.Color[3]},
				Z:         od.Sprite.Z,
				FacesLeft: od.Sprite.FacesLeft,
				FlipX:     od.Sprite.FlipX,
			}
		}
		w.AddWithID(obj, id)
		byID[id] = obj
		if obj.ID > next {
			next = obj.ID
		}
	}
	for i, od := range d.Objects {
		if od.Parent == 0 {
			continue
		}
		id := od.ID
		if id <= 0 {
			id = i + 1
		}
		child := byID[id]
		parent := byID[od.Parent]
		if child == nil || parent == nil || child == parent || child.IsAncestorOf(parent) {
			continue
		}
		attach(child, parent)
	}
	w.nextID = next
	return w
}

// legacyObject mirrors the exported fields of the old Moon GameObject.
type legacyObject struct {
	Name      string `json:"name"`
	Transform struct {
		Position [2]float32 `json:"position"`
		Scale    [2]float32 `json:"scale"`
	} `json:"transform"`
	ZIndex         int `json:"z_index"`
	UID            int `json:"uid"`
	SpriteRenderer *struct {
		Color  [4]float32 `json:"color"`
		Sprite *struct {
			Texture *struct {
				Filepath string `json:"filepath"`
			} `json:"texture"`
		} `json:"sprite"`
	} `json:"sprite_renderer"`
}

func parseLegacy(data []byte) (*World, error) {
	var legacy []legacyObject
	if err := json.Unmarshal(data, &legacy); err != nil {
		return nil, fmt.Errorf("scene: parse legacy: %w", err)
	}
	doc := Document{Version: SerialVersion, Objects: make([]ObjectData, 0, len(legacy))}
	for i, lo := range legacy {
		id := lo.UID
		if id <= 0 {
			id = i + 1
		}
		od := ObjectData{
			ID:       id,
			Name:     lo.Name,
			Position: lo.Transform.Position,
			Scale:    lo.Transform.Scale,
		}
		if od.Scale == ([2]float32{}) {
			od.Scale = [2]float32{128, 128}
		}
		if lo.SpriteRenderer != nil {
			color := lo.SpriteRenderer.Color
			if color == ([4]float32{}) {
				color = [4]float32{1, 1, 1, 1}
			}
			od.Sprite = &SpriteData{
				UV:    [4]float32{0, 1, 1, 0},
				Color: color,
				Z:     lo.ZIndex,
			}
			if lo.SpriteRenderer.Sprite != nil && lo.SpriteRenderer.Sprite.Texture != nil {
				od.Sprite.Texture = textureKey(lo.SpriteRenderer.Sprite.Texture.Filepath)
			}
		}
		doc.Objects = append(doc.Objects, od)
	}
	return doc.World(), nil
}

// textureKey reduces a legacy file path to the asset-store key.
func textureKey(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			path = path[i+1:]
			break
		}
	}
	for i := 0; i < len(path); i++ {
		if path[i] == '.' {
			return path[:i]
		}
	}
	return path
}
