// Package game runs the small gameplay slice on top of a scene.World: player
// input, patrols, triggers and a follow camera. It is deliberately independent
// of MGUI and GL so it can be tested headlessly.
package game

import (
	"math"

	"github.com/Dmitry-dms/mgui/engine/render2d"
	"github.com/Dmitry-dms/mgui/engine/scene"
	"github.com/go-gl/mathgl/mgl32"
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
	Deaths int
	Won    bool
	// Player is the object marked with Player (nil when the scene has none).
	Player *scene.GameObject

	spawn        mgl32.Vec2
	viewW, viewH int
}

// New starts a session and frames the camera on the player immediately.
func New(world *scene.World, camera *render2d.Camera, viewW, viewH int) *Session {
	s := &Session{World: world, Camera: camera, viewW: viewW, viewH: viewH}
	if world != nil {
		for _, obj := range world.Objects() {
			if obj.Player {
				s.Player = obj
				s.spawn = obj.Transform.Position
				break
			}
		}
	}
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
	s.World.Update(dt)
	s.resolveTriggers()
	s.follow()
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
	bottom := p.Transform.Position.Y()
	if bottom <= eps {
		return true
	}
	left := p.Transform.Position.X()
	right := left + p.Transform.Scale.X()
	for _, obj := range s.World.Objects() {
		if obj == p || !obj.Solid || obj.Hidden {
			continue
		}
		top := obj.Transform.Position.Y() + obj.Transform.Scale.Y()
		if math.Abs(float64(top-bottom)) > float64(eps) {
			continue
		}
		objLeft := obj.Transform.Position.X()
		objRight := objLeft + obj.Transform.Scale.X()
		if right > objLeft && left < objRight {
			return true
		}
	}
	return false
}

func (s *Session) resolveTriggers() {
	p := s.Player
	if p == nil {
		return
	}
	pMin, pMax := bounds(p)
	objects := append([]*scene.GameObject(nil), s.World.Objects()...)
	for _, obj := range objects {
		if obj.Trigger == "" || !s.World.Contains(obj) {
			continue
		}
		min, max := bounds(obj)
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
			p.Velocity = mgl32.Vec2{}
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
	s.Camera.Position = mgl32.Vec2{x, y}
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

func bounds(obj *scene.GameObject) (mgl32.Vec2, mgl32.Vec2) {
	min := obj.Transform.Position
	return min, min.Add(obj.Transform.Scale)
}
