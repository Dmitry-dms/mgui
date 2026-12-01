package game

import (
	"testing"

	"github.com/Dmitry-dms/mgui/engine/demo"
	"github.com/Dmitry-dms/mgui/engine/render2d"
	"github.com/Dmitry-dms/mgui/engine/scene"
)

func sunnyLandSession(t *testing.T) *Session {
	t.Helper()
	world := demo.NewSunnyLandWorld()
	s := New(world, render2d.NewCamera(), 1024, 576)
	for i := 0; i < 60; i++ {
		s.Update(1.0/60, Input{})
	}
	return s
}

func TestSunnyLandPlayerStandsOnGround(t *testing.T) {
	s := sunnyLandSession(t)
	p := s.Player
	if p == nil {
		t.Fatal("level has no player")
	}
	if y := p.Transform.Position.Y(); y < 31 || y > 34 {
		t.Fatalf("player Y = %v, want to rest on the ground at 32", y)
	}
	if p.Velocity.Y() < -1 {
		t.Fatalf("player is still falling: velocity %v", p.Velocity)
	}
}

func TestSunnyLandPlayerRunsAndJumps(t *testing.T) {
	s := sunnyLandSession(t)
	start := s.Player.Transform.Position.X()
	// Keep the run short: the first patrol starts near x=300 and would damage
	// the player before the jump check.
	for i := 0; i < 20; i++ {
		s.Update(1.0/60, Input{Move: 1})
	}
	moved := s.Player.Transform.Position.X()
	if moved <= start+50 {
		t.Fatalf("player X = %v after running, start %v", moved, start)
	}

	beforeY := s.Player.Transform.Position.Y()
	s.Update(1.0/60, Input{Jump: true})
	if s.Player.Velocity.Y() <= 0 {
		t.Fatalf("jump did not set upward velocity: %v", s.Player.Velocity)
	}
	for i := 0; i < 10; i++ {
		s.Update(1.0/60, Input{})
	}
	if y := s.Player.Transform.Position.Y(); y <= beforeY {
		t.Fatalf("player Y = %v after jumping, start %v", y, beforeY)
	}
}

func TestSunnyLandLadderClimb(t *testing.T) {
	s := sunnyLandSession(t)
	p := s.Player
	p.Transform.Position = [2]float32{1440, 32}
	p.Velocity = [2]float32{}
	for i := 0; i < 60; i++ {
		s.Update(1.0/60, Input{MoveY: 1})
	}
	if p.Transform.Position.Y() < 120 {
		t.Fatalf("player climbed to y=%v, want the ladder height", p.Transform.Position.Y())
	}
	if p.Gravity {
		t.Fatal("gravity stayed on at the end of the climb")
	}
}

func TestSunnyLandStompEnemy(t *testing.T) {
	s := sunnyLandSession(t)
	p := s.Player
	var enemy *scene.GameObject
	for _, obj := range s.World.Objects() {
		if obj.Trigger == "damage" {
			enemy = obj
			break
		}
	}
	if enemy == nil {
		t.Fatal("level has no damaging enemy")
	}
	p.Transform.Position = [2]float32{enemy.Transform.Position.X(), enemy.Transform.Position.Y() + 80}
	p.Velocity = [2]float32{}
	for i := 0; i < 90; i++ {
		s.Update(1.0/60, Input{})
		if !s.World.Contains(enemy) {
			if s.Health != s.MaxHealth {
				t.Fatalf("stomp hurt the player: health %d/%d", s.Health, s.MaxHealth)
			}
			return
		}
	}
	t.Fatal("stomp did not remove the enemy")
}

func TestSunnyLandCharactersFaceMovement(t *testing.T) {
	s := sunnyLandSession(t)
	p := s.Player

	// Running left mirrors the player and keeps the facing while standing.
	for i := 0; i < 5; i++ {
		s.Update(1.0/60, Input{Move: -1})
	}
	if !p.Sprite.FlipX {
		t.Fatal("player did not turn left")
	}
	for i := 0; i < 5; i++ {
		s.Update(1.0/60, Input{})
	}
	if !p.Sprite.FlipX {
		t.Fatal("player turned back to the right while standing still")
	}

	// Running right restores the original orientation.
	for i := 0; i < 5; i++ {
		s.Update(1.0/60, Input{Move: 1})
	}
	if p.Sprite.FlipX {
		t.Fatal("player did not turn right")
	}

	// Patrolling animals turn with their patrol direction.
	var patrol *scene.GameObject
	for _, obj := range s.World.Objects() {
		if obj.Patrol != nil && obj.Animation != nil {
			patrol = obj
			break
		}
	}
	if patrol == nil {
		t.Fatal("level has no animated patrol")
	}
	// Sunny Land enemies are drawn facing left, so moving left needs no mirror.
	if !patrol.Sprite.FacesLeft {
		t.Fatal("Sunny Land enemies must be marked as left-facing art")
	}
	patrol.Transform.Position[0] = patrol.Patrol.MaxX
	patrol.Patrol.Dir = 1
	s.Update(1.0/60, Input{})
	if patrol.Sprite.FlipX != !patrol.Sprite.FacesLeft {
		t.Fatal("patrol did not turn left at its right bound")
	}
	patrol.Transform.Position[0] = patrol.Patrol.MinX
	patrol.Patrol.Dir = -1
	s.Update(1.0/60, Input{})
	if patrol.Sprite.FlipX != patrol.Sprite.FacesLeft {
		t.Fatal("patrol did not turn right at its left bound")
	}

	// Characters without an animation (the old demo's Goomba) still turn.
	patrol.Animation = nil
	patrol.Transform.Position[0] = patrol.Patrol.MaxX
	patrol.Patrol.Dir = 1
	s.Update(1.0/60, Input{})
	if patrol.Sprite.FlipX != !patrol.Sprite.FacesLeft {
		t.Fatal("non-animated patrol did not turn left")
	}
}

func TestSunnyLandTriggers(t *testing.T) {
	s := sunnyLandSession(t)
	p := s.Player
	spawn := p.Transform.Position

	// A gem at (200,40) is collected on overlap.
	p.Transform.Position = [2]float32{200, 40}
	s.Update(0, Input{})
	if s.Score == 0 {
		t.Fatal("gem did not increment the score")
	}
	coins := s.Coins
	if coins < 40 {
		t.Fatalf("coins = %d, want the full gem/cherry count", coins)
	}

	// Ground spikes at (560,32) reset the player.
	p.Transform.Position = [2]float32{560, 32}
	s.Update(0, Input{})
	if s.Deaths != 1 {
		t.Fatalf("deaths = %d after spikes, want 1", s.Deaths)
	}
	if p.Transform.Position != spawn {
		t.Fatalf("player was not respawned: %v, want %v", p.Transform.Position, spawn)
	}

	// A player catching the edge of a pit above the thin spikes still dies.
	p.Transform.Position = [2]float32{1130, 20}
	s.Update(0, Input{})
	if s.Deaths != 2 {
		t.Fatalf("deaths = %d after a pit, want 2", s.Deaths)
	}

	// The door at (2330,32) wins the level.
	p.Transform.Position = [2]float32{2330, 32}
	s.Update(0, Input{})
	if !s.Won {
		t.Fatal("goal did not set Won")
	}
}
