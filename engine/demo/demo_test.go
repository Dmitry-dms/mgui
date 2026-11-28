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
