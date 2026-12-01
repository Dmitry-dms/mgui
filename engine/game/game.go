// Package game runs the small gameplay slice on top of a scene.World: player
// input, patrols, triggers and a follow camera. It is deliberately independent
// of MGUI and GL so it can be tested headlessly.
package game

import (
	"math"

	engmath "github.com/Dmitry-dms/mgui/engine/math"
	"github.com/Dmitry-dms/mgui/engine/render2d"
	"github.com/Dmitry-dms/mgui/engine/scene"
)

// Input is one frame of gameplay controls.
type Input struct {
	// Move is -1, 0 or 1 on the horizontal axis.
	Move float32
	// Jump is true only on the frame the jump key was pressed.
	Jump bool
}

// Session is a running play-test over a cloned world.
type Session struct {
	World  *scene.World
	Camera *render2d.Camera
	Score  int
	// Coins is the number of coin triggers present when the session started.
	Coins  int
	Deaths int
	Won    bool
	// Player is the object marked with Player (nil when the scene has none).
	Player *scene.GameObject

	spawn        engmath.Vec2
	viewW, viewH int
	anim         map[*scene.GameObject]float32
	states       map[*scene.GameObject]string
}

// New starts a session and frames the camera on the player immediately.
func New(world *scene.World, camera *render2d.Camera, viewW, viewH int) *Session {
	s := &Session{
		World:  world,
		Camera: camera,
		viewW:  viewW,
		viewH:  viewH,
		anim:   map[*scene.GameObject]float32{},
		states: map[*scene.GameObject]string{},
	}
	if world != nil {
		for _, obj := range world.Objects() {
			if obj.Trigger == "coin" {
				s.Coins++
			}
			if obj.Player && s.Player == nil {
				s.Player = obj
				s.spawn = obj.Transform.Position
			}
		}
	}
	s.applyAnimations(0)
	s.follow()
	return s
}

// Update advances one frame: behaviors, physics, triggers, camera.
func (s *Session) Update(dt float32, in Input) {
	if s == nil || s.World == nil {
		return
	}
	if dt < 0 {
		dt = 0
	}
	if !s.Won {
		s.applyPlayer(in)
		s.applyPatrols()
	}
	s.applyAnimations(dt)
	s.World.Update(dt)
	s.resolveTriggers()
	s.follow()
}

// animationState maps an object's motion to one of the named clips.
func animationState(obj *scene.GameObject) string {
	switch {
	case obj.Velocity.Y() > 1:
		return "jump"
	case obj.Velocity.Y() < -1:
		return "fall"
	case math.Abs(float64(obj.Velocity.X())) > 1:
		return "run"
	}
	return "idle"
}

// stateClip returns the configured clip for a state.
func stateClip(anim *scene.Animation, state string) scene.Clip {
	switch state {
	case "run":
		return anim.Run
	case "jump":
		return anim.Jump
	case "fall":
		return anim.Fall
	}
	return anim.Idle
}

// applyAnimations advances sprite UVs on animated objects. It runs on the
// runtime clone, so the editor world keeps its authored frame.
func (s *Session) applyAnimations(dt float32) {
	if s.anim == nil {
		s.anim = make(map[*scene.GameObject]float32)
	}
	if s.states == nil {
		s.states = make(map[*scene.GameObject]string)
	}
	for _, obj := range s.World.Objects() {
		// Face the direction of horizontal travel. This also covers characters
		// without an animation, such as the old demo's Goomba. Standing still
		// keeps the last facing, so a character does not snap back to the right.
		if obj.Sprite != nil {
			if vx := obj.Velocity.X(); vx > 1 {
				// Moving right: left-facing art must be mirrored.
				obj.Sprite.FlipX = obj.Sprite.FacesLeft
			} else if vx < -1 {
				obj.Sprite.FlipX = !obj.Sprite.FacesLeft
			}
		}

		anim := obj.Animation
		if anim == nil || obj.Sprite == nil || anim.Frames <= 0 {
			continue
		}

		rows := anim.Rows
		if rows < 1 {
			rows = 1
		}
		row, first, count := anim.Row, anim.First, anim.Frames-anim.First
		fps := anim.FPS
		state := ""
		if anim.States {
			state = animationState(obj)
			clip := stateClip(anim, state)
			row, first, count = clip.Row, clip.First, clip.Count
			if count <= 0 {
				count = anim.Frames - first
			}
		}

		if row < 0 {
			row = 0
		}
		if row >= rows {
			row = rows - 1
		}
		if first < 0 {
			first = 0
		}
		if first >= anim.Frames {
			first = anim.Frames - 1
		}
		if count < 1 {
			count = 1
		}
		if first+count > anim.Frames {
			count = anim.Frames - first
		}
		if fps <= 0 {
			fps = 8
		}

		if dt > 0 {
			s.anim[obj] += dt
		}
		if s.states[obj] != state {
			s.anim[obj] = 0
			s.states[obj] = state
		}

		step := int(s.anim[obj] * fps)
		if anim.Loop {
			step %= count
		} else if step >= count {
			step = count - 1
		}
		if step < 0 {
			step = 0
		}
		frame := first + step
		u0 := float32(frame) / float32(anim.Frames)
		u1 := float32(frame+1) / float32(anim.Frames)
		// Sprite UVs address the atlas with v=0 at the top row. The array is
		// {u0, vBottom, u1, vTop}: bottom-left uses index 1, top-left index 3.
		vTop := float32(row) / float32(rows)
		vBottom := float32(row+1) / float32(rows)
		obj.Sprite.UV = [4]float32{u0, vBottom, u1, vTop}
	}
}

func (s *Session) applyPlayer(in Input) {
	p := s.Player
	if p == nil {
		return
	}
	speed := s.World.Game.PlayerSpeed
	if speed <= 0 {
		speed = 260
	}
	p.Velocity[0] = in.Move * speed
	if in.Jump && s.grounded(p) {
		jump := s.World.Game.JumpSpeed
		if jump <= 0 {
			jump = 520
		}
		p.Velocity[1] = jump
	}
}

func (s *Session) applyPatrols() {
	for _, obj := range s.World.Objects() {
		patrol := obj.Patrol
		if patrol == nil {
			continue
		}
		speed := patrol.Speed
		if speed <= 0 {
			speed = 60
		}
		minX, maxX := patrol.MinX, patrol.MaxX
		if minX > maxX {
			minX, maxX = maxX, minX
		}
		dir := patrol.Dir
		if dir == 0 {
			dir = 1
		}
		x := obj.Transform.Position.X()
		if x <= minX {
			dir = 1
		} else if x >= maxX {
			dir = -1
		}
		patrol.Dir = dir
		obj.Velocity[0] = float32(dir) * speed
	}
}

func (s *Session) grounded(p *scene.GameObject) bool {
	const eps float32 = 0.75
	pMin, pMax := p.ColliderRect()
	bottom := pMin.Y()
	if bottom <= eps {
		return true
	}
	for _, obj := range s.World.Objects() {
		if obj == p || !obj.Solid || obj.Hidden {
			continue
		}
		oMin, oMax := obj.ColliderRect()
		if math.Abs(float64(oMax.Y()-bottom)) > float64(eps) {
			continue
		}
		if pMax.X() > oMin.X() && pMin.X() < oMax.X() {
			return true
		}
	}
	for _, tm := range s.World.Tilemaps {
		if tm == nil || !tm.Solid || tm.TileW <= 0 || tm.TileH <= 0 {
			continue
		}
		if tm.Slope != 0 {
			centerX := (pMin.X() + pMax.X()) / 2
			col := int(math.Floor(float64((centerX - tm.X) / float32(tm.TileW))))
			if col < 0 || col >= tm.Cols {
				continue
			}
			row := int(math.Floor(float64((bottom - eps - tm.Y) / float32(tm.TileH))))
			for r := row; r <= row+1; r++ {
				if surface, ok := tm.SlopeSurfaceAt(col, r, centerX); ok &&
					math.Abs(float64(surface-bottom)) <= 2 {
					return true
				}
			}
			continue
		}
		row := int(math.Floor(float64((bottom - eps - tm.Y) / float32(tm.TileH))))
		if row < 0 || row >= tm.Rows {
			continue
		}
		first := int(math.Floor(float64((pMin.X() - tm.X) / float32(tm.TileW))))
		last := int(math.Floor(float64((pMax.X() - tm.X - 0.001) / float32(tm.TileW))))
		for col := first; col <= last; col++ {
			if tm.TileAt(col, row) >= 0 {
				return true
			}
		}
	}
	return false
}

func (s *Session) resolveTriggers() {
	p := s.Player
	if p == nil {
		return
	}
	pMin, pMax := p.ColliderRect()
	objects := append([]*scene.GameObject(nil), s.World.Objects()...)
	for _, obj := range objects {
		if obj.Trigger == "" || !s.World.Contains(obj) {
			continue
		}
		min, max := obj.ColliderRect()
		if pMax.X() <= min.X() || max.X() <= pMin.X() || pMax.Y() <= min.Y() || max.Y() <= pMin.Y() {
			continue
		}
		switch obj.Trigger {
		case "coin":
			s.World.Remove(obj)
			s.Score++
		case "goal":
			s.Won = true
		case "hazard":
			s.Deaths++
			p.Transform.Position = s.spawn
			p.Velocity = engmath.Vec2{}
			return
		}
	}
}

// follow centers the camera on the configured target and clamps it to the play
// area. It is called every frame, including when the level is won.
func (s *Session) follow() {
	if s.Camera == nil || s.viewW <= 0 || s.viewH <= 0 {
		return
	}
	target := s.playerTarget()
	if target == nil {
		return
	}
	zoom := s.Camera.Zoom
	if zoom <= 0 {
		zoom = 1
	}
	viewW := float32(s.viewW) / zoom
	viewH := float32(s.viewH) / zoom
	center := target.Transform.Position.Add(target.Transform.Scale.Mul(0.5))
	x := center.X() - viewW/2
	y := center.Y() - viewH/2
	if s.World.Bounds.X() > 0 {
		x = followAxis(x, s.World.Bounds.X(), viewW)
	}
	if s.World.Bounds.Y() > 0 {
		y = followAxis(y, s.World.Bounds.Y(), viewH)
	}
	s.Camera.Position = engmath.Vec2{x, y}
}

func (s *Session) playerTarget() *scene.GameObject {
	if s.World.Game.CameraTarget != 0 {
		for _, obj := range s.World.Objects() {
			if obj.ID == s.World.Game.CameraTarget {
				return obj
			}
		}
	}
	return s.Player
}

func followAxis(pos, world, view float32) float32 {
	if world <= view {
		return (world - view) / 2
	}
	if pos < 0 {
		return 0
	}
	if max := world - view; pos > max {
		return max
	}
	return pos
}
