package scene

import (
	"math"
	"testing"

	engmath "github.com/Dmitry-dms/mgui/engine/math"
)

func TestWorldAddAssignsIDs(t *testing.T) {
	w := NewWorld()
	a := w.Add(NewGameObject("a", engmath.Vec2{10, 20}, engmath.Vec2{32, 32}))
	b := w.Add(NewGameObject("b", engmath.Vec2{0, 0}, engmath.Vec2{8, 8}))

	if a.ID != 1 || b.ID != 2 {
		t.Fatalf("ids = %d, %d; want 1, 2", a.ID, b.ID)
	}
	if len(w.Objects()) != 2 || w.Objects()[1] != b {
		t.Fatalf("objects = %+v", w.Objects())
	}
}

func TestSpriteDefaults(t *testing.T) {
	s := NewSprite("mario")
	if s.Texture != "mario" {
		t.Fatalf("texture = %q", s.Texture)
	}
	if s.UV != [4]float32{0, 1, 1, 0} {
		t.Fatalf("uv = %v", s.UV)
	}
	if s.Color != (engmath.Vec4{1, 1, 1, 1}) {
		t.Fatalf("color = %v", s.Color)
	}
}

func TestTransformRotation(t *testing.T) {
	tr := Transform{
		Position: engmath.Vec2{0, 0},
		Scale:    engmath.Vec2{10, 20},
		Rotation: 90,
	}
	if got := tr.Center(); got != (engmath.Vec2{5, 10}) {
		t.Fatalf("center = %v", got)
	}

	corners := tr.Corners()
	want := [4]engmath.Vec2{{15, 5}, {15, 15}, {-5, 15}, {-5, 5}}
	for i := range corners {
		if delta := corners[i].Sub(want[i]).Len(); delta > 1e-4 {
			t.Fatalf("corner %d = %v, want %v", i, corners[i], want[i])
		}
	}

	min, max := tr.AABB()
	if min != (engmath.Vec2{-5, 5}) || max != (engmath.Vec2{15, 15}) {
		t.Fatalf("aabb = %v..%v", min, max)
	}
	if !tr.Contains(engmath.Vec2{5, 10}) {
		t.Fatal("center must be inside")
	}
	if tr.Contains(engmath.Vec2{0, 0}) {
		t.Fatal("unrotated corner must be outside after 90 degree rotation")
	}
}

func TestWorldCloneIsIndependent(t *testing.T) {
	w := NewWorld()
	w.SetBounds(320, 180)
	obj := NewGameObject("sprite", engmath.Vec2{10, 20}, engmath.Vec2{32, 32})
	obj.Sprite = NewSprite("mario")
	obj.Velocity = engmath.Vec2{1, 2}
	w.Add(obj)
	w.SetTilemap(NewTilemap("decorations", 16, 16, 2, 2, 7, 12))
	w.Tilemap().SetTile(0, 0, 5)

	clone := w.Clone()
	if len(clone.Objects()) != 1 {
		t.Fatalf("clone objects = %d", len(clone.Objects()))
	}
	co := clone.Objects()[0]
	co.Transform.Position[0] = 100
	co.Velocity[1] = 50
	co.Sprite.Color[0] = 0.5

	if obj.Transform.Position.X() == 100 || obj.Velocity.Y() == 50 || obj.Sprite.Color.X() == 0.5 {
		t.Fatal("clone shares mutable state with the original")
	}
	if clone.Bounds != w.Bounds || co.ID != obj.ID {
		t.Fatal("clone must keep bounds and IDs")
	}
	if clone.Tilemap() == nil || clone.Tilemap() == w.Tilemap() || clone.Tilemap().TileAt(0, 0) != 5 {
		t.Fatalf("clone tilemap = %+v", clone.Tilemap())
	}
	clone.Tilemap().SetTile(0, 0, 9)
	if w.Tilemap().TileAt(0, 0) != 5 {
		t.Fatal("clone shares the tile slice")
	}
}

func TestWorldCloneCopiesGameplay(t *testing.T) {
	w := NewWorld()
	w.Game = GameSettings{CameraTarget: 3, PlayerSpeed: 300, JumpSpeed: 600}
	obj := NewGameObject("player", engmath.Vec2{10, 20}, engmath.Vec2{32, 32})
	obj.Player = true
	obj.Trigger = "goal"
	obj.OneWay = true
	obj.Patrol = &PatrolData{MinX: 0, MaxX: 100, Speed: 40, Dir: -1}
	obj.Collider = &Collider{OffsetX: 1, W: 20, H: 30}
	obj.Animation = &Animation{
		Frames: 4, Rows: 2, Row: 1, FPS: 6, Loop: true, States: true,
		Idle: Clip{Row: 0, Count: 1},
		Run:  Clip{Row: 0, First: 1, Count: 3},
	}
	w.Add(obj)

	clone := w.Clone()
	if clone.Game != w.Game {
		t.Fatalf("clone game = %+v, want %+v", clone.Game, w.Game)
	}
	co := clone.Objects()[0]
	if !co.Player || co.Trigger != "goal" || co.Patrol == nil {
		t.Fatalf("clone gameplay = player %v trigger %q patrol %+v", co.Player, co.Trigger, co.Patrol)
	}
	if co.Patrol == obj.Patrol {
		t.Fatal("clone shares the patrol pointer")
	}
	obj.Patrol.Speed = 999
	if co.Patrol.Speed == 999 {
		t.Fatal("clone shares patrol state")
	}
	if !co.OneWay || co.Collider == nil || co.Collider == obj.Collider || *co.Collider != *obj.Collider {
		t.Fatalf("clone collider = one-way %v collider %+v", co.OneWay, co.Collider)
	}
	obj.Collider.W = 999
	if co.Collider.W == 999 {
		t.Fatal("clone shares collider state")
	}
	if co.Animation == nil || co.Animation == obj.Animation || *co.Animation != *obj.Animation {
		t.Fatalf("clone animation = %+v", co.Animation)
	}
	obj.Animation.FPS = 999
	if co.Animation.FPS == 999 {
		t.Fatal("clone shares animation state")
	}
}

func TestWorldHierarchyLinksAndClone(t *testing.T) {
	w := NewWorld()
	parent := w.Add(NewGameObject("group", engmath.Vec2{100, 100}, engmath.Vec2{64, 64}))
	child := w.Add(NewGameObject("child", engmath.Vec2{120, 120}, engmath.Vec2{16, 16}))
	grand := w.Add(NewGameObject("grand", engmath.Vec2{130, 130}, engmath.Vec2{8, 8}))

	if parent.Parent() != nil || len(parent.Children()) != 0 {
		t.Fatal("new objects must be roots")
	}
	if !w.SetParent(child, parent) || !w.SetParent(grand, child) {
		t.Fatal("parenting failed")
	}
	if child.Parent() != parent || grand.Parent() != child {
		t.Fatal("parent links are wrong")
	}
	if len(parent.Children()) != 1 || len(child.Children()) != 1 {
		t.Fatalf("children = %d, %d", len(parent.Children()), len(child.Children()))
	}
	if got := parent.Descendants(); len(got) != 2 || got[0] != child || got[1] != grand {
		t.Fatalf("descendants = %v", got)
	}

	clone := w.Clone()
	cp := clone.Objects()[0]
	cc := clone.Objects()[1]
	cg := clone.Objects()[2]
	if cc.Parent() != cp || cg.Parent() != cc {
		t.Fatal("clone lost the hierarchy")
	}
	if cp.Children()[0] != cc {
		t.Fatal("clone children point to the original world")
	}
}

func TestWorldSetParentRejectsCycles(t *testing.T) {
	w := NewWorld()
	a := w.Add(NewGameObject("a", engmath.Vec2{}, engmath.Vec2{10, 10}))
	b := w.Add(NewGameObject("b", engmath.Vec2{}, engmath.Vec2{10, 10}))
	if !w.SetParent(b, a) {
		t.Fatal("first parent failed")
	}
	if w.SetParent(a, b) {
		t.Fatal("cycle must be rejected")
	}
	if w.SetParent(a, a) {
		t.Fatal("self parenting must be rejected")
	}
	if !w.SetParent(b, nil) || b.Parent() != nil || len(a.Children()) != 0 {
		t.Fatal("detach failed")
	}
}

func TestWorldInstantiateKeepsHierarchy(t *testing.T) {
	source := NewWorld()
	parent := source.Add(NewGameObject("group", engmath.Vec2{100, 100}, engmath.Vec2{64, 64}))
	child := source.Add(NewGameObject("child", engmath.Vec2{120, 140}, engmath.Vec2{16, 16}))
	source.SetParent(child, parent)

	target := NewWorld()
	existing := target.Add(NewGameObject("existing", engmath.Vec2{0, 0}, engmath.Vec2{8, 8}))
	roots := target.Instantiate(source, engmath.Vec2{300, 200})
	if len(roots) != 1 || len(target.Objects()) != 3 {
		t.Fatalf("roots = %d, objects = %d", len(roots), len(target.Objects()))
	}
	root := roots[0]
	if root.Transform.Position != (engmath.Vec2{400, 300}) {
		t.Fatalf("root position = %v", root.Transform.Position)
	}
	if len(root.Children()) != 1 {
		t.Fatalf("children = %d", len(root.Children()))
	}
	childCopy := root.Children()[0]
	if childCopy.Transform.Position != (engmath.Vec2{420, 340}) {
		t.Fatalf("child position = %v", childCopy.Transform.Position)
	}
	if root.ID <= existing.ID || childCopy.ID <= existing.ID {
		t.Fatal("instantiate did not assign fresh IDs")
	}
	if childCopy.ID == child.ID || root.ID == parent.ID {
		t.Fatal("instantiate reused source IDs")
	}
	if parent.Transform.Position != (engmath.Vec2{100, 100}) {
		t.Fatal("source world was modified")
	}
}

func TestWorldRemoveDeletesSubtree(t *testing.T) {
	w := NewWorld()
	parent := w.Add(NewGameObject("group", engmath.Vec2{}, engmath.Vec2{10, 10}))
	child := w.Add(NewGameObject("child", engmath.Vec2{}, engmath.Vec2{10, 10}))
	sibling := w.Add(NewGameObject("sibling", engmath.Vec2{}, engmath.Vec2{10, 10}))
	w.SetParent(child, parent)

	if !w.Remove(parent) {
		t.Fatal("remove returned false")
	}
	if len(w.Objects()) != 1 || w.Objects()[0] != sibling {
		t.Fatalf("objects = %v", w.Objects())
	}
	if child.Parent() != nil || len(parent.Children()) != 0 {
		t.Fatal("removed subtree kept links")
	}
	if w.Remove(child) {
		t.Fatal("child must already be gone")
	}
}

func TestWorldResolvesSolidCollisions(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	a := NewGameObject("a", engmath.Vec2{0, 0}, engmath.Vec2{20, 20})
	b := NewGameObject("b", engmath.Vec2{30, 0}, engmath.Vec2{20, 20})
	a.Solid, b.Solid = true, true
	a.Velocity = engmath.Vec2{100, 0}
	b.Velocity = engmath.Vec2{-100, 0}
	w.Add(a)
	w.Add(b)

	w.Update(0.1)

	if a.Transform.Position.X()+a.Transform.Scale.X() > b.Transform.Position.X() {
		t.Fatalf("solid objects still overlap: a=%v b=%v", a.Transform.Position, b.Transform.Position)
	}
	if a.Velocity.X() >= 0 || b.Velocity.X() <= 0 {
		t.Fatalf("collision did not reflect velocities: %v %v", a.Velocity, b.Velocity)
	}
}

func TestWorldNonSolidObjectsPassThrough(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	a := NewGameObject("a", engmath.Vec2{0, 0}, engmath.Vec2{20, 20})
	b := NewGameObject("b", engmath.Vec2{30, 0}, engmath.Vec2{20, 20})
	a.Velocity = engmath.Vec2{100, 0}
	b.Velocity = engmath.Vec2{-100, 0}
	w.Add(a)
	w.Add(b)

	w.Update(0.1)

	if a.Velocity.X() != 100 || b.Velocity.X() != -100 {
		t.Fatalf("non-solid objects collided: %v %v", a.Velocity, b.Velocity)
	}
}

func TestColliderRectDefaultsAndOverride(t *testing.T) {
	obj := NewGameObject("box", engmath.Vec2{10, 20}, engmath.Vec2{64, 32})
	min, max := obj.ColliderRect()
	if min != (engmath.Vec2{10, 20}) || max != (engmath.Vec2{74, 52}) {
		t.Fatalf("auto collider = %v..%v", min, max)
	}

	obj.Collider = &Collider{OffsetX: 4, OffsetY: 6, W: 20, H: 10}
	min, max = obj.ColliderRect()
	if min != (engmath.Vec2{14, 26}) || max != (engmath.Vec2{34, 36}) {
		t.Fatalf("custom collider = %v..%v", min, max)
	}

	obj.Collider = &Collider{W: 16}
	min, max = obj.ColliderRect()
	if min != (engmath.Vec2{10, 20}) || max != (engmath.Vec2{26, 52}) {
		t.Fatalf("partial collider = %v..%v", min, max)
	}
}

func TestSolidTilemapStopsFallingBody(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	w.Gravity = engmath.Vec2{0, -900}
	tm := NewTilemap("atlas", 16, 16, 3, 3, 4, 4)
	tm.Solid = true
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			tm.SetTile(col, row, 0)
		}
	}
	w.SetTilemap(tm)
	box := NewGameObject("box", engmath.Vec2{20, 200}, engmath.Vec2{20, 20})
	box.Solid, box.Gravity = true, true
	w.Add(box)

	for i := 0; i < 300; i++ {
		w.Update(1.0 / 60.0)
	}
	if got := box.Transform.Position.Y(); math.Abs(float64(got-48)) > 1 {
		t.Fatalf("box Y = %v, want it resting on the 3-row tile block at 48", got)
	}
}

func TestSolidTilemapBlocksHorizontalMove(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	tm := NewTilemap("atlas", 16, 16, 3, 3, 4, 4)
	tm.Solid = true
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			tm.SetTile(col, row, 0)
		}
	}
	w.SetTilemap(tm)
	box := NewGameObject("box", engmath.Vec2{70, 20}, engmath.Vec2{20, 20})
	box.Solid = true
	box.Velocity = engmath.Vec2{-120, 0}
	w.Add(box)

	for i := 0; i < 120; i++ {
		w.Update(1.0 / 60.0)
	}
	if box.Transform.Position.X() < 47.5 {
		t.Fatalf("box X = %v, want it stopped at the tile wall x=48", box.Transform.Position.X())
	}
}

func TestNonSolidTilemapDoesNotCollide(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	w.Gravity = engmath.Vec2{0, -900}
	tm := NewTilemap("atlas", 16, 16, 3, 3, 4, 4)
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			tm.SetTile(col, row, 0)
		}
	}
	w.SetTilemap(tm)
	box := NewGameObject("box", engmath.Vec2{20, 200}, engmath.Vec2{20, 20})
	box.Solid, box.Gravity = true, true
	w.Add(box)

	for i := 0; i < 300; i++ {
		w.Update(1.0 / 60.0)
	}
	if got := box.Transform.Position.Y(); math.Abs(float64(got)) > 1 {
		t.Fatalf("box Y = %v, want it to fall through the visual-only tilemap to 0", got)
	}
}

func TestSolidTilemapInSecondLayerStopsBody(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	w.Gravity = engmath.Vec2{0, -900}
	back := NewTilemap("back", 16, 16, 4, 4, 4, 4)
	floor := NewTilemap("floor", 16, 16, 4, 4, 4, 4)
	floor.Solid = true
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			floor.SetTile(col, row, 0)
		}
	}
	w.Tilemaps = []*Tilemap{back, floor}
	box := NewGameObject("box", engmath.Vec2{20, 200}, engmath.Vec2{20, 20})
	box.Solid, box.Gravity = true, true
	w.Add(box)

	for i := 0; i < 300; i++ {
		w.Update(1.0 / 60.0)
	}
	if got := box.Transform.Position.Y(); math.Abs(float64(got-48)) > 1 {
		t.Fatalf("box Y = %v, want 48 (resting on the second layer)", got)
	}
}

func TestSlopeSurfaceAt(t *testing.T) {
	tm := NewTilemap("atlas", 16, 16, 4, 4, 4, 4)
	tm.Slope = 1
	tm.SetTile(0, 0, 0)
	cases := []struct {
		x    float32
		want float32
	}{
		{0, 0}, {8, 8}, {16, 16},
	}
	for _, tc := range cases {
		got, ok := tm.SlopeSurfaceAt(0, 0, tc.x)
		if !ok || math.Abs(float64(got-tc.want)) > 0.01 {
			t.Fatalf("right slope at %v = %v, %v; want %v", tc.x, got, ok, tc.want)
		}
	}
	tm.Slope = -1
	for _, tc := range cases {
		got, ok := tm.SlopeSurfaceAt(0, 0, tc.x)
		want := 16 - tc.want
		if !ok || math.Abs(float64(got-want)) > 0.01 {
			t.Fatalf("left slope at %v = %v, %v; want %v", tc.x, got, ok, want)
		}
	}
	if _, ok := tm.SlopeSurfaceAt(3, 3, 8); ok {
		t.Fatal("empty slope cell reported a surface")
	}
}

func TestSlopeLayerLandsBox(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	w.Gravity = engmath.Vec2{0, -900}
	tm := NewTilemap("atlas", 16, 16, 4, 4, 4, 4)
	tm.Solid = true
	tm.Slope = 1
	for i := 0; i < 4; i++ {
		tm.SetTile(i, i, 0)
	}
	w.SetTilemap(tm)

	box := NewGameObject("box", engmath.Vec2{20, 300}, engmath.Vec2{8, 8})
	box.Solid, box.Gravity = true, true
	w.Add(box)
	for i := 0; i < 300; i++ {
		w.Update(1.0 / 60.0)
	}
	if got := box.Transform.Position.Y(); math.Abs(float64(got-24)) > 1 {
		t.Fatalf("box Y = %v, want it resting on the slope at 24", got)
	}
}

func TestSlopeLayerPassesFromBelow(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	tm := NewTilemap("atlas", 16, 16, 4, 4, 4, 4)
	tm.Solid = true
	tm.Slope = 1
	for i := 0; i < 4; i++ {
		tm.SetTile(i, i, 0)
	}
	w.SetTilemap(tm)

	box := NewGameObject("box", engmath.Vec2{20, -40}, engmath.Vec2{8, 8})
	box.Solid = true
	box.Velocity = engmath.Vec2{0, 400}
	w.Add(box)
	for i := 0; i < 30; i++ {
		w.Update(1.0 / 60.0)
	}
	if box.Transform.Position.Y() <= 40 {
		t.Fatalf("box Y = %v, want it to pass through the slope from below", box.Transform.Position.Y())
	}
}

func TestOneWayTilemapLayer(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	w.Gravity = engmath.Vec2{0, -900}
	tm := NewTilemap("atlas", 16, 16, 6, 1, 4, 4)
	tm.Y = 100
	tm.Solid = true
	tm.OneWay = true
	for col := 0; col < 6; col++ {
		tm.SetTile(col, 0, 0)
	}
	w.SetTilemap(tm)

	drop := NewGameObject("drop", engmath.Vec2{40, 300}, engmath.Vec2{20, 20})
	drop.Solid, drop.Gravity = true, true
	w.Add(drop)
	for i := 0; i < 300; i++ {
		w.Update(1.0 / 60.0)
	}
	if got := drop.Transform.Position.Y(); math.Abs(float64(got-116)) > 1 {
		t.Fatalf("drop Y = %v, want it resting on the one-way tilemap at 116", got)
	}

	jump := NewGameObject("jump", engmath.Vec2{40, 20}, engmath.Vec2{20, 20})
	jump.Solid = true
	jump.Velocity = engmath.Vec2{0, 400}
	w.Add(jump)
	for i := 0; i < 40; i++ {
		w.Update(1.0 / 60.0)
	}
	if jump.Transform.Position.Y() <= 116 {
		t.Fatalf("jump Y = %v, want it to pass through the one-way layer", jump.Transform.Position.Y())
	}

	side := NewGameObject("side", engmath.Vec2{80, 100}, engmath.Vec2{20, 20})
	side.Solid = true
	side.Velocity = engmath.Vec2{-200, 0}
	w.Add(side)
	for i := 0; i < 10; i++ {
		w.Update(1.0 / 60.0)
	}
	if side.Transform.Position.X() >= 75 {
		t.Fatalf("side X = %v, want it to pass through horizontally", side.Transform.Position.X())
	}
}

func TestOneWayMultiRowPassesFromSideAndBelow(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	tm := NewTilemap("atlas", 16, 16, 10, 3, 4, 4)
	tm.Y = 100
	tm.Solid = true
	tm.OneWay = true
	for row := 0; row < 3; row++ {
		for col := 0; col < 10; col++ {
			tm.SetTile(col, row, 0)
		}
	}
	w.SetTilemap(tm)

	// The box is level with the platform's lower rows: it must slide through.
	side := NewGameObject("side", engmath.Vec2{20, 120}, engmath.Vec2{20, 20})
	side.Solid = true
	side.Velocity = engmath.Vec2{200, 0}
	w.Add(side)
	for i := 0; i < 20; i++ {
		w.Update(1.0 / 60.0)
	}
	if side.Transform.Position.X() < 60 {
		t.Fatalf("side X = %v, want it to pass through the 3-row one-way layer", side.Transform.Position.X())
	}

	// A mover from below must pass through as well.
	up := NewGameObject("up", engmath.Vec2{200, 60}, engmath.Vec2{20, 20})
	up.Solid = true
	up.Velocity = engmath.Vec2{0, 300}
	w.Add(up)
	for i := 0; i < 30; i++ {
		w.Update(1.0 / 60.0)
	}
	if up.Transform.Position.Y() <= 148 {
		t.Fatalf("up Y = %v, want it to pass through the 3-row one-way layer", up.Transform.Position.Y())
	}
}

func TestLandingBounceIsTiny(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	w.Gravity = engmath.Vec2{0, -900}
	tm := NewTilemap("atlas", 16, 16, 10, 1, 4, 4)
	tm.Y = 100
	tm.Solid = true
	for col := 0; col < 10; col++ {
		tm.SetTile(col, 0, 0)
	}
	w.SetTilemap(tm)

	box := NewGameObject("box", engmath.Vec2{40, 300}, engmath.Vec2{20, 20})
	box.Solid, box.Gravity = true, true
	w.Add(box)

	const restY = 116
	var maxUp, peak float32
	touched := false
	for i := 0; i < 600; i++ {
		w.Update(1.0 / 120.0)
		y := box.Transform.Position.Y()
		if !touched && y <= restY+0.5 {
			touched = true
			peak = y
		}
		if touched && y > peak {
			peak = y
		}
		if v := box.Velocity.Y(); v > maxUp {
			maxUp = v
		}
	}
	if !touched {
		t.Fatal("box never landed")
	}
	if maxUp <= 0 {
		t.Fatal("landing has no rebound at all")
	}
	if maxUp > 70 {
		t.Fatalf("landing rebound = %v px/s, want a tiny bounce", maxUp)
	}
	if peak-restY > 4 {
		t.Fatalf("box bounced %v px above the floor, want at most 4", peak-restY)
	}
	if math.Abs(float64(box.Transform.Position.Y()-restY)) > 1 {
		t.Fatalf("box Y = %v, want it settled at %v", box.Transform.Position.Y(), restY)
	}
}

func TestOneWayPlatformLandsFromAbove(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	w.Gravity = engmath.Vec2{0, -900}
	platform := NewGameObject("platform", engmath.Vec2{0, 100}, engmath.Vec2{200, 10})
	platform.Solid, platform.Static, platform.OneWay = true, true, true
	box := NewGameObject("box", engmath.Vec2{50, 200}, engmath.Vec2{20, 20})
	box.Solid, box.Gravity = true, true
	w.Add(platform)
	w.Add(box)

	for i := 0; i < 300; i++ {
		w.Update(1.0 / 60.0)
	}
	if got := box.Transform.Position.Y(); math.Abs(float64(got-110)) > 1 {
		t.Fatalf("box Y = %v, want it resting on top at 110", got)
	}

	// A mover at the platform's height must pass through from the side.
	box.Transform.Position = engmath.Vec2{250, 105}
	box.Velocity = engmath.Vec2{-140, 0}
	box.Gravity = false
	for i := 0; i < 60; i++ {
		w.Update(1.0 / 60.0)
	}
	if box.Transform.Position.X() > 150 {
		t.Fatalf("one-way platform blocked a side pass: %v", box.Transform.Position)
	}
}

func TestCustomColliderOffsetsCollision(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	wall := NewGameObject("wall", engmath.Vec2{0, 0}, engmath.Vec2{10, 10})
	wall.Solid, wall.Static = true, true
	wall.Collider = &Collider{OffsetX: 100, W: 10, H: 10}
	box := NewGameObject("box", engmath.Vec2{105, 0}, engmath.Vec2{10, 10})
	box.Solid = true
	w.Add(wall)
	w.Add(box)

	w.Update(1.0 / 60.0)
	if wall.Transform.Position != (engmath.Vec2{0, 0}) {
		t.Fatalf("static wall moved: %v", wall.Transform.Position)
	}
	if box.Transform.Position.X() != 110 {
		t.Fatalf("box X = %v, want it pushed to 110 by the offset collider", box.Transform.Position.X())
	}
}

func TestWorldGravityMovesOnlyDynamicObjects(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	w.Gravity = engmath.Vec2{0, -200}

	falling := NewGameObject("falling", engmath.Vec2{100, 500}, engmath.Vec2{10, 10})
	falling.Gravity = true
	idle := NewGameObject("idle", engmath.Vec2{200, 100}, engmath.Vec2{10, 10})
	frozen := NewGameObject("frozen", engmath.Vec2{300, 100}, engmath.Vec2{10, 10})
	frozen.Gravity = true
	frozen.Static = true
	w.Add(falling)
	w.Add(idle)
	w.Add(frozen)

	w.Update(0.5)

	if falling.Velocity.Y() != -100 || falling.Transform.Position.Y() != 450 {
		t.Fatalf("falling = velocity %v position %v, want -100 and 450",
			falling.Velocity, falling.Transform.Position)
	}
	if idle.Velocity != (engmath.Vec2{}) || idle.Transform.Position.Y() != 100 {
		t.Fatalf("idle object moved: velocity %v position %v", idle.Velocity, idle.Transform.Position)
	}
	if frozen.Transform.Position.Y() != 100 {
		t.Fatalf("static object moved: %v", frozen.Transform.Position)
	}
}

func TestWorldGravityRestsOnStaticPlatform(t *testing.T) {
	w := NewWorld()
	w.SetBounds(1000, 1000)
	w.Gravity = engmath.Vec2{0, -900}

	platform := NewGameObject("ground", engmath.Vec2{0, 100}, engmath.Vec2{400, 20})
	platform.Solid, platform.Static = true, true
	box := NewGameObject("box", engmath.Vec2{150, 300}, engmath.Vec2{20, 20})
	box.Solid, box.Gravity = true, true
	w.Add(platform)
	w.Add(box)

	for i := 0; i < 600; i++ {
		w.Update(1.0 / 120.0)
	}

	if platform.Transform.Position != (engmath.Vec2{0, 100}) {
		t.Fatalf("static platform moved: %v", platform.Transform.Position)
	}
	if got := box.Transform.Position.Y(); got < 119 || got > 121 {
		t.Fatalf("box Y = %v, want it resting at 120", got)
	}
	if math.Abs(float64(box.Velocity.Y())) > 1 {
		t.Fatalf("box still moving: %v", box.Velocity)
	}
}

func TestWorldVelocityAndBounce(t *testing.T) {
	w := NewWorld()
	w.SetBounds(100, 100)
	obj := NewGameObject("box", engmath.Vec2{0, 0}, engmath.Vec2{10, 10})
	obj.Velocity = engmath.Vec2{50, 10}
	w.Add(obj)

	w.Update(1)
	if obj.Transform.Position != (engmath.Vec2{50, 10}) {
		t.Fatalf("position = %v, want (50,10)", obj.Transform.Position)
	}
	w.Update(2) // 50 + 100 -> clamp to 90, bounce
	if obj.Transform.Position.X() != 90 || obj.Velocity.X() >= 0 {
		t.Fatalf("after bounce position=%v velocity=%v", obj.Transform.Position, obj.Velocity)
	}
	if obj.Transform.Position.Y()+obj.Transform.Scale.Y() > 100 {
		t.Fatalf("object left the bounds: %v", obj.Transform.Position)
	}
}
