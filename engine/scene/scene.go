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
	Velocity  mgl32.Vec2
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
	// Bounds is the play area for simple velocity integration (0,0 disables it).
	Bounds mgl32.Vec2
}

// NewWorld creates an empty world.
func NewWorld() *World {
	return &World{}
}

// SetBounds sets the play area used for bouncing objects.
func (w *World) SetBounds(width, height float32) {
	w.Bounds = mgl32.Vec2{width, height}
}

// Clone returns a deep copy of the object (transform, sprite, velocity).
func (o *GameObject) Clone() *GameObject {
	if o == nil {
		return nil
	}
	cp := *o
	if o.Sprite != nil {
		s := *o.Sprite
		cp.Sprite = &s
	}
	return &cp
}

// Clone returns an independent copy of the world with the same IDs and bounds.
func (w *World) Clone() *World {
	cp := &World{
		Bounds:  w.Bounds,
		nextID:  w.nextID,
		objects: make([]*GameObject, 0, len(w.objects)),
	}
	for _, obj := range w.objects {
		cp.objects = append(cp.objects, obj.Clone())
	}
	return cp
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

// Update integrates simple velocities and bounces objects inside Bounds.
func (w *World) Update(dt float32) {
	for _, obj := range w.objects {
		if obj.Velocity.LenSqr() == 0 {
			continue
		}
		obj.Transform.Position = obj.Transform.Position.Add(obj.Velocity.Mul(dt))

		if w.Bounds.X() > 0 && w.Bounds.Y() > 0 {
			if obj.Transform.Position.X() < 0 {
				obj.Transform.Position[0] = 0
				obj.Velocity[0] = -obj.Velocity[0]
			}
			if obj.Transform.Position.X()+obj.Transform.Scale.X() > w.Bounds.X() {
				obj.Transform.Position[0] = w.Bounds.X() - obj.Transform.Scale.X()
				obj.Velocity[0] = -obj.Velocity[0]
			}
			if obj.Transform.Position.Y() < 0 {
				obj.Transform.Position[1] = 0
				obj.Velocity[1] = -obj.Velocity[1]
			}
			if obj.Transform.Position.Y()+obj.Transform.Scale.Y() > w.Bounds.Y() {
				obj.Transform.Position[1] = w.Bounds.Y() - obj.Transform.Scale.Y()
				obj.Velocity[1] = -obj.Velocity[1]
			}
		}
	}
}
