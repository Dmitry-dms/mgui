package editor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEditorStateRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "editor.json")
	e := newTestEditor(t)
	e.StatePath = path
	e.ScenePath = "engine/saves/other.json"
	e.InspectorTab = 2
	e.AssetsTab = 1
	e.ShowGrid = false
	e.ShowColliders = false
	e.GridStep = 32
	e.TileTexture = "decorations"
	e.TileIndex = 71
	e.AutoTile = true
	e.ActiveLayer = 1
	e.TilePaletteSize = 32
	e.AutosaveOn = false
	e.docks[dockPanelViewport] = dockLeftTop
	e.openAssets = false

	if err := e.SaveState(); err != nil {
		t.Fatal(err)
	}

	restored := newTestEditor(t)
	restored.StatePath = path
	if !restored.LoadState() {
		t.Fatal("LoadState returned false")
	}
	if restored.ScenePath != e.ScenePath || restored.InspectorTab != e.InspectorTab ||
		restored.AssetsTab != e.AssetsTab || restored.ShowGrid != e.ShowGrid ||
		restored.ShowColliders != e.ShowColliders || restored.GridStep != e.GridStep {
		t.Fatalf("state mismatch: %+v vs %+v", restored, e)
	}
	if restored.TileTexture != e.TileTexture || restored.TileIndex != e.TileIndex ||
		restored.AutoTile != e.AutoTile || restored.ActiveLayer != e.ActiveLayer ||
		restored.TilePaletteSize != e.TilePaletteSize {
		t.Fatalf("tile state mismatch: %+v vs %+v", restored, e)
	}
	if restored.AutosaveOn {
		t.Fatal("autosave preference was not restored")
	}
	if restored.docks[dockPanelViewport] != dockLeftTop {
		t.Fatalf("viewport dock = %v, want %v", restored.docks[dockPanelViewport], dockLeftTop)
	}
	if restored.openAssets {
		t.Fatal("assets panel open state was not restored")
	}
}

func TestEditorStateInvalidFileIsIgnored(t *testing.T) {
	path := filepath.Join(t.TempDir(), "editor.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := newTestEditor(t)
	e.StatePath = path
	scenePath := e.ScenePath
	if e.LoadState() {
		t.Fatal("LoadState accepted invalid JSON")
	}
	if e.ScenePath != scenePath {
		t.Fatalf("invalid state changed ScenePath to %q", e.ScenePath)
	}
}
