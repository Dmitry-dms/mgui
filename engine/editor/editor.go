// Package editor implements the MGUI-based editor panels on top of the engine
// scene, assets and render2d packages. It knows nothing about imgui or GLFW.
package editor

import (
	"fmt"
	"math"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	ui "github.com/Dmitry-dms/mgui"
	"github.com/Dmitry-dms/mgui/engine/assets"
	"github.com/Dmitry-dms/mgui/engine/game"
	engmath "github.com/Dmitry-dms/mgui/engine/math"
	"github.com/Dmitry-dms/mgui/engine/render2d"
	"github.com/Dmitry-dms/mgui/engine/scene"
	"github.com/Dmitry-dms/mgui/utils"
	"github.com/Dmitry-dms/mgui/widgets"
)

// Editor holds editor-only state: selection, play mode and panel visibility.
type Editor struct {
	World    *scene.World
	Store    *assets.Store
	Target   *render2d.Target
	Camera   *render2d.Camera
	Renderer render2d.SceneRenderer

	// Selected is the primary object shown by the inspector. selection holds
	// the whole multi-selection with Selected as its first element.
	Selected  *scene.GameObject
	selection []*scene.GameObject
	// InspectorTab selects which inspector section is visible: 0 object,
	// 1 sprite/animation, 2 gameplay/collider.
	InspectorTab int

	Playing bool
	Frames  int
	// Runtime is a snapshot used by Play/Step. nil means the editor world.
	Runtime *scene.World
	// Session drives the gameplay slice over Runtime (input, triggers, camera).
	Session *game.Session
	// PlayNextScene is loaded into Runtime after the player wins. It does not
	// replace the editor world, so Stop Play returns to the authored scene.
	PlayNextScene string
	playWinTimer  float32
	// io is captured from the UI context in SetupWindows for play input.
	io *ui.Io

	// ShowGrid toggles the world grid and axes in the game view.
	ShowGrid bool
	GridStep float32
	// ShowColliders draws AABB outlines for solid objects.
	ShowColliders bool
	// ScenePath is the JSON file used by SaveScene/LoadScene.
	ScenePath string
	// StatePath stores UI preferences between runs (tabs, docks, grid).
	StatePath string
	// SceneDir is scanned for the scene browser.
	SceneDir   string
	sceneFiles []string
	scenesRead bool
	// AutosaveOn enables recovery snapshots next to the current scene.
	AutosaveOn bool
	// AutosaveInterval is the number of seconds between snapshots. Zero or a
	// negative value disables the timer.
	AutosaveInterval float32
	autosaveClock    float32
	// Save As prompt state.
	saveAsOpen     bool
	saveAsPath     string
	saveAsArmedFor string
	openSaveAs     bool
	// Crash recovery prompt state.
	recoveryOpen bool
	openRecovery bool
	recoveryPath string
	recoveryTime time.Time
	// PrefabDir stores reusable object subtrees.
	PrefabDir   string
	prefabs     []string
	prefabsRead bool
	prefabName  string
	// Status is a short message shown in the toolbar (saved, loaded, error).
	Status string
	// QuitRequested is set by Ctrl+Q or the close button; the host application
	// closes the window after the frame finishes.
	QuitRequested bool

	// savedDoc is the last saved state used by Unsaved.
	savedDoc      scene.Document
	pendingAction sceneAction
	pendingPath   string
	openPrompt    bool

	dragAsset      string
	dragStart      engmath.Vec2
	viewportRect   [4]float32
	assetFilter    string
	assetSelection string

	drag    gizmoDrag
	marquee marqueeDrag

	// Stamp brush: PaintMode stamps copies of the selected object on the grid.
	PaintMode    bool
	paintSource  *scene.GameObject
	paintCells   map[[2]int]bool
	paintLast    [2]int
	paintHasLast bool
	paintActive  bool

	// Tile brush: TileMode paints the selected atlas tile into World.Tilemap.
	// AutoTile treats the selected tile as the center of a 3x3 border block.
	TileMode        bool
	TileIndex       int
	TileTexture     string
	AutoTile        bool
	AutoCenter      int
	FillMode        bool
	TilePaletteSize int
	// ActiveLayer is the index into World.Tilemaps edited by the tile brush.
	ActiveLayer int
	// Layer chips can be dragged to reorder the tile stack. from is -1 when no
	// drag is active; target is the chip currently under the cursor.
	layerDragFrom   int
	layerDragTarget int
	layerDragStartX float32
	layerDragMoved  bool
	tileLast        [2]int
	tileHasLast     bool
	tileActive      bool

	docks           map[string]dockZone
	draggingPanel   string
	dropZone        dockZone
	hierarchyFilter string
	collapsed       map[int]bool

	clipboard      []clipboardItem
	clipboardPaste int

	undo             []worldSnapshot
	redo             []worldSnapshot
	preEdit          *scene.World
	preEditSelected  []int
	nameEdit         *scene.World
	nameEditSelected []int

	openToolbar   bool
	openHierarchy bool
	openViewport  bool
	openInspector bool
	openAssets    bool
	// AssetsTab selects the Assets panel section: 0 files, 1 tiles,
	// 2 prefabs, 3 scenes.
	AssetsTab int
}

type gizmoMode int

const (
	gizmoNone gizmoMode = iota
	gizmoMove
	gizmoScale
	gizmoRotate
)

// sceneAction is an action that must be confirmed when the scene is unsaved.
type sceneAction int

const (
	actionNone sceneAction = iota
	actionNew
	actionLoad
	actionQuit
)

// objectStart remembers an object's transform at the beginning of a drag.
// driver is the selected ancestor that moves this object.
type objectStart struct {
	object   *scene.GameObject
	driver   *scene.GameObject
	pos      engmath.Vec2
	scale    engmath.Vec2
	rotation float32
}

// clipboardItem is a detached copy with an index of its parent in the same
// clipboard (-1 for a root).
type clipboardItem struct {
	object *scene.GameObject
	parent int
}

// treeNode is an object plus its nearest copied ancestor.
type treeNode struct {
	object *scene.GameObject
	parent *scene.GameObject
}

// gizmoDrag tracks an in-progress viewport manipulation.
type gizmoDrag struct {
	mode          gizmoMode
	handle        int
	object        *scene.GameObject
	startMouse    engmath.Vec2
	starts        []objectStart
	center        engmath.Vec2
	startRotation float32
	startAngle    float32
}

// marqueeDrag tracks rubber-band selection in world coordinates.
type marqueeDrag struct {
	active   bool
	additive bool
	start    engmath.Vec2
	current  engmath.Vec2
	base     []*scene.GameObject
}

type worldSnapshot struct {
	world       *scene.World
	selectedIDs []int
}

// alignMode selects which edge of the selection bounds objects snap to.
type alignMode int

const (
	alignLeft alignMode = iota
	alignCenterX
	alignRight
	alignBottom
	alignMiddleY
	alignTop
)

const maxHistory = 64

// New creates an editor around an existing world and renderer.
func New(world *scene.World, store *assets.Store, target *render2d.Target, camera *render2d.Camera, renderer render2d.SceneRenderer) *Editor {
	e := &Editor{
		World:           world,
		Store:           store,
		Target:          target,
		Camera:          camera,
		Renderer:        renderer,
		ShowGrid:        true,
		GridStep:        64,
		ShowColliders:   true,
		ScenePath:       "engine/saves/demo.json",
		StatePath:       DefaultStatePath,
		SceneDir:        "engine/saves",
		PrefabDir:       "engine/prefabs",
		prefabName:      "prefab",
		docks:           defaultDocks(),
		collapsed:       make(map[int]bool),
		openToolbar:     true,
		openHierarchy:   true,
		openViewport:    true,
		openInspector:   true,
		openAssets:      true,
		openPrompt:      true,
		TileTexture:     "decorations",
		TilePaletteSize: 24,
		layerDragFrom:   -1,
		// Autosave is on by default so a crash never loses a whole session.
		AutosaveOn:       true,
		AutosaveInterval: defaultAutosaveInterval,
	}
	if world != nil {
		e.savedDoc = world.Document()
	}
	return e
}

// Unsaved reports whether the editor world differs from the last saved scene.
func (e *Editor) Unsaved() bool {
	if e == nil || e.World == nil {
		return false
	}
	return !reflect.DeepEqual(e.World.Document(), e.savedDoc)
}

// SetupWindows places the panels once, before the first frame.
func (e *Editor) SetupWindows(c *ui.UiContext) {
	e.io = c.GetIo()
	if e.docks == nil {
		e.docks = defaultDocks()
	}
	rects := e.dockRects(c)
	for panel, zone := range e.docks {
		r, ok := rects[zone]
		if !ok {
			continue
		}
		c.SetWindowPosition(panel, r[0], r[1])
		c.SetWindowSize(panel, r[2], r[3])
	}
}

// RenderGame draws the active world (editor world or runtime snapshot).
func (e *Editor) RenderGame() {
	camera := e.Camera
	if e.Session != nil && e.Session.Camera != nil {
		camera = e.Session.Camera
	}
	e.Renderer.Begin(e.Target)
	if e.ShowGrid {
		e.Renderer.DrawGrid(camera, e.GridStep, gridColor)
		e.Renderer.DrawAxes(camera, axisXColor, axisYColor)
	}
	world := e.activeWorld()
	e.Renderer.Draw(world, camera, e.Store)

	zoom := camera.Zoom
	if zoom <= 0 {
		zoom = 1
	}
	if e.ShowColliders && e.Runtime == nil {
		for _, obj := range world.Objects() {
			if obj.Solid && !obj.Hidden {
				min, max := obj.ColliderRect()
				clr := colliderColor
				if obj.OneWay {
					clr = oneWayColor
				}
				e.Renderer.DrawOutline(min, max.Sub(min), 1/zoom, clr)
			}
		}
		for _, tm := range world.Tilemaps {
			if tm != nil && tm.Solid {
				clr := colliderColor
				if tm.Slope != 0 {
					clr = slopeColor
				} else if tm.OneWay {
					clr = oneWayColor
				}
				min, max := tm.WorldBounds()
				e.Renderer.DrawOutline(min, max.Sub(min), 1/zoom, clr)
			}
		}
	}
	if e.Runtime == nil {
		for i, obj := range e.selectionList() {
			if obj.Hidden {
				continue
			}
			clr := secondarySelectionColor
			if obj.Locked {
				clr = lockedColor
			} else if i == 0 {
				clr = selectionColor
			}
			e.drawTransformOutline(obj, 2/zoom, clr)
		}
		if len(e.selectionList()) == 1 && e.Selected != nil && !e.Selected.Hidden && !e.Selected.Locked {
			hs := 8 / zoom
			for _, corner := range e.Selected.Transform.Corners() {
				e.Renderer.DrawFill(corner.Sub(engmath.Vec2{hs / 2, hs / 2}),
					engmath.Vec2{hs, hs}, handleColor)
			}
			top := e.rotationHandleBase(e.Selected)
			handle := e.rotationHandlePos(e.Selected)
			e.Renderer.DrawLine(top, handle, 1/zoom, handleColor)
			e.Renderer.DrawFill(handle.Sub(engmath.Vec2{hs / 2, hs / 2}),
				engmath.Vec2{hs, hs}, handleColor)
		}
		if e.marquee.active {
			min, size := marqueeRect(e.marquee.start, e.marquee.current)
			e.Renderer.DrawFill(min, size, marqueeFillColor)
			e.Renderer.DrawOutline(min, size, 1/zoom, marqueeColor)
		}
	}
	e.Renderer.Flush(camera)
	e.Renderer.End()
}

// Update advances the runtime snapshot when Play is active and advances the
// autosave timer while the authored scene is dirty.
func (e *Editor) Update(dt float32) {
	e.maybeAutosave(dt)
	if !e.Playing || e.Runtime == nil || e.Session == nil {
		return
	}
	e.Frames++
	e.Session.Update(dt, e.gameInput())
	if e.Session.Won && e.PlayNextScene != "" {
		if e.playWinTimer == 0 {
			e.playWinTimer = 1.2
		}
		e.playWinTimer -= dt
		if e.playWinTimer <= 0 {
			next, err := scene.Load(e.PlayNextScene)
			if err != nil {
				e.Status = "next level: " + err.Error()
				e.PlayNextScene = ""
				e.playWinTimer = 0
				return
			}
			e.Runtime = next
			e.Session = e.newSession()
			e.Frames = 0
			e.PlayNextScene = ""
			e.playWinTimer = 0
		}
	}
}

// gameInput maps the editor's input state to gameplay controls. It is read only
// while a runtime snapshot is active.
func (e *Editor) gameInput() game.Input {
	if e.io == nil {
		return game.Input{}
	}
	var in game.Input
	if e.io.IsKeyPressed(ui.GuiKey_A) || e.io.IsKeyPressed(ui.GuiKey_LeftArrow) {
		in.Move--
	}
	if e.io.IsKeyPressed(ui.GuiKey_D) || e.io.IsKeyPressed(ui.GuiKey_RightArrow) {
		in.Move++
	}
	if e.io.IsKeyPressed(ui.GuiKey_S) || e.io.IsKeyPressed(ui.GuiKey_DownArrow) {
		in.MoveY--
		in.Crouch = true
	}
	if e.io.IsKeyPressed(ui.GuiKey_W) || e.io.IsKeyPressed(ui.GuiKey_UpArrow) {
		in.MoveY++
	}
	in.JumpHeld = e.io.IsKeyPressed(ui.GuiKey_Space) ||
		e.io.IsKeyPressed(ui.GuiKey_W) || e.io.IsKeyPressed(ui.GuiKey_UpArrow)
	if e.io.KeyPressedThisFrame {
		switch e.io.PressedKey {
		case ui.GuiKey_Space, ui.GuiKey_W, ui.GuiKey_UpArrow:
			in.Jump = true
		}
	}
	return in
}

func (e *Editor) activeWorld() *scene.World {
	if e.Runtime != nil {
		return e.Runtime
	}
	return e.World
}

func (e *Editor) startPlay() {
	e.PaintMode = false
	e.paintActive = false
	e.paintSource = nil
	e.paintCells = nil
	e.TileMode = false
	e.FillMode = false
	e.tileActive = false
	e.tileHasLast = false
	e.Runtime = e.World.Clone()
	e.Playing = true
	e.Frames = 0
	e.playWinTimer = 0
	e.Session = e.newSession()
}

// newSession frames a play camera on the player and starts the gameplay slice.
func (e *Editor) newSession() *game.Session {
	if e.Runtime == nil {
		return nil
	}
	camera := render2d.NewCamera()
	if e.Camera != nil {
		camera.Zoom = e.Camera.Zoom
	}
	viewW, viewH := 800, 450
	if e.Target != nil {
		viewW, viewH = e.Target.Size()
	}
	return game.New(e.Runtime, camera, viewW, viewH)
}

// SetPlaying switches between the editor world and a fresh runtime snapshot.
func (e *Editor) SetPlaying(playing bool) {
	if playing {
		e.startPlay()
		return
	}
	e.stopPlay()
}

func (e *Editor) stopPlay() {
	e.Playing = false
	e.Runtime = nil
	e.Session = nil
	e.playWinTimer = 0
}

func (e *Editor) step() {
	e.Playing = false
	e.PaintMode = false
	e.paintActive = false
	e.paintSource = nil
	e.paintCells = nil
	e.TileMode = false
	e.FillMode = false
	e.tileActive = false
	e.tileHasLast = false
	if e.Runtime == nil {
		e.Runtime = e.World.Clone()
	}
	if e.Session == nil {
		e.Session = e.newSession()
	}
	if e.Session != nil {
		e.Session.Update(1.0/60.0, e.gameInput())
		e.Frames++
	}
}

// DrawUI renders all editor panels for the current frame.
func (e *Editor) DrawUI(c *ui.UiContext) {
	e.updateDocking(c)
	if !e.scenesRead {
		e.RefreshScenes()
		e.scenesRead = true
	}
	if !e.prefabsRead {
		e.RefreshPrefabs()
		e.prefabsRead = true
	}
	e.trackNameEdit(c)
	e.beginMouseEdit(c)
	e.handleHotkeys(c)
	e.drawToolbar(c)
	e.drawHierarchy(c)
	e.drawViewport(c)
	e.drawAssets(c)
	e.drawInspector(c)
	e.drawUnsavedPrompt(c)
	e.drawSaveAsPrompt(c)
	e.drawRecoveryPrompt(c)
	e.drawDockPreview(c)
	e.finishMouseEdit(c)
}

// beginMouseEdit remembers the world before a mouse action so the whole click
// or drag becomes a single undo step.
func (e *Editor) beginMouseEdit(c *ui.UiContext) {
	if e.Runtime != nil || e.preEdit != nil {
		return
	}
	if !c.GetIo().MouseClicked[0] {
		return
	}
	e.preEdit = e.World.Clone()
	e.preEditSelected = e.selectedIDs()
}

func (e *Editor) finishMouseEdit(c *ui.UiContext) {
	if c.GetIo().MouseReleased[0] {
		// A layer drag may end outside the Tiles panel; never keep it stuck.
		e.layerDragFrom = -1
		e.layerDragTarget = -1
		e.layerDragMoved = false
	}
	if e.preEdit == nil || !c.GetIo().MouseReleased[0] {
		return
	}
	if e.Runtime == nil && !reflect.DeepEqual(e.preEdit.Document(), e.World.Document()) {
		e.pushUndo(e.preEdit, e.preEditSelected)
	}
	e.preEdit = nil
}

// trackNameEdit turns a whole rename (from focus to blur) into one undo step.
func (e *Editor) trackNameEdit(c *ui.UiContext) {
	focused := c.FocusedTextInput != nil && strings.HasSuffix(c.FocusedTextInput.Id(), "inspector-name")
	if focused && e.nameEdit == nil && e.Runtime == nil {
		e.nameEdit = e.World.Clone()
		e.nameEditSelected = e.selectedIDs()
		return
	}
	if focused || e.nameEdit == nil {
		return
	}
	if e.Runtime == nil && !reflect.DeepEqual(e.nameEdit.Document(), e.World.Document()) {
		e.pushUndo(e.nameEdit, e.nameEditSelected)
	}
	e.nameEdit = nil
}

// Selection returns a copy of the current multi-selection, primary first.
func (e *Editor) Selection() []*scene.GameObject {
	return append([]*scene.GameObject(nil), e.selectionList()...)
}

func (e *Editor) selectionList() []*scene.GameObject {
	if len(e.selection) > 0 {
		return e.selection
	}
	if e.Selected != nil {
		return []*scene.GameObject{e.Selected}
	}
	return nil
}

// Select replaces the selection with a single object.
func (e *Editor) Select(obj *scene.GameObject) {
	e.setSelection(obj)
}

func (e *Editor) setSelection(objs ...*scene.GameObject) {
	e.selection = e.selection[:0]
	for _, obj := range objs {
		if obj == nil || e.containsSelection(obj) {
			continue
		}
		e.selection = append(e.selection, obj)
	}
	if len(e.selection) == 0 {
		e.Selected = nil
		return
	}
	e.Selected = e.selection[0]
}

func (e *Editor) containsSelection(obj *scene.GameObject) bool {
	for _, selected := range e.selection {
		if selected == obj {
			return true
		}
	}
	return false
}

func (e *Editor) isSelected(obj *scene.GameObject) bool {
	for _, selected := range e.selectionList() {
		if selected == obj {
			return true
		}
	}
	return false
}

func (e *Editor) toggleSelection(obj *scene.GameObject) {
	if obj == nil {
		return
	}
	list := e.selectionList()
	out := make([]*scene.GameObject, 0, len(list)+1)
	removed := false
	for _, selected := range list {
		if selected == obj {
			removed = true
			continue
		}
		out = append(out, selected)
	}
	if !removed {
		out = append(out, obj)
	}
	e.setSelection(out...)
}

func (e *Editor) selectedIDs() []int {
	list := e.selectionList()
	ids := make([]int, 0, len(list))
	for _, obj := range list {
		ids = append(ids, obj.ID)
	}
	return ids
}

// objectsByIDs resolves snapshot IDs to objects, skipping stale entries.
func (e *Editor) objectsByIDs(ids []int) []*scene.GameObject {
	objs := make([]*scene.GameObject, 0, len(ids))
	for _, id := range ids {
		if obj := e.objectByID(id); obj != nil {
			objs = append(objs, obj)
		}
	}
	return objs
}

func (e *Editor) objectByID(id int) *scene.GameObject {
	if id == 0 {
		return nil
	}
	for _, obj := range e.World.Objects() {
		if obj.ID == id {
			return obj
		}
	}
	return nil
}

func (e *Editor) pushUndo(world *scene.World, selectedIDs []int) {
	e.undo = append(e.undo, worldSnapshot{world: world, selectedIDs: selectedIDs})
	if len(e.undo) > maxHistory {
		e.undo = e.undo[1:]
	}
	e.redo = e.redo[:0]
}

func (e *Editor) captureUndo() {
	if e.Runtime != nil {
		return
	}
	e.pushUndo(e.World.Clone(), e.selectedIDs())
}

func (e *Editor) dropUndo() {
	if len(e.undo) > 0 {
		e.undo = e.undo[:len(e.undo)-1]
	}
}

// Undo restores the previous editor snapshot.
func (e *Editor) Undo() bool {
	if e.Runtime != nil || len(e.undo) == 0 {
		return false
	}
	snap := e.undo[len(e.undo)-1]
	e.undo = e.undo[:len(e.undo)-1]
	e.redo = append(e.redo, worldSnapshot{world: e.World, selectedIDs: e.selectedIDs()})
	e.restore(snap, "undo")
	return true
}

// Redo reapplies the last undone snapshot.
func (e *Editor) Redo() bool {
	if e.Runtime != nil || len(e.redo) == 0 {
		return false
	}
	snap := e.redo[len(e.redo)-1]
	e.redo = e.redo[:len(e.redo)-1]
	e.undo = append(e.undo, worldSnapshot{world: e.World, selectedIDs: e.selectedIDs()})
	e.restore(snap, "redo")
	return true
}

func (e *Editor) restore(snap worldSnapshot, status string) {
	e.stopPlay()
	e.World = snap.world
	e.setSelection(e.objectsByIDs(snap.selectedIDs)...)
	e.drag = gizmoDrag{}
	e.marquee = marqueeDrag{}
	e.preEdit = nil
	e.nameEdit = nil
	e.Status = status
}

// drawUnsavedPrompt asks what to do with unsaved changes before a destructive
// scene action. It is a floating window centered on the display.
func (e *Editor) drawUnsavedPrompt(c *ui.UiContext) {
	if e.pendingAction == actionNone {
		return
	}
	const width, height = 460, 180
	size := c.GetIo().DisplaySize
	c.SetWindowPosition("Unsaved changes", (size.X-width)/2, (size.Y-height)/3)
	c.SetWindowSize("Unsaved changes", width, height)
	c.BeginWindow("Unsaved changes", &e.openPrompt)
	heading(c, "unsaved-title", "Unsaved changes")
	msg := "The scene has unsaved changes."
	switch e.pendingAction {
	case actionNew:
		msg = "Create a new scene and lose unsaved changes?"
	case actionLoad:
		msg = "Load another scene and lose unsaved changes?"
	case actionQuit:
		msg = "Quit the editor and lose unsaved changes?"
	}
	c.TextFitted("unsaved-text", width-40, msg)
	c.Row("unsaved-buttons", widgets.NoAlign, func() {
		if textButton(c, "unsaved-save", "Save") {
			e.ConfirmSave()
		}
		if textButton(c, "unsaved-discard", "Discard") {
			e.ConfirmDiscard()
		}
		if textButton(c, "unsaved-cancel", "Cancel") {
			e.CancelPending()
		}
	}, ui.RowGap(8))
	c.EndWindow()
}

func (e *Editor) drawToolbar(c *ui.UiContext) {
	c.BeginWindow("Toolbar", &e.openToolbar)
	c.Row("toolbar-row", widgets.NoAlign, func() {
		if e.Playing {
			if actionButton(c, "pause", "Pause") {
				e.stopPlay()
			}
		} else if actionButton(c, "play", "Play") {
			e.startPlay()
		}
		if actionButton(c, "step", "Step") {
			e.step()
		}
		if actionButton(c, "reset", "Reset") {
			e.stopPlay()
			e.Frames = 0
		}
		if actionButton(c, "save", "Save") {
			e.SaveScene()
		}
		if actionButton(c, "load", "Load") {
			e.RequestLoad(e.ScenePath)
		}
		if actionButton(c, "undo", "Undo") {
			e.Undo()
		}
		if actionButton(c, "redo", "Redo") {
			e.Redo()
		}
		if actionButton(c, "grid", "Grid") {
			e.ShowGrid = !e.ShowGrid
		}
		if actionButton(c, "fit", "Fit") {
			e.FitView()
		}
		if actionButton(c, "dock", "Dock") {
			e.ResetDockLayout()
		}
		paintLabel := "Paint"
		if e.PaintMode {
			paintLabel = "Paint on"
		}
		if actionButton(c, "paint", paintLabel) {
			e.TogglePaintMode()
		}
		tilesLabel := "Tiles"
		if e.TileMode {
			tilesLabel = "Tiles on"
		}
		if actionButton(c, "tiles", tilesLabel) {
			e.ToggleTileMode()
		}
		state := "editor"
		if e.Playing {
			state = "play"
		} else if e.Runtime != nil {
			state = "step preview"
		}
		if e.Unsaved() {
			state += " *"
		}
		grid := "off"
		if e.ShowGrid {
			grid = "on"
		}
		zoom := e.Camera.Zoom
		extra := ""
		if e.Session != nil {
			if camera := e.Session.Camera; camera != nil {
				zoom = camera.Zoom
			}
			extra = fmt.Sprintf("score: %d   hp: %d/%d", e.Session.Score, e.Session.Health, e.Session.MaxHealth)
			if e.Session.Deaths > 0 {
				extra += fmt.Sprintf("   deaths: %d", e.Session.Deaths)
			}
			if e.Session.Won {
				extra += "   level complete"
			}
			extra += "   "
		}
		c.Text("mode", fmt.Sprintf("%s   frames: %d   zoom: %.2f   grid: %s   %s%s",
			state, e.Frames, zoom, grid, extra, e.Status), ui.DefaultTextFlag)
	}, ui.RowGap(8))
	c.EndWindow()
}

// handleHotkeys processes editor shortcuts. It is ignored while a text field
// has focus so typing never triggers actions.
func (e *Editor) handleHotkeys(c *ui.UiContext) {
	io := c.GetIo()
	if !io.KeyPressedThisFrame {
		return
	}
	if c.FocusedTextInput != nil {
		// Escape leaves the field; the next press acts on the editor.
		if io.PressedKey == ui.GuiKey_Escape {
			c.FocusedTextInput = nil
		}
		return
	}
	if e.saveAsOpen {
		if io.PressedKey == ui.GuiKey_Escape {
			e.CancelSaveAs()
		}
		return
	}
	if e.recoveryOpen {
		return
	}
	// Quit stays available in play mode; every other shortcut is gameplay input.
	if io.IsKeyModPressed(ui.ModCtrl) && io.PressedKey == ui.GuiKey_Q {
		e.RequestQuit()
		return
	}
	if e.Playing || e.Runtime != nil {
		if io.PressedKey == ui.GuiKey_Escape {
			e.stopPlay()
		}
		return
	}
	ctrl := io.IsKeyModPressed(ui.ModCtrl)
	shift := io.IsKeyModPressed(ui.ModShift)
	switch io.PressedKey {
	case ui.GuiKey_Escape:
		if e.pendingAction != actionNone {
			e.CancelPending()
		} else if e.TileMode {
			e.ToggleTileMode()
		} else if e.PaintMode {
			e.TogglePaintMode()
		} else {
			e.setSelection()
		}
	case ui.GuiKey_B:
		e.TogglePaintMode()
	case ui.GuiKey_T:
		e.ToggleTileMode()
	case ui.GuiKey_Space:
		e.TogglePlay()
	case ui.GuiKey_Delete:
		if e.Runtime == nil && e.Selected != nil {
			e.captureUndo()
			if !e.DeleteSelected() {
				e.dropUndo()
			}
		}
	case ui.GuiKey_LeftArrow:
		e.nudgeSelected(-1, 0, shift)
	case ui.GuiKey_RightArrow:
		e.nudgeSelected(1, 0, shift)
	case ui.GuiKey_UpArrow:
		e.nudgeSelected(0, 1, shift)
	case ui.GuiKey_DownArrow:
		e.nudgeSelected(0, -1, shift)
	case ui.GuiKey_LeftBracket:
		e.rotateSelected(-15)
	case ui.GuiKey_RightBracket:
		e.rotateSelected(15)
	case ui.GuiKey_F:
		e.FitView()
	case ui.GuiKey_G:
		if !ctrl {
			e.ShowGrid = !e.ShowGrid
		}
	case ui.GuiKey_C:
		if ctrl {
			e.CopySelection()
		} else {
			e.ShowColliders = !e.ShowColliders
		}
	case ui.GuiKey_H:
		if !ctrl {
			e.captureUndo()
			if !e.ToggleHidden() {
				e.dropUndo()
			}
		}
	case ui.GuiKey_L:
		if !ctrl {
			e.captureUndo()
			if !e.ToggleLocked() {
				e.dropUndo()
			}
		}
	case ui.GuiKey_V:
		if ctrl {
			e.captureUndo()
			if !e.PasteClipboard() {
				e.dropUndo()
			}
		}
	case ui.GuiKey_A:
		if ctrl {
			e.setSelection(e.World.Objects()...)
		}
	case ui.GuiKey_D:
		if ctrl {
			e.captureUndo()
			if !e.DuplicateSelected() {
				e.dropUndo()
			}
		}
	case ui.GuiKey_P:
		if ctrl {
			e.captureUndo()
			ok := false
			if shift {
				ok = e.UnparentSelection()
			} else {
				ok = e.ParentSelection()
			}
			if !ok {
				e.dropUndo()
			}
		}
	case ui.GuiKey_Z:
		if ctrl {
			if shift {
				e.Redo()
			} else {
				e.Undo()
			}
		}
	case ui.GuiKey_Y:
		if ctrl {
			e.Redo()
		}
	case ui.GuiKey_N:
		if ctrl {
			e.requestNew(true)
		}
	case ui.GuiKey_S:
		if ctrl {
			if shift {
				e.RequestSaveAs()
			} else {
				e.SaveScene()
			}
		}
	case ui.GuiKey_O:
		if ctrl {
			e.requestLoad(true, e.ScenePath)
		}
	}
}

// TogglePlay starts a runtime snapshot or stops it.
func (e *Editor) TogglePlay() {
	if e.Playing {
		e.stopPlay()
		return
	}
	e.startPlay()
}

// DeleteSelected removes all selected objects and their subtrees from the
// editor world.
func (e *Editor) DeleteSelected() bool {
	selected := e.Selection()
	if e.Runtime != nil || len(selected) == 0 {
		return false
	}
	remaining := make([]*scene.GameObject, 0, len(selected))
	removed := 0
	for _, obj := range selected {
		if obj.Locked {
			remaining = append(remaining, obj)
			continue
		}
		if e.World.Remove(obj) {
			removed++
		}
	}
	if removed == 0 {
		e.Status = "selection is locked"
		return false
	}
	alive := remaining[:0]
	for _, obj := range remaining {
		if e.World.Contains(obj) {
			alive = append(alive, obj)
		}
	}
	e.setSelection(alive...)
	e.Status = fmt.Sprintf("deleted %d", removed)
	return true
}

// DuplicateSelected clones every selected object and its descendants with a
// small offset.
func (e *Editor) DuplicateSelected() bool {
	selected := e.Selection()
	if e.Runtime != nil || len(selected) == 0 {
		return false
	}
	copies, _ := e.cloneTrees(selected, engmath.Vec2{16, 16}, true)
	if len(copies) == 0 {
		e.Status = "selection is locked"
		return false
	}
	e.setSelection(copies...)
	e.Status = fmt.Sprintf("duplicated %d", len(copies))
	return true
}

// AddEmptyObject creates a sprite-less object at the center of the game view.
// It is the starting point for groups and hand-built hierarchies.
func (e *Editor) AddEmptyObject() *scene.GameObject {
	if e.Runtime != nil {
		return nil
	}
	obj := scene.NewGameObject("Object", e.snapPosition(e.viewportCenter()), engmath.Vec2{128, 128})
	e.World.Add(obj)
	obj.Name = fmt.Sprintf("Object %d", obj.ID)
	e.setSelection(obj)
	e.Status = "added " + obj.Name
	return obj
}

// GroupSelection wraps the selected roots into a new empty object placed at the
// center of their bounds. World transforms are kept, so nothing moves.
func (e *Editor) GroupSelection() *scene.GameObject {
	if e.Runtime != nil {
		return nil
	}
	roots := e.selectedRoots()
	if len(roots) == 0 {
		e.Status = "select objects to group"
		return nil
	}
	min, max := objectBounds(roots)
	center := min.Add(max.Sub(min).Mul(0.5))
	group := scene.NewGameObject("Group", center, engmath.Vec2{1, 1})
	e.World.Add(group)
	group.Name = fmt.Sprintf("Group %d", group.ID)
	for _, root := range roots {
		e.World.SetParent(root, group)
	}
	e.setSelection(group)
	e.Status = fmt.Sprintf("grouped %d", len(roots))
	return group
}

// CycleSprite assigns the next loaded asset to the selection's sprites. It
// creates a sprite when the object has none.
func (e *Editor) CycleSprite() bool {
	if e.Runtime != nil || e.Store == nil {
		return false
	}
	keys := e.Store.Keys()
	if len(keys) == 0 {
		e.Status = "no assets to assign"
		return false
	}
	changed := false
	for _, obj := range e.Selection() {
		if obj.Locked {
			continue
		}
		next := keys[0]
		if obj.Sprite != nil {
			current := -1
			for i, key := range keys {
				if key == obj.Sprite.Texture {
					current = i
					break
				}
			}
			if current >= 0 {
				next = keys[(current+1)%len(keys)]
			}
			obj.Sprite.Texture = next
		} else {
			obj.Sprite = scene.NewSprite(next)
		}
		changed = true
	}
	if changed {
		e.Status = "sprite changed"
	}
	return changed
}

// ClearSprite removes sprites from the selection.
func (e *Editor) ClearSprite() bool {
	if e.Runtime != nil {
		return false
	}
	changed := false
	for _, obj := range e.Selection() {
		if obj.Locked || obj.Sprite == nil {
			continue
		}
		obj.Sprite = nil
		changed = true
	}
	if changed {
		e.Status = "sprite removed"
	}
	return changed
}

// CopySelection stores independent copies of the selection and its descendants.
func (e *Editor) CopySelection() bool {
	selected := e.Selection()
	if len(selected) == 0 {
		return false
	}
	nodes := e.treeNodes(selected, false)
	if len(nodes) == 0 {
		return false
	}
	index := make(map[*scene.GameObject]int, len(nodes))
	for i, node := range nodes {
		index[node.object] = i
	}
	items := make([]clipboardItem, len(nodes))
	for i, node := range nodes {
		items[i] = clipboardItem{object: node.object.Clone(), parent: -1}
		if node.parent != nil {
			if parent, ok := index[node.parent]; ok {
				items[i].parent = parent
			}
		}
	}
	e.clipboard = items
	e.clipboardPaste = 0
	e.Status = fmt.Sprintf("copied %d", len(selected))
	return true
}

// PasteClipboard adds the copied tree with a growing offset.
func (e *Editor) PasteClipboard() bool {
	if e.Runtime != nil || len(e.clipboard) == 0 {
		return false
	}
	e.clipboardPaste++
	offset := engmath.Vec2{16 * float32(e.clipboardPaste), 16 * float32(e.clipboardPaste)}
	clones := make([]*scene.GameObject, len(e.clipboard))
	for i, item := range e.clipboard {
		cp := item.object.Clone()
		cp.Name = item.object.Name + " copy"
		cp.Transform.Position = cp.Transform.Position.Add(offset)
		cp.ID = 0
		cp.Locked = false
		clones[i] = e.World.Add(cp)
	}
	var roots []*scene.GameObject
	for i, item := range e.clipboard {
		if item.parent >= 0 && item.parent < len(clones) {
			e.World.SetParent(clones[i], clones[item.parent])
			continue
		}
		roots = append(roots, clones[i])
	}
	e.setSelection(roots...)
	e.Status = fmt.Sprintf("pasted %d", len(clones))
	return true
}

// ToggleHidden flips visibility for the whole selection.
func (e *Editor) ToggleHidden() bool {
	selected := e.Selection()
	if e.Runtime != nil || len(selected) == 0 {
		return false
	}
	hidden := !selected[0].Hidden
	for _, obj := range selected {
		obj.Hidden = hidden
	}
	e.Status = "visibility changed"
	return true
}

// TogglePlayer marks the primary object as the gameplay player.
func (e *Editor) TogglePlayer() bool {
	obj := e.Selected
	if e.Runtime != nil || obj == nil {
		return false
	}
	obj.Player = !obj.Player
	if obj.Player {
		obj.Solid, obj.Gravity, obj.Static = true, true, false
	}
	e.Status = "player toggled"
	return true
}

// TogglePatrol adds or removes a patrol path around the object's position.
func (e *Editor) TogglePatrol() bool {
	obj := e.Selected
	if e.Runtime != nil || obj == nil {
		return false
	}
	if obj.Patrol != nil {
		obj.Patrol = nil
		e.Status = "patrol removed"
		return true
	}
	x := obj.Transform.Position.X()
	obj.Patrol = &scene.PatrolData{
		MinX:  x - 100,
		MaxX:  x + 100,
		Speed: 60,
		Dir:   1,
	}
	obj.Static = false
	e.Status = "patrol added"
	return true
}

// CycleTrigger switches the primary object between no trigger, coin, goal,
// hazard and damage. Triggers are non-solid markers.
func (e *Editor) CycleTrigger() bool {
	obj := e.Selected
	if e.Runtime != nil || obj == nil {
		return false
	}
	switch obj.Trigger {
	case "":
		obj.Trigger = "coin"
	case "coin":
		obj.Trigger = "goal"
	case "goal":
		obj.Trigger = "hazard"
	case "hazard":
		obj.Trigger = "damage"
	default:
		obj.Trigger = ""
	}
	if obj.Trigger != "" && obj.Trigger != "damage" {
		// Pickups and hazards are markers; damage enemies keep their physics.
		obj.Solid = false
		obj.Static = true
	}
	e.Status = "trigger: " + obj.Trigger
	return true
}

// ToggleCameraTarget makes the play camera follow the primary object, or
// clears the follow target when it is already set.
func (e *Editor) ToggleCameraTarget() bool {
	obj := e.Selected
	if obj == nil {
		return false
	}
	if e.World.Game.CameraTarget == obj.ID {
		e.World.Game.CameraTarget = 0
		e.Status = "camera: player"
	} else {
		e.World.Game.CameraTarget = obj.ID
		e.Status = "camera follows " + obj.Name
	}
	return true
}

// ToggleAnimation adds or removes a horizontal sprite-sheet animation. The
// frame count is inferred from the texture when it is a square-frame strip.
func (e *Editor) ToggleAnimation() bool {
	obj := e.Selected
	if e.Runtime != nil || obj == nil || obj.Sprite == nil {
		return false
	}
	if obj.Animation != nil {
		obj.Animation = nil
		e.Status = "animation off"
		return true
	}
	frames, rows := 4, 1
	if e.Store != nil {
		if tex, ok := e.Store.Get(obj.Sprite.Texture); ok {
			frames, rows = animationGrid(tex.Width(), tex.Height(), obj.Sprite.UV)
		}
	}
	obj.Animation = &scene.Animation{Frames: frames, Rows: rows, FPS: 8, Loop: true}
	e.Status = "animation on"
	return true
}

// animationGrid infers the frame grid from the sprite's current UV cell. When
// the UV covers the whole texture it falls back to the square-strip heuristic
// (width/height frames in one row).
func animationGrid(width, height int, uv [4]float32) (frames, rows int) {
	frames, rows = 4, 1
	if width <= 0 || height <= 0 {
		return frames, rows
	}
	if n := width / height; n > 0 {
		frames = n
	}
	cellW := int(math.Round(math.Abs(float64(uv[2]-uv[0])) * float64(width)))
	cellH := int(math.Round(math.Abs(float64(uv[3]-uv[1])) * float64(height)))
	if cellW > 0 && cellH > 0 && cellW <= width && cellH <= height &&
		width%cellW == 0 && height%cellH == 0 {
		f, r := width/cellW, height/cellH
		if f > 0 && (f != 1 || r != 1) {
			return f, r
		}
	}
	if frames < 1 {
		frames = 1
	}
	return frames, rows
}

// ToggleAnimationLoop flips looping for the selected animation.
func (e *Editor) ToggleAnimationLoop() bool {
	obj := e.Selected
	if e.Runtime != nil || obj == nil || obj.Animation == nil {
		return false
	}
	obj.Animation.Loop = !obj.Animation.Loop
	return true
}

// ToggleAnimationStates enables idle/run/jump/fall clips. Turning it on with
// empty clips fills a sensible default: four rows if the sheet has them, or a
// single frame for idle and the last frame for jump/fall otherwise.
func (e *Editor) ToggleAnimationStates() bool {
	obj := e.Selected
	if e.Runtime != nil || obj == nil || obj.Animation == nil {
		return false
	}
	a := obj.Animation
	a.States = !a.States
	if a.States && a.Run.Count == 0 && a.Jump.Count == 0 && a.Fall.Count == 0 {
		rows := a.Rows
		if rows < 1 {
			rows = 1
		}
		if rows < 2 {
			a.Idle = scene.Clip{Row: 0, First: 0, Count: 1}
			a.Run = scene.Clip{Row: 0, First: 0, Count: a.Frames}
			a.Jump = scene.Clip{Row: 0, First: a.Frames - 1, Count: 1}
			a.Fall = scene.Clip{Row: 0, First: a.Frames - 1, Count: 1}
		} else {
			a.Idle = scene.Clip{Row: 0, Count: a.Frames}
			a.Run = scene.Clip{Row: min(1, rows-1), Count: a.Frames}
			a.Jump = scene.Clip{Row: min(2, rows-1), Count: a.Frames}
			a.Fall = scene.Clip{Row: min(3, rows-1), Count: a.Frames}
		}
	}
	if a.States {
		e.Status = "animation states on"
	} else {
		e.Status = "animation states off"
	}
	return true
}

// ResetUV restores the full-texture UV rectangle.
func (e *Editor) ResetUV() bool {
	obj := e.Selected
	if e.Runtime != nil || obj == nil || obj.Sprite == nil {
		return false
	}
	obj.Sprite.UV = [4]float32{0, 1, 1, 0}
	return true
}

// ToggleCollider switches between the automatic transform collider and a
// custom rectangle initialized from the current size.
func (e *Editor) ToggleCollider() bool {
	obj := e.Selected
	if e.Runtime != nil || obj == nil {
		return false
	}
	if obj.Collider != nil {
		obj.Collider = nil
		e.Status = "collider: auto"
		return true
	}
	obj.Collider = &scene.Collider{W: obj.Transform.Scale.X(), H: obj.Transform.Scale.Y()}
	e.Status = "collider: custom"
	return true
}

// ToggleOneWay makes a solid object collide only from above.
func (e *Editor) ToggleOneWay() bool {
	obj := e.Selected
	if e.Runtime != nil || obj == nil {
		return false
	}
	obj.OneWay = !obj.OneWay
	if obj.OneWay {
		obj.Solid = true
	}
	e.Status = "one-way toggled"
	return true
}

// ToggleLadder marks the primary object as a non-solid climb zone.
func (e *Editor) ToggleLadder() bool {
	obj := e.Selected
	if e.Runtime != nil || obj == nil {
		return false
	}
	obj.Ladder = !obj.Ladder
	if obj.Ladder {
		obj.Solid = false
		obj.Static = true
	}
	e.Status = "ladder toggled"
	return true
}

// ToggleStatic flips the immovable flag for the whole selection.
func (e *Editor) ToggleStatic() bool {
	selected := e.Selection()
	if e.Runtime != nil || len(selected) == 0 {
		return false
	}
	static := !selected[0].Static
	for _, obj := range selected {
		obj.Static = static
	}
	e.Status = "static changed"
	return true
}

// ToggleGravity flips the gravity flag for the whole selection.
func (e *Editor) ToggleGravity() bool {
	selected := e.Selection()
	if e.Runtime != nil || len(selected) == 0 {
		return false
	}
	gravity := !selected[0].Gravity
	for _, obj := range selected {
		obj.Gravity = gravity
	}
	e.Status = "gravity changed"
	return true
}

// ToggleSolid flips the collision flag for the whole selection.
func (e *Editor) ToggleSolid() bool {
	selected := e.Selection()
	if e.Runtime != nil || len(selected) == 0 {
		return false
	}
	solid := !selected[0].Solid
	for _, obj := range selected {
		obj.Solid = solid
	}
	e.Status = "solid changed"
	return true
}

// ToggleLocked flips the lock flag for the whole selection.
func (e *Editor) ToggleLocked() bool {
	selected := e.Selection()
	if e.Runtime != nil || len(selected) == 0 {
		return false
	}
	locked := !selected[0].Locked
	for _, obj := range selected {
		obj.Locked = locked
	}
	e.Status = "lock changed"
	return true
}

// ParentSelection attaches every other selected object to the primary one and
// keeps the new group selected.
func (e *Editor) ParentSelection() bool {
	selected := e.Selection()
	if e.Runtime != nil || len(selected) < 2 {
		e.Status = "select two or more objects"
		return false
	}
	parent := selected[0]
	moved := 0
	for _, obj := range selected[1:] {
		if e.World.SetParent(obj, parent) {
			moved++
		}
	}
	if moved == 0 {
		e.Status = "nothing to parent"
		return false
	}
	e.setSelection(parent)
	e.collapsed[parent.ID] = false
	e.Status = fmt.Sprintf("parented %d", moved)
	return true
}

// UnparentSelection detaches every selected object from its parent.
func (e *Editor) UnparentSelection() bool {
	selected := e.Selection()
	if e.Runtime != nil || len(selected) == 0 {
		return false
	}
	moved := 0
	for _, obj := range selected {
		if obj.Parent() != nil && e.World.SetParent(obj, nil) {
			moved++
		}
	}
	if moved == 0 {
		e.Status = "nothing to detach"
		return false
	}
	e.Status = fmt.Sprintf("detached %d", moved)
	return true
}

// treeNodes orders the selection and its descendants parents-first. Nodes
// below a locked object are skipped when skipLocked is set.
func (e *Editor) treeNodes(selected []*scene.GameObject, skipLocked bool) []treeNode {
	included := make(map[*scene.GameObject]bool)
	var mark func(obj *scene.GameObject)
	mark = func(obj *scene.GameObject) {
		if obj == nil || included[obj] || !e.World.Contains(obj) {
			return
		}
		if skipLocked && obj.Locked {
			return
		}
		included[obj] = true
		for _, child := range obj.Children() {
			mark(child)
		}
	}
	for _, obj := range selected {
		mark(obj)
	}
	roots := make([]*scene.GameObject, 0, len(selected))
	for _, obj := range e.World.Objects() {
		if !included[obj] {
			continue
		}
		if parent := obj.Parent(); parent != nil && included[parent] {
			continue
		}
		roots = append(roots, obj)
	}
	var nodes []treeNode
	var walk func(obj, parent *scene.GameObject)
	walk = func(obj, parent *scene.GameObject) {
		nodes = append(nodes, treeNode{object: obj, parent: parent})
		for _, child := range obj.Children() {
			if included[child] {
				walk(child, obj)
			}
		}
	}
	for _, root := range roots {
		walk(root, nil)
	}
	return nodes
}

// cloneTrees copies nodes into the world with an offset and returns the clones
// of the requested objects plus the clone roots.
func (e *Editor) cloneTrees(selected []*scene.GameObject, offset engmath.Vec2, skipLocked bool) ([]*scene.GameObject, []*scene.GameObject) {
	nodes := e.treeNodes(selected, skipLocked)
	if len(nodes) == 0 {
		return nil, nil
	}
	clones := make(map[*scene.GameObject]*scene.GameObject, len(nodes))
	selectedClones := make([]*scene.GameObject, 0, len(selected))
	var roots []*scene.GameObject
	for _, node := range nodes {
		cp := node.object.Clone()
		cp.Name = node.object.Name + " copy"
		cp.Transform.Position = cp.Transform.Position.Add(offset)
		cp.ID = 0
		clones[node.object] = e.World.Add(cp)
		if node.parent == nil {
			roots = append(roots, cp)
		}
	}
	for _, node := range nodes {
		if node.parent == nil {
			continue
		}
		e.World.SetParent(clones[node.object], clones[node.parent])
	}
	for _, obj := range selected {
		if clone := clones[obj]; clone != nil {
			selectedClones = append(selectedClones, clone)
		}
	}
	return selectedClones, roots
}

// selectedRoots returns unlocked selected objects that have no selected
// ancestor. Their subtrees move together, so children are not moved twice.
func (e *Editor) selectedRoots() []*scene.GameObject {
	selected := e.Selection()
	isSelected := make(map[*scene.GameObject]bool, len(selected))
	for _, obj := range selected {
		isSelected[obj] = true
	}
	roots := make([]*scene.GameObject, 0, len(selected))
	for _, obj := range selected {
		if obj.Locked {
			continue
		}
		if parent := obj.Parent(); parent != nil && isSelected[parent] {
			continue
		}
		roots = append(roots, obj)
	}
	return roots
}

func (e *Editor) translateTree(obj *scene.GameObject, delta engmath.Vec2) {
	if obj == nil || delta == (engmath.Vec2{}) {
		return
	}
	obj.Transform.Position = obj.Transform.Position.Add(delta)
	for _, child := range obj.Descendants() {
		child.Transform.Position = child.Transform.Position.Add(delta)
	}
}

// AlignSelection snaps the selected roots to one edge of their common bounds.
func (e *Editor) AlignSelection(mode alignMode) bool {
	if e.Runtime != nil {
		return false
	}
	roots := e.selectedRoots()
	if len(roots) < 2 {
		e.Status = "select two or more objects"
		return false
	}
	min, max := objectBounds(roots)
	for _, obj := range roots {
		objMin, objMax := obj.Transform.AABB()
		var delta engmath.Vec2
		switch mode {
		case alignLeft:
			delta[0] = min.X() - objMin.X()
		case alignCenterX:
			delta[0] = (min.X()+max.X())/2 - (objMin.X()+objMax.X())/2
		case alignRight:
			delta[0] = max.X() - objMax.X()
		case alignBottom:
			delta[1] = min.Y() - objMin.Y()
		case alignMiddleY:
			delta[1] = (min.Y()+max.Y())/2 - (objMin.Y()+objMax.Y())/2
		case alignTop:
			delta[1] = max.Y() - objMax.Y()
		}
		e.translateTree(obj, delta)
	}
	e.Status = "aligned"
	return true
}

// DistributeSelection spaces the selected roots evenly between the first and
// last objects, keeping their order along the chosen axis.
func (e *Editor) DistributeSelection(horizontal bool) bool {
	if e.Runtime != nil {
		return false
	}
	roots := e.selectedRoots()
	if len(roots) < 3 {
		e.Status = "select three or more objects"
		return false
	}

	type span struct {
		object *scene.GameObject
		min    float32
		max    float32
	}
	spans := make([]span, 0, len(roots))
	for _, obj := range roots {
		objMin, objMax := obj.Transform.AABB()
		lo, hi := objMin.X(), objMax.X()
		if !horizontal {
			lo, hi = objMin.Y(), objMax.Y()
		}
		spans = append(spans, span{object: obj, min: lo, max: hi})
	}
	sort.SliceStable(spans, func(i, j int) bool { return spans[i].min < spans[j].min })

	first, last := spans[0], spans[len(spans)-1]
	total := float32(0)
	for _, s := range spans {
		total += s.max - s.min
	}
	gap := ((last.max - first.min) - total) / float32(len(spans)-1)
	cursor := first.min
	for _, s := range spans {
		delta := cursor - s.min
		if horizontal {
			e.translateTree(s.object, engmath.Vec2{delta, 0})
		} else {
			e.translateTree(s.object, engmath.Vec2{0, delta})
		}
		cursor += (s.max - s.min) + gap
	}
	e.Status = "distributed"
	return true
}

// rotateSelected adds delta degrees to every selected object.
func (e *Editor) rotateSelected(delta float32) {
	selected := e.Selection()
	if e.Runtime != nil || len(selected) == 0 {
		return
	}
	e.captureUndo()
	starts := e.dragStarts()
	if len(starts) == 0 {
		return
	}
	drivers := make(map[*scene.GameObject]objectStart, len(selected))
	for _, start := range starts {
		if start.driver == start.object {
			drivers[start.object] = start
		}
	}
	for _, start := range starts {
		if start.driver == start.object {
			start.object.Transform.Rotation = normalizeAngle(start.rotation + delta)
			continue
		}
		driver, ok := drivers[start.driver]
		if !ok {
			continue
		}
		center := driver.pos.Add(driver.scale.Mul(0.5))
		childCenter := start.pos.Add(start.scale.Mul(0.5))
		newCenter := center.Add(rotateVec(childCenter.Sub(center), delta))
		start.object.Transform.Position = newCenter.Sub(start.scale.Mul(0.5))
		start.object.Transform.Rotation = normalizeAngle(start.rotation + delta)
	}
	e.Status = "rotated"
}

// nudgeSelected moves the selection by 1 or 10 pixels.
func (e *Editor) nudgeSelected(dx, dy float32, big bool) {
	selected := e.Selection()
	if e.Runtime != nil || len(selected) == 0 {
		return
	}
	step := float32(1)
	if big {
		step = 10
	}
	e.captureUndo()
	for _, start := range e.dragStarts() {
		start.object.Transform.Position = start.pos.Add(engmath.Vec2{dx * step, dy * step})
	}
	e.Status = "moved"
}

// RefreshScenes reloads the scene file list from SceneDir.
func (e *Editor) RefreshScenes() {
	files, err := scene.ListFiles(e.SceneDir)
	if err != nil {
		e.Status = "scene list failed: " + err.Error()
		e.sceneFiles = nil
		return
	}
	e.sceneFiles = files
}

// NewScene replaces the world with an empty scene of the same bounds.
func (e *Editor) NewScene() {
	if e.blockedByRecovery() {
		return
	}
	bounds := e.World.Bounds
	e.stopPlay()
	e.PlayNextScene = ""
	e.World = scene.NewWorld()
	e.World.SetBounds(bounds.X(), bounds.Y())
	e.setSelection()
	e.ActiveLayer = 0
	e.TileMode = false
	e.FillMode = false
	e.AutoTile = false
	e.Frames = 0
	e.FitView()
	e.savedDoc = e.World.Document()
	e.autosaveClock = 0
	e.removeAutosave(e.ScenePath)
	e.Status = "new scene"
	e.RefreshScenes()
}

// RefreshPrefabs reloads the prefab list. A missing directory is not an error:
// prefabs are created on the first save.
func (e *Editor) RefreshPrefabs() {
	files, err := scene.ListFiles(e.PrefabDir)
	if err != nil {
		e.prefabs = nil
		return
	}
	e.prefabs = files
}

// fragmentFromSelection copies the selected trees into a standalone world whose
// bottom-left corner is at the origin.
func (e *Editor) fragmentFromSelection() *scene.World {
	nodes := e.treeNodes(e.Selection(), false)
	if len(nodes) == 0 {
		return nil
	}
	anchor := nodes[0].object.Transform.Position
	for _, node := range nodes {
		p := node.object.Transform.Position
		if p.X() < anchor.X() {
			anchor[0] = p.X()
		}
		if p.Y() < anchor.Y() {
			anchor[1] = p.Y()
		}
	}
	frag := scene.NewWorld()
	clones := make(map[*scene.GameObject]*scene.GameObject, len(nodes))
	for _, node := range nodes {
		cp := node.object.Clone()
		cp.Transform.Position = cp.Transform.Position.Sub(anchor)
		cp.ID = 0
		clones[node.object] = frag.Add(cp)
	}
	for _, node := range nodes {
		if node.parent != nil {
			frag.SetParent(clones[node.object], clones[node.parent])
		}
	}
	return frag
}

func prefabFileName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.NewReplacer("\\", "_", "/", "_", " ", "_").Replace(name)
	if name == "" {
		name = "prefab"
	}
	return name
}

// SavePrefabSelection writes the selected trees as a reusable prefab.
func (e *Editor) SavePrefabSelection() error {
	frag := e.fragmentFromSelection()
	if frag == nil {
		e.Status = "select objects to save a prefab"
		return fmt.Errorf("editor: empty prefab selection")
	}
	name := prefabFileName(e.prefabName)
	path := filepath.Join(e.PrefabDir, name+".json")
	if err := frag.Save(path); err != nil {
		e.Status = "prefab save failed: " + err.Error()
		return err
	}
	e.prefabName = name
	e.Status = "prefab saved: " + name
	e.RefreshPrefabs()
	return nil
}

// SpawnPrefab instantiates a saved prefab centered in the viewport.
func (e *Editor) SpawnPrefab(file string) bool {
	frag, err := scene.Load(filepath.Join(e.PrefabDir, file))
	if err != nil {
		e.Status = "prefab load failed: " + err.Error()
		return false
	}
	center := engmath.Vec2{160, 160}
	if e.Target != nil {
		tw, th := e.Target.Size()
		if tw > 0 && th > 0 {
			center = e.Camera.ScreenToWorld(float32(tw)/2, float32(th)/2, tw, th)
		}
	}
	min, max := objectBounds(frag.Objects())
	size := max.Sub(min)
	offset := center.Sub(min).Sub(size.Mul(0.5))
	roots := e.World.Instantiate(frag, offset)
	if len(roots) == 0 {
		e.Status = "prefab is empty"
		return false
	}
	e.setSelection(roots...)
	e.Status = "spawned prefab: " + strings.TrimSuffix(file, filepath.Ext(file))
	return true
}

// SaveScene writes the editor world to ScenePath.
func (e *Editor) SaveScene() error {
	if e.blockedByRecovery() {
		return fmt.Errorf("editor: recovery prompt is open")
	}
	if err := e.World.Save(e.ScenePath); err != nil {
		e.Status = "save failed: " + err.Error()
		return err
	}
	e.savedDoc = e.World.Document()
	e.autosaveClock = 0
	e.removeAutosave(e.ScenePath)
	e.Status = "saved"
	if dir := filepath.Dir(e.ScenePath); dir != "" && dir != "." {
		e.SceneDir = dir
	}
	e.RefreshScenes()
	return nil
}

// LoadScene replaces the editor world with the scene stored at ScenePath.
func (e *Editor) LoadScene() error {
	if e.blockedByRecovery() {
		return fmt.Errorf("editor: recovery prompt is open")
	}
	world, err := scene.Load(e.ScenePath)
	if err != nil {
		e.Status = "load failed: " + err.Error()
		return err
	}
	e.stopPlay()
	e.PlayNextScene = ""
	e.World = world
	e.savedDoc = e.World.Document()
	e.setSelection()
	e.ActiveLayer = 0
	e.TileMode = false
	e.FillMode = false
	e.AutoTile = false
	e.autosaveClock = 0
	e.removeAutosave(e.ScenePath)
	e.RefreshScenes()
	e.FitView()
	e.Status = "loaded"
	return nil
}

// RequestNew replaces the scene, asking first when it has unsaved changes.
func (e *Editor) RequestNew() { e.requestNew(false) }

func (e *Editor) requestNew(capture bool) {
	if e.pendingAction != actionNone || e.blockedByRecovery() {
		return
	}
	if !e.Unsaved() {
		if capture {
			e.captureUndo()
		}
		e.NewScene()
		return
	}
	e.startPending(actionNew, "")
}

// RequestLoad loads path (ScenePath when empty), asking first when the current
// scene has unsaved changes.
func (e *Editor) RequestLoad(path string) { e.requestLoad(false, path) }

func (e *Editor) requestLoad(capture bool, path string) {
	if e.pendingAction != actionNone || e.blockedByRecovery() {
		return
	}
	if path == "" {
		path = e.ScenePath
	}
	if !e.Unsaved() {
		if capture {
			e.captureUndo()
		}
		e.loadScenePath(path)
		return
	}
	e.startPending(actionLoad, path)
}

// RequestQuit quits the editor, asking first when the scene is unsaved.
func (e *Editor) RequestQuit() {
	if e.pendingAction != actionNone {
		return
	}
	if e.recoveryOpen {
		// Keep the snapshot for the next launch; quitting is not a decision
		// about recovery.
		e.QuitRequested = true
		return
	}
	if !e.Unsaved() {
		e.removeAutosave(e.ScenePath)
		e.QuitRequested = true
		return
	}
	e.startPending(actionQuit, "")
}

// CancelPending dismisses the unsaved-changes prompt.
func (e *Editor) CancelPending() {
	if e.pendingAction == actionNone {
		return
	}
	e.pendingAction = actionNone
	e.pendingPath = ""
	e.Status = "cancelled"
}

// ConfirmSave saves the scene and runs the pending action.
func (e *Editor) ConfirmSave() bool {
	if e.pendingAction == actionNone {
		return false
	}
	if err := e.SaveScene(); err != nil {
		return false
	}
	e.finishPending()
	return true
}

// ConfirmDiscard runs the pending action without saving.
func (e *Editor) ConfirmDiscard() {
	if e.pendingAction == actionNone {
		return
	}
	e.removeAutosave(e.ScenePath)
	e.finishPending()
}

func (e *Editor) startPending(action sceneAction, path string) {
	e.pendingAction = action
	e.pendingPath = path
	e.Status = "unsaved changes"
}

func (e *Editor) finishPending() {
	action := e.pendingAction
	path := e.pendingPath
	e.pendingAction = actionNone
	e.pendingPath = ""
	switch action {
	case actionNew:
		e.NewScene()
	case actionLoad:
		e.loadScenePath(path)
	case actionQuit:
		e.QuitRequested = true
	}
}

func (e *Editor) loadScenePath(path string) {
	if path != "" {
		e.ScenePath = path
	}
	_ = e.LoadScene()
}

// FitView frames the selection, or the whole play area when nothing is selected.
func (e *Editor) FitView() {
	if e.Target == nil {
		return
	}
	tw, th := e.Target.Size()
	if selected := e.Selection(); len(selected) > 0 {
		min, max := objectBounds(selected)
		e.Camera.FitRect(min, max.Sub(min), tw, th, 40)
		return
	}
	if e.World.Bounds.X() > 0 && e.World.Bounds.Y() > 0 {
		e.Camera.FitToBounds(e.World.Bounds, tw, th, 20)
		return
	}
	e.Camera.Position = engmath.Vec2{}
	e.Camera.Zoom = 1
}

// textButton draws a button sized from its label and the current font metrics.
func textButton(c *ui.UiContext, id, label string) bool {
	return c.Button(id, ui.Label(label), ui.Size(c.ControlWidth(label), c.ControlHeight()))
}

// actionButton draws a toolbar button with a centered label.
func actionButton(c *ui.UiContext, id, label string) bool {
	return textButton(c, id, label)
}

var (
	gridColor               = engmath.Vec4{0.16, 0.17, 0.20, 1}
	axisXColor              = engmath.Vec4{0.65, 0.18, 0.20, 1}
	axisYColor              = engmath.Vec4{0.18, 0.60, 0.28, 1}
	selectionColor          = engmath.Vec4{1, 0.72, 0.18, 1}
	secondarySelectionColor = engmath.Vec4{0.40, 0.72, 1, 1}
	lockedColor             = engmath.Vec4{1, 0.35, 0.30, 1}
	handleColor             = engmath.Vec4{1, 0.88, 0.42, 1}
	colliderColor           = engmath.Vec4{0.20, 0.80, 0.45, 0.9}
	oneWayColor             = engmath.Vec4{1.00, 0.78, 0.25, 0.9}
	slopeColor              = engmath.Vec4{0.35, 0.85, 1.00, 0.9}
	marqueeColor            = engmath.Vec4{0.75, 0.85, 1, 1}
	marqueeFillColor        = engmath.Vec4{0.35, 0.55, 0.95, 0.18}
	hierarchySelectedColor  = engmath.Vec4{210, 140, 50, 1}
	hierarchyHiddenColor    = engmath.Vec4{90, 90, 96, 1}
	hierarchyLockedColor    = engmath.Vec4{160, 80, 80, 1}
	tileSelectionColor      = [4]float32{255, 210, 80, 1}
	inspectorTabColor       = [4]float32{58, 118, 186, 1}
)

// heading draws a panel title with the style's heading size and bold weight.
func heading(c *ui.UiContext, id, text string) {
	opts := []ui.WidgetOption{ui.Bold()}
	if c.CurrentStyle != nil && c.CurrentStyle.HeadingFontSize > 0 {
		opts = append(opts, ui.FontSize(c.CurrentStyle.HeadingFontSize))
	}
	c.Text(id, text, ui.DefaultTextFlag, opts...)
}

func (e *Editor) drawHierarchy(c *ui.UiContext) {
	c.BeginWindow("Hierarchy", &e.openHierarchy)
	heading(c, "hierarchy-title", "Scene objects")
	c.TextInput("hierarchy-filter", 260, 0, &e.hierarchyFilter)
	c.Row("hierarchy-create", widgets.NoAlign, func() {
		if textButton(c, "hierarchy-add", "Add") {
			e.AddEmptyObject()
		}
		if textButton(c, "hierarchy-group", "Group") {
			e.GroupSelection()
		}
	}, ui.RowGap(6))
	c.Row("hierarchy-tools", widgets.NoAlign, func() {
		if textButton(c, "hierarchy-parent", "Parent") {
			e.ParentSelection()
		}
		if textButton(c, "hierarchy-detach", "Detach") {
			e.UnparentSelection()
		}
	}, ui.RowGap(6))

	filter := strings.ToLower(strings.TrimSpace(e.hierarchyFilter))
	visible := e.hierarchyVisible(filter)
	io := c.GetIo()
	additive := io.IsKeyModPressed(ui.ModShift) || io.IsKeyModPressed(ui.ModCtrl)
	shown := 0
	for _, obj := range e.World.Objects() {
		if obj.Parent() != nil {
			continue
		}
		if visible != nil && !visible[obj] {
			continue
		}
		shown += e.drawHierarchyNode(c, obj, 0, filter, visible, additive)
	}
	if filter != "" && shown == 0 {
		c.Text("hierarchy-empty", "No matches", ui.DefaultTextFlag)
	}
	c.EndWindow()
}

// hierarchyVisible returns the objects matching the filter plus all of their
// ancestors. A nil result means "everything is visible".
func (e *Editor) hierarchyVisible(filter string) map[*scene.GameObject]bool {
	if filter == "" {
		return nil
	}
	visible := make(map[*scene.GameObject]bool)
	for _, obj := range e.World.Objects() {
		if !strings.Contains(strings.ToLower(obj.Name), filter) {
			continue
		}
		for node := obj; node != nil; node = node.Parent() {
			visible[node] = true
		}
	}
	return visible
}

func (e *Editor) drawHierarchyNode(c *ui.UiContext, obj *scene.GameObject, depth int, filter string, visible map[*scene.GameObject]bool, additive bool) int {
	if visible != nil && !visible[obj] {
		return 0
	}
	children := obj.Children()
	indent := float32(depth) * 16
	labelWidth := float32(150) - indent
	if labelWidth < 80 {
		labelWidth = 80
	}
	rowH := c.ControlHeight()

	c.Row(fmt.Sprintf("hierarchy-row-%d", obj.ID), widgets.NoAlign, func() {
		if indent > 0 {
			c.HSpace(fmt.Sprintf("hierarchy-indent-%d", obj.ID), indent)
		}
		if len(children) > 0 {
			mark := "+"
			if !e.collapsed[obj.ID] {
				mark = "-"
			}
			if c.Button(fmt.Sprintf("hierarchy-fold-%d", obj.ID), ui.Label(mark), ui.Size(22, rowH)) {
				e.collapsed[obj.ID] = !e.collapsed[obj.ID]
			}
		} else {
			c.HSpace(fmt.Sprintf("hierarchy-foldgap-%d", obj.ID), 22)
		}

		visibleLabel := "V"
		if obj.Hidden {
			visibleLabel = "H"
		}
		visOpts := []ui.WidgetOption{ui.Label(visibleLabel), ui.Size(28, rowH)}
		if obj.Hidden {
			visOpts = append(visOpts, ui.Color(hierarchyHiddenColor))
		}
		if c.Button(fmt.Sprintf("hierarchy-vis-%d", obj.ID), visOpts...) {
			obj.Hidden = !obj.Hidden
		}

		locked := "U"
		lockOpts := []ui.WidgetOption{ui.Label(locked), ui.Size(28, rowH)}
		if obj.Locked {
			locked = "L"
			lockOpts[0] = ui.Label(locked)
			lockOpts = append(lockOpts, ui.Color(hierarchyLockedColor))
		}
		if c.Button(fmt.Sprintf("hierarchy-lock-%d", obj.ID), lockOpts...) {
			obj.Locked = !obj.Locked
		}

		label := fmt.Sprintf("%s #%d", obj.Name, obj.ID)
		opts := []ui.WidgetOption{ui.Label(label), ui.Size(labelWidth, rowH)}
		switch {
		case e.isSelected(obj):
			opts = append(opts, ui.Color(hierarchySelectedColor))
		case obj.Hidden:
			opts = append(opts, ui.Color(hierarchyHiddenColor))
		case obj.Locked:
			opts = append(opts, ui.Color(hierarchyLockedColor))
		}
		if c.Button(fmt.Sprintf("hierarchy-%d", obj.ID), opts...) {
			if additive {
				e.toggleSelection(obj)
			} else {
				e.setSelection(obj)
			}
		}
	}, ui.RowGap(4))

	shown := 1
	expanded := !e.collapsed[obj.ID] || filter != ""
	if expanded {
		for _, child := range children {
			shown += e.drawHierarchyNode(c, child, depth+1, filter, visible, additive)
		}
	}
	return shown
}

func (e *Editor) drawViewport(c *ui.UiContext) {
	c.BeginWindow("Viewport", &e.openViewport)
	heading(c, "viewport-title", "Game view")

	_, _, bw, bh := c.ContentRect()
	if bw <= 0 || bh <= 0 {
		c.EndWindow()
		return
	}

	clicked := c.ImageAspect("viewport-image", bw, bh, e.Target.Texture())
	if w, ok := c.GetWidget("viewport-image"); ok {
		b := w.BoundingBox()
		c.BlockWindowDrag(b[0], b[1], b[2], b[3])

		tw, th := e.Target.Size()
		fw, fh := utils.FitSize(b[2], b[3], float32(tw), float32(th))
		e.viewportRect = [4]float32{
			b[0] + (b[2]-fw)/2,
			b[1] + (b[3]-fh)/2,
			fw, fh,
		}
	}

	io := c.GetIo()
	// The play camera follows the player; panning and zooming would fight it.
	if e.Session == nil && e.viewportRect[2] > 0 && e.viewportRect[3] > 0 &&
		pointIn(e.viewportRect, io.MousePos.X, io.MousePos.Y) {
		tw, th := e.Target.Size()
		sx := float32(tw) / e.viewportRect[2]
		sy := float32(th) / e.viewportRect[3]

		if io.MouseDown[2] || (io.MouseDown[1] && !e.TileMode) {
			e.Camera.Pan(io.MouseDelta.X*sx, io.MouseDelta.Y*sy)
		}
		if io.ScrollY != 0 {
			mx := (io.MousePos.X - e.viewportRect[0]) * sx
			my := (io.MousePos.Y - e.viewportRect[1]) * sy
			e.Camera.ZoomAt(mx, my, tw, th, 1+float32(io.ScrollY)*0.1)
		}
	}
	if e.Runtime == nil {
		switch {
		case e.TileMode:
			e.handleTilePaint(io)
		case e.PaintMode:
			e.handlePaint(io)
		default:
			e.handleViewportMouse(io, clicked)
		}
	}
	e.drawPlayHUD(c)
	c.EndWindow()
}

// drawPlayHUD paints score, health and deaths inside the game view during Play/Step.
// It is drawn after the viewport image, so the text stays above the scene.
func (e *Editor) drawPlayHUD(c *ui.UiContext) {
	s := e.Session
	if s == nil || e.viewportRect[2] <= 0 || e.viewportRect[3] <= 0 {
		return
	}
	msg := fmt.Sprintf("Score %d", s.Score)
	if s.Coins > 0 {
		msg = fmt.Sprintf("Score %d/%d", s.Score, s.Coins)
	}
	msg += fmt.Sprintf("   HP %d/%d   Deaths %d", s.Health, s.MaxHealth, s.Deaths)
	if s.Won {
		msg += "   complete"
	}
	x, y := e.viewportRect[0]+10, e.viewportRect[1]+8
	w, _ := c.MeasureText(msg)
	c.OverlayRect("play-hud-bg", x-6, y-4, w+16, c.ControlHeight()+6, [4]float32{0, 0, 0, 0.72})
	c.GlobalWidgetSpace("play-hud", x, y, w+4, c.ControlHeight(),
		ui.Resizable|ui.IgnoreClipping, func() {
			c.Text("play-hud-text", msg, ui.DefaultTextFlag)
		})
}

func pointIn(r [4]float32, x, y float32) bool {
	return x >= r[0] && x <= r[0]+r[2] && y >= r[1] && y <= r[1]+r[3]
}

func (e *Editor) handleViewportMouse(io *ui.Io, clicked bool) {
	if e.viewportRect[2] <= 0 || e.viewportRect[3] <= 0 {
		return
	}
	additive := io.IsKeyModPressed(ui.ModShift) || io.IsKeyModPressed(ui.ModCtrl)

	if clicked {
		e.drag = gizmoDrag{}
		e.marquee = marqueeDrag{}
		if !pointIn(e.viewportRect, io.MousePos.X, io.MousePos.Y) {
			return
		}

		world := e.worldAt(io.MousePos.X, io.MousePos.Y)
		if len(e.selectionList()) == 1 && e.Selected != nil && !e.Selected.Hidden && !e.Selected.Locked {
			center := e.Selected.Transform.Center()
			if e.rotationHandlePos(e.Selected).Sub(world).Len() <= 10/e.zoom() {
				e.drag = gizmoDrag{
					mode:          gizmoRotate,
					object:        e.Selected,
					startMouse:    world,
					center:        center,
					startRotation: e.Selected.Transform.Rotation,
					startAngle:    angleAt(center, world),
				}
				return
			}
			if handle, ok := handleAt(e.Selected, world, 9/e.zoom()); ok {
				e.drag = gizmoDrag{
					mode:       gizmoScale,
					handle:     handle,
					object:     e.Selected,
					startMouse: world,
					starts:     e.dragStarts(),
				}
				return
			}
		}

		hit := e.pickAt(world)
		if hit != nil {
			if additive {
				e.toggleSelection(hit)
				return
			}
			if !e.isSelected(hit) {
				e.setSelection(hit)
			}
			e.drag = e.moveDrag(world)
			return
		}

		e.marquee = marqueeDrag{
			active:   true,
			additive: additive,
			start:    world,
			current:  world,
			base:     append([]*scene.GameObject(nil), e.selectionList()...),
		}
		if !additive {
			e.setSelection()
		}
		return
	}

	if !io.MouseDown[0] {
		if e.marquee.active {
			e.finishMarquee()
		}
		e.drag = gizmoDrag{}
		return
	}
	if e.marquee.active {
		e.marquee.current = e.worldAt(io.MousePos.X, io.MousePos.Y)
		return
	}
	if e.drag.mode == gizmoNone || e.drag.object == nil || len(e.drag.starts) == 0 {
		return
	}

	world := e.worldAt(io.MousePos.X, io.MousePos.Y)
	if io.IsKeyModPressed(ui.ModShift) {
		world = snapVec(world, e.snapStep())
	}

	switch e.drag.mode {
	case gizmoMove:
		delta := world.Sub(e.drag.startMouse)
		for _, start := range e.drag.starts {
			start.object.Transform.Position = start.pos.Add(delta)
		}
	case gizmoScale:
		start := e.drag.starts[0]
		pos, size := resizeObject(start, e.drag.handle, world, 8)
		start.object.Transform.Position = pos
		start.object.Transform.Scale = size
		for _, child := range e.drag.starts[1:] {
			scaleChildWithDriver(child, start, pos, size)
		}
	case gizmoRotate:
		rotation := e.drag.startRotation + float32((angleAt(e.drag.center, world)-e.drag.startAngle)*180/math.Pi)
		if io.IsKeyModPressed(ui.ModShift) {
			rotation = float32(math.Round(float64(rotation)/15) * 15)
		}
		e.drag.object.Transform.Rotation = normalizeAngle(rotation)
		delta := angleDelta(e.drag.startRotation, rotation)
		for _, start := range e.drag.starts[1:] {
			childCenter := start.pos.Add(start.scale.Mul(0.5))
			newCenter := e.drag.center.Add(rotateVec(childCenter.Sub(e.drag.center), delta))
			start.object.Transform.Position = newCenter.Sub(start.scale.Mul(0.5))
			start.object.Transform.Rotation = normalizeAngle(start.rotation + delta)
		}
	}
}

// TogglePaintMode enables the stamp brush. While it is on, a click-drag in the
// viewport paints copies of the selected object on the grid instead of
// selecting. Undo treats the whole stroke as one step.
func (e *Editor) TogglePaintMode() {
	e.PaintMode = !e.PaintMode
	e.paintActive = false
	e.paintSource = nil
	e.paintCells = nil
	e.paintHasLast = false
	e.TileMode = false
	e.FillMode = false
	e.tileActive = false
	e.tileHasLast = false
	if e.PaintMode {
		if e.Selected == nil {
			e.Status = "select an object to paint"
		} else if !e.ShowGrid || e.GridStep <= 0 {
			e.Status = "paint needs the grid (G)"
		} else {
			e.Status = "paint: " + e.Selected.Name
		}
		return
	}
	e.Status = "paint off"
}

func (e *Editor) handlePaint(io *ui.Io) {
	if e.viewportRect[2] <= 0 || e.viewportRect[3] <= 0 {
		return
	}
	inside := pointIn(e.viewportRect, io.MousePos.X, io.MousePos.Y)
	if io.MouseClicked[0] {
		if !inside {
			return
		}
		if !e.ShowGrid || e.GridStep <= 0 {
			e.Status = "paint needs the grid (G)"
			return
		}
		if e.Selected == nil {
			e.Status = "select an object to paint"
			return
		}
		e.paintSource = e.Selected
		e.paintCells = make(map[[2]int]bool)
		e.paintHasLast = false
		e.paintActive = true
		e.paintAt(io.MousePos)
	}
	if !e.paintActive {
		return
	}
	if io.MouseDown[0] && inside {
		e.paintAt(io.MousePos)
	}
	if io.MouseReleased[0] || !io.MouseDown[0] {
		e.paintActive = false
		e.paintSource = nil
		e.paintCells = nil
		e.paintHasLast = false
	}
}

func (e *Editor) paintAt(pos utils.Vec2) {
	cell := e.paintCellAt(pos)
	if e.paintHasLast {
		e.paintLine(e.paintLast, cell)
	} else {
		e.paintCell(cell)
	}
	e.paintLast = cell
	e.paintHasLast = true
}

func (e *Editor) paintCellAt(pos utils.Vec2) [2]int {
	world := e.worldAt(pos.X, pos.Y)
	step := float64(e.GridStep)
	if step <= 0 {
		return [2]int{}
	}
	return [2]int{
		int(math.Floor(float64(world.X()) / step)),
		int(math.Floor(float64(world.Y()) / step)),
	}
}

func (e *Editor) paintCell(cell [2]int) {
	if e.paintSource == nil || e.paintCells == nil {
		return
	}
	if e.paintCells[cell] {
		return
	}
	e.paintCells[cell] = true
	copy := e.paintSource.Clone()
	if copy == nil {
		return
	}
	copy.ID = 0
	copy.Locked = false
	copy.Transform.Position = engmath.Vec2{
		float32(cell[0]) * e.GridStep,
		float32(cell[1]) * e.GridStep,
	}
	e.World.Add(copy)
	e.Status = fmt.Sprintf("painted %d", len(e.paintCells))
}

// paintLine fills the grid cells along a segment so a fast drag leaves no gaps.
func (e *Editor) paintLine(from, to [2]int) {
	rasterLine(from, to, e.paintCell)
}

func rasterLine(from, to [2]int, visit func([2]int)) {
	dx := absInt(to[0] - from[0])
	dy := -absInt(to[1] - from[1])
	sx, sy := -1, -1
	if from[0] < to[0] {
		sx = 1
	}
	if from[1] < to[1] {
		sy = 1
	}
	err := dx + dy
	for {
		visit(from)
		if from[0] == to[0] && from[1] == to[1] {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			from[0] += sx
		}
		if e2 <= dx {
			err += dx
			from[1] += sy
		}
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// activeTilemap returns the tile layer edited by the brush, or nil.
func (e *Editor) activeTilemap() *scene.Tilemap {
	if e.World == nil || e.ActiveLayer < 0 || e.ActiveLayer >= len(e.World.Tilemaps) {
		return nil
	}
	return e.World.Tilemaps[e.ActiveLayer]
}

// setActiveLayer clamps the active layer index into the tile layer range.
func (e *Editor) setActiveLayer(index int) {
	if e.World == nil {
		e.ActiveLayer = 0
		return
	}
	n := len(e.World.Tilemaps)
	if index < 0 {
		index = 0
	}
	if n == 0 {
		e.ActiveLayer = 0
		return
	}
	if index >= n {
		index = n - 1
	}
	e.ActiveLayer = index
}

// MoveTileLayer swaps the active layer with its neighbour. Positive delta
// moves it toward the camera (later draw order), negative toward the back.
func (e *Editor) MoveTileLayer(delta int) bool {
	if e.Runtime != nil || e.World == nil {
		return false
	}
	i := e.ActiveLayer
	j := i + delta
	if i < 0 || i >= len(e.World.Tilemaps) || j < 0 || j >= len(e.World.Tilemaps) {
		e.Status = "layer is already at the edge"
		return false
	}
	return e.MoveTileLayerTo(i, j)
}

// MoveTileLayerTo moves a tile layer to another index, keeping the active
// layer on the moved layer. Indices are clamped to the existing stack.
func (e *Editor) MoveTileLayerTo(from, to int) bool {
	if e.Runtime != nil || e.World == nil {
		return false
	}
	n := len(e.World.Tilemaps)
	if from < 0 || from >= n || to < 0 || to >= n || from == to {
		return false
	}
	layer := e.World.Tilemaps[from]
	layers := make([]*scene.Tilemap, 0, n)
	layers = append(layers, e.World.Tilemaps[:from]...)
	layers = append(layers, e.World.Tilemaps[from+1:]...)
	layers = append(layers, nil)
	copy(layers[to+1:], layers[to:])
	layers[to] = layer
	e.World.Tilemaps = layers
	e.ActiveLayer = to
	e.Status = fmt.Sprintf("layer %d moved to %d", from+1, to+1)
	return true
}

// updateLayerDrag reorders the tile stack when a layer chip is dragged. A
// click without movement is left to the chip button (it selects the layer).
func (e *Editor) updateLayerDrag(io *ui.Io, rects [][4]float32) {
	if e.Runtime != nil {
		e.layerDragFrom = -1
		return
	}
	if io.MouseClicked[0] && e.layerDragFrom < 0 {
		for i, r := range rects {
			if r[2] <= 0 || !pointIn(r, io.MousePos.X, io.MousePos.Y) {
				continue
			}
			e.layerDragFrom = i
			e.layerDragTarget = i
			e.layerDragStartX = io.MousePos.X
			e.layerDragMoved = false
			break
		}
	}
	if e.layerDragFrom < 0 {
		return
	}
	if io.MouseDown[0] {
		dx := float32(math.Abs(float64(io.MousePos.X - e.layerDragStartX)))
		if dx > 6 {
			e.layerDragMoved = true
		}
		e.layerDragTarget = layerTargetAt(io.MousePos.X, rects, e.layerDragFrom)
	}
	if io.MouseReleased[0] {
		from, to := e.layerDragFrom, e.layerDragTarget
		moved := e.layerDragMoved
		e.layerDragFrom = -1
		e.layerDragTarget = -1
		e.layerDragMoved = false
		if moved && from != to {
			e.MoveTileLayerTo(from, to)
		}
	}
}

// layerTargetAt returns the chip nearest to x, or fallback when no chip is
// visible.
func layerTargetAt(x float32, rects [][4]float32, fallback int) int {
	best, bestDist := fallback, float32(math.MaxFloat32)
	for i, r := range rects {
		if r[2] <= 0 {
			continue
		}
		dist := float32(math.Abs(float64(x - (r[0] + r[2]/2))))
		if dist < bestDist {
			best, bestDist = i, dist
		}
	}
	return best
}

// ToggleTileLayerLock locks or unlocks the active layer for painting.
func (e *Editor) ToggleTileLayerLock() bool {
	tm := e.activeTilemap()
	if e.Runtime != nil || tm == nil {
		return false
	}
	tm.Locked = !tm.Locked
	if tm.Locked {
		e.Status = "layer locked"
	} else {
		e.Status = "layer unlocked"
	}
	return true
}

// ToggleTileMode enables the tile brush. Clicking the palette selects a tile;
// dragging over the viewport paints it into the active tile layer.
func (e *Editor) ToggleTileMode() {
	if e.TileMode {
		e.TileMode = false
		e.FillMode = false
		e.tileActive = false
		e.tileHasLast = false
		e.Status = "tiles off"
		return
	}
	if e.World == nil || e.activeTilemap() == nil {
		e.Status = "create a tilemap first"
		return
	}
	e.PaintMode = false
	e.paintActive = false
	e.paintSource = nil
	e.paintCells = nil
	e.TileMode = true
	e.FillMode = false
	e.tileActive = false
	e.tileHasLast = false
	e.Status = "tiles: paint or erase"
}

func (e *Editor) handleTilePaint(io *ui.Io) {
	if e.viewportRect[2] <= 0 || e.viewportRect[3] <= 0 || e.World == nil || e.activeTilemap() == nil {
		return
	}
	inside := pointIn(e.viewportRect, io.MousePos.X, io.MousePos.Y)
	if io.MouseClicked[1] {
		if inside {
			e.captureUndo()
			if !e.eraseTileAt(io.MousePos) {
				e.dropUndo()
			}
		}
		return
	}
	if io.MouseClicked[0] {
		if !inside {
			return
		}
		if e.FillMode {
			e.fillTileAt(io.MousePos)
			return
		}
		e.tileActive = true
		e.tileHasLast = false
		e.paintTileAt(io.MousePos)
	}
	if !e.tileActive {
		return
	}
	if io.MouseDown[0] && inside {
		e.paintTileAt(io.MousePos)
	}
	if io.MouseReleased[0] || !io.MouseDown[0] {
		e.tileActive = false
		e.tileHasLast = false
	}
}

// ToggleFillMode switches the bucket-fill brush on or off.
func (e *Editor) ToggleFillMode() {
	if e.World == nil || e.activeTilemap() == nil {
		return
	}
	e.FillMode = !e.FillMode
	if e.FillMode {
		e.Status = "fill: click a region"
		return
	}
	e.Status = "fill off"
}

func (e *Editor) fillTileAt(pos utils.Vec2) bool {
	return e.fillTileCells(e.tileCellAt(pos))
}

// fillTileCells flood-fills the connected region around start with the
// selected tile, or with the autotile block center when Auto is on.
func (e *Editor) fillTileCells(start [2]int) bool {
	tm := e.activeTilemap()
	if tm == nil || !tm.InBounds(start[0], start[1]) {
		return false
	}
	if tm.Locked {
		e.Status = "layer is locked"
		return false
	}
	from := tm.TileAt(start[0], start[1])
	target := e.TileIndex
	if target >= tm.AtlasTileCount() {
		target = -1
	}
	center := target
	if e.AutoTile {
		if target >= 0 {
			if !autoTemplateFits(tm, target) {
				e.Status = "autotile needs a 3x3 block around the selected tile"
				return false
			}
			center = target
			e.AutoCenter = center
		} else if !autoTemplateFits(tm, e.AutoCenter) {
			center = -1
		}
	}
	if !e.AutoTile && from == target {
		return false
	}
	if e.AutoTile && target < 0 && from < 0 {
		return false
	}

	match := func(col, row int) bool {
		tile := tm.TileAt(col, row)
		if !e.AutoTile {
			return tile == from
		}
		if from < 0 {
			return tile < 0
		}
		return inAutoBlock(tm, tile, center)
	}

	fill := target
	if e.AutoTile && target >= 0 {
		fill = center
	}
	queue := [][2]int{start}
	seen := map[[2]int]bool{start: true}
	region := make([][2]int, 0, 32)
	for len(queue) > 0 {
		cell := queue[0]
		queue = queue[1:]
		region = append(region, cell)
		tm.SetTile(cell[0], cell[1], fill)
		for _, n := range [4][2]int{
			{cell[0] - 1, cell[1]}, {cell[0] + 1, cell[1]},
			{cell[0], cell[1] - 1}, {cell[0], cell[1] + 1},
		} {
			if seen[n] || !tm.InBounds(n[0], n[1]) || !match(n[0], n[1]) {
				continue
			}
			seen[n] = true
			queue = append(queue, n)
		}
	}
	if len(region) == 0 {
		return false
	}
	if e.AutoTile && center >= 0 {
		for _, cell := range region {
			e.retileAutoBlock(tm, cell, center, target >= 0)
		}
	}
	e.Status = fmt.Sprintf("filled %d cells", len(region))
	return true
}

// eraseTileAt clears one tile under the cursor, repairing autotile edges.
func (e *Editor) eraseTileAt(pos utils.Vec2) bool {
	tm := e.activeTilemap()
	if tm == nil {
		return false
	}
	if tm.Locked {
		e.Status = "layer is locked"
		return false
	}
	cell := e.tileCellAt(pos)
	if !tm.InBounds(cell[0], cell[1]) || tm.TileAt(cell[0], cell[1]) < 0 {
		return false
	}
	tm.SetTile(cell[0], cell[1], -1)
	if e.AutoTile && autoTemplateFits(tm, e.AutoCenter) {
		e.retileAutoBlock(tm, cell, e.AutoCenter, false)
	}
	e.Status = fmt.Sprintf("erased %d,%d", cell[0], cell[1])
	return true
}

func (e *Editor) paintTileAt(pos utils.Vec2) {
	cell := e.tileCellAt(pos)
	if e.tileHasLast {
		rasterLine(e.tileLast, cell, e.paintTileCell)
	} else {
		e.paintTileCell(cell)
	}
	e.tileLast = cell
	e.tileHasLast = true
}

func (e *Editor) tileCellAt(pos utils.Vec2) [2]int {
	tm := e.activeTilemap()
	if tm == nil || tm.TileW <= 0 || tm.TileH <= 0 {
		return [2]int{}
	}
	world := e.worldAt(pos.X, pos.Y)
	return [2]int{
		int(math.Floor(float64((world.X() - tm.X) / float32(tm.TileW)))),
		int(math.Floor(float64((world.Y() - tm.Y) / float32(tm.TileH)))),
	}
}

func (e *Editor) paintTileCell(cell [2]int) {
	tm := e.activeTilemap()
	if tm == nil || !tm.InBounds(cell[0], cell[1]) {
		return
	}
	if tm.Locked {
		e.Status = "layer is locked"
		return
	}
	if e.AutoTile {
		e.paintAutoTileCell(cell)
		return
	}
	tile := e.TileIndex
	if tile >= tm.AtlasTileCount() {
		tile = -1
	}
	if tm.TileAt(cell[0], cell[1]) == tile {
		return
	}
	tm.SetTile(cell[0], cell[1], tile)
	if tile < 0 {
		e.Status = fmt.Sprintf("erased %d,%d", cell[0], cell[1])
		return
	}
	e.Status = fmt.Sprintf("tile %d at %d,%d", tile, cell[0], cell[1])
}

// autoTemplateFits reports whether center has a full 3x3 block around it.
func autoTemplateFits(tm *scene.Tilemap, center int) bool {
	if tm == nil || tm.AtlasCols < 3 || tm.AtlasRows < 3 || center < 0 || center >= tm.AtlasTileCount() {
		return false
	}
	col, row := center%tm.AtlasCols, center/tm.AtlasCols
	return col >= 1 && col < tm.AtlasCols-1 && row >= 1 && row < tm.AtlasRows-1
}

// inAutoBlock reports whether tile belongs to the 3x3 block centered on center.
func inAutoBlock(tm *scene.Tilemap, tile, center int) bool {
	if tm == nil || tile < 0 || center < 0 {
		return false
	}
	centerCol, centerRow := center%tm.AtlasCols, center/tm.AtlasCols
	col, row := tile%tm.AtlasCols, tile/tm.AtlasCols
	return col >= centerCol-1 && col <= centerCol+1 &&
		row >= centerRow-1 && row <= centerRow+1
}

// paintAutoTileCell fills a cell and re-tiles the neighboring cells that
// belong to the same 3x3 block. With TileIndex < 0 it erases and fixes edges.
func (e *Editor) paintAutoTileCell(cell [2]int) {
	tm := e.activeTilemap()
	if tm == nil || !tm.InBounds(cell[0], cell[1]) {
		return
	}
	center := e.TileIndex
	if center < 0 {
		center = e.AutoCenter
		tm.SetTile(cell[0], cell[1], -1)
		if autoTemplateFits(tm, center) {
			e.retileAutoBlock(tm, cell, center, false)
		}
		e.Status = fmt.Sprintf("autotile erase %d,%d", cell[0], cell[1])
		return
	}
	if !autoTemplateFits(tm, center) {
		e.Status = "autotile needs a 3x3 block around the selected tile"
		return
	}
	e.AutoCenter = center
	tm.SetTile(cell[0], cell[1], center)
	e.retileAutoBlock(tm, cell, center, true)
	e.Status = fmt.Sprintf("autotile at %d,%d", cell[0], cell[1])
}

// retileAutoBlock recalculates the painted cell and its neighbors that still
// carry a tile from the same 3x3 block.
func (e *Editor) retileAutoBlock(tm *scene.Tilemap, cell [2]int, center int, includeCenter bool) {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			col, row := cell[0]+dx, cell[1]+dy
			if !tm.InBounds(col, row) {
				continue
			}
			if dx == 0 && dy == 0 {
				if includeCenter {
					tm.Autotile3x3At(col, row, center)
				}
				continue
			}
			if inAutoBlock(tm, tm.TileAt(col, row), center) {
				tm.Autotile3x3At(col, row, center)
			}
		}
	}
}

// CycleTilemapSlope switches the active layer between flat, slope-right and
// slope-left. Slopes are solid and collide only from above.
func (e *Editor) CycleTilemapSlope() bool {
	tm := e.activeTilemap()
	if e.Runtime != nil || tm == nil {
		return false
	}
	switch tm.Slope {
	case 0:
		tm.Slope = 1
	case 1:
		tm.Slope = -1
	default:
		tm.Slope = 0
	}
	if tm.Slope != 0 {
		tm.Solid = true
	}
	switch tm.Slope {
	case 1:
		e.Status = "slope: rises right"
	case -1:
		e.Status = "slope: rises left"
	default:
		e.Status = "slope off"
	}
	return true
}

// ToggleTilemapOneWay flips the one-way flag of the active tile layer.
func (e *Editor) ToggleTilemapOneWay() bool {
	tm := e.activeTilemap()
	if e.Runtime != nil || tm == nil {
		return false
	}
	tm.OneWay = !tm.OneWay
	if tm.OneWay {
		tm.Solid = true
		e.Status = "layer: one-way"
	} else {
		e.Status = "layer: full solid"
	}
	return true
}

// ToggleAutoTile switches the 3x3 border brush on or off.
func (e *Editor) ToggleAutoTile() {
	if e.World == nil || e.activeTilemap() == nil {
		return
	}
	e.AutoTile = !e.AutoTile
	if !e.AutoTile {
		e.Status = "autotile off"
		return
	}
	if e.TileIndex < 0 {
		e.Status = "autotile: pick the center tile"
		return
	}
	if !autoTemplateFits(e.activeTilemap(), e.TileIndex) {
		e.Status = "autotile: the center needs a full 3x3 block"
		return
	}
	e.AutoCenter = e.TileIndex
	e.Status = "autotile on: select the center tile"
}

func (e *Editor) hasTexture(key string) bool {
	if e.Store == nil {
		return false
	}
	_, ok := e.Store.Get(key)
	return ok
}

// CycleTileAtlas switches the atlas used by the next CreateTilemap call.
func (e *Editor) CycleTileAtlas() bool {
	if e.Store == nil {
		return false
	}
	keys := e.Store.Keys()
	if len(keys) == 0 {
		e.Status = "no assets"
		return false
	}
	index := -1
	for i, key := range keys {
		if key == e.TileTexture {
			index = i
			break
		}
	}
	index = (index + 1) % len(keys)
	e.TileTexture = keys[index]
	e.Status = "tile atlas: " + e.TileTexture
	return true
}

// CreateTilemap builds a full-world grid from the selected atlas using 16px
// tiles. Existing tiles are replaced.
func (e *Editor) CreateTilemap() bool {
	if e.Runtime != nil || e.World == nil || e.Store == nil {
		return false
	}
	key := e.TileTexture
	if key == "" || !e.hasTexture(key) {
		keys := e.Store.Keys()
		if len(keys) == 0 {
			e.Status = "no assets"
			return false
		}
		key = keys[0]
		e.TileTexture = key
	}
	tex, ok := e.Store.Get(key)
	if !ok {
		return false
	}
	const tileW, tileH = 16, 16
	atlasCols := tex.Width() / tileW
	atlasRows := tex.Height() / tileH
	if atlasCols < 1 || atlasRows < 1 {
		e.Status = "atlas is smaller than a 16px tile"
		return false
	}
	cols := int(e.World.Bounds.X()) / tileW
	rows := int(e.World.Bounds.Y()) / tileH
	if cols <= 0 {
		cols = 40
	}
	if rows <= 0 {
		rows = 20
	}
	e.World.AddTilemap(scene.NewTilemap(key, tileW, tileH, cols, rows, atlasCols, atlasRows))
	e.ActiveLayer = len(e.World.Tilemaps) - 1
	e.TileIndex = 0
	e.AutoTile = false
	e.AutoCenter = 0
	e.Status = fmt.Sprintf("tilemap %dx%d from %s", cols, rows, key)
	return true
}

// selectTileIndex clamps and applies an atlas tile index.
func (e *Editor) selectTileIndex(index int) bool {
	tm := e.activeTilemap()
	if tm == nil {
		return false
	}
	count := tm.AtlasTileCount()
	if count <= 0 {
		return false
	}
	if index < -1 {
		index = -1
	} else if index >= count {
		index = count - 1
	}
	e.TileIndex = index
	if e.AutoTile {
		e.AutoCenter = index
	}
	return true
}

// tileLayerFlags returns a compact flag string for layer chips.
func tileLayerFlags(layer *scene.Tilemap) string {
	if layer == nil {
		return ""
	}
	flags := ""
	if layer.Solid {
		flags += "S"
	}
	if layer.OneWay {
		flags += "W"
	}
	if layer.Slope > 0 {
		flags += "R"
	} else if layer.Slope < 0 {
		flags += "L"
	}
	if layer.Locked {
		flags += "K"
	}
	if layer.Hidden {
		flags += "H"
	}
	return flags
}

// DuplicateTileLayer copies the active layer and inserts it above.
func (e *Editor) DuplicateTileLayer() bool {
	active := e.activeTilemap()
	if e.Runtime != nil || e.World == nil || active == nil || e.ActiveLayer < 0 ||
		e.ActiveLayer >= len(e.World.Tilemaps) {
		return false
	}
	e.captureUndo()
	layers := e.World.Tilemaps
	clone := active.Clone()
	at := e.ActiveLayer + 1
	layers = append(layers, nil)
	copy(layers[at+1:], layers[at:])
	layers[at] = clone
	e.World.Tilemaps = layers
	e.setActiveLayer(at)
	e.Status = "layer duplicated"
	return true
}

// AddTileLayer appends an empty tile layer with the background's grid and
// texture, and makes it the active layer.
func (e *Editor) AddTileLayer() bool {
	if e.Runtime != nil || e.World == nil || e.Store == nil {
		return false
	}
	key, tileW, tileH := e.TileTexture, 16, 16
	cols, rows, atlasCols, atlasRows := 40, 20, 1, 1
	if base := e.World.Tilemap(); base != nil {
		key = base.Texture
		tileW, tileH = base.TileW, base.TileH
		cols, rows = base.Cols, base.Rows
		atlasCols, atlasRows = base.AtlasCols, base.AtlasRows
	} else if tex, ok := e.Store.Get(key); ok && tileW > 0 && tileH > 0 {
		atlasCols, atlasRows = tex.Width()/tileW, tex.Height()/tileH
	}
	if key == "" || !e.hasTexture(key) {
		e.Status = "pick an atlas"
		return false
	}
	e.World.AddTilemap(scene.NewTilemap(key, tileW, tileH, cols, rows, atlasCols, atlasRows))
	e.ActiveLayer = len(e.World.Tilemaps) - 1
	e.TileMode = true
	e.Status = fmt.Sprintf("layer %d added", e.ActiveLayer+1)
	return true
}

// ClearTilemap empties every cell of the active layer but keeps the grid.
func (e *Editor) ClearTilemap() bool {
	tm := e.activeTilemap()
	if e.Runtime != nil || e.World == nil || tm == nil {
		return false
	}
	if tm.Locked {
		e.Status = "layer is locked"
		return false
	}
	tm.Fill(-1)
	e.Status = "layer cleared"
	return true
}

// RemoveTilemap deletes the active tile layer.
func (e *Editor) RemoveTilemap() bool {
	if e.Runtime != nil || e.World == nil || e.ActiveLayer < 0 || e.ActiveLayer >= len(e.World.Tilemaps) {
		return false
	}
	if e.World.Tilemaps[e.ActiveLayer].Locked {
		e.Status = "layer is locked"
		return false
	}
	layers := e.World.Tilemaps
	e.World.Tilemaps = append(layers[:e.ActiveLayer], layers[e.ActiveLayer+1:]...)
	e.setActiveLayer(e.ActiveLayer)
	e.TileMode = false
	e.FillMode = false
	e.AutoTile = false
	e.AutoCenter = 0
	e.Status = "layer removed"
	return true
}

func (e *Editor) dragStarts() []objectStart {
	list := e.selectionList()
	seen := make(map[*scene.GameObject]bool, len(list))
	starts := make([]objectStart, 0, len(list))
	add := func(obj, driver *scene.GameObject) {
		if obj == nil || obj.Locked || seen[obj] {
			return
		}
		seen[obj] = true
		starts = append(starts, objectStart{
			object:   obj,
			driver:   driver,
			pos:      obj.Transform.Position,
			scale:    obj.Transform.Scale,
			rotation: obj.Transform.Rotation,
		})
	}
	for _, obj := range list {
		if obj.Locked {
			continue
		}
		add(obj, obj)
		for _, child := range obj.Descendants() {
			add(child, obj)
		}
	}
	return starts
}

// rotateVec rotates v by deg degrees around the origin.
func rotateVec(v engmath.Vec2, deg float32) engmath.Vec2 {
	if deg == 0 {
		return v
	}
	rad := float64(deg) * math.Pi / 180
	cos, sin := float32(math.Cos(rad)), float32(math.Sin(rad))
	return engmath.Vec2{v.X()*cos - v.Y()*sin, v.X()*sin + v.Y()*cos}
}

// scaleChildWithDriver keeps a child at the same normalized offset inside its
// driver while the driver is resized.
func scaleChildWithDriver(child, driver objectStart, newPos, newSize engmath.Vec2) {
	transformChildWithDriver(child, driver, newPos, newSize, driver.rotation)
}

// transformChildWithDriver maps a child from the driver's old transform to its
// new one. It preserves the child's normalized offset, scales its size and adds
// the driver's rotation delta.
func transformChildWithDriver(child, driver objectStart, newPos, newScale engmath.Vec2, newRotation float32) {
	if driver.scale.X() == 0 || driver.scale.Y() == 0 {
		return
	}
	oldCenter := driver.pos.Add(driver.scale.Mul(0.5))
	newCenter := newPos.Add(newScale.Mul(0.5))
	childCenter := child.pos.Add(child.scale.Mul(0.5))
	local := rotateVec(childCenter.Sub(oldCenter), -driver.rotation)
	nx := local.X() / (driver.scale.X() / 2)
	ny := local.Y() / (driver.scale.Y() / 2)
	offset := rotateVec(engmath.Vec2{nx * newScale.X() / 2, ny * newScale.Y() / 2}, newRotation)
	scale := engmath.Vec2{
		child.scale.X() * newScale.X() / driver.scale.X(),
		child.scale.Y() * newScale.Y() / driver.scale.Y(),
	}
	child.object.Transform.Position = newCenter.Add(offset).Sub(scale.Mul(0.5))
	child.object.Transform.Scale = scale
	child.object.Transform.Rotation = normalizeAngle(child.rotation + angleDelta(driver.rotation, newRotation))
}

// propagateDescendants updates the subtrees after the driver was edited through
// the inspector or another direct transform change.
func (e *Editor) propagateDescendants(driver *scene.GameObject, oldPos, oldScale engmath.Vec2, oldRot float32) {
	if driver == nil {
		return
	}
	newPos, newScale, newRot := driver.Transform.Position, driver.Transform.Scale, driver.Transform.Rotation
	if newPos == oldPos && newScale == oldScale && newRot == oldRot {
		return
	}
	var starts []objectStart
	var collect func(node *scene.GameObject)
	collect = func(node *scene.GameObject) {
		for _, child := range node.Children() {
			if child.Locked {
				continue
			}
			starts = append(starts, objectStart{
				object:   child,
				driver:   driver,
				pos:      child.Transform.Position,
				scale:    child.Transform.Scale,
				rotation: child.Transform.Rotation,
			})
			collect(child)
		}
	}
	collect(driver)
	driverStart := objectStart{object: driver, pos: oldPos, scale: oldScale, rotation: oldRot}
	for _, start := range starts {
		transformChildWithDriver(start, driverStart, newPos, newScale, newRot)
	}
}

func angleAt(center, point engmath.Vec2) float32 {
	d := point.Sub(center)
	return float32(math.Atan2(float64(d.Y()), float64(d.X())))
}

func normalizeAngle(deg float32) float32 {
	for deg < 0 {
		deg += 360
	}
	for deg >= 360 {
		deg -= 360
	}
	return deg
}

// angleDelta returns the shortest signed rotation from one angle to another.
func angleDelta(from, to float32) float32 {
	delta := normalizeAngle(to - from)
	if delta > 180 {
		delta -= 360
	}
	return delta
}

// resizeObject resizes an object from a handle while keeping the opposite
// corner fixed. Rotation is handled in local space.
func resizeObject(start objectStart, handle int, mouse engmath.Vec2, minSize float32) (engmath.Vec2, engmath.Vec2) {
	signs := [4][2]float32{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}
	sx, sy := signs[handle][0], signs[handle][1]

	center := start.pos.Add(start.scale.Mul(0.5))
	rad := float64(start.rotation) * math.Pi / 180
	cos, sin := float32(math.Cos(rad)), float32(math.Sin(rad))

	ax := -sx * start.scale.X() / 2
	ay := -sy * start.scale.Y() / 2
	anchor := engmath.Vec2{
		center.X() + ax*cos - ay*sin,
		center.Y() + ax*sin + ay*cos,
	}

	dx, dy := mouse.X()-anchor.X(), mouse.Y()-anchor.Y()
	localX := dx*cos + dy*sin
	localY := -dx*sin + dy*cos

	width := float32(math.Max(float64(minSize), math.Abs(float64(localX))))
	height := float32(math.Max(float64(minSize), math.Abs(float64(localY))))
	cx, cy := sx*width/2, sy*height/2
	newCenter := engmath.Vec2{
		anchor.X() + cx*cos - cy*sin,
		anchor.Y() + cx*sin + cy*cos,
	}
	return engmath.Vec2{newCenter.X() - width/2, newCenter.Y() - height/2},
		engmath.Vec2{width, height}
}

func (e *Editor) rotationHandleBase(obj *scene.GameObject) engmath.Vec2 {
	corners := obj.Transform.Corners()
	return corners[2].Add(corners[3]).Mul(0.5)
}

func (e *Editor) rotationHandlePos(obj *scene.GameObject) engmath.Vec2 {
	base := e.rotationHandleBase(obj)
	dir := base.Sub(obj.Transform.Center())
	length := dir.Len()
	if length == 0 {
		dir = engmath.Vec2{0, 1}
		length = 1
	}
	return base.Add(dir.Mul(28 / e.zoom() / length))
}

func (e *Editor) drawTransformOutline(obj *scene.GameObject, thickness float32, clr engmath.Vec4) {
	corners := obj.Transform.Corners()
	for i := 0; i < 4; i++ {
		e.Renderer.DrawLine(corners[i], corners[(i+1)%4], thickness, clr)
	}
}

func (e *Editor) moveDrag(world engmath.Vec2) gizmoDrag {
	starts := e.dragStarts()
	var primary *scene.GameObject
	if len(starts) > 0 {
		primary = starts[0].object
	}
	return gizmoDrag{
		mode:       gizmoMove,
		object:     primary,
		startMouse: world,
		starts:     starts,
	}
}

func (e *Editor) finishMarquee() {
	if !e.marquee.active {
		return
	}
	min, size := marqueeRect(e.marquee.start, e.marquee.current)
	var hits []*scene.GameObject
	for _, obj := range e.World.Objects() {
		if !obj.Hidden && !obj.Locked && objectIntersects(obj, min, size) {
			hits = append(hits, obj)
		}
	}
	if e.marquee.additive {
		hits = append(e.marquee.base, hits...)
	}
	e.setSelection(hits...)
	e.marquee = marqueeDrag{}
}

func marqueeRect(a, b engmath.Vec2) (engmath.Vec2, engmath.Vec2) {
	minX := float32(math.Min(float64(a.X()), float64(b.X())))
	minY := float32(math.Min(float64(a.Y()), float64(b.Y())))
	maxX := float32(math.Max(float64(a.X()), float64(b.X())))
	maxY := float32(math.Max(float64(a.Y()), float64(b.Y())))
	return engmath.Vec2{minX, minY}, engmath.Vec2{maxX - minX, maxY - minY}
}

// objectBounds returns the union AABB of the objects.
func objectBounds(objects []*scene.GameObject) (min, max engmath.Vec2) {
	if len(objects) == 0 {
		return engmath.Vec2{}, engmath.Vec2{}
	}
	min, max = objects[0].Transform.AABB()
	for _, obj := range objects[1:] {
		objMin, objMax := obj.Transform.AABB()
		if objMin.X() < min.X() {
			min[0] = objMin.X()
		}
		if objMin.Y() < min.Y() {
			min[1] = objMin.Y()
		}
		if objMax.X() > max.X() {
			max[0] = objMax.X()
		}
		if objMax.Y() > max.Y() {
			max[1] = objMax.Y()
		}
	}
	return min, max
}

func objectIntersects(obj *scene.GameObject, min, size engmath.Vec2) bool {
	objMin, objMax := obj.Transform.AABB()
	return min.X() <= objMax.X() && objMin.X() <= min.X()+size.X() &&
		min.Y() <= objMax.Y() && objMin.Y() <= min.Y()+size.Y()
}

func (e *Editor) worldAt(x, y float32) engmath.Vec2 {
	tw, th := e.Target.Size()
	sx := float32(tw) / e.viewportRect[2]
	sy := float32(th) / e.viewportRect[3]
	return e.Camera.ScreenToWorld((x-e.viewportRect[0])*sx, (y-e.viewportRect[1])*sy, tw, th)
}

// viewportCenter returns the world point in the middle of the game view.
func (e *Editor) viewportCenter() engmath.Vec2 {
	if e.Target == nil {
		return engmath.Vec2{}
	}
	if e.viewportRect[2] > 0 && e.viewportRect[3] > 0 {
		return e.worldAt(e.viewportRect[0]+e.viewportRect[2]/2, e.viewportRect[1]+e.viewportRect[3]/2)
	}
	tw, th := e.Target.Size()
	if tw > 0 && th > 0 {
		return e.Camera.ScreenToWorld(float32(tw)/2, float32(th)/2, tw, th)
	}
	return engmath.Vec2{}
}

func (e *Editor) zoom() float32 {
	zoom := e.Camera.Zoom
	if zoom <= 0 {
		return 1
	}
	return zoom
}

func (e *Editor) snapStep() float32 {
	step := e.GridStep / 8
	if step < 1 {
		return 1
	}
	return step
}

func snapVec(v engmath.Vec2, step float32) engmath.Vec2 {
	if step <= 0 {
		return v
	}
	return engmath.Vec2{
		float32(math.Round(float64(v.X()/step))) * step,
		float32(math.Round(float64(v.Y()/step))) * step,
	}
}

func objectCorners(pos, scale engmath.Vec2) [4]engmath.Vec2 {
	return [4]engmath.Vec2{
		{pos.X(), pos.Y()},
		{pos.X() + scale.X(), pos.Y()},
		{pos.X() + scale.X(), pos.Y() + scale.Y()},
		{pos.X(), pos.Y() + scale.Y()},
	}
}

func pointInObject(obj *scene.GameObject, p engmath.Vec2) bool {
	return obj.Transform.Contains(p)
}

func handleAt(obj *scene.GameObject, p engmath.Vec2, radius float32) (int, bool) {
	for i, corner := range obj.Transform.Corners() {
		if corner.Sub(p).Len() <= radius {
			return i, true
		}
	}
	return 0, false
}

func resizeFromAnchor(anchor, mouse engmath.Vec2, minSize float32) (engmath.Vec2, engmath.Vec2) {
	x0, x1 := anchor.X(), mouse.X()
	if x1 < x0 {
		x0, x1 = x1, x0
	}
	y0, y1 := anchor.Y(), mouse.Y()
	if y1 < y0 {
		y0, y1 = y1, y0
	}
	if x1-x0 < minSize {
		if mouse.X() < anchor.X() {
			x0 = x1 - minSize
		} else {
			x1 = x0 + minSize
		}
	}
	if y1-y0 < minSize {
		if mouse.Y() < anchor.Y() {
			y0 = y1 - minSize
		} else {
			y1 = y0 + minSize
		}
	}
	return engmath.Vec2{x0, y0}, engmath.Vec2{x1 - x0, y1 - y0}
}

func (e *Editor) pickAt(world engmath.Vec2) *scene.GameObject {
	var best *scene.GameObject
	bestZ := -1 << 31
	for _, obj := range e.World.Objects() {
		if obj.Hidden || obj.Locked || !pointInObject(obj, world) {
			continue
		}
		z := 0
		if obj.Sprite != nil {
			z = obj.Sprite.Z
		}
		if best == nil || z >= bestZ {
			best = obj
			bestZ = z
		}
	}
	return best
}

func (e *Editor) drawAssets(c *ui.UiContext) {
	c.BeginWindow("Assets", &e.openAssets)
	rowH := c.ControlHeight()
	c.Row("assets-tabs-main", widgets.NoAlign, func() {
		e.assetTab(c, "assets-tab-files", "Files", 0)
		e.assetTab(c, "assets-tab-tiles", "Tiles", 1)
	}, ui.RowGap(6))
	c.Row("assets-tabs-extra", widgets.NoAlign, func() {
		e.assetTab(c, "assets-tab-prefabs", "Prefabs", 2)
		e.assetTab(c, "assets-tab-scenes", "Scenes", 3)
	}, ui.RowGap(6))
	_, _, contentW, _ := c.ContentRect()

	switch e.AssetsTab {
	case 1:
		e.drawTilesPanel(c, contentW)
	case 2:
		e.drawPrefabsPanel(c, rowH)
	case 3:
		e.drawScenesPanel(c, rowH)
	default:
		e.drawAssetFiles(c, contentW)
	}
	e.finishAssetDrag(c)
	c.EndWindow()
}

// assetTab draws one Assets tab button and switches the section.
func (e *Editor) assetTab(c *ui.UiContext, id, label string, index int) {
	opts := []ui.WidgetOption{
		ui.Label(label),
		ui.Size(c.ControlWidth(label)+6, c.ControlHeight()),
	}
	if e.AssetsTab == index {
		opts = append(opts, ui.Color(inspectorTabColor))
	}
	if c.Button(id, opts...) {
		e.AssetsTab = index
	}
}

func (e *Editor) drawAssetFiles(c *ui.UiContext, contentW float32) {
	all := []string(nil)
	if e.Store != nil {
		all = e.Store.Keys()
	}
	keys := filterAssetKeys(all, e.assetFilter)

	c.Row("assets-tools", widgets.NoAlign, func() {
		if textButton(c, "assets-rescan", "Rescan") {
			e.rescanAssets()
		}
		if e.Store != nil {
			c.Text("assets-count", fmt.Sprintf("%d/%d assets", len(keys), len(all)), ui.DefaultTextFlag)
		}
	}, ui.RowGap(8))
	c.Text("assets-filter-label", "Search", ui.DefaultTextFlag)
	c.TextInput("assets-filter", 200, 0, &e.assetFilter)
	c.Text("assets-drop-hint", "Drop PNG/JPG or a scene", ui.DefaultTextFlag)

	if e.Store != nil && e.assetSelection != "" {
		if tex, ok := e.Store.Get(e.assetSelection); ok {
			c.TextFitted("assets-selected", contentW, e.assetSelection)
			c.Text("assets-selected-info", fmt.Sprintf("%dx%d   used in %d",
				tex.Width(), tex.Height(), e.assetUsageCount(e.assetSelection)), ui.DefaultTextFlag)
			c.Row("assets-selected-actions", widgets.NoAlign, func() {
				if textButton(c, "assets-spawn", "Spawn") {
					e.spawn(e.assetSelection)
				}
			}, ui.RowGap(6))
		} else {
			e.assetSelection = ""
		}
	}

	columns := int((contentW + 8) / 72)
	if columns < 1 {
		columns = 1
	}
	for start := 0; start < len(keys); start += columns {
		end := start + columns
		if end > len(keys) {
			end = len(keys)
		}
		row := keys[start:end]
		c.Row(fmt.Sprintf("assets-row-%d", start), widgets.NoAlign, func() {
			for _, key := range row {
				tex, ok := e.Store.Get(key)
				if !ok {
					continue
				}
				if c.Image("asset-"+key, 64, 64, tex) {
					e.assetSelection = key
					e.dragAsset = key
					e.dragStart = engmath.Vec2{c.GetIo().MousePos.X, c.GetIo().MousePos.Y}
					e.setSelection()
				}
				if w, ok := c.GetWidget("asset-" + key); ok {
					b := w.BoundingBox()
					c.BlockWindowDrag(b[0], b[1], b[2], b[3])
					if e.assetSelection == key {
						c.OverlayRect("asset-selected-top-"+key, b[0], b[1], b[2], 2, tileSelectionColor)
						c.OverlayRect("asset-selected-bottom-"+key, b[0], b[1]+b[3]-2, b[2], 2, tileSelectionColor)
						c.OverlayRect("asset-selected-left-"+key, b[0], b[1], 2, b[3], tileSelectionColor)
						c.OverlayRect("asset-selected-right-"+key, b[0]+b[2]-2, b[1], 2, b[3], tileSelectionColor)
					}
				}
			}
		}, ui.RowGap(8))
	}
	if len(keys) == 0 {
		c.Text("assets-empty", "No matching assets", ui.DefaultTextFlag)
	}
}

// filterAssetKeys returns keys containing filter, case-insensitively.
func filterAssetKeys(keys []string, filter string) []string {
	filter = strings.TrimSpace(filter)
	if filter == "" {
		return keys
	}
	needle := strings.ToLower(filter)
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		if strings.Contains(strings.ToLower(key), needle) {
			out = append(out, key)
		}
	}
	return out
}

// assetUsageCount counts sprites and tilemap layers that reference key.
func (e *Editor) assetUsageCount(key string) int {
	if e.World == nil {
		return 0
	}
	count := 0
	for _, obj := range e.World.Objects() {
		if obj.Sprite != nil && obj.Sprite.Texture == key {
			count++
		}
	}
	for _, tm := range e.World.Tilemaps {
		if tm != nil && tm.Texture == key {
			count++
		}
	}
	return count
}

func (e *Editor) drawPrefabsPanel(c *ui.UiContext, rowH float32) {
	c.TextInput("prefab-name", 260, 0, &e.prefabName)
	c.Row("prefab-tools", widgets.NoAlign, func() {
		if textButton(c, "prefab-save", "Save sel") {
			e.SavePrefabSelection()
		}
		if textButton(c, "prefab-find", "Find") {
			e.RefreshPrefabs()
		}
	}, ui.RowGap(6))
	for _, file := range e.prefabs {
		file := file
		label := strings.TrimSuffix(file, filepath.Ext(file))
		if c.Button("prefab-"+file, ui.Label(label), ui.Size(260, rowH)) {
			e.SpawnPrefab(file)
		}
	}
	if len(e.prefabs) == 0 {
		c.Text("prefabs-empty", "No prefabs", ui.DefaultTextFlag)
	}
}

func (e *Editor) drawScenesPanel(c *ui.UiContext, rowH float32) {
	c.Row("scene-tools", widgets.NoAlign, func() {
		if textButton(c, "scene-new", "New") {
			e.RequestNew()
		}
		if textButton(c, "scene-save", "Save") {
			e.SaveScene()
		}
		if textButton(c, "scene-save-as", "Save As") {
			e.RequestSaveAs()
		}
	}, ui.RowGap(6))
	c.Row("scene-tools-load", widgets.NoAlign, func() {
		if textButton(c, "scene-load", "Load") {
			e.RequestLoad(e.ScenePath)
		}
		if textButton(c, "scene-find", "Find") {
			e.RefreshScenes()
		}
		if textButton(c, "scene-snapshot", "Snapshot") {
			if !e.Unsaved() {
				e.Status = "scene is already saved"
			} else if err := e.AutosaveNow(); err != nil {
				e.Status = "snapshot failed: " + err.Error()
			} else {
				e.Status = "snapshot saved"
			}
		}
	}, ui.RowGap(6))
	auto := "Autosave off"
	if e.AutosaveOn {
		auto = "Autosave on"
	}
	if textButton(c, "scene-autosave", auto) {
		e.AutosaveOn = !e.AutosaveOn
		e.autosaveClock = 0
	}
	if e.AutosaveOn {
		_, _, contentW, _ := c.ContentRect()
		c.TextFitted("scene-autosave-hint", contentW, fmt.Sprintf(
			"Snapshot every %.0f s while unsaved", e.AutosaveInterval))
	}
	c.TextInput("scene-path", 260, 0, &e.ScenePath)
	for _, name := range e.sceneFiles {
		name := name
		if c.Button("scene-file-"+name, ui.Label(name), ui.Size(260, rowH)) {
			e.RequestLoad(filepath.Join(e.SceneDir, name))
		}
	}
	if len(e.sceneFiles) == 0 {
		c.Text("scenes-empty", "No scene files", ui.DefaultTextFlag)
	}
}

// finishAssetDrag spawns an asset when a drag started in the Files tab ends.
func (e *Editor) finishAssetDrag(c *ui.UiContext) {
	io := c.GetIo()
	if e.dragAsset == "" || !io.MouseReleased[0] {
		return
	}
	key := e.dragAsset
	e.dragAsset = ""
	moved := e.dragStart.Sub(engmath.Vec2{io.MousePos.X, io.MousePos.Y}).LenSqr() > 25
	if e.viewportRect[2] > 0 && pointIn(e.viewportRect, io.MousePos.X, io.MousePos.Y) {
		tw, th := e.Target.Size()
		sx := float32(tw) / e.viewportRect[2]
		sy := float32(th) / e.viewportRect[3]
		mx := (io.MousePos.X - e.viewportRect[0]) * sx
		my := (io.MousePos.Y - e.viewportRect[1]) * sy
		e.spawnAt(key, e.Camera.ScreenToWorld(mx, my, tw, th))
		return
	}
	if !moved {
		e.spawn(key)
	}
}

// drawTilesPanel is the tile palette and tilemap controls in the Tiles tab.
func (e *Editor) drawTilesPanel(c *ui.UiContext, contentW float32) {
	if e.World == nil {
		return
	}
	if len(e.World.Tilemaps) == 0 {
		c.Row("tiles-setup", widgets.VerticalAlign, func() {

			c.Text("tiles-atlas", "Atlas: "+e.TileTexture, ui.DefaultTextFlag)
			if textButton(c, "tiles-atlas-cycle", "Cycle") {
				e.CycleTileAtlas()
			}
			if textButton(c, "tiles-create", "Create") {
				e.CreateTilemap()
			}
		}, ui.RowGap(6))
		c.Text("tiles-hint", "No tilemap: pick an atlas and press Create.", ui.DefaultTextFlag)
		return
	}
	e.setActiveLayer(e.ActiveLayer)
	tm := e.activeTilemap()
	if tm == nil {
		return
	}

	c.Row("tiles-layers", widgets.VerticalAlign, func() {
		if textButton(c, "tiles-layer-prev", "<") {
			e.setActiveLayer(e.ActiveLayer - 1)
		}
		c.Text("tiles-layer-idx", fmt.Sprintf("Layer %d/%d", e.ActiveLayer+1, len(e.World.Tilemaps)), ui.DefaultTextFlag)
		if textButton(c, "tiles-layer-next", ">") {
			e.setActiveLayer(e.ActiveLayer + 1)
		}
		if textButton(c, "tiles-layer-add", "Add") {
			e.AddTileLayer()
		}
	}, ui.RowGap(6))
	c.Row("tiles-layer-order", widgets.VerticalAlign, func() {
		if textButton(c, "tiles-layer-down", "Down") {
			e.MoveTileLayer(-1)
		}
		if textButton(c, "tiles-layer-up", "Up") {
			e.MoveTileLayer(1)
		}
		lock := "Lock off"
		if tm.Locked {
			lock = "Lock on"
		}
		if textButton(c, "tiles-layer-lock", lock) {
			e.ToggleTileLayerLock()
		}
	}, ui.RowGap(6))
	layerRowH := c.ControlHeight()
	c.Row("tiles-layer-list", widgets.NoAlign, func() {
		for i, layer := range e.World.Tilemaps {
			if layer == nil {
				continue
			}
			label := fmt.Sprintf("%d", i+1)
			opts := []ui.WidgetOption{ui.Label(label), ui.Size(34, layerRowH)}
			if i == e.ActiveLayer {
				opts = append(opts, ui.Color(inspectorTabColor))
			}
			if c.Button(fmt.Sprintf("tiles-layer-row-%d", i), opts...) {
				e.setActiveLayer(i)
			}
		}
		if textButton(c, "tiles-layer-dup", "Dup") {
			e.DuplicateTileLayer()
		}
	}, ui.RowGap(4))
	layerRects := make([][4]float32, len(e.World.Tilemaps))
	for i := range e.World.Tilemaps {
		if w, ok := c.GetWidget(fmt.Sprintf("tiles-layer-row-%d", i)); ok {
			layerRects[i] = w.BoundingBox()
		}
	}
	e.updateLayerDrag(c.GetIo(), layerRects)
	if e.layerDragFrom >= 0 && e.layerDragTarget >= 0 && e.layerDragTarget < len(layerRects) {
		r := layerRects[e.layerDragTarget]
		if r[2] > 0 {
			c.OverlayRect("tiles-layer-drop-top", r[0], r[1], r[2], 2, tileSelectionColor)
			c.OverlayRect("tiles-layer-drop-bottom", r[0], r[1]+r[3]-2, r[2], 2, tileSelectionColor)
		}
	}
	layerFlags := tileLayerFlags(tm)
	if layerFlags == "" {
		layerFlags = "-"
	}
	c.Text("tiles-info", fmt.Sprintf("Layer %d/%d  %s  %s",
		e.ActiveLayer+1, len(e.World.Tilemaps), tm.Texture, layerFlags), ui.DefaultTextFlag)
	c.Text("tiles-size", fmt.Sprintf("%dpx  %dx%d cells",
		tm.TileW, tm.Cols, tm.Rows), ui.DefaultTextFlag)
	alpha := tm.Alpha()
	c.Text("tiles-opacity-label", fmt.Sprintf("Opacity %d%%", int(alpha*100+0.5)), ui.DefaultTextFlag)
	c.Slider("tiles-opacity", &alpha, 0.05, 1)
	if alpha != tm.Opacity {
		tm.Opacity = alpha
	}
	if tm.Locked {
		c.Text("tiles-locked-hint", "Layer locked: unlock to paint.", ui.DefaultTextFlag)
	}
	c.Row("tiles-mode", widgets.VerticalAlign, func() {
		solid := "Solid off"
		if tm.Solid {
			solid = "Solid on"
		}
		if textButton(c, "tiles-solid", solid) {
			tm.Solid = !tm.Solid
		}
		oneWay := "One-way off"
		if tm.OneWay {
			oneWay = "One-way on"
		}
		if textButton(c, "tiles-oneway", oneWay) {
			e.ToggleTilemapOneWay()
		}
	}, ui.RowGap(6))
	c.Row("tiles-mode-2", widgets.VerticalAlign, func() {
		slope := "Slope: off"
		if tm.Slope > 0 {
			slope = "Slope: right"
		} else if tm.Slope < 0 {
			slope = "Slope: left"
		}
		if textButton(c, "tiles-slope", slope) {
			e.CycleTilemapSlope()
		}
		if !e.TileMode {
			if textButton(c, "tiles-open-btn", "Edit") {
				e.ToggleTileMode()
			}
			c.Text("tiles-mode-hint", "or T", ui.DefaultTextFlag)
		}
	}, ui.RowGap(6))
	if tm.Slope != 0 {
		c.Text("tiles-slope-hint", "45 deg slope, collides from above", ui.DefaultTextFlag)
	}
	c.Row("tiles-actions", widgets.VerticalAlign, func() {
		if textButton(c, "tiles-clear", "Clear") {
			e.ClearTilemap()
		}
		if textButton(c, "tiles-remove", "Remove") {
			e.RemoveTilemap()
		}
		hidden := "Visible"
		if tm.Hidden {
			hidden = "Hidden"
		}
		if textButton(c, "tiles-hidden", hidden) {
			tm.Hidden = !tm.Hidden
		}
	}, ui.RowGap(6))
	if e.activeTilemap() != tm {
		return
	}

	c.Row("tiles-brush", widgets.VerticalAlign, func() {
		erase := "Erase"
		if e.TileIndex < 0 {
			erase = "Erase on"
		}
		if textButton(c, "tiles-erase", erase) {
			e.TileIndex = -1
			if !e.TileMode {
				e.ToggleTileMode()
			}
		}
		auto := "Auto off"
		if e.AutoTile {
			auto = "Auto on"
		}
		if textButton(c, "tiles-auto", auto) {
			e.ToggleAutoTile()
		}
		fill := "Fill off"
		if e.FillMode {
			fill = "Fill on"
		}
		if textButton(c, "tiles-fill", fill) {
			e.ToggleFillMode()
		}
	}, ui.RowGap(6))
	if e.AutoTile {
		c.Text("tiles-auto-hint", "3x3 border: selected tile is the center", ui.DefaultTextFlag)
	}
	if e.FillMode {
		c.Text("tiles-fill-hint", "Click: fill region; RMB: erase", ui.DefaultTextFlag)
	}

	if e.Store == nil {
		return
	}
	tex, ok := e.Store.Get(tm.Texture)
	if !ok {
		c.Text("tiles-missing", "Atlas texture is not loaded", ui.DefaultTextFlag)
		return
	}
	count := tm.AtlasTileCount()
	c.Row("tiles-preview", widgets.VerticalAlign, func() {
		if e.TileIndex >= 0 && e.TileIndex < count {
			c.Image("tiles-preview-img", 56, 56, tex.WithUV(tm.AtlasUV(e.TileIndex)))
			c.Column("tiles-preview-info", func() {
				c.Text("tiles-selected", fmt.Sprintf("Tile %d", e.TileIndex), ui.DefaultTextFlag)
				col, row := e.TileIndex%tm.AtlasCols, e.TileIndex/tm.AtlasCols
				c.Text("tiles-selected-coords", fmt.Sprintf("col %d  row %d", col, row), ui.DefaultTextFlag)
				c.Text("tiles-selected-atlas", fmt.Sprintf("atlas %dx%d", tm.AtlasCols, tm.AtlasRows), ui.DefaultTextFlag)
			})
		} else {
			c.Text("tiles-selected", "Tile: erase", ui.DefaultTextFlag)
		}
	}, ui.RowGap(8))
	c.Row("tiles-index-row", widgets.VerticalAlign, func() {
		c.Text("tiles-index-label", "Index", ui.DefaultTextFlag)
		v := float32(e.TileIndex)
		c.DragFloat("tiles-index", &v, 1, -1, float32(count-1), ui.Size(110, 0))
		if int(v) != e.TileIndex {
			e.selectTileIndex(int(v))
		}
	}, ui.RowGap(6))
	c.Row("tiles-palette-size", widgets.VerticalAlign, func() {
		c.Text("tiles-palette-label", "Palette", ui.DefaultTextFlag)
		for _, option := range []struct {
			label string
			size  int
		}{{"S", 24}, {"M", 32}, {"L", 40}} {
			label := option.label
			if e.TilePaletteSize == option.size {
				label = "[" + label + "]"
			}
			if textButton(c, "tiles-palette-"+option.label, label) {
				e.TilePaletteSize = option.size
			}
		}
	}, ui.RowGap(4))
	tileSize := float32(e.TilePaletteSize)
	if tileSize < 20 || tileSize > 48 {
		tileSize = 24
	}
	perRow := int(contentW / (tileSize + 4))
	if perRow < 1 {
		perRow = 1
	}
	for start := 0; start < count; start += perRow {
		end := start + perRow
		if end > count {
			end = count
		}
		c.Row(fmt.Sprintf("tiles-row-%d", start), widgets.NoAlign, func() {
			for i := start; i < end; i++ {
				id := fmt.Sprintf("tiles-%s-%d", tm.Texture, i)
				if c.Image(id, tileSize, tileSize, tex.WithUV(tm.AtlasUV(i))) {
					e.selectTileIndex(i)
					if !e.TileMode {
						e.ToggleTileMode()
					}
					e.Status = fmt.Sprintf("tile %d selected", i)
				}
				if w, ok := c.GetWidget(id); ok {
					b := w.BoundingBox()
					c.BlockWindowDrag(b[0], b[1], b[2], b[3])
					if e.TileIndex == i {
						c.OverlayRect(fmt.Sprintf("tiles-sel-%d-top", i), b[0], b[1], b[2], 2, tileSelectionColor)
						c.OverlayRect(fmt.Sprintf("tiles-sel-%d-bottom", i), b[0], b[1]+b[3]-2, b[2], 2, tileSelectionColor)
						c.OverlayRect(fmt.Sprintf("tiles-sel-%d-left", i), b[0], b[1], 2, b[3], tileSelectionColor)
						c.OverlayRect(fmt.Sprintf("tiles-sel-%d-right", i), b[0]+b[2]-2, b[1], 2, b[3], tileSelectionColor)
					}
				}
			}
		}, ui.RowGap(4))
	}
}

// ImportFiles handles files dropped onto the editor window. Images are loaded
// into the asset store and spawned at the viewport center; scene files open
// through the usual unsaved-changes prompt.
func (e *Editor) ImportFiles(paths []string) {
	if e == nil || e.World == nil || len(paths) == 0 {
		return
	}
	if e.Runtime != nil {
		e.Status = "stop play to import"
		return
	}

	center := e.viewportCenter()
	imported, offset := 0, float32(0)
	pushed := false
	for _, path := range paths {
		switch strings.ToLower(filepath.Ext(path)) {
		case ".json", ".txt":
			e.RequestLoad(path)
			return
		case ".png", ".jpg", ".jpeg":
			if !pushed {
				e.captureUndo()
				pushed = true
			}
			pos := center.Add(engmath.Vec2{offset, -offset})
			if e.importImage(path, pos) {
				imported++
				offset += 24
			}
		default:
			e.Status = "unsupported file: " + filepath.Base(path)
		}
	}
	if pushed && imported == 0 {
		e.dropUndo()
	}
}

// importImage loads one image and adds a sprite object with a sensible size.
func (e *Editor) importImage(path string, position engmath.Vec2) bool {
	if e.Store == nil {
		e.Status = "no asset store"
		return false
	}
	key := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if key == "" {
		key = "asset"
	}
	if err := e.Store.ImportFile(key, path, "images"); err != nil {
		e.Status = "import failed: " + err.Error()
		return false
	}
	tex, _ := e.Store.Get(key)
	width, height := float32(128), float32(128)
	if tex.Width() > 0 && tex.Height() > 0 {
		width, height = float32(tex.Width()), float32(tex.Height())
		long := width
		if height > long {
			long = height
		}
		switch {
		case long < 48:
			width, height = width*48/long, height*48/long
		case long > 256:
			width, height = width*256/long, height*256/long
		}
	}
	obj := scene.NewGameObject(key, e.snapPosition(position), engmath.Vec2{width, height})
	obj.Sprite = scene.NewSprite(key)
	e.World.Add(obj)
	e.setSelection(obj)
	e.Status = fmt.Sprintf("imported %s (%dx%d)", key, tex.Width(), tex.Height())
	return true
}

// rescanAssets imports every image under engine/assets/images into the store.
func (e *Editor) rescanAssets() {
	if e.Store == nil {
		return
	}
	n, err := e.Store.LoadDir("images")
	if err != nil {
		e.Status = "asset scan failed: " + err.Error()
		return
	}
	e.Status = fmt.Sprintf("scanned %d assets", n)
}

func (e *Editor) spawn(key string) {
	e.spawnAt(key, engmath.Vec2{160, 160})
}

func (e *Editor) spawnAt(key string, position engmath.Vec2) {
	obj := scene.NewGameObject(key, e.snapPosition(position), engmath.Vec2{128, 128})
	obj.Sprite = scene.NewSprite(key)
	// New objects stay still and non-solid; physics is opt-in per object.
	e.World.Add(obj)
	e.setSelection(obj)
}

// snapPosition aligns a spawn point to the visible grid so hand-placed
// platforms line up. Turn the grid off (G) for free placement.
func (e *Editor) snapPosition(p engmath.Vec2) engmath.Vec2 {
	if !e.ShowGrid || e.GridStep <= 0 {
		return p
	}
	step := float64(e.GridStep)
	p[0] = float32(math.Round(float64(p[0])/step) * step)
	p[1] = float32(math.Round(float64(p[1])/step) * step)
	return p
}

// inspectorTab draws one tab button and switches the inspector section.
func (e *Editor) inspectorTab(c *ui.UiContext, id, label string, index int) {
	opts := []ui.WidgetOption{
		ui.Label(label),
		ui.Size(c.ControlWidth(label)+6, c.ControlHeight()),
	}
	if e.InspectorTab == index {
		opts = append(opts, ui.Color(inspectorTabColor))
	}
	if c.Button(id, opts...) {
		e.InspectorTab = index
	}
}

func (e *Editor) drawInspector(c *ui.UiContext) {
	c.BeginWindow("Inspector", &e.openInspector)
	obj := e.Selected
	if obj == nil {
		c.Text("inspector-empty", "Select an object", ui.DefaultTextFlag)
		heading(c, "inspector-scene-title", "Scene")
		c.Text("inspector-bounds-label", "World size", ui.DefaultTextFlag)
		c.DragFloat2("scene-bounds", &e.World.Bounds[0], &e.World.Bounds[1], 1, 0, 10000)
		c.Text("inspector-gravity-label", "Gravity", ui.DefaultTextFlag)
		c.DragFloat2("scene-gravity", &e.World.Gravity[0], &e.World.Gravity[1], 5, -5000, 5000)
		c.Text("inspector-player-tune-label", "Run / jump speed", ui.DefaultTextFlag)
		c.Row("scene-player-tune", widgets.NoAlign, func() {
			c.DragFloat("scene-run-speed", &e.World.Game.PlayerSpeed, 5, 0, 3000, ui.Size(170, 0))
			c.DragFloat("scene-jump-speed", &e.World.Game.JumpSpeed, 5, 0, 3000, ui.Size(170, 0))
		}, ui.RowGap(6))
		c.Text("inspector-bounds-hint", "Bounds limit play; -Y gravity; A/D + Space in play.", ui.DefaultTextFlag)
		c.EndWindow()
		return
	}

	rowH := c.ControlHeight()
	if n := len(e.selectionList()); n > 1 {
		c.Text("inspector-count", fmt.Sprintf("%d objects selected", n), ui.DefaultTextFlag)
		c.Text("inspector-align-label", "Align", ui.DefaultTextFlag)
		// Keep the alignment grid uniform: one width for every button.
		alignW := c.ControlWidth("Middle")
		c.Row("inspector-align-x", widgets.NoAlign, func() {
			if c.Button("align-left", ui.Label("Left"), ui.Size(alignW, rowH)) {
				e.AlignSelection(alignLeft)
			}
			if c.Button("align-center-x", ui.Label("Center"), ui.Size(alignW, rowH)) {
				e.AlignSelection(alignCenterX)
			}
			if c.Button("align-right", ui.Label("Right"), ui.Size(alignW, rowH)) {
				e.AlignSelection(alignRight)
			}
			if c.Button("distribute-x", ui.Label("Dist X"), ui.Size(alignW, rowH)) {
				e.DistributeSelection(true)
			}
		}, ui.RowGap(6))
		c.Row("inspector-align-y", widgets.NoAlign, func() {
			if c.Button("align-bottom", ui.Label("Bottom"), ui.Size(alignW, rowH)) {
				e.AlignSelection(alignBottom)
			}
			if c.Button("align-middle-y", ui.Label("Middle"), ui.Size(alignW, rowH)) {
				e.AlignSelection(alignMiddleY)
			}
			if c.Button("align-top", ui.Label("Top"), ui.Size(alignW, rowH)) {
				e.AlignSelection(alignTop)
			}
			if c.Button("distribute-y", ui.Label("Dist Y"), ui.Size(alignW, rowH)) {
				e.DistributeSelection(false)
			}
		}, ui.RowGap(6))
	}
	c.Row("inspector-name-row", widgets.VerticalAlign, func() {
		c.Text("inspector-name-label", "Name", ui.DefaultTextFlag)
		c.TextInput("inspector-name", 300, 0, &obj.Name)
	}, ui.RowGap(6))
	c.Row("inspector-actions", widgets.NoAlign, func() {
		if textButton(c, "inspector-duplicate", "Duplicate") {
			e.DuplicateSelected()
		}
		if textButton(c, "inspector-delete", "Delete") {
			e.DeleteSelected()
		}
	}, ui.RowGap(8))

	visible := "Vis on"
	if obj.Hidden {
		visible = "Vis off"
	}
	locked := "Lock off"
	if obj.Locked {
		locked = "Lock on"
	}
	solid := "Solid off"
	if obj.Solid {
		solid = "Solid on"
	}
	c.Row("inspector-flags", widgets.NoAlign, func() {
		if textButton(c, "hidden-toggle", visible) {
			e.ToggleHidden()
		}
		if textButton(c, "locked-toggle", locked) {
			e.ToggleLocked()
		}
		if textButton(c, "solid-toggle", solid) {
			e.ToggleSolid()
		}
	}, ui.RowGap(8))
	c.Row("inspector-tabs", widgets.NoAlign, func() {
		e.inspectorTab(c, "inspector-tab-object", "Object", 0)
		e.inspectorTab(c, "inspector-tab-sprite", "Sprite", 1)
		e.inspectorTab(c, "inspector-tab-game", "Game", 2)
	}, ui.RowGap(6))

	if e.InspectorTab == 2 {
		player := "Player off"
		if obj.Player {
			player = "Player on"
		}
		patrol := "Patrol off"
		if obj.Patrol != nil {
			patrol = "Patrol on"
		}
		trigger := "Trigger: -"
		if obj.Trigger != "" {
			trigger = "Trigger: " + obj.Trigger
		}
		cameraLabel := "Camera off"
		if e.World.Game.CameraTarget == obj.ID {
			cameraLabel = "Camera on"
		}
		c.Row("inspector-gameplay", widgets.VerticalAlign, func() {
			if textButton(c, "player-toggle", player) {
				e.TogglePlayer()
			}
			if textButton(c, "patrol-toggle", patrol) {
				e.TogglePatrol()
			}
			if textButton(c, "trigger-cycle", trigger) {
				e.CycleTrigger()
			}
		}, ui.RowGap(6))
		ladder := "Ladder off"
		if obj.Ladder {
			ladder = "Ladder on"
		}
		c.Row("inspector-camera", widgets.VerticalAlign, func() {
			if textButton(c, "camera-toggle", cameraLabel) {
				e.ToggleCameraTarget()
			}
			if textButton(c, "ladder-toggle", ladder) {
				e.ToggleLadder()
			}
		}, ui.RowGap(6))
		colliderLabel := "Collider auto"
		if obj.Collider != nil {
			colliderLabel = "Collider custom"
		}
		oneWay := "One-way off"
		if obj.OneWay {
			oneWay = "One-way on"
		}
		c.Row("inspector-collider", widgets.VerticalAlign, func() {
			if textButton(c, "collider-toggle", colliderLabel) {
				e.ToggleCollider()
			}
			if textButton(c, "oneway-toggle", oneWay) {
				e.ToggleOneWay()
			}
		}, ui.RowGap(6))
		if obj.Collider != nil {
			c.Text("inspector-collider-label", "Collider offset / size", ui.DefaultTextFlag)
			fields := []struct {
				label string
				value *float32
			}{
				{"X", &obj.Collider.OffsetX},
				{"Y", &obj.Collider.OffsetY},
				{"W", &obj.Collider.W},
				{"H", &obj.Collider.H},
			}
			c.Row("inspector-collider-fields", widgets.NoAlign, func() {
				for _, f := range fields {
					f := f
					c.Column("collider-col-"+f.label, func() {
						c.Text("collider-label-"+f.label, f.label, ui.DefaultTextFlag)
						c.DragFloat("collider-"+f.label, f.value, 1, -10000, 10000, ui.Size(84, 0))
					})
				}
			}, ui.RowGap(6))
		}
		if obj.Patrol != nil {
			c.Text("inspector-patrol-label", "Patrol range / speed", ui.DefaultTextFlag)
			c.DragFloat2("patrol-range", &obj.Patrol.MinX, &obj.Patrol.MaxX, 1, -10000, 10000)
			c.DragFloat("patrol-speed", &obj.Patrol.Speed, 1, 0, 3000)
		}
	}

	if e.InspectorTab == 1 {
		spriteLabel := "None"
		if obj.Sprite != nil {
			spriteLabel = obj.Sprite.Texture
			if spriteLabel == "" {
				spriteLabel = "(empty)"
			}
		}
		c.Row("inspector-sprite", widgets.VerticalAlign, func() {
			c.Text("inspector-sprite-label", "Sprite", ui.DefaultTextFlag)
			if textButton(c, "sprite-cycle", spriteLabel) {
				e.CycleSprite()
			}
			if obj.Sprite != nil {
				if textButton(c, "sprite-none", "Remove") {
					e.ClearSprite()
				}
			}
		}, ui.RowGap(6))
		if obj.Sprite != nil {
			c.Row("sprite-uv-head", widgets.VerticalAlign, func() {
				c.Text("sprite-uv-label", "UV u0/v0/u1/v1", ui.DefaultTextFlag)
				if textButton(c, "sprite-uv-reset", "Reset") {
					e.ResetUV()
				}
			}, ui.RowGap(6))
			uvFields := []struct {
				label string
				value *float32
			}{
				{"U0", &obj.Sprite.UV[0]},
				{"V0", &obj.Sprite.UV[1]},
				{"U1", &obj.Sprite.UV[2]},
				{"V1", &obj.Sprite.UV[3]},
			}
			c.Row("sprite-uv-fields", widgets.NoAlign, func() {
				for _, f := range uvFields {
					f := f
					c.Column("sprite-uv-"+f.label, func() {
						c.Text("sprite-uv-label-"+f.label, f.label, ui.DefaultTextFlag)
						c.DragFloat("sprite-uv-"+f.label, f.value, 0.005, -4, 4, ui.Size(84, 0))
					})
				}
			}, ui.RowGap(6))

			animLabel := "Anim off"
			if obj.Animation != nil {
				animLabel = "Anim on"
			}
			loopLabel := "Loop off"
			if obj.Animation != nil && obj.Animation.Loop {
				loopLabel = "Loop on"
			}
			c.Row("sprite-anim", widgets.VerticalAlign, func() {
				if textButton(c, "anim-toggle", animLabel) {
					e.ToggleAnimation()
				}
				if obj.Animation != nil {
					if textButton(c, "anim-loop", loopLabel) {
						e.ToggleAnimationLoop()
					}
					statesLabel := "States off"
					if obj.Animation.States {
						statesLabel = "States on"
					}
					if textButton(c, "anim-states", statesLabel) {
						e.ToggleAnimationStates()
					}
				}
			}, ui.RowGap(6))
			if obj.Animation != nil {
				a := obj.Animation
				frames := float32(a.Frames)
				rows := float32(a.Rows)
				if rows < 1 {
					rows = 1
				}
				row := float32(a.Row)
				first := float32(a.First)
				fps := a.FPS
				c.Row("anim-grid", widgets.NoAlign, func() {
					c.Column("anim-frames-col", func() {
						c.Text("anim-frames-label", "Frames", ui.DefaultTextFlag)
						c.DragFloat("anim-frames", &frames, 1, 1, 256, ui.Size(112, 0))
					})
					c.Column("anim-rows-col", func() {
						c.Text("anim-rows-label", "Rows", ui.DefaultTextFlag)
						c.DragFloat("anim-rows", &rows, 1, 1, 64, ui.Size(112, 0))
					})
					c.Column("anim-row-col", func() {
						c.Text("anim-row-label", "Row", ui.DefaultTextFlag)
						c.DragFloat("anim-row", &row, 1, 0, 63, ui.Size(112, 0))
					})
				}, ui.RowGap(6))
				c.Row("anim-clip", widgets.NoAlign, func() {
					c.Column("anim-first-col", func() {
						c.Text("anim-first-label", "First", ui.DefaultTextFlag)
						c.DragFloat("anim-first", &first, 1, 0, 255, ui.Size(112, 0))
					})
					c.Column("anim-fps-col", func() {
						c.Text("anim-fps-label", "FPS", ui.DefaultTextFlag)
						c.DragFloat("anim-fps", &fps, 1, 0, 60, ui.Size(112, 0))
					})
				}, ui.RowGap(6))
				a.Frames = int(frames)
				if a.Frames < 1 {
					a.Frames = 1
				}
				a.Rows = int(rows)
				if a.Rows < 1 {
					a.Rows = 1
				}
				a.Row = int(row)
				if a.Row >= a.Rows {
					a.Row = a.Rows - 1
				}
				a.First = int(first)
				if a.First >= a.Frames {
					a.First = a.Frames - 1
				}
				a.FPS = fps

				if a.States {
					c.Text("anim-state-head", "State   row  first  count", ui.DefaultTextFlag)
					drawClip := func(name string, clip *scene.Clip) {
						clipRow := float32(clip.Row)
						clipFirst := float32(clip.First)
						clipCount := float32(clip.Count)
						c.Row("anim-state-"+name, widgets.VerticalAlign, func() {
							c.Text("anim-state-label-"+name, name, ui.DefaultTextFlag)
							c.DragFloat("anim-state-"+name+"-row", &clipRow, 1, 0, 63, ui.Size(70, 0))
							c.DragFloat("anim-state-"+name+"-first", &clipFirst, 1, 0, 255, ui.Size(70, 0))
							c.DragFloat("anim-state-"+name+"-count", &clipCount, 1, 0, 255, ui.Size(70, 0))
						}, ui.RowGap(6))
						clip.Row = int(clipRow)
						if clip.Row >= a.Rows {
							clip.Row = a.Rows - 1
						}
						clip.First = int(clipFirst)
						if clip.First >= a.Frames {
							clip.First = a.Frames - 1
						}
						clip.Count = int(clipCount)
						if clip.Count < 0 {
							clip.Count = 0
						}
					}
					drawClip("Idle", &a.Idle)
					drawClip("Run", &a.Run)
					drawClip("Jump", &a.Jump)
					drawClip("Fall", &a.Fall)
				}
			}
		}

		if obj.Sprite == nil {
			c.Text("inspector-no-sprite", "No sprite: assign one above.", ui.DefaultTextFlag)
		}
	}

	if e.InspectorTab == 0 {
		if len(e.selectionList()) > 1 {
			c.Text("inspector-primary-note", "Transform fields edit the primary object", ui.DefaultTextFlag)
		}
		oldPos := obj.Transform.Position
		oldScale := obj.Transform.Scale
		oldRotation := obj.Transform.Rotation
		c.Text("inspector-pos", "Position", ui.DefaultTextFlag)
		c.DragFloat2("pos", &obj.Transform.Position[0], &obj.Transform.Position[1], 1, -10000, 10000)
		c.Text("inspector-scale", "Scale", ui.DefaultTextFlag)
		c.DragFloat2("scale", &obj.Transform.Scale[0], &obj.Transform.Scale[1], 1, 0.01, 10000)
		c.Text("inspector-rotation", "Rotation", ui.DefaultTextFlag)
		rotation := obj.Transform.Rotation
		c.DragFloat("rotation", &rotation, 0.5, 0, 360)
		obj.Transform.Rotation = normalizeAngle(rotation)
		e.propagateDescendants(obj, oldPos, oldScale, oldRotation)

		c.Row("inspector-physics", widgets.VerticalAlign, func() {
			c.Text("inspector-velocity-label", "Velocity", ui.DefaultTextFlag)
			static := "Static off"
			if obj.Static {
				static = "Static on"
			}
			if textButton(c, "static-toggle", static) {
				e.ToggleStatic()
			}
			gravity := "Gravity off"
			if obj.Gravity {
				gravity = "Gravity on"
			}
			if textButton(c, "gravity-toggle", gravity) {
				e.ToggleGravity()
			}
		}, ui.RowGap(8))
		c.DragFloat2("velocity", &obj.Velocity[0], &obj.Velocity[1], 1, -5000, 5000)

		if obj.Sprite != nil {
			c.Text("inspector-color", "Color", ui.DefaultTextFlag)
			channels := []struct {
				label string
				value *float32
			}{
				{"R", &obj.Sprite.Color[0]},
				{"G", &obj.Sprite.Color[1]},
				{"B", &obj.Sprite.Color[2]},
				{"A", &obj.Sprite.Color[3]},
			}
			c.Row("inspector-color-row", widgets.NoAlign, func() {
				for _, ch := range channels {
					ch := ch
					c.Column("inspector-color-"+ch.label, func() {
						c.Text("inspector-color-"+ch.label+"-label", ch.label, ui.DefaultTextFlag)
						c.DragFloat("inspector-color-"+ch.label, ch.value, 0.005, 0, 1, ui.Size(84, 0))
					})
				}
			}, ui.RowGap(6))
			z := float32(obj.Sprite.Z)
			c.Text("inspector-z", "Z index", ui.DefaultTextFlag)
			c.DragFloat("z-index", &z, 0.1, -1000, 1000)
			obj.Sprite.Z = int(z)
		}
	}
	c.EndWindow()
}
