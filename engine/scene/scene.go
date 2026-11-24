// Package scene contains the mutable game world: objects, transforms and
// sprites. It does not know about rendering backends or UI.
package scene

import (
	"math"

	"github.com/Dmitry-dms/mgui/engine/physics2d"
	"github.com/go-gl/mathgl/mgl32"
)

// Transform is a 2D transform in world pixels (origin at the bottom-left).
// Rotation is in degrees around the object's center.
type Transform struct {
	Position mgl32.Vec2
	Scale    mgl32.Vec2
	Rotation float32
}

// Center returns the rotation/scale pivot.
func (t Transform) Center() mgl32.Vec2 {
	return t.Position.Add(t.Scale.Mul(0.5))
}

// Corners returns the rotated corners in bottom-left, bottom-right, top-right,
// top-left order.
func (t Transform) Corners() [4]mgl32.Vec2 {
	center := t.Center()
	half := t.Scale.Mul(0.5)
	local := [4]mgl32.Vec2{
		{-half.X(), -half.Y()},
		{half.X(), -half.Y()},
		{half.X(), half.Y()},
		{-half.X(), half.Y()},
	}
	if t.Rotation == 0 {
		return [4]mgl32.Vec2{
			t.Position,
			{t.Position.X() + t.Scale.X(), t.Position.Y()},
			{t.Position.X() + t.Scale.X(), t.Position.Y() + t.Scale.Y()},
			{t.Position.X(), t.Position.Y() + t.Scale.Y()},
		}
	}
	rad := float64(t.Rotation) * math.Pi / 180
	cos, sin := float32(math.Cos(rad)), float32(math.Sin(rad))
	var out [4]mgl32.Vec2
	for i, p := range local {
		out[i] = mgl32.Vec2{
			center.X() + p.X()*cos - p.Y()*sin,
			center.Y() + p.X()*sin + p.Y()*cos,
		}
	}
	return out
}

// LocalPoint converts a world point into the unrotated local space where the
// object center is the origin. Useful for hit testing.
func (t Transform) LocalPoint(p mgl32.Vec2) mgl32.Vec2 {
	d := p.Sub(t.Center())
	if t.Rotation == 0 {
		return d
	}
	rad := -float64(t.Rotation) * math.Pi / 180
	cos, sin := float32(math.Cos(rad)), float32(math.Sin(rad))
	return mgl32.Vec2{d.X()*cos - d.Y()*sin, d.X()*sin + d.Y()*cos}
}

// Contains reports whether a world point lies inside the rotated rectangle.
func (t Transform) Contains(p mgl32.Vec2) bool {
	if t.Scale.X() <= 0 || t.Scale.Y() <= 0 {
		return false
	}
	local := t.LocalPoint(p)
	return math.Abs(float64(local.X())) <= float64(t.Scale.X()/2) &&
		math.Abs(float64(local.Y())) <= float64(t.Scale.Y()/2)
}

// AABB returns the axis-aligned bounds of the rotated rectangle.
func (t Transform) AABB() (min, max mgl32.Vec2) {
	corners := t.Corners()
	min, max = corners[0], corners[0]
	for _, p := range corners[1:] {
		if p.X() < min.X() {
			min[0] = p.X()
		}
		if p.Y() < min.Y() {
			min[1] = p.Y()
		}
		if p.X() > max.X() {
			max[0] = p.X()
		}
		if p.Y() > max.Y() {
			max[1] = p.Y()
		}
	}
	return min, max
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
	// Solid makes the object collide with other solid objects during Update.
	Solid bool
	// Hidden objects are not rendered. Locked objects cannot be edit-dragged.
	Hidden bool
	Locked bool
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

// AddWithID appends an object with an explicit ID. It is used by scene
// loading and keeps the running ID counter above the restored IDs.
func (w *World) AddWithID(obj *GameObject, id int) *GameObject {
	if obj == nil {
		return nil
	}
	if id <= 0 {
		return w.Add(obj)
	}
	if id > w.nextID {
		w.nextID = id
	}
	obj.ID = id
	w.objects = append(w.objects, obj)
	return obj
}

// Remove deletes obj from the world and reports whether it was present.
func (w *World) Remove(obj *GameObject) bool {
	for i, o := range w.objects {
		if o == obj {
			w.objects = append(w.objects[:i], w.objects[i+1:]...)
			return true
		}
	}
	return false
}

// Objects returns the objects in insertion order.
func (w *World) Objects() []*GameObject {
	return w.objects
}

const collisionRestitution float32 = 0.5

// Update integrates simple velocities, bounces objects inside Bounds and
// resolves overlaps between solid AABBs.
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
	w.resolveCollisions()
}

// resolveCollisions separates overlapping solid AABBs and reflects their
// velocities. It is an O(n²) pass, which is fine for the editor MVP.
func (w *World) resolveCollisions() {
	for i := 0; i < len(w.objects); i++ {
		ai := w.objects[i]
		if !ai.Solid || ai.Transform.Scale.X() <= 0 || ai.Transform.Scale.Y() <= 0 {
			continue
		}
		for j := i + 1; j < len(w.objects); j++ {
			bj := w.objects[j]
			if !bj.Solid || bj.Transform.Scale.X() <= 0 || bj.Transform.Scale.Y() <= 0 {
				continue
			}

			a := physics2d.NewBody(ai.Transform.Position, ai.Transform.Scale)
			b := physics2d.NewBody(bj.Transform.Position, bj.Transform.Scale)
			a.Velocity = ai.Velocity
			b.Velocity = bj.Velocity
			if !physics2d.Resolve(a, b, collisionRestitution) {
				continue
			}
			ai.Transform.Position = a.Min()
			bj.Transform.Position = b.Min()
			ai.Velocity = a.Velocity
			bj.Velocity = b.Velocity
		}
	}
}
