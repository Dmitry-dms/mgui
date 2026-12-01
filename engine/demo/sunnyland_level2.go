// Sunset Ridge is the second Sunny Land level. It reuses the tileset and props
// but adds a warmer sky, more vertical routes, four ladders and four eagles.
package demo

import (
	engmath "github.com/Dmitry-dms/mgui/engine/math"
	"github.com/Dmitry-dms/mgui/engine/scene"
)

// NewSunnyLandLevel2 builds the 2400x576 Sunset Ridge level.
func NewSunnyLandLevel2() *scene.World {
	world := scene.NewWorld()
	world.SetBounds(slWorldW, slWorldH)
	world.Gravity = engmath.Vec2{0, -900}
	world.Game = scene.GameSettings{PlayerSpeed: 235, JumpSpeed: 490}

	addBackground(world)
	addBackgroundTint(world, engmath.Vec4{1.0, 0.55, 0.30, 0.14})

	ground := scene.NewTilemap(SunnyLandTileset, slTileSize, slTileSize,
		slCols, slRows, slAtlasCols, slAtlasRows)
	ground.Solid = true
	for _, segment := range [][2]int{{0, 18}, {23, 60}, {65, 104}, {109, 149}} {
		fillGround(ground, segment[0], segment[1])
	}

	decor := scene.NewTilemap(SunnyLandTileset, slTileSize, slTileSize,
		slCols, slRows, slAtlasCols, slAtlasRows)
	for i, col := range []int{4, 10, 27, 34, 44, 52, 58, 70, 75, 83, 90, 98, 112, 120, 128, 138, 145} {
		tile := slPlant
		if i%2 == 1 {
			tile = slPlantAlt
		}
		decor.SetTile(col, 2, tile)
	}
	decor.SetTile(15, 2, slBushTile)
	decor.SetTile(83, 2, slBushTile)
	decor.SetTile(140, 2, slBushTile)

	platforms := scene.NewTilemap(SunnyLandTileset, slTileSize, slTileSize,
		slCols, slRows, slAtlasCols, slAtlasRows)
	platforms.Solid = true
	platforms.OneWay = true
	type platform struct {
		col, topRow, width int
	}
	for _, p := range []platform{
		{12, 5, 7},   // top 96
		{25, 8, 8},   // top 144
		{36, 12, 6},  // top 208
		{45, 7, 9},   // top 128
		{55, 14, 6},  // top 240
		{68, 6, 8},   // top 112
		{78, 10, 7},  // top 176
		{88, 15, 6},  // top 256
		{96, 9, 8},   // top 160
		{115, 6, 8},  // top 112
		{125, 11, 7}, // top 192
		{135, 8, 6},  // top 144
	} {
		addGrassPlatform(platforms, p.col, p.topRow, p.width)
	}

	ladders := scene.NewTilemap(SunnyLandTileset, slTileSize, slTileSize,
		slCols, slRows, slAtlasCols, slAtlasRows)
	addLadder(ladders, 15, 2, 5)
	addLadder(ladders, 47, 2, 7)
	addLadder(ladders, 70, 2, 6)
	addLadder(ladders, 127, 2, 11)
	world.Tilemaps = []*scene.Tilemap{ground, decor, platforms, ladders}
	addLadderZone(world, 232, 32, 32, 64)
	addLadderZone(world, 744, 32, 32, 96)
	addLadderZone(world, 1112, 32, 32, 80)
	addLadderZone(world, 2024, 32, 32, 160)

	addLevel2Props(world)

	// Pits and ground spike clusters.
	for _, pit := range []struct {
		x, tiles int
	}{{19, 4}, {61, 4}, {105, 4}} {
		x := float32(pit.x * slTileSize)
		width := float32(pit.tiles * slTileSize)
		addSpikes(world, x, 0, pit.tiles)
		addPitHazard(world, x, width)
	}
	addSpikes(world, 500, 32, 2)
	addSpikes(world, 1320, 32, 2)
	addSpikes(world, 2120, 32, 2)

	addOpossum(world, 420, 32, 380, 600, 50)
	addFrog(world, 430, 144, 410, 500, 30)
	addOpossum(world, 800, 32, 700, 950, 55)
	addOpossum(world, 1200, 32, 1180, 1400, 55)
	addFrog(world, 1150, 112, 1100, 1200, 30)
	addFrog(world, 1580, 160, 1550, 1650, 35)
	addOpossum(world, 1800, 32, 1750, 2000, 55)
	addOpossum(world, 2250, 32, 2200, 2350, 60)
	addEagle(world, 700, 240, 550, 850, 55)
	addEagle(world, 1350, 300, 1150, 1500, 65)
	addEagle(world, 1900, 220, 1750, 2050, 60)
	addEagle(world, 2200, 320, 2100, 2350, 50)

	for _, g := range [][2]float32{
		{200, 40}, {230, 40}, {260, 40},
		{220, 104}, {250, 104}, {280, 104},
		{310, 72}, {330, 72}, {350, 72},
		{430, 152}, {460, 152}, {490, 152},
		{590, 216}, {620, 216}, {650, 216},
		{730, 136}, {760, 136}, {790, 136},
		{890, 248}, {920, 248}, {950, 248},
		{980, 80}, {1005, 80}, {1030, 80},
		{1100, 120}, {1130, 120}, {1160, 120},
		{1260, 184}, {1290, 184}, {1320, 184},
		{1420, 264}, {1450, 264}, {1480, 264},
		{1540, 168}, {1570, 168}, {1600, 168},
		{1690, 88}, {1715, 88}, {1740, 88},
		{1860, 120}, {1890, 120}, {1920, 120},
		{2010, 200}, {2040, 200}, {2070, 200},
		{2170, 152}, {2200, 152}, {2230, 152},
		{2300, 40}, {2330, 40},
	} {
		addGem(world, g[0], g[1])
	}
	addCherry(world, 650, 270)
	addCherry(world, 1500, 310)
	addCherry(world, 2250, 80)

	addGoal(world, 2330, 32)
	addProp(world, "DoorFrame", SunnyLandDoorOpen, 2366, 32, 32, 48, -1, false)
	addSunnyPlayer(world, 128, 32)

	return world
}

func addLevel2Props(world *scene.World) {
	addProp(world, "House", SunnyLandHouse, 24, 32, 87, 108, -1, false)
	addProp(world, "Sign", SunnyLandSign, 280, 32, 18, 20, -1, false)
	addProp(world, "BushA", SunnyLandBush, 250, 32, 46, 28, -1, false)
	addProp(world, "TreeA", SunnyLandTree, 700, 32, 105, 93, -1, false)
	addProp(world, "RockA", SunnyLandRock, 940, 32, 28, 15, -1, false)
	addProp(world, "TreeB", SunnyLandTree, 1060, 32, 105, 93, -1, false)
	addProp(world, "Crate", SunnyLandCrate, 1600, 32, 32, 32, 1, true)
	addProp(world, "BushB", SunnyLandBush, 1800, 32, 46, 28, -1, false)
	addProp(world, "TreeC", SunnyLandTree, 1870, 32, 105, 93, -1, false)
	addProp(world, "RockB", SunnyLandRock, 2280, 32, 28, 15, -1, false)
}
