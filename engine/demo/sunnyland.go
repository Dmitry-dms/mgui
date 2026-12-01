// Sunny Land level built from the public-domain pixel-art pack by Luis Zuno
// (@ansimuz). The pack ships individual frames and ready-made sheets; this
// file combines the player and frog sheets into multi-row atlases and lays out
// one complete platformer level with ground, one-way platforms, hazards,
// collectibles and a goal.
package demo

import (
	engmath "github.com/Dmitry-dms/mgui/engine/math"
	"github.com/Dmitry-dms/mgui/engine/scene"
)

// Texture keys used by NewSunnyLandWorld. All files live in engine/assets/images.
const (
	SunnyLandTileset      = "sl_tileset"
	SunnyLandBack         = "sl_back"
	SunnyLandPlayer       = "sl_player"
	SunnyLandFrog         = "sl_frog"
	SunnyLandOpossum      = "sl_opossum"
	SunnyLandGem          = "sl_gem"
	SunnyLandCherry       = "sl_cherry"
	SunnyLandSpikes       = "sl_spikes"
	SunnyLandEagle        = "sl_eagle"
	SunnyLandEnemyDeath   = "sl_enemy_death"
	SunnyLandItemFeedback = "sl_item_feedback"
	SunnyLandTree         = "sl_tree"
	SunnyLandHouse        = "sl_house"
	SunnyLandSign         = "sl_sign"
	SunnyLandCrate        = "sl_crate"
	SunnyLandBush         = "sl_bush"
	SunnyLandRock         = "sl_rock"
	SunnyLandDoor         = "sl_door"
	SunnyLandDoorOpen     = "sl_door_open"
)

// Tile indices in the 25x23 Sunny Land tileset.
const (
	slGrassLeft  = 26
	slGrassMid   = 28
	slGrassRight = 30
	slDirt       = 76
	slPlant      = 184
	slPlantAlt   = 186
	slBushTile   = 176
	slLadderTile = 257
)

const (
	slTileSize  = 16
	slCols      = 150
	slRows      = 36
	slWorldW    = slCols * slTileSize
	slWorldH    = slRows * slTileSize
	slAtlasCols = 25
	slAtlasRows = 23
)

// SunnyLandAssets lists every texture the level references. Keys match the file
// names below engine/assets/images (without the extension).
func SunnyLandAssets() []Asset {
	return []Asset{
		{Key: SunnyLandTileset, Path: "images/sl_tileset.png"},
		{Key: SunnyLandBack, Path: "images/sl_back.png"},
		{Key: SunnyLandPlayer, Path: "images/sl_player.png"},
		{Key: SunnyLandFrog, Path: "images/sl_frog.png"},
		{Key: SunnyLandOpossum, Path: "images/sl_opossum.png"},
		{Key: SunnyLandGem, Path: "images/sl_gem.png"},
		{Key: SunnyLandCherry, Path: "images/sl_cherry.png"},
		{Key: SunnyLandSpikes, Path: "images/sl_spikes.png"},
		{Key: SunnyLandEagle, Path: "images/sl_eagle.png"},
		{Key: SunnyLandEnemyDeath, Path: "images/sl_enemy_death.png"},
		{Key: SunnyLandItemFeedback, Path: "images/sl_item_feedback.png"},
		{Key: SunnyLandTree, Path: "images/sl_tree.png"},
		{Key: SunnyLandHouse, Path: "images/sl_house.png"},
		{Key: SunnyLandSign, Path: "images/sl_sign.png"},
		{Key: SunnyLandCrate, Path: "images/sl_crate.png"},
		{Key: SunnyLandBush, Path: "images/sl_bush.png"},
		{Key: SunnyLandRock, Path: "images/sl_rock.png"},
		{Key: SunnyLandDoor, Path: "images/sl_door.png"},
		{Key: SunnyLandDoorOpen, Path: "images/sl_door_open.png"},
	}
}

// NewSunnyLandWorld builds the 2400x576 Sunny Land level. Ground segments are
// separated by spike pits; grass platforms are one-way so the player can jump
// through them; gems, cherries, patrolling animals and a door goal finish the
// layout.
func NewSunnyLandWorld() *scene.World {
	world := scene.NewWorld()
	world.SetBounds(slWorldW, slWorldH)
	world.Gravity = engmath.Vec2{0, -900}
	world.Game = scene.GameSettings{PlayerSpeed: 230, JumpSpeed: 480}

	addBackground(world)

	ground := scene.NewTilemap(SunnyLandTileset, slTileSize, slTileSize,
		slCols, slRows, slAtlasCols, slAtlasRows)
	ground.Solid = true
	for _, segment := range [][2]int{{0, 24}, {28, 68}, {73, 117}, {122, 149}} {
		fillGround(ground, segment[0], segment[1])
	}

	decor := scene.NewTilemap(SunnyLandTileset, slTileSize, slTileSize,
		slCols, slRows, slAtlasCols, slAtlasRows)
	for i, col := range []int{3, 9, 15, 31, 39, 57, 64, 80, 94, 101, 110, 128, 140, 147} {
		tile := slPlant
		if i%2 == 1 {
			tile = slPlantAlt
		}
		decor.SetTile(col, 2, tile)
	}
	decor.SetTile(21, 2, slBushTile)
	decor.SetTile(86, 2, slBushTile)
	decor.SetTile(133, 2, slBushTile)

	platforms := scene.NewTilemap(SunnyLandTileset, slTileSize, slTileSize,
		slCols, slRows, slAtlasCols, slAtlasRows)
	platforms.Solid = true
	platforms.OneWay = true
	type platform struct {
		col, topRow, width int
	}
	for _, p := range []platform{
		{31, 6, 8},   // top 112
		{42, 9, 6},   // top 160
		{52, 13, 6},  // top 224
		{61, 8, 7},   // top 144
		{77, 7, 7},   // top 128
		{88, 10, 8},  // top 176
		{100, 14, 6}, // top 240
		{108, 9, 7},  // top 160
		{126, 6, 8},  // top 112
		{137, 10, 6}, // top 176
	} {
		addGrassPlatform(platforms, p.col, p.topRow, p.width)
	}

	ladders := scene.NewTilemap(SunnyLandTileset, slTileSize, slTileSize,
		slCols, slRows, slAtlasCols, slAtlasRows)
	addLadder(ladders, 90, 2, 11)
	addLadder(ladders, 130, 2, 7)
	world.Tilemaps = []*scene.Tilemap{ground, decor, platforms, ladders}
	addLadderZone(world, 1432, 32, 32, 160)
	addLadderZone(world, 2072, 32, 32, 96)

	addProps(world)

	// Hazards in the three pits and under a few ground clusters.
	for _, pit := range []struct {
		x, tiles int
	}{{25, 3}, {69, 4}, {118, 4}} {
		x := float32(pit.x * slTileSize)
		width := float32(pit.tiles * slTileSize)
		addSpikes(world, x, 0, pit.tiles)
		// The visible spikes are thin; this invisible volume still kills a
		// player that catches the pit edge above them.
		addPitHazard(world, x, width)
	}
	addSpikes(world, 560, 32, 2)
	addSpikes(world, 1000, 32, 2)
	addSpikes(world, 1500, 32, 2)
	addSpikes(world, 2200, 32, 2)

	// Enemies patrol the ground and the wider platforms.
	addOpossum(world, 300, 32, 270, 350, 45)
	addFrog(world, 520, 112, 505, 600, 30)
	addOpossum(world, 760, 32, 700, 1000, 55)
	addFrog(world, 1000, 144, 990, 1055, 35)
	addOpossum(world, 1450, 32, 1300, 1700, 55)
	addFrog(world, 1750, 160, 1740, 1800, 30)
	addOpossum(world, 2100, 32, 2010, 2250, 60)

	// Gems above the ground, platforms and pits.
	for _, g := range [][2]float32{
		{200, 40}, {230, 40}, {260, 40},
		{406, 72}, {424, 72}, {442, 72},
		{530, 120}, {560, 120}, {590, 120},
		{700, 168}, {730, 168},
		{860, 232}, {890, 232},
		{1000, 152}, {1030, 152}, {1060, 152},
		{1112, 88}, {1136, 88}, {1160, 88},
		{1220, 40}, {1250, 40},
		{1260, 136}, {1290, 136}, {1320, 136},
		{1430, 184}, {1460, 184}, {1490, 184},
		{1620, 248}, {1650, 248},
		{1750, 168}, {1780, 168}, {1810, 168},
		{1896, 88}, {1920, 88}, {1944, 88},
		{2020, 40}, {2050, 40},
		{2050, 120}, {2080, 120}, {2110, 120},
		{2220, 184}, {2250, 184},
	} {
		addGem(world, g[0], g[1])
	}
	addCherry(world, 900, 282)
	addCherry(world, 1660, 300)
	addCherry(world, 2140, 72)

	addGoal(world, 2330, 32)
	addProp(world, "DoorFrame", SunnyLandDoorOpen, 2366, 32, 32, 48, -1, false)
	addEagle(world, 1120, 230, 980, 1240, 50)
	addSunnyPlayer(world, 128, 32)

	return world
}

// addSunnyPlayer places the fox with the complete state animation set.
func addSunnyPlayer(world *scene.World, x, y float32) *scene.GameObject {
	player := scene.NewGameObject("Player", engmath.Vec2{x, y}, engmath.Vec2{33, 32})
	player.Sprite = scene.NewSprite(SunnyLandPlayer)
	player.Sprite.Z = 2
	player.Collider = &scene.Collider{OffsetX: 4, OffsetY: 0, W: 25, H: 30}
	player.Solid = true
	player.Gravity = true
	player.Player = true
	player.Animation = &scene.Animation{
		Frames: 6,
		Rows:   6,
		FPS:    10,
		Loop:   true,
		States: true,
		Idle:   scene.Clip{Row: 0, First: 0, Count: 4},
		Run:    scene.Clip{Row: 1, First: 0, Count: 6},
		Jump:   scene.Clip{Row: 2, First: 0, Count: 1},
		Fall:   scene.Clip{Row: 2, First: 1, Count: 1},
		Crouch: scene.Clip{Row: 3, First: 0, Count: 2},
		Climb:  scene.Clip{Row: 4, First: 0, Count: 3},
		Hurt:   scene.Clip{Row: 5, First: 0, Count: 2},
	}
	world.Add(player)
	return player
}

// addBackground paints a flat sky and tiles the 384x150 cloud/sea band just
// above the ground, so the horizon sits near the floor instead of flooding the
// play area with water. Negative Z sprites are emitted before tile layers by
// render2d.Renderer.
func addBackground(world *scene.World) {
	base := scene.NewGameObject("Sky", engmath.Vec2{0, 0}, engmath.Vec2{slWorldW, slWorldH})
	base.Sprite = scene.NewSprite("")
	base.Sprite.Color = engmath.Vec4{71.0 / 255.0, 243.0 / 255.0, 1, 1}
	base.Sprite.Z = -20
	base.Static = true
	world.Add(base)

	for i := 0; i < 4; i++ {
		sky := scene.NewGameObject("Clouds", engmath.Vec2{float32(i * 600), 32}, engmath.Vec2{600, slWorldH - 32})
		sky.Sprite = scene.NewSprite(SunnyLandBack)
		sky.Sprite.Z = -10
		sky.Static = true
		world.Add(sky)
	}
}

// addBackgroundTint washes the sky, clouds and sea without touching the
// foreground tile layers. Alpha zero is a no-op.
func addBackgroundTint(world *scene.World, color engmath.Vec4) {
	if world == nil || color.W() <= 0 {
		return
	}
	tint := scene.NewGameObject("Dusk", engmath.Vec2{0, 0}, engmath.Vec2{slWorldW, slWorldH})
	tint.Sprite = scene.NewSprite("")
	tint.Sprite.Color = color
	tint.Sprite.Z = -5
	tint.Static = true
	world.Add(tint)
}

// fillGround writes two rows: grass on top and dirt below.
func fillGround(tm *scene.Tilemap, fromCol, toCol int) {
	if tm == nil || toCol < fromCol {
		return
	}
	count := toCol - fromCol + 1
	for i := 0; i < count; i++ {
		col := fromCol + i
		top := slGrassMid
		switch {
		case count == 1:
			top = slGrassMid
		case i == 0:
			top = slGrassLeft
		case i == count-1:
			top = slGrassRight
		}
		tm.SetTile(col, 1, top)
		tm.SetTile(col, 0, slDirt)
	}
}

// addGrassPlatform writes a floating platform (grass + two dirt rows) whose
// top surface is (topRow+1)*TileSize.
func addGrassPlatform(tm *scene.Tilemap, col, topRow, width int) {
	if tm == nil || width <= 0 {
		return
	}
	for i := 0; i < width; i++ {
		top := slGrassMid
		switch {
		case width == 1:
			top = slGrassMid
		case i == 0:
			top = slGrassLeft
		case i == width-1:
			top = slGrassRight
		}
		tm.SetTile(col+i, topRow, top)
		tm.SetTile(col+i, topRow-1, slDirt)
		if topRow-2 >= 0 {
			tm.SetTile(col+i, topRow-2, slDirt)
		}
	}
}

// addLadder writes a vertical ladder strip into a non-solid visual layer.
func addLadder(tm *scene.Tilemap, col, fromRow, toRow int) {
	if tm == nil {
		return
	}
	for row := fromRow; row <= toRow; row++ {
		tm.SetTile(col, row, slLadderTile)
	}
}

// addLadderZone marks the invisible climb volume behind a ladder strip.
func addLadderZone(world *scene.World, x, y, w, h float32) {
	obj := scene.NewGameObject("Ladder", engmath.Vec2{x, y}, engmath.Vec2{w, h})
	obj.Ladder = true
	obj.Static = true
	world.Add(obj)
}

func addProp(world *scene.World, name, texture string, x, y, w, h float32, z int, solid bool) {
	obj := scene.NewGameObject(name, engmath.Vec2{x, y}, engmath.Vec2{w, h})
	obj.Sprite = scene.NewSprite(texture)
	obj.Sprite.Z = z
	obj.Static = true
	obj.Solid = solid
	world.Add(obj)
}

func addProps(world *scene.World) {
	addProp(world, "House", SunnyLandHouse, 24, 32, 87, 108, -1, false)
	addProp(world, "Sign", SunnyLandSign, 378, 32, 18, 20, -1, false)
	addProp(world, "BushStart", SunnyLandBush, 470, 32, 46, 28, -1, false)
	addProp(world, "Rock", SunnyLandRock, 640, 32, 28, 15, -1, false)
	addProp(world, "TreeMid", SunnyLandTree, 900, 32, 105, 93, -1, false)
	addProp(world, "BushMid", SunnyLandBush, 980, 32, 46, 28, -1, false)
	addProp(world, "TreeFar", SunnyLandTree, 1240, 32, 105, 93, -1, false)
	addProp(world, "RockFar", SunnyLandRock, 1550, 32, 28, 15, -1, false)
	addProp(world, "Crate", SunnyLandCrate, 1760, 32, 32, 32, 1, true)
	addProp(world, "BushEnd", SunnyLandBush, 2000, 32, 46, 28, -1, false)
	addProp(world, "TreeEnd", SunnyLandTree, 2080, 32, 105, 93, -1, false)
	addProp(world, "RockEnd", SunnyLandRock, 2180, 32, 28, 15, -1, false)
}

// addPitHazard fills a pit with an invisible hazard volume up to just below
// the ground surface.
func addPitHazard(world *scene.World, x, width float32) {
	obj := scene.NewGameObject("PitHazard", engmath.Vec2{x, 0}, engmath.Vec2{width, 24})
	obj.Trigger = "hazard"
	obj.Static = true
	world.Add(obj)
}

func addSpikes(world *scene.World, x, y float32, tiles int) {
	for i := 0; i < tiles; i++ {
		obj := scene.NewGameObject("Spikes", engmath.Vec2{x + float32(i*slTileSize), y},
			engmath.Vec2{slTileSize, 10})
		obj.Sprite = scene.NewSprite(SunnyLandSpikes)
		obj.Trigger = "hazard"
		obj.Static = true
		world.Add(obj)
	}
}

// addEagle places a flying enemy that patrols horizontally and bobs vertically.
func addEagle(world *scene.World, x, y, minX, maxX, speed float32) {
	obj := scene.NewGameObject("Eagle", engmath.Vec2{x, y}, engmath.Vec2{40, 41})
	obj.Sprite = scene.NewSprite(SunnyLandEagle)
	obj.Sprite.FacesLeft = true
	obj.Sprite.Z = 1
	obj.Collider = &scene.Collider{OffsetX: 4, OffsetY: 8, W: 32, H: 24}
	obj.Gravity = false
	obj.Fly = true
	obj.Trigger = "damage"
	obj.Effect = SunnyLandEnemyDeath
	obj.Patrol = &scene.PatrolData{MinX: minX, MaxX: maxX, Speed: speed, Dir: 1}
	obj.Animation = &scene.Animation{Frames: 4, FPS: 8, Loop: true}
	world.Add(obj)
}

func addOpossum(world *scene.World, x, y, minX, maxX, speed float32) {
	obj := scene.NewGameObject("Opossum", engmath.Vec2{x, y}, engmath.Vec2{36, 28})
	obj.Sprite = scene.NewSprite(SunnyLandOpossum)
	obj.Sprite.FacesLeft = true
	obj.Sprite.Z = 1
	obj.Collider = &scene.Collider{OffsetX: 2, OffsetY: 0, W: 32, H: 26}
	obj.Solid = true
	obj.Gravity = true
	obj.Trigger = "damage"
	obj.Effect = SunnyLandEnemyDeath
	obj.Patrol = &scene.PatrolData{MinX: minX, MaxX: maxX, Speed: speed, Dir: 1}
	obj.Animation = &scene.Animation{Frames: 6, Rows: 1, FPS: 8, Loop: true}
	world.Add(obj)
}

func addFrog(world *scene.World, x, y, minX, maxX, speed float32) {
	obj := scene.NewGameObject("Frog", engmath.Vec2{x, y}, engmath.Vec2{35, 32})
	obj.Sprite = scene.NewSprite(SunnyLandFrog)
	obj.Sprite.FacesLeft = true
	obj.Sprite.Z = 1
	obj.Collider = &scene.Collider{OffsetX: 4, OffsetY: 0, W: 27, H: 30}
	obj.Solid = true
	obj.Gravity = true
	obj.Trigger = "damage"
	obj.Effect = SunnyLandEnemyDeath
	obj.Patrol = &scene.PatrolData{MinX: minX, MaxX: maxX, Speed: speed, Dir: 1}
	obj.Animation = &scene.Animation{Frames: 4, Rows: 2, FPS: 8, Loop: true}
	world.Add(obj)
}

func addGem(world *scene.World, x, y float32) {
	obj := scene.NewGameObject("Gem", engmath.Vec2{x, y}, engmath.Vec2{20, 18})
	obj.Sprite = scene.NewSprite(SunnyLandGem)
	obj.Sprite.Z = 1
	obj.Trigger = "coin"
	obj.Effect = SunnyLandItemFeedback
	obj.Static = true
	obj.Animation = &scene.Animation{Frames: 5, FPS: 8, Loop: true}
	world.Add(obj)
}

func addCherry(world *scene.World, x, y float32) {
	obj := scene.NewGameObject("Cherry", engmath.Vec2{x, y}, engmath.Vec2{24, 28})
	obj.Sprite = scene.NewSprite(SunnyLandCherry)
	obj.Sprite.Z = 1
	obj.Trigger = "coin"
	obj.Effect = SunnyLandItemFeedback
	obj.Static = true
	obj.Animation = &scene.Animation{Frames: 7, FPS: 10, Loop: true}
	world.Add(obj)
}

func addGoal(world *scene.World, x, y float32) {
	obj := scene.NewGameObject("Goal", engmath.Vec2{x, y}, engmath.Vec2{32, 48})
	obj.Sprite = scene.NewSprite(SunnyLandDoor)
	obj.Sprite.Z = 1
	obj.Trigger = "goal"
	obj.Static = true
	world.Add(obj)
}
