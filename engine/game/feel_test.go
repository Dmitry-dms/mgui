package game

import (
	"math"
	"testing"

	engmath "github.com/Dmitry-dms/mgui/engine/math"
	"github.com/Dmitry-dms/mgui/engine/render2d"
	"github.com/Dmitry-dms/mgui/engine/scene"
)

func flatWorld() (*scene.World, *scene.GameObject) {
	w := scene.NewWorld()
	w.SetBounds(1000, 450)
	w.Gravity = engmath.Vec2{0, -900}
	w.Game = scene.GameSettings{PlayerSpeed: 200, JumpSpeed: 480}

	p := scene.NewGameObject("player", engmath.Vec2{100, 0}, engmath.Vec2{32, 32})
	p.Player, p.Solid, p.Gravity = true, true, true
	w.Add(p)
	return w, p
}

func heroAnimation() *scene.Animation {
	return &scene.Animation{
		Frames: 6, Rows: 6, FPS: 10, Loop: true, States: true,
		Idle:   scene.Clip{Row: 0, First: 0, Count: 4},
		Run:    scene.Clip{Row: 1, First: 0, Count: 6},
		Jump:   scene.Clip{Row: 2, First: 0, Count: 1},
		Fall:   scene.Clip{Row: 2, First: 1, Count: 1},
		Crouch: scene.Clip{Row: 3, First: 0, Count: 2},
		Climb:  scene.Clip{Row: 4, First: 0, Count: 3},
		Hurt:   scene.Clip{Row: 5, First: 0, Count: 2},
	}
}

func TestVariableJumpHeight(t *testing.T) {
	peak := func(release bool) float32 {
		w, p := flatWorld()
		p.Sprite = scene.NewSprite("hero")
		p.Animation = heroAnimation()
		s := New(w, render2d.NewCamera(), 800, 450)
		s.Update(1.0/60, Input{Jump: true, JumpHeld: true})
		if release {
			s.Update(1.0/60, Input{})
		}
		var top float32
		for i := 0; i < 120; i++ {
			in := Input{JumpHeld: !release}
			if release {
				in = Input{}
			}
			s.Update(1.0/60, in)
			if y := p.Transform.Position.Y(); y > top {
				top = y
			}
			if p.Velocity.Y() < 0 && i > 2 {
				break
			}
		}
		return top
	}
	full := peak(false)
	short := peak(true)
	if short >= full-20 {
		t.Fatalf("short jump peak = %v, full peak = %v; want a noticeably lower short jump", short, full)
	}
}

func TestCoyoteTimeAllowsLateJump(t *testing.T) {
	w := scene.NewWorld()
	w.SetBounds(1000, 450)
	w.Gravity = engmath.Vec2{0, -900}
	platform := scene.NewGameObject("ledge", engmath.Vec2{0, 0}, engmath.Vec2{100, 20})
	platform.Solid, platform.Static = true, true
	w.Add(platform)
	p := scene.NewGameObject("player", engmath.Vec2{60, 20}, engmath.Vec2{32, 32})
	p.Player, p.Solid, p.Gravity = true, true, true
	w.Add(p)
	s := New(w, render2d.NewCamera(), 800, 450)

	for i := 0; i < 60 && s.grounded(p); i++ {
		s.Update(1.0/60, Input{Move: 1})
	}
	if s.grounded(p) {
		t.Fatal("player never left the ledge")
	}
	s.Update(1.0/60, Input{Jump: true, JumpHeld: true})
	if p.Velocity.Y() <= 0 {
		t.Fatalf("late jump after leaving the ledge failed: velocity %v", p.Velocity)
	}
}

func TestJumpBufferFiresOnLanding(t *testing.T) {
	w, p := flatWorld()
	p.Transform.Position = engmath.Vec2{100, 14}
	p.Velocity = engmath.Vec2{0, -260}
	s := New(w, render2d.NewCamera(), 800, 450)

	s.Update(1.0/60, Input{Jump: true, JumpHeld: true})
	for i := 0; i < 30; i++ {
		s.Update(1.0/60, Input{JumpHeld: true})
		if p.Velocity.Y() > 0 && p.Transform.Position.Y() > 1 {
			return
		}
	}
	t.Fatalf("buffered jump did not fire on landing: y=%v vy=%v", p.Transform.Position.Y(), p.Velocity.Y())
}

func TestCrouchShrinksColliderAndAnimation(t *testing.T) {
	w, p := flatWorld()
	p.Sprite = scene.NewSprite("hero")
	p.Animation = heroAnimation()
	s := New(w, render2d.NewCamera(), 800, 450)
	standHeight := p.Collider.H

	s.Update(1.0/60, Input{Crouch: true, MoveY: -1})
	if p.Collider.H >= standHeight {
		t.Fatalf("crouch collider H = %v, want less than %v", p.Collider.H, standHeight)
	}
	if got := s.stateFor(p); got != "crouch" {
		t.Fatalf("player state = %q, want crouch", got)
	}

	s.Update(1.0/60, Input{})
	if p.Collider.H != standHeight {
		t.Fatalf("standing collider H = %v, want %v", p.Collider.H, standHeight)
	}
}

func TestLadderClimbAndHang(t *testing.T) {
	w := scene.NewWorld()
	w.SetBounds(1000, 450)
	w.Gravity = engmath.Vec2{0, -900}
	ladder := scene.NewGameObject("ladder", engmath.Vec2{0, 0}, engmath.Vec2{32, 300})
	ladder.Ladder, ladder.Static = true, true
	w.Add(ladder)
	p := scene.NewGameObject("player", engmath.Vec2{0, 50}, engmath.Vec2{32, 32})
	p.Player, p.Solid, p.Gravity = true, true, true
	p.Sprite = scene.NewSprite("hero")
	p.Animation = heroAnimation()
	w.Add(p)
	s := New(w, render2d.NewCamera(), 800, 450)

	y0 := p.Transform.Position.Y()
	s.Update(1.0/60, Input{MoveY: 1})
	if p.Gravity {
		t.Fatal("gravity stayed on while climbing")
	}
	if p.Velocity.Y() <= 0 || p.Transform.Position.Y() <= y0 {
		t.Fatalf("player did not climb: y=%v vy=%v", p.Transform.Position.Y(), p.Velocity.Y())
	}
	if got := s.stateFor(p); got != "climb" {
		t.Fatalf("player state = %q, want climb", got)
	}

	s.Update(1.0/60, Input{MoveY: 0})
	if p.Velocity.Y() != 0 {
		t.Fatalf("hanging velocity = %v, want 0", p.Velocity.Y())
	}

	p.Transform.Position[0] = 200
	s.Update(1.0/60, Input{})
	if s.climbing || !p.Gravity {
		t.Fatalf("left the ladder: climbing=%v gravity=%v", s.climbing, p.Gravity)
	}
}

func TestFlyingEnemyPatrolsAndBobs(t *testing.T) {
	w := scene.NewWorld()
	w.SetBounds(1000, 450)
	eagle := scene.NewGameObject("eagle", engmath.Vec2{100, 200}, engmath.Vec2{40, 41})
	eagle.Fly = true
	eagle.Patrol = &scene.PatrolData{MinX: 50, MaxX: 300, Speed: 100, Dir: 1}
	w.Add(eagle)
	s := New(w, render2d.NewCamera(), 800, 450)

	startX, startY := eagle.Transform.Position.X(), eagle.Transform.Position.Y()
	for i := 0; i < 30; i++ {
		s.Update(1.0/60, Input{})
	}
	if eagle.Transform.Position.X() <= startX+20 {
		t.Fatalf("eagle X = %v, want horizontal patrol from %v", eagle.Transform.Position.X(), startX)
	}
	if math.Abs(float64(eagle.Transform.Position.Y()-startY)) < 1 {
		t.Fatalf("eagle Y = %v, want a vertical bob from %v", eagle.Transform.Position.Y(), startY)
	}
	if eagle.Gravity {
		t.Fatal("flying enemy has gravity enabled")
	}
}

func TestLadderDownAtBaseDoesNotStartClimb(t *testing.T) {
	w := scene.NewWorld()
	w.SetBounds(1000, 450)
	ladder := scene.NewGameObject("ladder", engmath.Vec2{0, 50}, engmath.Vec2{32, 200})
	ladder.Ladder, ladder.Static = true, true
	w.Add(ladder)
	p := scene.NewGameObject("player", engmath.Vec2{0, 50}, engmath.Vec2{32, 32})
	p.Player, p.Solid, p.Gravity = true, true, true
	w.Add(p)
	s := New(w, render2d.NewCamera(), 800, 450)

	s.Update(1.0/60, Input{MoveY: -1, Crouch: true})
	if s.climbing {
		t.Fatal("pressing down at the ladder base started a climb into the floor")
	}
}

func TestEnemyDamageHealthAndInvulnerability(t *testing.T) {
	w, p := flatWorld()
	enemy := scene.NewGameObject("enemy", engmath.Vec2{100, 0}, engmath.Vec2{32, 32})
	enemy.Trigger, enemy.Static, enemy.Effect = "damage", true, "sl_enemy_death"
	w.Add(enemy)
	s := New(w, render2d.NewCamera(), 800, 450)

	if s.Health != 3 {
		t.Fatalf("health = %d, want 3", s.Health)
	}
	s.Update(1.0/60, Input{})
	if s.Health != 2 {
		t.Fatalf("health after hit = %d, want 2", s.Health)
	}
	if s.invulnTimer <= 0 || s.hurtTimer <= 0 {
		t.Fatalf("hurt=%v invuln=%v, want both active", s.hurtTimer, s.invulnTimer)
	}
	if p.Velocity.X() == 0 && p.Velocity.Y() == 0 {
		t.Fatal("hit did not knock the player back")
	}

	// A second contact during invulnerability is ignored.
	s.Update(1.0/60, Input{})
	if s.Health != 2 {
		t.Fatalf("health during invulnerability = %d, want 2", s.Health)
	}

	// Drop the shield for the second hit: one heart left.
	s.invulnTimer = 0
	s.hurtTimer = 0
	s.Update(1.0/60, Input{})
	if s.Health != 1 || s.Deaths != 0 {
		t.Fatalf("after second hit health=%d deaths=%d, want 1/0", s.Health, s.Deaths)
	}

	// The third hit respawns at full health and counts a death.
	s.invulnTimer = 0
	s.hurtTimer = 0
	s.Update(1.0/60, Input{})
	if s.Health != 3 || s.Deaths != 1 {
		t.Fatalf("after fatal hit health=%d deaths=%d, want 3/1", s.Health, s.Deaths)
	}
	if p.Transform.Position != s.spawn {
		t.Fatalf("player was not respawned: %v", p.Transform.Position)
	}
}

func TestSolidEnemySideContactDamages(t *testing.T) {
	w, p := flatWorld()
	enemy := scene.NewGameObject("enemy", engmath.Vec2{132, 0}, engmath.Vec2{32, 32})
	enemy.Trigger, enemy.Static, enemy.Solid = "damage", true, true
	w.Add(enemy)
	s := New(w, render2d.NewCamera(), 800, 450)

	for i := 0; i < 30 && s.Health == s.MaxHealth; i++ {
		s.Update(1.0/60, Input{Move: 1})
	}
	if s.Health != s.MaxHealth-1 {
		t.Fatalf("solid enemy side contact did not damage: health %d/%d", s.Health, s.MaxHealth)
	}
	if p.Velocity.X() >= 0 {
		t.Fatalf("side hit did not knock the player away: vx=%v", p.Velocity.X())
	}
}

func TestStompRemovesEnemyAndBounces(t *testing.T) {
	w, p := flatWorld()
	p.Transform.Position = engmath.Vec2{100, 70}
	p.Velocity = engmath.Vec2{0, -200}
	enemy := scene.NewGameObject("enemy", engmath.Vec2{100, 0}, engmath.Vec2{32, 32})
	enemy.Trigger, enemy.Static, enemy.Effect = "damage", true, "sl_enemy_death"
	w.Add(enemy)
	s := New(w, render2d.NewCamera(), 800, 450)

	for i := 0; i < 60; i++ {
		s.Update(1.0/60, Input{})
		if !s.World.Contains(enemy) {
			if p.Velocity.Y() <= 0 {
				t.Fatalf("stomp did not bounce the player: %v", p.Velocity.Y())
			}
			return
		}
	}
	t.Fatal("stomp never removed the enemy")
}

func TestCoinSpawnsAndClearsEffect(t *testing.T) {
	w, p := flatWorld()
	p.Transform.Position = engmath.Vec2{100, 0}
	coin := scene.NewGameObject("coin", engmath.Vec2{100, 0}, engmath.Vec2{20, 20})
	coin.Trigger, coin.Static, coin.Effect = "coin", true, "sl_item_feedback"
	w.Add(coin)
	s := New(w, render2d.NewCamera(), 800, 450)

	s.Update(0, Input{})
	if s.Score != 1 {
		t.Fatalf("score = %d, want 1", s.Score)
	}
	var effect *scene.GameObject
	for _, obj := range s.World.Objects() {
		if obj.Lifetime > 0 {
			effect = obj
			break
		}
	}
	if effect == nil || effect.Sprite == nil || effect.Sprite.Texture != "sl_item_feedback" {
		t.Fatalf("coin effect = %+v", effect)
	}
	for i := 0; i < 60; i++ {
		s.Update(1.0/30, Input{})
	}
	if s.World.Contains(effect) {
		t.Fatal("coin effect outlived its lifetime")
	}
}

func TestCameraDeadzone(t *testing.T) {
	w, p := flatWorld()
	w.SetBounds(2000, 450)
	s := New(w, render2d.NewCamera(), 800, 450)
	if s.Camera.Position.X() != 0 {
		t.Fatalf("start camera x = %v, want 0", s.Camera.Position.X())
	}

	p.Transform.Position[0] = 300
	s.Update(1.0/60, Input{})
	if s.Camera.Position.X() != 0 {
		t.Fatalf("camera moved for a small step: x=%v", s.Camera.Position.X())
	}

	p.Transform.Position[0] = 900
	s.Update(1.0/60, Input{})
	if s.Camera.Position.X() <= 0 {
		t.Fatalf("camera did not follow past the deadzone: x=%v", s.Camera.Position.X())
	}
}
