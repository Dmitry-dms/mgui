// Package demo builds the small platformer level shared by the editor and the
// standalone player. It keeps the sample content in one place so both entry
// points show exactly the same scene.
package demo

import (
	engmath "github.com/Dmitry-dms/mgui/engine/math"
	"github.com/Dmitry-dms/mgui/engine/scene"
)

// Asset is one logical texture key and its path below engine/assets.
type Asset struct {
	Key  string
	Path string
}

// Assets lists every texture shipped with the built-in levels.
func Assets() []Asset {
	assets := []Asset{
		{Key: "mario", Path: "images/mario.png"},
		{Key: "goomba", Path: "images/goomba.png"},
		{Key: "blend1", Path: "images/blend1.png"},
		{Key: "blend2", Path: "images/blend2.png"},
		{Key: "spritesheet", Path: "images/spritesheet.png"},
		{Key: "decorations", Path: "images/decorations.png"},
	}
	return append(assets, SunnyLandAssets()...)
}

// NewWorld builds the demo level: a player, one patrolling enemy, two
// platforms (the first is one-way), three coins, a goal and an animated
// sprite-sheet spinner.
func NewWorld() *scene.World {
	world := scene.NewWorld()
	world.SetBounds(800, 450)
	world.Gravity = engmath.Vec2{0, -900}

	// The 224x32 sheet is a 14x2 grid of 16x16 frames: the top row is Mario,
	// the bottom row is a recolourable enemy reel.
	player := scene.NewGameObject("Mario", engmath.Vec2{60, 32}, engmath.Vec2{96, 96})
	player.Sprite = scene.NewSprite("spritesheet")
	player.Sprite.UV = [4]float32{0, 0.5, 1.0 / 14, 0}
	player.Solid = true
	player.Gravity = true
	player.Player = true
	player.Animation = &scene.Animation{
		Frames: 14,
		Rows:   2,
		Row:    0,
		FPS:    10,
		Loop:   true,
		States: true,
		Idle:   scene.Clip{Row: 0, First: 0, Count: 1},
		Run:    scene.Clip{Row: 0, First: 1, Count: 6},
		Jump:   scene.Clip{Row: 0, First: 4, Count: 1},
		Fall:   scene.Clip{Row: 0, First: 13, Count: 1},
	}
	world.Add(player)

	goomba := scene.NewGameObject("Goomba", engmath.Vec2{260, 32}, engmath.Vec2{96, 96})
	goomba.Sprite = scene.NewSprite("goomba")
	goomba.Solid = true
	goomba.Gravity = true
	goomba.Patrol = &scene.PatrolData{MinX: 220, MaxX: 380, Speed: 60, Dir: 1}
	world.Add(goomba)

	// A group shows the hierarchy: moving it moves both actors.
	actors := scene.NewGameObject("Actors", engmath.Vec2{80, 80}, engmath.Vec2{400, 250})
	world.Add(actors)
	world.SetParent(player, actors)
	world.SetParent(goomba, actors)

	addPlatform := func(x, y, w, h float32, oneWay bool) {
		platform := scene.NewGameObject("Platform", engmath.Vec2{x, y}, engmath.Vec2{w, h})
		platform.Sprite = scene.NewSprite("")
		if oneWay {
			platform.Sprite.Color = engmath.Vec4{0.85, 0.7, 0.3, 1}
		} else {
			platform.Sprite.Color = engmath.Vec4{0.55, 0.58, 0.62, 1}
		}
		platform.Solid = true
		platform.Static = true
		platform.OneWay = oneWay
		world.Add(platform)
	}
	addPlatform(250, 110, 150, 16, true)
	addPlatform(470, 150, 150, 16, false)

	addCoin := func(x, y float32) {
		coin := scene.NewGameObject("Coin", engmath.Vec2{x, y}, engmath.Vec2{24, 24})
		coin.Sprite = scene.NewSprite("")
		coin.Sprite.Color = engmath.Vec4{1, 0.85, 0.2, 1}
		coin.Trigger = "coin"
		coin.Static = true
		world.Add(coin)
	}
	addCoin(290, 160)
	addCoin(510, 200)
	addCoin(680, 60)

	goal := scene.NewGameObject("Goal", engmath.Vec2{740, 32}, engmath.Vec2{48, 120})
	goal.Sprite = scene.NewSprite("")
	goal.Sprite.Color = engmath.Vec4{0.3, 0.95, 0.5, 1}
	goal.Trigger = "goal"
	goal.Static = true
	world.Add(goal)

	// A floating reel on the sheet's bottom row: 14 frames of 16x16.
	reel := scene.NewGameObject("Reel", engmath.Vec2{560, 260}, engmath.Vec2{64, 64})
	reel.Sprite = scene.NewSprite("spritesheet")
	reel.Sprite.UV = [4]float32{0, 1, 1.0 / 14, 0.5}
	reel.Animation = &scene.Animation{Frames: 14, Rows: 2, Row: 1, FPS: 8, Loop: true}
	reel.Static = true
	world.Add(reel)

	// Layer 0 is a decorative brick ceiling, layer 1 is the solid floor.
	back := scene.NewTilemap("decorations", 16, 16, 50, 28, 7, 12)
	back.Locked = true
	for col := 0; col < back.Cols; col++ {
		back.SetTile(col, 26, 5)
		back.SetTile(col, 27, 5)
	}

	tiles := scene.NewTilemap("decorations", 16, 16, 50, 28, 7, 12)
	tiles.Solid = true
	for col := 0; col < tiles.Cols; col++ {
		tiles.SetTile(col, 0, 5)  // brown bricks (atlas row 0, col 5)
		tiles.SetTile(col, 1, 36) // green grass (atlas row 5, col 1)
	}

	// Layer 2 is a one-way floating platform autotiled from the 3x3 green
	// block centered on tile 71.
	const autoCenter = 71
	platforms := scene.NewTilemap("decorations", 16, 16, 50, 28, 7, 12)
	platforms.Solid = true
	platforms.OneWay = true
	for row := 12; row <= 13; row++ {
		for col := 40; col <= 43; col++ {
			platforms.SetTile(col, row, autoCenter)
		}
	}
	for row := 12; row <= 13; row++ {
		for col := 40; col <= 43; col++ {
			platforms.Autotile3x3At(col, row, autoCenter)
		}
	}
	// Layer 3 is a 45-degree green ramp rising to the right from the floor.
	slopes := scene.NewTilemap("decorations", 16, 16, 50, 28, 7, 12)
	slopes.Solid = true
	slopes.Slope = 1
	for i := 0; i < 4; i++ {
		slopes.SetTile(10+i, 2+i, 36)
	}
	world.Tilemaps = []*scene.Tilemap{back, tiles, platforms, slopes}

	return world
}
