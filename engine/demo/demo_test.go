package demo

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Dmitry-dms/mgui/engine/scene"
)

func TestWorldHasPlayableContent(t *testing.T) {
	w := NewWorld()
	var player *scene.GameObject
	var patrol, coins, goal, animation int
	for _, obj := range w.Objects() {
		if obj.Player {
			player = obj
		}
		if obj.Patrol != nil {
			patrol++
		}
		switch obj.Trigger {
		case "coin":
			coins++
		case "goal":
			goal++
		}
		if obj.Animation != nil {
			animation++
		}
	}
	if player == nil {
		t.Fatal("demo has no player")
	}
	if patrol == 0 || coins == 0 || goal == 0 || animation == 0 {
		t.Fatalf("demo content = patrol %d coins %d goal %d animation %d", patrol, coins, goal, animation)
	}
	if player.Animation == nil || !player.Animation.States || player.Animation.Rows != 2 {
		t.Fatalf("player animation = %+v, want a two-row state animation", player.Animation)
	}
	if player.Animation.Run.Count == 0 {
		t.Fatalf("player run clip is empty: %+v", player.Animation.Run)
	}
	if len(w.Tilemaps) != 4 {
		t.Fatalf("demo tile layers = %d, want 4", len(w.Tilemaps))
	}
	back := w.Tilemaps[0]
	if back == nil || back.Solid || !back.Locked || back.TileAt(0, 26) < 0 || back.TileAt(49, 27) < 0 {
		t.Fatalf("ceiling layer = %+v", back)
	}
	floor := w.Tilemaps[1]
	if floor == nil || floor.Rows != 28 || !floor.Solid || floor.OneWay ||
		floor.TileAt(0, 0) < 0 || floor.TileAt(0, 1) < 0 {
		t.Fatalf("demo floor layer = %+v", floor)
	}
	platforms := w.Tilemaps[2]
	if platforms == nil || !platforms.Solid || !platforms.OneWay {
		t.Fatalf("platform layer = %+v", platforms)
	}
	// The 4x2 floating platform uses the 3x3 green border block (63..79).
	corners := map[[2]int]int{
		{40, 13}: 63, {43, 13}: 65,
		{40, 12}: 77, {43, 12}: 79,
	}
	for cell, want := range corners {
		if got := platforms.TileAt(cell[0], cell[1]); got != want {
			t.Fatalf("autotile cell %v = %d, want %d", cell, got, want)
		}
	}
	if got := platforms.TileAt(41, 13); got != 64 {
		t.Fatalf("platform top edge = %d, want 64", got)
	}
	slopes := w.Tilemaps[3]
	if slopes == nil || !slopes.Solid || slopes.Slope != 1 {
		t.Fatalf("slope layer = %+v", slopes)
	}
	for i := 0; i < 4; i++ {
		if got := slopes.TileAt(10+i, 2+i); got < 0 {
			t.Fatalf("slope tile %d is empty", i)
		}
	}
}

func TestWorldRoundTripsThroughDocument(t *testing.T) {
	w := NewWorld()
	path := filepath.Join(t.TempDir(), "demo.json")
	if err := w.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := scene.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if want, got := w.Document(), loaded.Document(); !reflect.DeepEqual(want, got) {
		t.Fatalf("round-trip changed the world:\nwant %+v\ngot  %+v", want, got)
	}
}
