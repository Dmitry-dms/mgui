package editor

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// DefaultStatePath is where the editor remembers its UI state between runs.
const DefaultStatePath = "engine/editor_state.json"

// editorState is the persisted editor UI state. It intentionally contains no
// world data: scenes are still saved separately.
type editorState struct {
	ScenePath       string          `json:"scene_path,omitempty"`
	InspectorTab    int             `json:"inspector_tab"`
	AssetsTab       int             `json:"assets_tab"`
	ShowGrid        bool            `json:"show_grid"`
	ShowColliders   bool            `json:"show_colliders"`
	GridStep        float32         `json:"grid_step"`
	TileTexture     string          `json:"tile_texture,omitempty"`
	TileIndex       int             `json:"tile_index"`
	AutoTile        bool            `json:"auto_tile"`
	ActiveLayer     int             `json:"active_layer"`
	TilePaletteSize int             `json:"tile_palette_size,omitempty"`
	Autosave        *bool           `json:"autosave,omitempty"`
	Docks           map[string]int  `json:"docks,omitempty"`
	Panels          map[string]bool `json:"panels,omitempty"`
}

// SaveState writes the editor UI state to StatePath.
func (e *Editor) SaveState() error {
	if e == nil || e.StatePath == "" {
		return nil
	}
	autosave := e.AutosaveOn
	state := editorState{
		ScenePath:       e.ScenePath,
		InspectorTab:    e.InspectorTab,
		AssetsTab:       e.AssetsTab,
		ShowGrid:        e.ShowGrid,
		ShowColliders:   e.ShowColliders,
		GridStep:        e.GridStep,
		TileTexture:     e.TileTexture,
		TileIndex:       e.TileIndex,
		AutoTile:        e.AutoTile,
		ActiveLayer:     e.ActiveLayer,
		TilePaletteSize: e.TilePaletteSize,
		Autosave:        &autosave,
		Docks:           make(map[string]int, len(e.docks)),
		Panels: map[string]bool{
			"toolbar":   e.openToolbar,
			"hierarchy": e.openHierarchy,
			"viewport":  e.openViewport,
			"inspector": e.openInspector,
			"assets":    e.openAssets,
		},
	}
	for panel, zone := range e.docks {
		state.Docks[panel] = int(zone)
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if dir := filepath.Dir(e.StatePath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(e.StatePath, data, 0o644)
}

// LoadState restores the editor UI state. Missing or invalid files are
// ignored; zero/out-of-range values keep the current defaults.
func (e *Editor) LoadState() bool {
	if e == nil || e.StatePath == "" {
		return false
	}
	data, err := os.ReadFile(e.StatePath)
	if err != nil {
		return false
	}
	var state editorState
	if err := json.Unmarshal(data, &state); err != nil {
		return false
	}
	if state.ScenePath != "" {
		e.ScenePath = state.ScenePath
	}
	if state.InspectorTab >= 0 && state.InspectorTab <= 2 {
		e.InspectorTab = state.InspectorTab
	}
	if state.AssetsTab >= 0 && state.AssetsTab <= 3 {
		e.AssetsTab = state.AssetsTab
	}
	e.ShowGrid = state.ShowGrid
	e.ShowColliders = state.ShowColliders
	if state.GridStep > 0 {
		e.GridStep = state.GridStep
	}
	if state.TileTexture != "" {
		e.TileTexture = state.TileTexture
	}
	if state.TileIndex >= -1 {
		e.TileIndex = state.TileIndex
	}
	e.AutoTile = state.AutoTile
	if state.ActiveLayer >= 0 {
		e.ActiveLayer = state.ActiveLayer
	}
	if state.TilePaletteSize >= 20 && state.TilePaletteSize <= 48 {
		e.TilePaletteSize = state.TilePaletteSize
	}
	if state.Autosave != nil {
		e.AutosaveOn = *state.Autosave
	}
	if state.Docks != nil {
		for panel := range e.docks {
			zone, ok := state.Docks[panel]
			if ok && zone >= int(dockFloating) && zone <= int(dockRight) {
				e.docks[panel] = dockZone(zone)
			}
		}
	}
	if state.Panels != nil {
		apply := func(key string, target *bool) {
			if value, ok := state.Panels[key]; ok {
				*target = value
			}
		}
		apply("toolbar", &e.openToolbar)
		apply("hierarchy", &e.openHierarchy)
		apply("viewport", &e.openViewport)
		apply("inspector", &e.openInspector)
		apply("assets", &e.openAssets)
	}
	return true
}
