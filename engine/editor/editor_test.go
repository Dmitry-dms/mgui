package editor

import (
	"path/filepath"
	"strings"
	"testing"

	ui "github.com/Dmitry-dms/mgui"
	"github.com/Dmitry-dms/mgui/engine/render2d"
	"github.com/Dmitry-dms/mgui/engine/scene"
	"github.com/Dmitry-dms/mgui/render"
	"github.com/Dmitry-dms/mgui/uitest"
	"github.com/go-gl/mathgl/mgl32"
)

func newTestEditor(t *testing.T) *Editor {
	t.Helper()
	world := scene.NewWorld()
	world.SetBounds(800, 450)
	obj := scene.NewGameObject("Mario", mgl32.Vec2{100, 100}, mgl32.Vec2{128, 128})
	obj.Sprite = scene.NewSprite("mario")
	obj.Solid = true
	world.Add(obj)

	e := New(world, nil, nil, render2d.NewCamera(), nil)
	dir := t.TempDir()
	e.ScenePath = filepath.Join(dir, "scene.json")
	e.SceneDir = dir
	e.Select(obj)
	return e
}

func TestEditorSaveLoadAndDelete(t *testing.T) {
	e := newTestEditor(t)
	if err := e.SaveScene(); err != nil {
		t.Fatal(err)
	}
	if e.Status != "saved" {
		t.Fatalf("status = %q", e.Status)
	}

	if !e.DeleteSelected() {
		t.Fatal("selected object was not deleted")
	}
	if len(e.World.Objects()) != 0 || e.Selected != nil {
		t.Fatalf("world after delete: %d objects, selected=%v", len(e.World.Objects()), e.Selected)
	}

	if err := e.LoadScene(); err != nil {
		t.Fatal(err)
	}
	if len(e.World.Objects()) != 1 {
		t.Fatalf("loaded objects = %d", len(e.World.Objects()))
	}
	obj := e.World.Objects()[0]
	if obj.Name != "Mario" || !obj.Solid {
		t.Fatalf("loaded object = %+v", obj)
	}
	if e.Selected != nil {
		t.Fatal("selection must be cleared after load")
	}
	if e.Status != "loaded" {
		t.Fatalf("status = %q", e.Status)
	}
}

func TestEditorDeleteIsDisabledDuringPlay(t *testing.T) {
	e := newTestEditor(t)
	e.SetPlaying(true)
	if e.DeleteSelected() {
		t.Fatal("delete must not modify the editor world during play")
	}
	if len(e.World.Objects()) != 1 {
		t.Fatalf("editor world changed: %d objects", len(e.World.Objects()))
	}
}

func addTestObject(e *Editor, name string, pos mgl32.Vec2) *scene.GameObject {
	obj := scene.NewGameObject(name, pos, mgl32.Vec2{32, 32})
	obj.Sprite = scene.NewSprite("goomba")
	return e.World.Add(obj)
}

func TestEditorSelectionHelpers(t *testing.T) {
	e := newTestEditor(t)
	first := e.Selected
	second := addTestObject(e, "Goomba", mgl32.Vec2{300, 100})

	e.Select(second)
	if e.Selected != second || len(e.Selection()) != 1 {
		t.Fatalf("single selection = %v (%d)", e.Selected, len(e.Selection()))
	}

	e.toggleSelection(first)
	if len(e.Selection()) != 2 || e.Selected != second {
		t.Fatalf("multi selection = %v, primary %v", e.Selection(), e.Selected)
	}
	if !e.isSelected(first) || !e.isSelected(second) {
		t.Fatal("selection does not contain both objects")
	}

	e.toggleSelection(second)
	if len(e.Selection()) != 1 || e.Selected != first {
		t.Fatalf("toggle off = %v, primary %v", e.Selection(), e.Selected)
	}
}

func TestEditorDeleteAndUndoGroup(t *testing.T) {
	e := newTestEditor(t)
	addTestObject(e, "Goomba", mgl32.Vec2{300, 100})
	e.setSelection(e.World.Objects()...)

	e.captureUndo()
	if !e.DeleteSelected() {
		t.Fatal("delete returned false")
	}
	if len(e.World.Objects()) != 0 || len(e.Selection()) != 0 {
		t.Fatalf("world = %d, selection = %d", len(e.World.Objects()), len(e.Selection()))
	}

	if !e.Undo() {
		t.Fatal("undo returned false")
	}
	if len(e.World.Objects()) != 2 {
		t.Fatalf("undo restored %d objects", len(e.World.Objects()))
	}
	if len(e.Selection()) != 2 {
		t.Fatalf("undo restored selection of %d", len(e.Selection()))
	}
}

func TestEditorDuplicateGroup(t *testing.T) {
	e := newTestEditor(t)
	addTestObject(e, "Goomba", mgl32.Vec2{300, 100})
	e.setSelection(e.World.Objects()...)

	e.captureUndo()
	if !e.DuplicateSelected() {
		t.Fatal("duplicate returned false")
	}
	if len(e.World.Objects()) != 4 {
		t.Fatalf("objects after duplicate = %d", len(e.World.Objects()))
	}
	if len(e.Selection()) != 2 {
		t.Fatalf("duplicated selection = %d", len(e.Selection()))
	}
	for _, obj := range e.Selection() {
		if !strings.HasSuffix(obj.Name, " copy") {
			t.Fatalf("duplicate name = %q", obj.Name)
		}
	}
	if !e.Undo() || len(e.World.Objects()) != 2 {
		t.Fatalf("undo duplicate failed: %d objects", len(e.World.Objects()))
	}
}

func TestEditorCopyPasteOffsets(t *testing.T) {
	e := newTestEditor(t)
	orig := e.Selected
	if !e.CopySelection() {
		t.Fatal("copy returned false")
	}
	if !e.PasteClipboard() {
		t.Fatal("paste returned false")
	}
	if len(e.World.Objects()) != 2 {
		t.Fatalf("objects = %d", len(e.World.Objects()))
	}
	pasted := e.Selected
	if pasted.Transform.Position != orig.Transform.Position.Add(mgl32.Vec2{16, 16}) {
		t.Fatalf("first paste position = %v", pasted.Transform.Position)
	}

	if !e.PasteClipboard() {
		t.Fatal("second paste returned false")
	}
	if e.Selected.Transform.Position != orig.Transform.Position.Add(mgl32.Vec2{32, 32}) {
		t.Fatalf("second paste position = %v", e.Selected.Transform.Position)
	}
}

func TestMarqueeRectAndIntersection(t *testing.T) {
	min, size := marqueeRect(mgl32.Vec2{40, 50}, mgl32.Vec2{10, 20})
	if min != (mgl32.Vec2{10, 20}) || size != (mgl32.Vec2{30, 30}) {
		t.Fatalf("marquee = %v %v", min, size)
	}

	inside := scene.NewGameObject("in", mgl32.Vec2{20, 30}, mgl32.Vec2{5, 5})
	outside := scene.NewGameObject("out", mgl32.Vec2{100, 100}, mgl32.Vec2{5, 5})
	if !objectIntersects(inside, min, size) {
		t.Fatal("object inside the marquee was not selected")
	}
	if objectIntersects(outside, min, size) {
		t.Fatal("object outside the marquee was selected")
	}
}

func TestObjectBoundsUnion(t *testing.T) {
	a := scene.NewGameObject("a", mgl32.Vec2{10, 20}, mgl32.Vec2{30, 40})
	b := scene.NewGameObject("b", mgl32.Vec2{60, 5}, mgl32.Vec2{20, 10})
	min, max := objectBounds([]*scene.GameObject{a, b})
	if min != (mgl32.Vec2{10, 5}) || max != (mgl32.Vec2{80, 60}) {
		t.Fatalf("bounds = %v..%v", min, max)
	}
}

func TestEditorToggleHiddenAndLocked(t *testing.T) {
	e := newTestEditor(t)
	if !e.ToggleHidden() {
		t.Fatal("hide returned false")
	}
	if !e.Selected.Hidden {
		t.Fatal("object was not hidden")
	}
	if !e.ToggleLocked() {
		t.Fatal("lock returned false")
	}
	if !e.Selected.Locked {
		t.Fatal("object was not locked")
	}
	e.ToggleHidden()
	e.ToggleLocked()
	if e.Selected.Hidden || e.Selected.Locked {
		t.Fatal("flags were not toggled back")
	}
}

func TestEditorLockedObjectsIgnoreEdits(t *testing.T) {
	e := newTestEditor(t)
	first := e.Selected
	second := addTestObject(e, "Goomba", mgl32.Vec2{300, 100})
	first.Locked = true
	e.setSelection(first, second)

	before := first.Transform.Position
	e.nudgeSelected(10, 0, false)

	if first.Transform.Position != before {
		t.Fatalf("locked object moved: %v -> %v", before, first.Transform.Position)
	}
	if second.Transform.Position == (mgl32.Vec2{300, 100}) {
		t.Fatal("unlocked object did not move")
	}

	if !e.DeleteSelected() {
		t.Fatal("delete returned false")
	}
	if len(e.World.Objects()) != 1 || e.World.Objects()[0] != first {
		t.Fatalf("locked object must survive delete: %d", len(e.World.Objects()))
	}
	if len(e.Selection()) != 1 || e.Selected != first {
		t.Fatal("locked object must stay selected after delete")
	}
}

func TestEditorPasteUnlocksCopies(t *testing.T) {
	e := newTestEditor(t)
	e.Selected.Locked = true
	e.CopySelection()
	if !e.PasteClipboard() {
		t.Fatal("paste returned false")
	}
	if e.Selected.Locked {
		t.Fatal("pasted copy must not keep the lock flag")
	}
}

func TestHierarchyFilterHidesObjects(t *testing.T) {
	h, err := uitest.New(1600, 900)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	addTestObject(e, "Goomba", mgl32.Vec2{300, 100})
	e.SetupWindows(h.Ctx)
	e.hierarchyFilter = "goom"

	h.Frame(e.drawHierarchy)

	if _, ok := h.Ctx.GetWidget("hierarchy-1"); ok {
		t.Fatal("Mario must be filtered out")
	}
	if _, ok := h.Ctx.GetWidget("hierarchy-2"); !ok {
		t.Fatal("Goomba must stay visible")
	}
}

func TestDockPanelSwapsOccupant(t *testing.T) {
	e := New(scene.NewWorld(), nil, nil, render2d.NewCamera(), nil)
	e.docks = defaultDocks()

	e.dockPanel(dockPanelHierarchy, dockCenter)

	if e.docks[dockPanelHierarchy] != dockCenter {
		t.Fatalf("hierarchy zone = %v", e.docks[dockPanelHierarchy])
	}
	if e.docks[dockPanelViewport] != dockLeftTop {
		t.Fatalf("viewport should move to the old zone, got %v", e.docks[dockPanelViewport])
	}
}

func TestResetDockLayout(t *testing.T) {
	e := New(scene.NewWorld(), nil, nil, render2d.NewCamera(), nil)
	e.docks[dockPanelToolbar] = dockFloating
	e.docks[dockPanelAssets] = dockRight
	e.ResetDockLayout()
	want := defaultDocks()
	for panel, zone := range want {
		if e.docks[panel] != zone {
			t.Fatalf("%s zone = %v, want %v", panel, e.docks[panel], zone)
		}
	}
}

func TestDockingIgnoresBlockedWidgetDrag(t *testing.T) {
	h, err := uitest.New(1600, 900)
	if err != nil {
		t.Skip(err)
	}
	e := New(scene.NewWorld(), nil, nil, render2d.NewCamera(), nil)
	open := true
	draw := func(c *ui.UiContext) {
		e.updateDocking(c)
		c.BeginWindow(dockPanelHierarchy, &open)
		c.Image("blocked-img", 200, 100, render.Texture{})
		if w, ok := c.GetWidget("blocked-img"); ok {
			b := w.BoundingBox()
			c.BlockWindowDrag(b[0], b[1], b[2], b[3])
		}
		c.EndWindow()
	}

	h.Frame(draw)
	img, ok := h.Ctx.GetWidget("blocked-img")
	if !ok {
		t.Fatal("image was not created")
	}
	b := img.BoundingBox()

	h.Click(b[0]+20, b[1]+20)
	h.Frame(draw)
	h.Move(b[0]+120, b[1]+80)
	h.Frame(draw)

	if e.draggingPanel != "" {
		t.Fatalf("blocked widget drag was treated as a panel drag: %q", e.draggingPanel)
	}
	if e.docks[dockPanelHierarchy] != dockLeftTop {
		t.Fatalf("hierarchy panel was docked away: %v", e.docks[dockPanelHierarchy])
	}
}

func TestDockingDragSwapsZones(t *testing.T) {
	h, err := uitest.New(1600, 900)
	if err != nil {
		t.Skip(err)
	}
	e := New(scene.NewWorld(), nil, nil, render2d.NewCamera(), nil)
	open := true
	names := []string{dockPanelToolbar, dockPanelHierarchy, dockPanelAssets, dockPanelViewport, dockPanelInspector}
	draw := func(c *ui.UiContext) {
		e.updateDocking(c)
		for _, name := range names {
			c.BeginWindow(name, &open)
			c.EndWindow()
		}
	}

	h.Frame(draw)
	var hierarchy *ui.Window
	for _, wnd := range h.Ctx.Windows {
		if wnd.Id == dockPanelHierarchy {
			hierarchy = wnd
		}
	}
	if hierarchy == nil {
		t.Fatal("hierarchy window was not created")
	}

	x, y := hierarchy.Position()
	h.Click(x+80, y+10)
	h.Frame(draw)
	h.Move(1000, 500)
	h.Frame(draw)
	h.Release()
	h.Frame(draw)

	if e.docks[dockPanelHierarchy] != dockCenter {
		t.Fatalf("hierarchy was not docked to the center: %v", e.docks[dockPanelHierarchy])
	}
	if e.docks[dockPanelViewport] != dockLeftTop {
		t.Fatalf("viewport was not swapped: %v", e.docks[dockPanelViewport])
	}

	rects := e.dockRects(h.Ctx)
	for _, wnd := range h.Ctx.Windows {
		if wnd.Id != dockPanelHierarchy {
			continue
		}
		wx, wy := wnd.Position()
		ww, wh := wnd.Size()
		want := rects[dockCenter]
		if wx != want[0] || wy != want[1] || ww != want[2] || wh != want[3] {
			t.Fatalf("docked rect = %v,%v %vx%v, want %v", wx, wy, ww, wh, want)
		}
	}
}

func TestEditorNewSceneKeepsBounds(t *testing.T) {
	e := newTestEditor(t)
	e.World.SetBounds(1024, 768)
	e.NewScene()

	if len(e.World.Objects()) != 0 || e.Selected != nil {
		t.Fatalf("new scene is not empty: %d objects", len(e.World.Objects()))
	}
	if e.World.Bounds != (mgl32.Vec2{1024, 768}) {
		t.Fatalf("bounds = %v", e.World.Bounds)
	}
	if e.Status != "new scene" {
		t.Fatalf("status = %q", e.Status)
	}
}

func TestEditorSaveRefreshesSceneList(t *testing.T) {
	e := newTestEditor(t)
	if err := e.SaveScene(); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, name := range e.sceneFiles {
		if name == "scene.json" {
			found = true
		}
	}
	if !found {
		t.Fatalf("saved scene missing from the browser: %v", e.sceneFiles)
	}
}

func TestEditorUndoRedo(t *testing.T) {
	e := newTestEditor(t)
	obj := e.Selected
	start := obj.Transform.Position

	e.captureUndo()
	obj.Transform.Position = start.Add(mgl32.Vec2{40, 20})
	if !e.Undo() {
		t.Fatal("undo returned false")
	}
	if got := e.Selected.Transform.Position; got != start {
		t.Fatalf("after undo position = %v, want %v", got, start)
	}
	if !e.Redo() {
		t.Fatal("redo returned false")
	}
	if got := e.Selected.Transform.Position; got != start.Add(mgl32.Vec2{40, 20}) {
		t.Fatalf("after redo position = %v", got)
	}
}

func TestEditorUndoRestoresDeletedObject(t *testing.T) {
	e := newTestEditor(t)
	e.captureUndo()
	e.DeleteSelected()
	if len(e.World.Objects()) != 0 {
		t.Fatal("object was not deleted")
	}
	if !e.Undo() {
		t.Fatal("undo returned false")
	}
	if len(e.World.Objects()) != 1 || e.Selected == nil {
		t.Fatalf("undo did not restore the object: %d selected=%v",
			len(e.World.Objects()), e.Selected)
	}
	if e.Selected.ID != 1 {
		t.Fatalf("restored selection ID = %d", e.Selected.ID)
	}
}

func TestEditorDuplicateSelected(t *testing.T) {
	e := newTestEditor(t)
	orig := e.Selected
	if !e.DuplicateSelected() {
		t.Fatal("duplicate returned false")
	}
	if len(e.World.Objects()) != 2 {
		t.Fatalf("objects = %d", len(e.World.Objects()))
	}
	cp := e.Selected
	if cp == orig || cp.ID == orig.ID {
		t.Fatal("duplicate must be a new object")
	}
	if cp.Name != orig.Name+" copy" {
		t.Fatalf("name = %q", cp.Name)
	}
	if cp.Transform.Position != orig.Transform.Position.Add(mgl32.Vec2{16, 16}) {
		t.Fatalf("position = %v", cp.Transform.Position)
	}
	if !cp.Solid || cp.Sprite == nil || cp.Sprite.Texture != orig.Sprite.Texture {
		t.Fatalf("duplicate lost components: %+v", cp)
	}
}

func TestResizeFromAnchor(t *testing.T) {
	pos, size := resizeFromAnchor(mgl32.Vec2{100, 100}, mgl32.Vec2{140, 160}, 8)
	if pos != (mgl32.Vec2{100, 100}) || size != (mgl32.Vec2{40, 60}) {
		t.Fatalf("resize = %v %v", pos, size)
	}

	pos, size = resizeFromAnchor(mgl32.Vec2{100, 100}, mgl32.Vec2{60, 40}, 8)
	if pos != (mgl32.Vec2{60, 40}) || size != (mgl32.Vec2{40, 60}) {
		t.Fatalf("reverse resize = %v %v", pos, size)
	}

	_, size = resizeFromAnchor(mgl32.Vec2{100, 100}, mgl32.Vec2{101, 102}, 8)
	if size != (mgl32.Vec2{8, 8}) {
		t.Fatalf("minimum size = %v", size)
	}
}

func TestHandleAtCorners(t *testing.T) {
	obj := scene.NewGameObject("box", mgl32.Vec2{10, 20}, mgl32.Vec2{40, 30})
	corners := objectCorners(obj.Transform.Position, obj.Transform.Scale)
	want := [4]mgl32.Vec2{{10, 20}, {50, 20}, {50, 50}, {10, 50}}
	if corners != want {
		t.Fatalf("corners = %v", corners)
	}
	handle, ok := handleAt(obj, mgl32.Vec2{50, 50}, 2)
	if !ok || handle != 2 {
		t.Fatalf("handle = %d %v, want 2", handle, ok)
	}
	if _, ok := handleAt(obj, mgl32.Vec2{30, 35}, 2); ok {
		t.Fatal("center must not hit a corner handle")
	}
}

func TestResizeObjectRotatedKeepsAnchor(t *testing.T) {
	start := objectStart{
		pos:      mgl32.Vec2{0, 0},
		scale:    mgl32.Vec2{10, 10},
		rotation: 90,
	}
	startTransform := scene.Transform{Position: start.pos, Scale: start.scale, Rotation: start.rotation}
	anchor := startTransform.Corners()[2]

	pos, size := resizeObject(start, 0, mgl32.Vec2{-5, 10}, 8)
	got := scene.Transform{Position: pos, Scale: size, Rotation: 90}.Corners()[2]
	if delta := got.Sub(anchor).Len(); delta > 1e-4 {
		t.Fatalf("anchor moved: %v -> %v (pos=%v size=%v)", anchor, got, pos, size)
	}
}

func TestResizeObjectUnrotatedMatchesAnchorResize(t *testing.T) {
	start := objectStart{pos: mgl32.Vec2{10, 20}, scale: mgl32.Vec2{40, 60}}
	mouse := mgl32.Vec2{80, 110}

	wantPos, wantSize := resizeFromAnchor(start.pos, mouse, 8)
	gotPos, gotSize := resizeObject(start, 2, mouse, 8)
	if gotPos != wantPos || gotSize != wantSize {
		t.Fatalf("resize = %v %v, want %v %v", gotPos, gotSize, wantPos, wantSize)
	}
}

func TestNormalizeAngle(t *testing.T) {
	cases := map[float32]float32{-45: 315, 0: 0, 359: 359, 360: 0, 405: 45, 720: 0}
	for in, want := range cases {
		if got := normalizeAngle(in); got != want {
			t.Fatalf("normalizeAngle(%v) = %v, want %v", in, got, want)
		}
	}
}

func TestEditorTogglePlay(t *testing.T) {
	e := newTestEditor(t)
	e.TogglePlay()
	if !e.Playing || e.Runtime == nil {
		t.Fatal("toggle did not start play")
	}
	e.Update(1.0 / 60.0)
	if e.Frames != 1 {
		t.Fatalf("frames = %d", e.Frames)
	}
	e.TogglePlay()
	if e.Playing || e.Runtime != nil {
		t.Fatal("toggle did not stop play")
	}
}
