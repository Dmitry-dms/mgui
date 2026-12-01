// Package scene contains the mutable game world: objects, transforms and
// sprites. It does not know about rendering backends or UI.
package scene

import (
	"math"

	engmath "github.com/Dmitry-dms/mgui/engine/math"
	"github.com/Dmitry-dms/mgui/engine/physics2d"
)

// Transform is a 2D transform in world pixels (origin at the bottom-left).
// Rotation is in degrees around the object's center.
type Transform struct {
	Position engmath.Vec2
	Scale    engmath.Vec2
	Rotation float32
}

// Center returns the rotation/scale pivot.
func (t Transform) Center() engmath.Vec2 {
	return t.Position.Add(t.Scale.Mul(0.5))
}

// Corners returns the rotated corners in bottom-left, bottom-right, top-right,
// top-left order.
func (t Transform) Corners() [4]engmath.Vec2 {
	center := t.Center()
	half := t.Scale.Mul(0.5)
	local := [4]engmath.Vec2{
		{-half.X(), -half.Y()},
		{half.X(), -half.Y()},
		{half.X(), half.Y()},
		{-half.X(), half.Y()},
	}
	if t.Rotation == 0 {
		return [4]engmath.Vec2{
			t.Position,
			{t.Position.X() + t.Scale.X(), t.Position.Y()},
			{t.Position.X() + t.Scale.X(), t.Position.Y() + t.Scale.Y()},
			{t.Position.X(), t.Position.Y() + t.Scale.Y()},
		}
	}
	rad := float64(t.Rotation) * math.Pi / 180
	cos, sin := float32(math.Cos(rad)), float32(math.Sin(rad))
	var out [4]engmath.Vec2
	for i, p := range local {
		out[i] = engmath.Vec2{
			center.X() + p.X()*cos - p.Y()*sin,
			center.Y() + p.X()*sin + p.Y()*cos,
		}
	}
	return out
}

// LocalPoint converts a world point into the unrotated local space where the
// object center is the origin. Useful for hit testing.
func (t Transform) LocalPoint(p engmath.Vec2) engmath.Vec2 {
	d := p.Sub(t.Center())
	if t.Rotation == 0 {
		return d
	}
	rad := -float64(t.Rotation) * math.Pi / 180
	cos, sin := float32(math.Cos(rad)), float32(math.Sin(rad))
	return engmath.Vec2{d.X()*cos - d.Y()*sin, d.X()*sin + d.Y()*cos}
}

// Contains reports whether a world point lies inside the rotated rectangle.
func (t Transform) Contains(p engmath.Vec2) bool {
	if t.Scale.X() <= 0 || t.Scale.Y() <= 0 {
		return false
	}
	local := t.LocalPoint(p)
	return math.Abs(float64(local.X())) <= float64(t.Scale.X()/2) &&
		math.Abs(float64(local.Y())) <= float64(t.Scale.Y()/2)
}

// AABB returns the axis-aligned bounds of the rotated rectangle.
func (t Transform) AABB() (min, max engmath.Vec2) {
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
	Color   engmath.Vec4
	Z       int
	// FacesLeft marks art that was drawn looking left. FlipX is applied on top
	// of this base direction: moving right mirrors such a sprite, moving left
	// leaves it as drawn.
	FacesLeft bool
	// FlipX mirrors the sprite horizontally. The game layer sets it from
	// horizontal movement so characters face where they walk.
	FlipX bool
}

// PatrolData moves an object back and forth between two world X positions.
type PatrolData struct {
	MinX  float32 `json:"min_x"`
	MaxX  float32 `json:"max_x"`
	Speed float32 `json:"speed"`
	// Dir is -1 or 1 and is updated by the runtime.
	Dir int `json:"dir,omitempty"`
}

// Clip selects a range of equal frames inside one row of a sprite sheet.
// A zero Count means "to the end of the row".
type Clip struct {
	Row   int `json:"row,omitempty"`
	First int `json:"first,omitempty"`
	Count int `json:"count,omitempty"`
}

// Animation cycles through equal frames of a sprite-sheet grid. The sprite's
// UV is replaced by the current frame while playing.
type Animation struct {
	// Frames is the number of equal frames in one sheet row.
	Frames int `json:"frames"`
	// Rows is the number of rows in the grid (0/1 = single row).
	Rows int `json:"rows,omitempty"`
	// Row is the base row when States is off.
	Row int `json:"row,omitempty"`
	// First is the first frame of the base clip.
	First int `json:"first,omitempty"`
	// FPS is the playback speed.
	FPS float32 `json:"fps,omitempty"`
	// Loop repeats the clip; otherwise it stops on the last frame.
	Loop bool `json:"loop,omitempty"`
	// States picks idle/run/jump/fall clips from the object's motion.
	States bool `json:"states,omitempty"`
	// State clips used when States is on.
	Idle   Clip `json:"idle,omitempty"`
	Run    Clip `json:"run,omitempty"`
	Jump   Clip `json:"jump,omitempty"`
	Fall   Clip `json:"fall,omitempty"`
	Crouch Clip `json:"crouch,omitempty"`
	Climb  Clip `json:"climb,omitempty"`
	Hurt   Clip `json:"hurt,omitempty"`
}

// Collider overrides the physics AABB of an object. Offset is relative to the
// transform's bottom-left corner. A zero W/H keeps the transform size.
type Collider struct {
	OffsetX float32 `json:"offset_x,omitempty"`
	OffsetY float32 `json:"offset_y,omitempty"`
	W       float32 `json:"w,omitempty"`
	H       float32 `json:"h,omitempty"`
}

// GameSettings are the world-level knobs used by the game slice.
type GameSettings struct {
	// CameraTarget is the object ID followed by the play camera; 0 follows the
	// player.
	CameraTarget int     `json:"camera_target,omitempty"`
	PlayerSpeed  float32 `json:"player_speed,omitempty"`
	JumpSpeed    float32 `json:"jump_speed,omitempty"`
}

// GameObject is a single entity in the world.
type GameObject struct {
	ID        int
	Name      string
	Transform Transform
	Sprite    *Sprite
	Velocity  engmath.Vec2
	// Solid makes the object collide with other solid objects during Update.
	Solid bool
	// Static objects do not integrate velocity, ignore gravity and are treated
	// as immovable during collisions.
	Static bool
	// Gravity applies World.Gravity to the object during Update.
	Gravity bool
	// Animation cycles the sprite through a horizontal sheet row.
	Animation *Animation
	// Collider overrides the physics AABB; nil uses the transform size.
	Collider *Collider
	// OneWay makes a solid object collide only from above.
	OneWay bool
	// Player marks the object controlled by gameplay input.
	Player bool
	// Patrol moves the object between its bounds during play (nil = static).
	Patrol *PatrolData
	// Trigger fires when the player overlaps it: "coin", "goal", "hazard" or
	// "damage" (enemy contact).
	Trigger string
	// Effect is an optional texture key for a one-shot particle effect spawned
	// by the trigger (coin pickup, enemy death).
	Effect string
	// Ladder marks a non-solid climb zone; the player can move vertically in it.
	Ladder bool
	// Fly keeps an enemy airborne; the game adds a gentle vertical bob.
	Fly bool
	// Lifetime removes a runtime effect after the given seconds (0 = permanent).
	Lifetime float32
	// Hidden objects are not rendered. Locked objects cannot be edit-dragged.
	Hidden bool
	Locked bool

	// parent and children form the editor hierarchy. Transforms stay in world
	// space; moving a parent moves its descendants.
	parent   *GameObject
	children []*GameObject
}

// NewGameObject builds an object with a default white color and a full UV.
func NewGameObject(name string, position, scale engmath.Vec2) *GameObject {
	return &GameObject{
		Name:      name,
		Transform: Transform{Position: position, Scale: scale},
	}
}

// ColliderRect returns the physics AABB in world coordinates. Without a
// collider override it is the transform rectangle.
func (o *GameObject) ColliderRect() (min, max engmath.Vec2) {
	if o == nil {
		return engmath.Vec2{}, engmath.Vec2{}
	}
	min = o.Transform.Position
	size := o.Transform.Scale
	if o.Collider != nil {
		min = min.Add(engmath.Vec2{o.Collider.OffsetX, o.Collider.OffsetY})
		if o.Collider.W > 0 {
			size[0] = o.Collider.W
		}
		if o.Collider.H > 0 {
			size[1] = o.Collider.H
		}
	}
	return min, min.Add(size)
}

// NewSprite returns a sprite with full UV and white color.
func NewSprite(texture string) *Sprite {
	return &Sprite{
		Texture: texture,
		UV:      [4]float32{0, 1, 1, 0},
		Color:   engmath.Vec4{1, 1, 1, 1},
	}
}

// World is an ordered set of game objects.
type World struct {
	objects []*GameObject
	nextID  int
	// Bounds is the play area for simple velocity integration (0,0 disables it).
	Bounds engmath.Vec2
	// Gravity is the acceleration applied to objects with Gravity enabled,
	// in pixels per second squared.
	Gravity engmath.Vec2
	// Game holds gameplay settings used by engine/game.
	Game GameSettings
	// Tilemaps are the tile layers, drawn back-to-front behind objects. The
	// first entry is the background layer.
	Tilemaps []*Tilemap
}

// Tilemap returns the first (background) tile layer, or nil when empty.
func (w *World) Tilemap() *Tilemap {
	if w == nil || len(w.Tilemaps) == 0 {
		return nil
	}
	return w.Tilemaps[0]
}

// SetTilemap replaces all tile layers with a single background layer.
func (w *World) SetTilemap(t *Tilemap) {
	if w == nil {
		return
	}
	if t == nil {
		w.Tilemaps = nil
		return
	}
	w.Tilemaps = []*Tilemap{t}
}

// AddTilemap appends a tile layer on top of the existing ones.
func (w *World) AddTilemap(t *Tilemap) {
	if w == nil || t == nil {
		return
	}
	w.Tilemaps = append(w.Tilemaps, t)
}

// NewWorld creates an empty world with default gameplay tuning.
func NewWorld() *World {
	return &World{Game: GameSettings{PlayerSpeed: 260, JumpSpeed: 520}}
}

// SetBounds sets the play area used for bouncing objects.
func (w *World) SetBounds(width, height float32) {
	w.Bounds = engmath.Vec2{width, height}
}

// Parent returns the parent object, or nil for a root.
func (o *GameObject) Parent() *GameObject {
	if o == nil {
		return nil
	}
	return o.parent
}

// Children returns the direct children in the order they were attached.
func (o *GameObject) Children() []*GameObject {
	if o == nil {
		return nil
	}
	return o.children
}

// IsAncestorOf reports whether o is an ancestor of other.
func (o *GameObject) IsAncestorOf(other *GameObject) bool {
	if o == nil {
		return false
	}
	for p := other; p != nil; p = p.parent {
		if p == o {
			return true
		}
	}
	return false
}

// Descendants returns the whole subtree below o, parents before children.
func (o *GameObject) Descendants() []*GameObject {
	if o == nil {
		return nil
	}
	out := make([]*GameObject, 0, len(o.children))
	var walk func(node *GameObject)
	walk = func(node *GameObject) {
		for _, child := range node.children {
			out = append(out, child)
			walk(child)
		}
	}
	walk(o)
	return out
}

// Clone returns a deep copy of the object (transform, sprite, velocity).
func (o *GameObject) Clone() *GameObject {
	if o == nil {
		return nil
	}
	cp := *o
	cp.parent = nil
	cp.children = nil
	if o.Sprite != nil {
		s := *o.Sprite
		cp.Sprite = &s
	}
	if o.Patrol != nil {
		p := *o.Patrol
		cp.Patrol = &p
	}
	if o.Collider != nil {
		c := *o.Collider
		cp.Collider = &c
	}
	if o.Animation != nil {
		a := *o.Animation
		cp.Animation = &a
	}
	return &cp
}

// Clone returns an independent copy of the world with the same IDs, bounds and
// hierarchy.
func (w *World) Clone() *World {
	cp := &World{
		Bounds:   w.Bounds,
		Gravity:  w.Gravity,
		Game:     w.Game,
		Tilemaps: cloneTilemaps(w.Tilemaps),
		nextID:   w.nextID,
		objects:  make([]*GameObject, 0, len(w.objects)),
	}
	byID := make(map[int]*GameObject, len(w.objects))
	for _, obj := range w.objects {
		clone := obj.Clone()
		cp.objects = append(cp.objects, clone)
		byID[obj.ID] = clone
	}
	for _, obj := range w.objects {
		if obj.parent == nil {
			continue
		}
		child := byID[obj.ID]
		parent := byID[obj.parent.ID]
		if child != nil && parent != nil {
			attach(child, parent)
		}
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
	detach(obj)
	obj.children = nil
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
	detach(obj)
	obj.children = nil
	w.objects = append(w.objects, obj)
	return obj
}

// Contains reports whether obj is part of the world.
func (w *World) Contains(obj *GameObject) bool {
	for _, o := range w.objects {
		if o == obj {
			return true
		}
	}
	return false
}

// SetParent attaches child to parent. A nil parent detaches the object.
// Cycles and objects from other worlds are rejected.
func (w *World) SetParent(child, parent *GameObject) bool {
	if child == nil || child == parent || !w.Contains(child) {
		return false
	}
	if parent != nil {
		if !w.Contains(parent) || child.IsAncestorOf(parent) {
			return false
		}
	}
	detach(child)
	if parent != nil {
		attach(child, parent)
	}
	return true
}

func attach(child, parent *GameObject) {
	child.parent = parent
	parent.children = append(parent.children, child)
}

func detach(child *GameObject) {
	if child.parent == nil {
		return
	}
	parent := child.parent
	for i, c := range parent.children {
		if c == child {
			parent.children = append(parent.children[:i], parent.children[i+1:]...)
			break
		}
	}
	child.parent = nil
}

// Remove deletes obj and its whole subtree from the world. It reports whether
// obj was present.
func (w *World) Remove(obj *GameObject) bool {
	if obj == nil || !w.Contains(obj) {
		return false
	}
	removed := make(map[*GameObject]bool, len(obj.children)+1)
	removed[obj] = true
	for _, child := range obj.Descendants() {
		removed[child] = true
	}
	kept := w.objects[:0]
	for _, o := range w.objects {
		if removed[o] {
			continue
		}
		kept = append(kept, o)
	}
	w.objects = kept
	detach(obj)
	for o := range removed {
		o.parent = nil
		o.children = nil
	}
	return true
}

// Objects returns the objects in insertion order.
func (w *World) Objects() []*GameObject {
	return w.objects
}

// Instantiate appends a clone of every object in source to w, assigns fresh
// IDs, offsets all positions and returns the new roots. Hierarchy inside the
// source is preserved; the source world is left untouched.
func (w *World) Instantiate(source *World, offset engmath.Vec2) []*GameObject {
	if source == nil || len(source.objects) == 0 {
		return nil
	}
	clones := make(map[*GameObject]*GameObject, len(source.objects))
	for _, obj := range source.objects {
		cp := obj.Clone()
		cp.Transform.Position = cp.Transform.Position.Add(offset)
		cp.ID = 0
		clones[obj] = w.Add(cp)
	}
	for _, obj := range source.objects {
		if obj.parent == nil {
			continue
		}
		if child, parent := clones[obj], clones[obj.parent]; child != nil && parent != nil {
			w.SetParent(child, parent)
		}
	}
	roots := make([]*GameObject, 0)
	for _, obj := range source.objects {
		if obj.parent == nil {
			roots = append(roots, clones[obj])
		}
	}
	return roots
}

const (
	// collisionRestitution keeps landings nearly dead: a full jump rebounds
	// only a couple of pixels instead of bouncing back into the air.
	collisionRestitution float32 = 0.1
	// boundsRestitution damps bounces off the play area so gravity playtests
	// settle instead of bouncing forever.
	boundsRestitution float32 = 0.5
	// collisionRestSpeed is the vertical speed below which a contact is treated
	// as resting instead of bouncing.
	collisionRestSpeed float32 = 40
)

// Update integrates simple velocities, applies gravity, bounces objects inside
// Bounds and resolves overlaps between solid AABBs. Static objects are skipped.
func (w *World) Update(dt float32) {
	prevBottoms := make(map[*GameObject]float32, len(w.objects))
	for _, obj := range w.objects {
		if obj.Static {
			continue
		}
		prevMin, _ := obj.ColliderRect()
		prevBottoms[obj] = prevMin.Y()
		if obj.Gravity {
			obj.Velocity = obj.Velocity.Add(w.Gravity.Mul(dt))
		}
		if obj.Velocity.LenSqr() == 0 {
			continue
		}
		obj.Transform.Position = obj.Transform.Position.Add(obj.Velocity.Mul(dt))

		if w.Bounds.X() > 0 && w.Bounds.Y() > 0 {
			min, max := obj.ColliderRect()
			if min.X() < 0 {
				obj.Transform.Position[0] -= min.X()
				obj.Velocity[0] = -obj.Velocity[0] * boundsRestitution
			}
			min, max = obj.ColliderRect()
			if max.X() > w.Bounds.X() {
				obj.Transform.Position[0] -= max.X() - w.Bounds.X()
				obj.Velocity[0] = -obj.Velocity[0] * boundsRestitution
			}
			min, _ = obj.ColliderRect()
			if min.Y() < 0 {
				obj.Transform.Position[1] -= min.Y()
				obj.Velocity[1] = -obj.Velocity[1] * boundsRestitution
				if math.Abs(float64(obj.Velocity[1])) < float64(collisionRestSpeed) {
					obj.Velocity[1] = 0
				}
			}
			_, max = obj.ColliderRect()
			if max.Y() > w.Bounds.Y() {
				obj.Transform.Position[1] -= max.Y() - w.Bounds.Y()
				obj.Velocity[1] = -obj.Velocity[1] * boundsRestitution
				if math.Abs(float64(obj.Velocity[1])) < float64(collisionRestSpeed) {
					obj.Velocity[1] = 0
				}
			}
		}
	}
	w.resolveCollisions(prevBottoms)
	w.resolveTilemap(prevBottoms)
	w.resolveSlopes(prevBottoms)
}

// resolveCollisions separates overlapping solid AABBs and reflects their
// velocities. prevBottoms holds each dynamic object's collider bottom before
// integration, which one-way platforms use to tell "from above" from "side".
func (w *World) resolveCollisions(prevBottoms map[*GameObject]float32) {
	for i := 0; i < len(w.objects); i++ {
		ai := w.objects[i]
		if !ai.Solid {
			continue
		}
		aMin, aMax := ai.ColliderRect()
		if aMax.X() <= aMin.X() || aMax.Y() <= aMin.Y() {
			continue
		}
		for j := i + 1; j < len(w.objects); j++ {
			bj := w.objects[j]
			if !bj.Solid {
				continue
			}
			bMin, bMax := bj.ColliderRect()
			if bMax.X() <= bMin.X() || bMax.Y() <= bMin.Y() {
				continue
			}
			if !oneWayAllows(ai, bj, bMax, prevBottoms) || !oneWayAllows(bj, ai, aMax, prevBottoms) {
				continue
			}

			a := physics2d.NewBody(aMin, aMax.Sub(aMin))
			b := physics2d.NewBody(bMin, bMax.Sub(bMin))
			if ai.Static {
				a.InvMass = 0
			}
			if bj.Static {
				b.InvMass = 0
			}
			a.Velocity = ai.Velocity
			b.Velocity = bj.Velocity
			if !physics2d.Resolve(a, b, collisionRestitution) {
				continue
			}
			ai.Transform.Position = a.Min().Sub(colliderOffset(ai))
			bj.Transform.Position = b.Min().Sub(colliderOffset(bj))
			ai.Velocity = a.Velocity
			bj.Velocity = b.Velocity
			// Damp micro-bounces so gravity does not make a resting body jitter.
			if !ai.Static && math.Abs(float64(ai.Velocity.Y())) < float64(collisionRestSpeed) {
				ai.Velocity[1] = 0
			}
			if !bj.Static && math.Abs(float64(bj.Velocity.Y())) < float64(collisionRestSpeed) {
				bj.Velocity[1] = 0
			}
		}
	}
}

// oneWayAllows reports whether the pair may collide when platform is one-way.
// The mover must have been above the platform's top before integration and must
// not be moving up.
func oneWayAllows(mover, platform *GameObject, platformMax engmath.Vec2, prevBottoms map[*GameObject]float32) bool {
	if !platform.OneWay || mover.OneWay {
		return true
	}
	if mover.Velocity.Y() > 0 {
		return false
	}
	prev, ok := prevBottoms[mover]
	if !ok {
		// Static movers have no previous sample; use the current position.
		min, _ := mover.ColliderRect()
		prev = min.Y()
	}
	return prev >= platformMax.Y()-1
}

func colliderOffset(o *GameObject) engmath.Vec2 {
	if o == nil || o.Collider == nil {
		return engmath.Vec2{}
	}
	return engmath.Vec2{o.Collider.OffsetX, o.Collider.OffsetY}
}

// resolveTilemap separates solid dynamic objects from every solid tile layer.
// Tiles are merged into horizontal runs per row, so a wide floor behaves as one
// rectangle instead of pushing the object sideways at every tile seam.
func (w *World) resolveTilemap(prevBottoms map[*GameObject]float32) {
	for _, tm := range w.Tilemaps {
		w.resolveTilemapLayer(tm, prevBottoms)
	}
}

// resolveSlopes keeps solid dynamic objects on 45-degree slope layers. Slopes
// are one-way: only objects falling onto or walking along the surface are
// snapped; moving up passes through.
func (w *World) resolveSlopes(prevBottoms map[*GameObject]float32) {
	for _, obj := range w.objects {
		if obj.Static || !obj.Solid || obj.Velocity.Y() > 0 {
			continue
		}
		objMin, objMax := obj.ColliderRect()
		if objMax.X() <= objMin.X() || objMax.Y() <= objMin.Y() {
			continue
		}
		centerX := (objMin.X() + objMax.X()) / 2
		prev, ok := prevBottoms[obj]
		if !ok {
			prev = objMin.Y()
		}
		best := float32(math.Inf(-1))
		found := false
		for _, tm := range w.Tilemaps {
			if tm == nil || !tm.Solid || tm.Slope == 0 || tm.TileW <= 0 || tm.TileH <= 0 {
				continue
			}
			col := int(math.Floor(float64((centerX - tm.X) / float32(tm.TileW))))
			if col < 0 || col >= tm.Cols {
				continue
			}
			firstRow := int(math.Floor(float64((objMin.Y() - tm.Y) / float32(tm.TileH))))
			lastRow := int(math.Floor(float64((objMax.Y() - tm.Y - 0.001) / float32(tm.TileH))))
			if firstRow < 0 {
				firstRow = 0
			}
			if lastRow >= tm.Rows {
				lastRow = tm.Rows - 1
			}
			for row := firstRow; row <= lastRow; row++ {
				surface, has := tm.SlopeSurfaceAt(col, row, centerX)
				if !has || objMin.Y() > surface+0.001 {
					continue
				}
				// Allow a step up of at most one tile while walking; ignore
				// objects that are deep below the surface.
				if prev < surface-float32(tm.TileH)-1 {
					continue
				}
				if surface > best {
					best = surface
					found = true
				}
			}
		}
		if !found {
			continue
		}
		obj.Transform.Position[1] += best - objMin.Y()
		if obj.Velocity.Y() < 0 {
			obj.Velocity[1] = 0
		}
	}
}

func (w *World) resolveTilemapLayer(tm *Tilemap, prevBottoms map[*GameObject]float32) {
	if tm == nil || !tm.Solid || tm.Slope != 0 ||
		tm.TileW <= 0 || tm.TileH <= 0 || tm.Cols <= 0 || tm.Rows <= 0 {
		return
	}
	for _, obj := range w.objects {
		if obj.Static || !obj.Solid {
			continue
		}
		min, max := obj.ColliderRect()
		if max.X() <= min.X() || max.Y() <= min.Y() {
			continue
		}
		firstCol := int(math.Floor(float64((min.X() - tm.X) / float32(tm.TileW))))
		lastCol := int(math.Floor(float64((max.X() - tm.X - 0.001) / float32(tm.TileW))))
		firstRow := int(math.Floor(float64((min.Y() - tm.Y) / float32(tm.TileH))))
		lastRow := int(math.Floor(float64((max.Y() - tm.Y - 0.001) / float32(tm.TileH))))
		if firstCol < 0 {
			firstCol = 0
		}
		if lastCol >= tm.Cols {
			lastCol = tm.Cols - 1
		}
		if firstRow < 0 {
			firstRow = 0
		}
		if lastRow >= tm.Rows {
			lastRow = tm.Rows - 1
		}

		for row := firstRow; row <= lastRow; row++ {
			col := firstCol
			for col <= lastCol {
				if tm.TileAt(col, row) < 0 {
					col++
					continue
				}
				start := col
				for col <= lastCol && tm.TileAt(col, row) >= 0 {
					col++
				}
				runMin := engmath.Vec2{
					tm.X + float32(start*tm.TileW),
					tm.Y + float32(row*tm.TileH),
				}
				runSize := engmath.Vec2{
					float32((col - start) * tm.TileW),
					float32(tm.TileH),
				}
				if tm.OneWay {
					objMin, _ := obj.ColliderRect()
					prev, ok := prevBottoms[obj]
					if !ok {
						prev = objMin.Y()
					}
					// The previous bottom must have been at or above this
					// run's top edge. Using the bottom edge lets a player
					// standing below a thick platform collide with its lower
					// rows, turning one-way layers into walls.
					if obj.Velocity.Y() > 0 || prev < runMin.Y()+runSize.Y()-1 {
						continue
					}
				}
				objMin, objMax := obj.ColliderRect()
				a := physics2d.NewBody(objMin, objMax.Sub(objMin))
				b := physics2d.NewBody(runMin, runSize)
				b.InvMass = 0
				a.Velocity = obj.Velocity
				if !physics2d.Resolve(a, b, collisionRestitution) {
					continue
				}
				obj.Transform.Position = a.Min().Sub(colliderOffset(obj))
				obj.Velocity = a.Velocity
				if math.Abs(float64(obj.Velocity.Y())) < float64(collisionRestSpeed) {
					obj.Velocity[1] = 0
				}
			}
		}
	}
}
