package demo

import (
	"flag"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Dmitry-dms/mgui/engine/scene"
)

var updateSunnyLand = flag.Bool("update-sunnyland", false, "rewrite engine/saves/platformer.json from the builder")

func TestSunnyLandAssetsExist(t *testing.T) {
	for _, asset := range SunnyLandAssets() {
		path := filepath.Join("..", "assets", filepath.FromSlash(asset.Path))
		f, err := os.Open(path)
		if err != nil {
			t.Fatalf("asset %s: %v", asset.Key, err)
		}
		if _, _, err := image.DecodeConfig(f); err != nil {
			f.Close()
			t.Fatalf("asset %s is not an image: %v", asset.Key, err)
		}
		f.Close()
	}
}

func TestSunnyLandSheetsMatchAnimations(t *testing.T) {
	cases := []struct {
		texture string
		frames  int
		rows    int
		frameW  int
		frameH  int
	}{
		{SunnyLandPlayer, 6, 6, 33, 32},
		{SunnyLandFrog, 4, 2, 35, 32},
		{SunnyLandOpossum, 6, 1, 36, 28},
		{SunnyLandEagle, 4, 1, 40, 41},
		{SunnyLandGem, 5, 1, 15, 13},
		{SunnyLandCherry, 7, 1, 15, 21},
		{SunnyLandEnemyDeath, 6, 1, 40, 41},
		{SunnyLandItemFeedback, 4, 1, 32, 32},
	}
	for _, tc := range cases {
		f, err := os.Open(filepath.Join("..", "assets", "images", tc.texture+".png"))
		if err != nil {
			t.Fatal(err)
		}
		cfg, _, err := image.DecodeConfig(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Width != tc.frames*tc.frameW || cfg.Height != tc.rows*tc.frameH {
			t.Fatalf("%s = %dx%d, want %dx%d", tc.texture, cfg.Width, cfg.Height,
				tc.frames*tc.frameW, tc.rows*tc.frameH)
		}
	}
}

func TestSunnyLandWorldLayout(t *testing.T) {
	w := NewSunnyLandWorld()
	if w.Bounds.X() != slWorldW || w.Bounds.Y() != slWorldH {
		t.Fatalf("bounds = %v, want %dx%d", w.Bounds, slWorldW, slWorldH)
	}
	if len(w.Tilemaps) != 4 {
		t.Fatalf("tile layers = %d, want 4", len(w.Tilemaps))
	}
	ground, decor, platforms, ladders := w.Tilemaps[0], w.Tilemaps[1], w.Tilemaps[2], w.Tilemaps[3]
	if ground == nil || !ground.Solid || ground.OneWay {
		t.Fatalf("ground layer = %+v", ground)
	}
	if decor == nil || decor.Solid {
		t.Fatalf("decor layer must not collide: %+v", decor)
	}
	if platforms == nil || !platforms.Solid || !platforms.OneWay {
		t.Fatalf("platform layer = %+v", platforms)
	}

	if got := ground.TileAt(0, 1); got != slGrassLeft {
		t.Fatalf("left ground edge = %d, want %d", got, slGrassLeft)
	}
	if got := ground.TileAt(24, 1); got != slGrassRight {
		t.Fatalf("right ground edge = %d, want %d", got, slGrassRight)
	}
	if got := ground.TileAt(25, 1); got != -1 {
		t.Fatalf("first pit cell = %d, want empty", got)
	}
	if got := ground.TileAt(0, 0); got != slDirt {
		t.Fatalf("dirt fill = %d, want %d", got, slDirt)
	}
	if got := platforms.TileAt(31, 6); got != slGrassLeft {
		t.Fatalf("platform left edge = %d, want %d", got, slGrassLeft)
	}
	if got := platforms.TileAt(38, 6); got != slGrassRight {
		t.Fatalf("platform right edge = %d, want %d", got, slGrassRight)
	}
	if ladders == nil || ladders.Solid || ladders.TileAt(90, 2) != slLadderTile {
		t.Fatalf("ladder layer = %+v", ladders)
	}

	var player *scene.GameObject
	var coins, hazards, goals, patrols, ladderZones, eagles int
	for _, obj := range w.Objects() {
		if obj.Player {
			player = obj
		}
		switch obj.Trigger {
		case "coin":
			coins++
		case "hazard":
			hazards++
		case "goal":
			goals++
		}
		if obj.Patrol != nil {
			patrols++
		}
		if obj.Ladder {
			ladderZones++
		}
		if obj.Fly {
			eagles++
		}
	}
	if player == nil {
		t.Fatal("level has no player")
	}
	if player.Transform.Position.X() != 128 || player.Transform.Position.Y() != 32 {
		t.Fatalf("player spawn = %v, want (128,32)", player.Transform.Position)
	}
	if player.Collider == nil || player.Collider.W != 25 || player.Collider.H != 30 {
		t.Fatalf("player collider = %+v", player.Collider)
	}
	if player.Animation == nil || !player.Animation.States || player.Animation.Rows != 6 {
		t.Fatalf("player animation = %+v", player.Animation)
	}
	if player.Animation.Crouch.Count == 0 || player.Animation.Climb.Count == 0 ||
		player.Animation.Hurt.Count == 0 {
		t.Fatalf("player special clips = %+v", player.Animation)
	}
	if coins < 20 || hazards < 5 || goals != 1 || patrols != 8 || ladderZones != 2 || eagles != 1 {
		t.Fatalf("content = coins %d hazards %d goals %d patrols %d ladders %d eagles %d",
			coins, hazards, goals, patrols, ladderZones, eagles)
	}
}

func TestLevelsCampaign(t *testing.T) {
	levels := Levels()
	if len(levels) != 2 {
		t.Fatalf("levels = %d, want 2", len(levels))
	}
	for _, level := range levels {
		if level.Name == "" || level.File == "" || level.NewWorld == nil {
			t.Fatalf("level = %+v", level)
		}
		world := level.NewWorld()
		if world == nil || world.Bounds.X() != slWorldW || world.Bounds.Y() != slWorldH {
			t.Fatalf("%s bounds = %v", level.Name, world.Bounds)
		}
	}
}

func TestCampaignFrom(t *testing.T) {
	fromFirst := CampaignFrom("platformer.json")
	if len(fromFirst) != 2 || fromFirst[0].Name != "Sunny Land" || fromFirst[1].Name != "Sunset Ridge" {
		t.Fatalf("campaign from platformer.json = %+v", fromFirst)
	}
	fromSecond := CampaignFrom("engine/saves/level2.json")
	if len(fromSecond) != 1 || fromSecond[0].Name != "Sunset Ridge" {
		t.Fatalf("campaign from level2.json = %+v", fromSecond)
	}
	if got := CampaignFrom("demo.json"); got != nil {
		t.Fatalf("demo.json campaign = %+v, want nil", got)
	}
}

func TestSunnyLandLevel2Layout(t *testing.T) {
	w := NewSunnyLandLevel2()
	if len(w.Tilemaps) != 4 {
		t.Fatalf("tile layers = %d, want 4", len(w.Tilemaps))
	}
	if ladders := w.Tilemaps[3]; ladders == nil || ladders.Solid || ladders.TileAt(15, 2) != slLadderTile {
		t.Fatalf("ladder layer = %+v", ladders)
	}
	var player *scene.GameObject
	var coins, hazards, goals, ladderZones, eagles int
	for _, obj := range w.Objects() {
		if obj.Player {
			player = obj
		}
		switch obj.Trigger {
		case "coin":
			coins++
		case "hazard":
			hazards++
		case "goal":
			goals++
		}
		if obj.Ladder {
			ladderZones++
		}
		if obj.Fly {
			eagles++
		}
	}
	if player == nil {
		t.Fatal("level 2 has no player")
	}
	if player.Transform.Position.X() != 128 || player.Transform.Position.Y() != 32 {
		t.Fatalf("player spawn = %v", player.Transform.Position)
	}
	if coins < 20 || hazards < 3 || goals != 1 || ladderZones != 4 || eagles != 4 {
		t.Fatalf("content = coins %d hazards %d goals %d ladders %d eagles %d",
			coins, hazards, goals, ladderZones, eagles)
	}
}

func TestSunnyLandSceneFileMatchesBuilder(t *testing.T) {
	path := filepath.Join("..", "saves", "platformer.json")
	want := NewSunnyLandWorld().Document()
	if *updateSunnyLand {
		if err := NewSunnyLandWorld().Save(path); err != nil {
			t.Fatal(err)
		}
		return
	}
	loaded, err := scene.Load(path)
	if err != nil {
		t.Fatalf("load %s: %v (run go test ./engine/demo -run TestSunnyLandSceneFileMatchesBuilder -update-sunnyland)", path, err)
	}
	if got := loaded.Document(); !reflect.DeepEqual(want, got) {
		t.Fatalf("%s is stale; rerun with -update-sunnyland", path)
	}
}

func TestSunnyLandLevel2SceneFileMatchesBuilder(t *testing.T) {
	path := filepath.Join("..", "saves", "level2.json")
	want := NewSunnyLandLevel2().Document()
	if *updateSunnyLand {
		if err := NewSunnyLandLevel2().Save(path); err != nil {
			t.Fatal(err)
		}
		return
	}
	loaded, err := scene.Load(path)
	if err != nil {
		t.Fatalf("load %s: %v (run go test ./engine/demo -update-sunnyland)", path, err)
	}
	if got := loaded.Document(); !reflect.DeepEqual(want, got) {
		t.Fatalf("%s is stale; rerun with -update-sunnyland", path)
	}
}
