package game

import (
	"math"
	"testing"

	engmath "github.com/Dmitry-dms/mgui/engine/math"
	"github.com/Dmitry-dms/mgui/engine/render2d"
	"github.com/Dmitry-dms/mgui/engine/scene"
)

func testWorld() (*scene.World, *scene.GameObject) {
	w := scene.NewWorld()
	w.SetBounds(2000, 450)
	w.Gravity = engmath.Vec2{0, -900}
	p := scene.NewGameObject("player", engmath.Vec2{100, 0}, engmath.Vec2{32, 32})
	p.Player, p.Solid, p.Gravity = true, true, true
	w.Add(p)
	return w, p
}

func TestPlayerMovesAndJumps(t *testing.T) {
	w, p := testWorld()
	s := New(w, render2d.NewCamera(), 800, 450)

	s.Update(1.0/60, Input{Move: 1})
	if p.Velocity.X() <= 0 || p.Transform.Position.X() <= 100 {
		t.Fatalf("player did not move right: velocity %v position %v", p.Velocity, p.Transform.Position)
	}

	s.Update(1.0/60, Input{Jump: true})
	if p.Velocity.Y() <= 0 {
		t.Fatalf("jump did not lift the player: %v", p.Velocity.Y())
	}
	if s.Camera.Position.X() < 0 {
		t.Fatalf("camera left the world: %v", s.Camera.Position)
	}

	for i := 0; i < 300; i++ {
		s.Update(1.0/60, Input{})
	}
	if math.Abs(float64(p.Transform.Position.Y())) > 1 {
		t.Fatalf("player did not settle on the floor: %v", p.Transform.Position.Y())
	}
}

func TestPlayerJumpsFromStaticPlatform(t *testing.T) {
	w := scene.NewWorld()
	w.SetBounds(1000, 450)
	w.Gravity = engmath.Vec2{0, -900}
	platform := scene.NewGameObject("platform", engmath.Vec2{80, 80}, engmath.Vec2{100, 20})
	platform.Solid, platform.Static = true, true
	w.Add(platform)
	p := scene.NewGameObject("player", engmath.Vec2{100, 100}, engmath.Vec2{32, 32})
	p.Player, p.Solid, p.Gravity = true, true, true
	w.Add(p)
	s := New(w, render2d.NewCamera(), 800, 450)

	if !s.grounded(p) {
		t.Fatal("player standing on the platform is not grounded")
	}
	s.Update(1.0/60, Input{Jump: true})
	if p.Velocity.Y() <= 0 {
		t.Fatalf("player did not jump from the platform: %v", p.Velocity.Y())
	}
}

func TestPatrolReverses(t *testing.T) {
	w := scene.NewWorld()
	w.SetBounds(0, 0) // no bounds, patrol range controls the path
	obj := scene.NewGameObject("walker", engmath.Vec2{150, 100}, engmath.Vec2{20, 20})
	obj.Patrol = &scene.PatrolData{MinX: 100, MaxX: 200, Speed: 120, Dir: 1}
	w.Add(obj)
	s := New(w, render2d.NewCamera(), 800, 450)

	sawLeft := false
	for i := 0; i < 300; i++ {
		s.Update(1.0/60, Input{})
		if obj.Patrol.Dir < 0 {
			sawLeft = true
		}
	}
	if !sawLeft {
		t.Fatal("patrol never reversed")
	}
	if x := obj.Transform.Position.X(); x < 95 || x > 205 {
		t.Fatalf("patrol left its range: %v", x)
	}
}

func TestCoinTriggerScoresAndRemoves(t *testing.T) {
	w, _ := testWorld()
	coin := scene.NewGameObject("coin", engmath.Vec2{110, 0}, engmath.Vec2{20, 20})
	coin.Trigger, coin.Static = "coin", true
	w.Add(coin)
	s := New(w, render2d.NewCamera(), 800, 450)

	s.Update(1.0/60, Input{})
	if s.Score != 1 {
		t.Fatalf("score = %d, want 1", s.Score)
	}
	if w.Contains(coin) {
		t.Fatal("coin was not removed")
	}
}

func TestAnimationAdvancesAndLoops(t *testing.T) {
	w := scene.NewWorld()
	obj := scene.NewGameObject("anim", engmath.Vec2{0, 0}, engmath.Vec2{32, 32})
	obj.Sprite = scene.NewSprite("sheet")
	obj.Animation = &scene.Animation{Frames: 7, FPS: 10, Loop: true}
	w.Add(obj)
	s := New(w, render2d.NewCamera(), 800, 450)

	if got := obj.Sprite.UV[0]; got != 0 {
		t.Fatalf("initial frame u0 = %v, want 0", got)
	}
	s.Update(0.15, Input{})
	if got, want := obj.Sprite.UV[0], float32(1)/7; math.Abs(float64(got-want)) > 1e-6 {
		t.Fatalf("frame 1 u0 = %v, want %v", got, want)
	}
	s.Update(0.6, Input{})
	if got := obj.Sprite.UV[0]; got != 0 {
		t.Fatalf("loop wrap u0 = %v, want 0", got)
	}
}

func TestAnimationClampsAndStartsAtFirst(t *testing.T) {
	w := scene.NewWorld()
	clamped := scene.NewGameObject("clamped", engmath.Vec2{}, engmath.Vec2{32, 32})
	clamped.Sprite = scene.NewSprite("sheet")
	clamped.Animation = &scene.Animation{Frames: 3, FPS: 10, Loop: false}
	w.Add(clamped)

	clipped := scene.NewGameObject("clipped", engmath.Vec2{}, engmath.Vec2{32, 32})
	clipped.Sprite = scene.NewSprite("sheet")
	clipped.Animation = &scene.Animation{Frames: 7, First: 4, FPS: 10, Loop: true}
	w.Add(clipped)

	s := New(w, render2d.NewCamera(), 800, 450)
	if got, want := clipped.Sprite.UV[0], float32(4)/7; math.Abs(float64(got-want)) > 1e-6 {
		t.Fatalf("first clip frame u0 = %v, want %v", got, want)
	}
	s.Update(1.0, Input{})
	if got, want := clamped.Sprite.UV[0], float32(2)/3; math.Abs(float64(got-want)) > 1e-6 {
		t.Fatalf("non-looping u0 = %v, want last frame %v", got, want)
	}
}

func TestGroundedOnSolidTilemap(t *testing.T) {
	w := scene.NewWorld()
	w.SetBounds(1000, 450)
	w.Gravity = engmath.Vec2{0, -900}
	tm := scene.NewTilemap("atlas", 16, 16, 20, 1, 4, 4)
	tm.Solid = true
	for col := 0; col < tm.Cols; col++ {
		tm.SetTile(col, 0, 0)
	}
	w.SetTilemap(tm)
	p := scene.NewGameObject("player", engmath.Vec2{100, 16}, engmath.Vec2{32, 32})
	p.Player, p.Solid, p.Gravity = true, true, true
	w.Add(p)

	s := New(w, render2d.NewCamera(), 800, 450)
	if !s.grounded(p) {
		t.Fatal("player standing on a solid tilemap is not grounded")
	}
	s.Update(1.0/60, Input{Jump: true})
	if p.Velocity.Y() <= 0 {
		t.Fatalf("jump from a tilemap did not lift the player: %v", p.Velocity.Y())
	}
	for i := 0; i < 240; i++ {
		s.Update(1.0/60, Input{})
	}
	if got := p.Transform.Position.Y(); math.Abs(float64(got-16)) > 1 {
		t.Fatalf("player Y = %v, want it back on the tile floor at 16", got)
	}
}

func TestPlayerWalksUpSlope(t *testing.T) {
	w := scene.NewWorld()
	w.SetBounds(1000, 1000)
	w.Gravity = engmath.Vec2{0, -900}
	tm := scene.NewTilemap("atlas", 16, 16, 8, 8, 4, 4)
	tm.Solid = true
	tm.Slope = 1
	for i := 0; i < 4; i++ {
		tm.SetTile(1+i, i, 0)
	}
	w.SetTilemap(tm)
	p := scene.NewGameObject("player", engmath.Vec2{0, 0}, engmath.Vec2{16, 16})
	p.Player, p.Solid, p.Gravity = true, true, true
	w.Add(p)

	s := New(w, render2d.NewCamera(), 800, 450)
	for i := 0; i < 12; i++ {
		s.Update(1.0/60, Input{Move: 1})
	}
	if p.Transform.Position.Y() < 15 {
		t.Fatalf("player Y = %v, want it to climb the slope", p.Transform.Position.Y())
	}
}

func TestSessionCountsCoins(t *testing.T) {
	w, _ := testWorld()
	for i := 0; i < 3; i++ {
		coin := scene.NewGameObject("coin", engmath.Vec2{float32(i) * 10, 0}, engmath.Vec2{10, 10})
		coin.Trigger, coin.Static = "coin", true
		w.Add(coin)
	}
	s := New(w, render2d.NewCamera(), 800, 450)
	if s.Coins != 3 {
		t.Fatalf("Coins = %d, want 3", s.Coins)
	}
}

func TestAnimationMultiRowUV(t *testing.T) {
	w := scene.NewWorld()
	obj := scene.NewGameObject("sheet", engmath.Vec2{}, engmath.Vec2{16, 16})
	obj.Sprite = scene.NewSprite("sheet")
	obj.Animation = &scene.Animation{Frames: 4, Rows: 2, Row: 1, FPS: 10, Loop: true}
	w.Add(obj)
	New(w, render2d.NewCamera(), 800, 450)

	uv := obj.Sprite.UV
	if uv[1] != 1 || uv[3] != 0.5 {
		t.Fatalf("bottom-row v = %v..%v, want 1..0.5", uv[1], uv[3])
	}
	if uv[0] != 0 || math.Abs(float64(uv[2]-0.25)) > 1e-6 {
		t.Fatalf("first frame u = %v..%v, want 0..0.25", uv[0], uv[2])
	}
}

func TestAnimationStatesFollowMotion(t *testing.T) {
	w := scene.NewWorld()
	w.SetBounds(1000, 1000)
	obj := scene.NewGameObject("actor", engmath.Vec2{100, 0}, engmath.Vec2{16, 16})
	obj.Sprite = scene.NewSprite("sheet")
	obj.Solid = true
	obj.Player = true
	obj.Animation = &scene.Animation{
		Frames: 8,
		Rows:   2,
		FPS:    10,
		Loop:   true,
		States: true,
		Idle:   scene.Clip{Row: 0, First: 0, Count: 1},
		Run:    scene.Clip{Row: 0, First: 2, Count: 3},
		Jump:   scene.Clip{Row: 1, First: 6, Count: 1},
		Fall:   scene.Clip{Row: 1, First: 7, Count: 1},
	}
	w.Add(obj)
	s := New(w, render2d.NewCamera(), 800, 450)

	s.Update(1.0/60, Input{})
	if got := obj.Sprite.UV[0]; got != 0 {
		t.Fatalf("idle u0 = %v, want 0", got)
	}

	s.Update(1.0/60, Input{Move: 1})
	if got, want := obj.Sprite.UV[0], float32(2)/8; math.Abs(float64(got-want)) > 1e-6 {
		t.Fatalf("run u0 = %v, want %v", got, want)
	}

	s.Update(1.0/60, Input{Jump: true})
	if got, want := obj.Sprite.UV[0], float32(6)/8; math.Abs(float64(got-want)) > 1e-6 {
		t.Fatalf("jump u0 = %v, want %v", got, want)
	}
	if obj.Sprite.UV[1] != 1 {
		t.Fatalf("jump v0 = %v, want 1 (bottom of the second row)", obj.Sprite.UV[1])
	}
	if obj.Sprite.UV[3] != 0.5 {
		t.Fatalf("jump v1 = %v, want 0.5 (top of the second row)", obj.Sprite.UV[3])
	}

	obj.Velocity = engmath.Vec2{0, -100}
	s.Update(1.0/60, Input{})
	if got, want := obj.Sprite.UV[0], float32(7)/8; math.Abs(float64(got-want)) > 1e-6 {
		t.Fatalf("fall u0 = %v, want %v", got, want)
	}
}

func TestTriggerUsesColliderRect(t *testing.T) {
	w, _ := testWorld()
	coin := scene.NewGameObject("coin", engmath.Vec2{0, 0}, engmath.Vec2{10, 10})
	coin.Trigger, coin.Static = "coin", true
	coin.Collider = &scene.Collider{OffsetX: 100, W: 20, H: 20}
	w.Add(coin)
	s := New(w, render2d.NewCamera(), 800, 450)
	s.Update(1.0/60, Input{})
	if s.Score != 1 {
		t.Fatalf("collider trigger score = %d, want 1", s.Score)
	}
}

func TestGoalAndHazard(t *testing.T) {
	w, p := testWorld()
	goal := scene.NewGameObject("goal", engmath.Vec2{110, 0}, engmath.Vec2{20, 20})
	goal.Trigger = "goal"
	w.Add(goal)
	s := New(w, render2d.NewCamera(), 800, 450)
	s.Update(1.0/60, Input{Move: 1})
	if !s.Won {
		t.Fatal("goal did not win the level")
	}

	w2, p2 := testWorld()
	hazard := scene.NewGameObject("spike", engmath.Vec2{160, 0}, engmath.Vec2{20, 20})
	hazard.Trigger = "hazard"
	w2.Add(hazard)
	s2 := New(w2, render2d.NewCamera(), 800, 450)
	for i := 0; i < 120 && s2.Deaths == 0; i++ {
		s2.Update(1.0/60, Input{Move: 1})
	}
	if s2.Deaths != 1 {
		t.Fatalf("deaths = %d, want 1", s2.Deaths)
	}
	if p2.Transform.Position.X() != 100 {
		t.Fatalf("player was not respawned: %v", p2.Transform.Position)
	}
	_ = p
}

func TestFollowCameraClampsToBounds(t *testing.T) {
	w, p := testWorld()
	w.Game.CameraTarget = p.ID
	cam := render2d.NewCamera()
	s := New(w, cam, 800, 450)
	if cam.Position.X() != 0 {
		t.Fatalf("camera at the left edge = %v, want 0", cam.Position.X())
	}

	p.Transform.Position[0] = 1900
	s.Update(1.0/60, Input{})
	if cam.Position.X() != 1200 {
		t.Fatalf("camera at the right edge = %v, want 1200", cam.Position.X())
	}

	other := scene.NewGameObject("other", engmath.Vec2{100, 100}, engmath.Vec2{20, 20})
	w.Add(other)
	w.Game.CameraTarget = other.ID
	s.Update(1.0/60, Input{})
	if cam.Position.X() != 0 {
		t.Fatalf("camera target was ignored: x = %v", cam.Position.X())
	}
}
