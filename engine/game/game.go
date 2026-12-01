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
	// MoveY is -1 (down), 0 or 1 (up). It drives ladders and crouching.
	MoveY int
	// Jump is true only on the frame the jump key was pressed.
	Jump bool
	// JumpHeld is true while a jump key is held, for variable jump height.
	JumpHeld bool
	// Crouch is true while the crouch key is held.
	Crouch bool
}

const (
	defaultMaxHealth = 3
	coyoteTime       = 0.10
	jumpBufferTime   = 0.12
	hurtTime         = 0.35
	invulnTime       = 1.10
	climbSpeed       = 110
	climbSideSpeed   = 70
	stompBounce      = 330
	damageKnockX     = 190
	damageKnockY     = 260
	itemEffectTime   = 0.40
	deathEffectTime  = 0.70
)

// Session is a running play-test over a cloned world.
type Session struct {
	World  *scene.World
	Camera *render2d.Camera
	Score  int
	// Coins is the number of coin triggers present when the session started.
	Coins     int
	Deaths    int
	Health    int
	MaxHealth int
	Won       bool
	// Player is the object marked with Player (nil when the scene has none).
	Player *scene.GameObject

	spawn        engmath.Vec2
	viewW, viewH int
	anim         map[*scene.GameObject]float32
	states       map[*scene.GameObject]string

	crouching, climbing, onLadder bool
	hurtTimer, invulnTimer        float32
	ladderCooldown                float32
	coyote, jumpBuffer            float32
	jumpCut, jumpHeldPrev         bool
	standCollider, crouchCollider scene.Collider
	prevBottom, prevVelocityY     float32
	cameraReady                   bool
	elapsed                       float32
}

// New starts a session and frames the camera on the player immediately.
func New(world *scene.World, camera *render2d.Camera, viewW, viewH int) *Session {
	s := &Session{
		World:     world,
		Camera:    camera,
		viewW:     viewW,
		viewH:     viewH,
		anim:      map[*scene.GameObject]float32{},
		states:    map[*scene.GameObject]string{},
		MaxHealth: defaultMaxHealth,
	}
	s.Health = s.MaxHealth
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
	if s.Player != nil {
		if s.Player.Collider != nil {
			s.standCollider = *s.Player.Collider
		} else {
			s.standCollider = scene.Collider{
				W: s.Player.Transform.Scale.X(),
				H: s.Player.Transform.Scale.Y(),
			}
		}
		s.crouchCollider = s.standCollider
		s.crouchCollider.H = s.standCollider.H * 0.55
		if s.Player.Collider == nil {
			s.Player.Collider = &scene.Collider{}
		}
		*s.Player.Collider = s.standCollider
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
	s.tickTimers(dt)
	s.elapsed += dt
	if !s.Won {
		s.resolveLadder(in)
		s.applyPlayer(dt, in)
		s.applyPatrols()
	}
	s.applyAnimations(dt)
	s.updateEffects(dt)
	if p := s.Player; p != nil {
		min, _ := p.ColliderRect()
		s.prevBottom = min.Y()
		s.prevVelocityY = p.Velocity.Y()
	}
	s.World.Update(dt)
	s.resolveTriggers()
	s.follow()
}

func (s *Session) tickTimers(dt float32) {
	for _, timer := range []*float32{&s.hurtTimer, &s.invulnTimer, &s.ladderCooldown} {
		if *timer > 0 {
			*timer -= dt
			if *timer < 0 {
				*timer = 0
			}
		}
	}
}

func (s *Session) updateEffects(dt float32) {
	if s.World == nil || dt <= 0 {
		return
	}
	objects := append([]*scene.GameObject(nil), s.World.Objects()...)
	for _, obj := range objects {
		if obj.Lifetime <= 0 {
			continue
		}
		obj.Lifetime -= dt
		if obj.Lifetime <= 0 {
			s.World.Remove(obj)
		}
	}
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

// stateFor prefers gameplay states (hurt, climb, crouch) for the player and
// falls back to motion for every other object.
func (s *Session) stateFor(obj *scene.GameObject) string {
	if obj == s.Player {
		switch {
		case s.hurtTimer > 0:
			return "hurt"
		case s.climbing:
			return "climb"
		case s.crouching:
			return "crouch"
		}
	}
	return animationState(obj)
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
	case "crouch":
		if anim.Crouch.Count > 0 {
			return anim.Crouch
		}
	case "climb":
		if anim.Climb.Count > 0 {
			return anim.Climb
		}
	case "hurt":
		if anim.Hurt.Count > 0 {
			return anim.Hurt
		}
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
			state = s.stateFor(obj)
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

		if obj == s.Player {
			alpha := float32(1)
			if s.invulnTimer > 0 && int(s.invulnTimer*18)%2 == 0 {
				alpha = 0.35
			}
			obj.Sprite.Color[3] = alpha
		}
	}
}

func (s *Session) applyPlayer(dt float32, in Input) {
	p := s.Player
	if p == nil {
		return
	}
	prevHeld := s.jumpHeldPrev
	s.jumpHeldPrev = in.JumpHeld

	if s.hurtTimer > 0 {
		// Keep the knockback and let gravity finish the arc.
		return
	}

	if s.climbing {
		p.Gravity = false
		p.Velocity[0] = in.Move * climbSideSpeed
		p.Velocity[1] = float32(in.MoveY) * climbSpeed
		// Space (no vertical input) jumps off the ladder; W/Up still climbs.
		if in.Jump && in.MoveY == 0 {
			s.climbing = false
			s.ladderCooldown = 0.2
			p.Gravity = true
			p.Velocity[1] = s.jumpSpeed() * 0.8
			s.jumpCut = false
		}
		return
	}
	p.Gravity = true

	grounded := s.grounded(p)
	if grounded {
		s.coyote = coyoteTime
	} else if s.coyote > 0 {
		s.coyote -= dt
		if s.coyote < 0 {
			s.coyote = 0
		}
	}

	if in.Crouch && grounded {
		s.crouching = true
	} else if s.crouching && !s.canStand(p) {
		s.crouching = true
	} else {
		s.crouching = false
	}
	s.applyPlayerCollider(p)

	speed := s.playerSpeed()
	if s.crouching {
		speed *= 0.35
	}
	p.Velocity[0] = in.Move * speed

	if in.Jump {
		s.jumpBuffer = jumpBufferTime
	}
	if s.jumpBuffer > 0 {
		if grounded || s.coyote > 0 {
			p.Velocity[1] = s.jumpSpeed()
			s.jumpBuffer = 0
			s.coyote = 0
			s.jumpCut = false
		} else {
			s.jumpBuffer -= dt
			if s.jumpBuffer < 0 {
				s.jumpBuffer = 0
			}
		}
	}

	// Variable height: cut the ascent only after a held jump is released.
	if !in.JumpHeld && prevHeld && p.Velocity.Y() > 0 && !s.jumpCut {
		p.Velocity[1] *= 0.45
		s.jumpCut = true
	}
}

func (s *Session) playerSpeed() float32 {
	speed := s.World.Game.PlayerSpeed
	if speed <= 0 {
		return 260
	}
	return speed
}

func (s *Session) jumpSpeed() float32 {
	jump := s.World.Game.JumpSpeed
	if jump <= 0 {
		return 520
	}
	return jump
}

func (s *Session) applyPlayerCollider(p *scene.GameObject) {
	if p == nil {
		return
	}
	if p.Collider == nil {
		p.Collider = &scene.Collider{}
	}
	if s.crouching {
		*p.Collider = s.crouchCollider
	} else {
		*p.Collider = s.standCollider
	}
}

// resolveLadder detects ladder zones and decides when the player is climbing.
func (s *Session) resolveLadder(in Input) {
	p := s.Player
	if p == nil {
		return
	}
	ladderBottom, onLadder := s.ladderAt(p)
	s.onLadder = onLadder
	if !onLadder || s.ladderCooldown > 0 {
		s.climbing = false
		return
	}
	if in.Jump && s.climbing && in.MoveY == 0 {
		// Handled in applyPlayer so the jump velocity uses the game settings.
		return
	}
	pMin, _ := p.ColliderRect()
	// Climbing down from the floor is blocked by the ground below; pressing
	// down only enters the ladder when there is room beneath the feet.
	if in.MoveY > 0 || (in.MoveY < 0 && (s.climbing || pMin.Y() > ladderBottom+1)) {
		s.climbing = true
	}
}

// ladderAt returns the bottom of the ladder zone under the player.
func (s *Session) ladderAt(p *scene.GameObject) (float32, bool) {
	if s.World == nil || p == nil {
		return 0, false
	}
	pMin, pMax := p.ColliderRect()
	for _, obj := range s.World.Objects() {
		if !obj.Ladder || obj.Hidden {
			continue
		}
		min, max := obj.ColliderRect()
		if pMax.X() <= min.X() || max.X() <= pMin.X() ||
			pMax.Y() <= min.Y() || max.Y() <= pMin.Y() {
			continue
		}
		return min.Y(), true
	}
	return 0, false
}

// canStand reports whether the standing collider fits at the player's current
// position. One-way platforms do not block standing up through them.
func (s *Session) canStand(p *scene.GameObject) bool {
	if p == nil {
		return true
	}
	min := p.Transform.Position.Add(engmath.Vec2{s.standCollider.OffsetX, s.standCollider.OffsetY})
	max := min.Add(engmath.Vec2{s.standCollider.W, s.standCollider.H})
	for _, tm := range s.World.Tilemaps {
		if tm == nil || !tm.Solid || tm.OneWay || tm.Slope != 0 ||
			tm.TileW <= 0 || tm.TileH <= 0 {
			continue
		}
		firstCol := int(math.Floor(float64((min.X() - tm.X) / float32(tm.TileW))))
		lastCol := int(math.Floor(float64((max.X() - tm.X - 0.001) / float32(tm.TileW))))
		firstRow := int(math.Floor(float64((min.Y() - tm.Y) / float32(tm.TileH))))
		lastRow := int(math.Floor(float64((max.Y() - tm.Y - 0.001) / float32(tm.TileH))))
		for row := firstRow; row <= lastRow; row++ {
			for col := firstCol; col <= lastCol; col++ {
				if tm.TileAt(col, row) >= 0 {
					return false
				}
			}
		}
	}
	for _, obj := range s.World.Objects() {
		if obj == p || !obj.Solid || !obj.Static || obj.OneWay || obj.Hidden {
			continue
		}
		oMin, oMax := obj.ColliderRect()
		if max.X() <= oMin.X() || oMax.X() <= min.X() ||
			max.Y() <= oMin.Y() || oMax.Y() <= min.Y() {
			continue
		}
		return false
	}
	return true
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
		if obj.Fly {
			// A slow sine keeps the eagle at roughly its authored altitude.
			obj.Velocity[1] = float32(math.Sin(float64(s.elapsed*2+float32(obj.ID)))) * 26
		}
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
		// Physics separates solid enemies from the player before triggers run,
		// so a small contact margin keeps side hits reliable.
		margin := float32(0)
		if obj.Trigger == "damage" {
			margin = 4
		}
		if pMax.X()+margin <= min.X() || max.X()+margin <= pMin.X() ||
			pMax.Y()+margin <= min.Y() || max.Y()+margin <= pMin.Y() {
			continue
		}
		switch obj.Trigger {
		case "coin":
			s.World.Remove(obj)
			s.Score++
			s.spawnEffect(obj.Effect, effectPosition(obj, 32, 32), 32, 32, 4, 12, itemEffectTime)
		case "goal":
			s.Won = true
		case "hazard":
			s.Deaths++
			s.respawn()
			return
		case "damage":
			if s.invulnTimer > 0 {
				continue
			}
			if s.isStomp(obj, pMin) {
				s.World.Remove(obj)
				s.spawnEffect(obj.Effect, effectPosition(obj, 40, 41), 40, 41, 6, 10, deathEffectTime)
				p.Velocity[1] = stompBounce
				s.jumpCut = false
				continue
			}
			if s.damagePlayer(obj) {
				return
			}
		}
	}
}

// isStomp reports whether the player touched the enemy from above.
func (s *Session) isStomp(obj *scene.GameObject, pMin engmath.Vec2) bool {
	_, oMax := obj.ColliderRect()
	if s.prevVelocityY > 1 {
		return false
	}
	if pMin.Y() >= oMax.Y()-3 {
		return true
	}
	return s.prevBottom >= oMax.Y()-8
}

func (s *Session) damagePlayer(obj *scene.GameObject) bool {
	p := s.Player
	s.Health--
	if s.Health <= 0 {
		s.Deaths++
		s.respawn()
		return true
	}
	s.hurtTimer = hurtTime
	s.invulnTimer = invulnTime
	s.climbing = false
	dir := float32(1)
	pMin, pMax := p.ColliderRect()
	oMin, oMax := obj.ColliderRect()
	if (pMin.X()+pMax.X())/2 < (oMin.X()+oMax.X())/2 {
		dir = -1
	}
	p.Gravity = true
	p.Velocity = engmath.Vec2{dir * damageKnockX, damageKnockY}
	return false
}

func (s *Session) respawn() {
	p := s.Player
	if p == nil {
		return
	}
	p.Transform.Position = s.spawn
	p.Velocity = engmath.Vec2{}
	p.Gravity = true
	s.crouching, s.climbing, s.onLadder = false, false, false
	s.hurtTimer, s.invulnTimer, s.ladderCooldown = 0, 0, 0
	s.coyote, s.jumpBuffer = 0, 0
	s.jumpCut, s.jumpHeldPrev = false, false
	s.Health = s.MaxHealth
	s.applyPlayerCollider(p)
	if p.Sprite != nil {
		p.Sprite.Color[3] = 1
	}
	delete(s.states, p)
	delete(s.anim, p)
}

// spawnEffect adds a one-shot animated effect that removes itself after ttl.
func (s *Session) spawnEffect(texture string, pos engmath.Vec2, w, h float32, frames int, fps, ttl float32) {
	if texture == "" || s.World == nil {
		return
	}
	obj := scene.NewGameObject("Effect", pos, engmath.Vec2{w, h})
	obj.Sprite = scene.NewSprite(texture)
	obj.Sprite.Z = 3
	obj.Animation = &scene.Animation{Frames: frames, FPS: fps, Loop: false}
	obj.Static = true
	obj.Lifetime = ttl
	s.World.Add(obj)
}

func effectPosition(obj *scene.GameObject, w, h float32) engmath.Vec2 {
	return engmath.Vec2{
		obj.Transform.Position.X() + (obj.Transform.Scale.X()-w)/2,
		obj.Transform.Position.Y() + (obj.Transform.Scale.Y()-h)/2,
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

	var x, y float32
	if !s.cameraReady {
		x = center.X() - viewW/2
		y = center.Y() - viewH/2
		s.cameraReady = true
	} else {
		// Deadzone: small jumps and steps do not move the camera; the view
		// starts scrolling only when the player pushes past the frame.
		camCenter := s.Camera.Position.Add(engmath.Vec2{viewW / 2, viewH / 2})
		dzX := viewW * 0.18
		dzY := viewH * 0.12
		if center.X() > camCenter.X()+dzX {
			camCenter[0] = center.X() - dzX
		} else if center.X() < camCenter.X()-dzX {
			camCenter[0] = center.X() + dzX
		}
		if center.Y() > camCenter.Y()+dzY {
			camCenter[1] = center.Y() - dzY
		} else if center.Y() < camCenter.Y()-dzY {
			camCenter[1] = center.Y() + dzY
		}
		x = camCenter.X() - viewW/2
		y = camCenter.Y() - viewH/2
	}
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
