// Package scene contains the mutable game world: objects, transforms and
// sprites. It does not know about rendering backends or UI.
package scene

import "github.com/go-gl/mathgl/mgl32"

// Transform is a 2D transform in world pixels (origin at the bottom-left).
type Transform struct {
	Position mgl32.Vec2
	Scale    mgl32.Vec2
}

// Sprite is a textured quad description. Texture is a key in an asset store;
// UV is (u0, v0, u1, v1).
type Sprite struct {
	Texture string
	UV      [4]float32
	Color   mgl32.Vec4
	Z       int
}

// GameObject is a single entity in the world.
type GameObject struct {
	ID        int
	Name      string
	Transform Transform
	Sprite    *Sprite
}

// NewGameObject builds an object with a default white color and a full UV.
func NewGameObject(name string, position, scale mgl32.Vec2) *GameObject {
	return &GameObject{
		Name:      name,
		Transform: Transform{Position: position, Scale: scale},
	}
}

// NewSprite returns a sprite with full UV and white color.
func NewSprite(texture string) *Sprite {
	return &Sprite{
		Texture: texture,
		UV:      [4]float32{0, 1, 1, 0},
		Color:   mgl32.Vec4{1, 1, 1, 1},
	}
}

// World is an ordered set of game objects.
type World struct {
	objects []*GameObject
	nextID  int
}

// NewWorld creates an empty world.
func NewWorld() *World {
	return &World{}
}

// Add appends an object and assigns a stable ID.
func (w *World) Add(obj *GameObject) *GameObject {
	if obj == nil {
		return nil
	}
	w.nextID++
	obj.ID = w.nextID
	w.objects = append(w.objects, obj)
	return obj
}

// Objects returns the objects in insertion order.
func (w *World) Objects() []*GameObject {
	return w.objects
}

// Update advances the world. It is a no-op until behaviours are introduced.
func (w *World) Update(dt float32) {
	for _, obj := range w.objects {
		_ = obj
	}
}
