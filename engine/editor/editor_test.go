package editor

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ui "github.com/Dmitry-dms/mgui"
	"github.com/Dmitry-dms/mgui/engine/assets"
	engmath "github.com/Dmitry-dms/mgui/engine/math"
	"github.com/Dmitry-dms/mgui/engine/render2d"
	"github.com/Dmitry-dms/mgui/engine/scene"
	"github.com/Dmitry-dms/mgui/render"
	"github.com/Dmitry-dms/mgui/uitest"
	"github.com/Dmitry-dms/mgui/widgets"
)

func newTestEditor(t *testing.T) *Editor {
	t.Helper()
	world := scene.NewWorld()
	world.SetBounds(800, 450)
	obj := scene.NewGameObject("Mario", engmath.Vec2{100, 100}, engmath.Vec2{128, 128})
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

func TestEscapeStopsPlayThenDeselects(t *testing.T) {
	h, err := uitest.New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	e.SetPlaying(true)
	if e.Runtime == nil {
		t.Fatal("play did not start")
	}

	h.Ctx.NewFrame([2]float32{h.Width, h.Height})
	h.KeyDown(ui.GuiKey_Escape)
	e.handleHotkeys(h.Ctx)
	h.Ctx.EndFrame([2]float32{h.Width, h.Height})
	if e.Playing || e.Runtime != nil {
		t.Fatal("Escape did not stop play")
	}
	if e.Selected == nil {
		t.Fatal("stopping play must keep the selection")
	}

	h.Ctx.NewFrame([2]float32{h.Width, h.Height})
	h.KeyDown(ui.GuiKey_Escape)
	e.handleHotkeys(h.Ctx)
	h.Ctx.EndFrame([2]float32{h.Width, h.Height})
	if e.Selected != nil {
		t.Fatal("Escape did not clear the selection")
	}
	if e.QuitRequested {
		t.Fatal("Escape must not request quit")
	}
}

func TestEscapeBlursFocusedInput(t *testing.T) {
	h, err := uitest.New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	h.Ctx.FocusedTextInput = &widgets.Text{}

	h.Ctx.NewFrame([2]float32{h.Width, h.Height})
	h.KeyDown(ui.GuiKey_Escape)
	e.handleHotkeys(h.Ctx)
	h.Ctx.EndFrame([2]float32{h.Width, h.Height})
	if h.Ctx.FocusedTextInput != nil {
		t.Fatal("Escape did not blur the text field")
	}
	if e.Selected == nil {
		t.Fatal("blurring must not change the editor selection")
	}
}

func TestCtrlQRequestsQuit(t *testing.T) {
	h, err := uitest.New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)

	h.Ctx.NewFrame([2]float32{h.Width, h.Height})
	h.KeyDownMod(ui.GuiKey_Q, ui.ModCtrl)
	e.handleHotkeys(h.Ctx)
	h.Ctx.EndFrame([2]float32{h.Width, h.Height})
	if !e.QuitRequested {
		t.Fatal("Ctrl+Q did not request quit")
	}
}

// TestInspectorFreeRanges drags the inspector fields outside the old limits:
// positions must go negative and scale must go below 1.
func TestInspectorFreeRanges(t *testing.T) {
	h, err := uitest.New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	e.openInspector = true
	h.Frame(nil)
	h.Ctx.SetWindowPosition("Inspector", 20, 20)
	h.Ctx.SetWindowSize("Inspector", 420, 700)
	draw := func(c *ui.UiContext) { e.drawInspector(c) }
	h.Frame(draw)

	dragLeft := func(id string) {
		w, ok := h.Ctx.GetWidget(id)
		if !ok {
			t.Fatalf("widget %q is missing", id)
		}
		b := w.BoundingBox()
		y := b[1] + b[3]/2
		h.Move(b[0]+b[2]-2, y)
		h.Frame(draw)
		h.Click(b[0]+b[2]-2, y)
		h.Frame(draw)
		h.Move(b[0]+2, y)
		h.Frame(draw)
		h.Release()
		h.Frame(draw)
	}

	dragLeft("pos-x")
	if got := e.Selected.Transform.Position.X(); got >= 0 {
		t.Fatalf("position x = %v, want negative", got)
	}
	dragLeft("scale-x")
	if got := e.Selected.Transform.Scale.X(); got >= 1 {
		t.Fatalf("scale x = %v, want below 1", got)
	}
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

// TestClickEditIsUndoable checks the mouse journal: a whole click (press to
// release) that changes the world becomes one undo step, even when the action
// comes from a panel button rather than a hotkey.
func TestClickEditIsUndoable(t *testing.T) {
	h, err := uitest.New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	h.Frame(nil) // warm-up frame: Io marks released buttons as "not clicked"
	h.Click(10, 10)
	h.Frame(nil) // press frame: Io computes MouseClicked
	e.beginMouseEdit(h.Ctx)
	if !e.DeleteSelected() {
		t.Fatal("delete did not run")
	}
	h.Release()
	h.Frame(nil) // release frame: Io computes MouseReleased
	e.finishMouseEdit(h.Ctx)
	if !e.Undo() {
		t.Fatal("undo did not restore a click-driven delete")
	}
	if got := len(e.World.Objects()); got != 1 {
		t.Fatalf("objects after undo = %d, want 1", got)
	}
}

func TestPlayCampaignLoadsNextSceneIntoRuntime(t *testing.T) {
	e := newTestEditor(t)
	next := scene.NewWorld()
	next.SetBounds(800, 450)
	next.Add(scene.NewGameObject("NextLevel", engmath.Vec2{20, 20}, engmath.Vec2{32, 32}))
	nextPath := filepath.Join(e.SceneDir, "next.json")
	if err := next.Save(nextPath); err != nil {
		t.Fatal(err)
	}
	e.PlayNextScene = nextPath
	e.SetPlaying(true)
	if e.Session == nil {
		t.Fatal("play did not create a session")
	}
	e.Session.Won = true
	for i := 0; i < 120; i++ {
		e.Update(1.0 / 60.0)
	}
	if e.PlayNextScene != "" || e.Session == nil || e.Session.Won {
		t.Fatalf("next scene was not loaded: next=%q won=%v", e.PlayNextScene, e.Session != nil && e.Session.Won)
	}
	found := false
	for _, obj := range e.Runtime.Objects() {
		if obj.Name == "NextLevel" {
			found = true
		}
	}
	if !found {
		t.Fatal("runtime does not contain the next level")
	}
	found = false
	for _, obj := range e.World.Objects() {
		if obj.Name == "NextLevel" {
			found = true
		}
	}
	if found {
		t.Fatal("play progression replaced the editor world")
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

func addTestObject(e *Editor, name string, pos engmath.Vec2) *scene.GameObject {
	obj := scene.NewGameObject(name, pos, engmath.Vec2{32, 32})
	obj.Sprite = scene.NewSprite("goomba")
	return e.World.Add(obj)
}

func TestEditorSelectionHelpers(t *testing.T) {
	e := newTestEditor(t)
	first := e.Selected
	second := addTestObject(e, "Goomba", engmath.Vec2{300, 100})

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
	addTestObject(e, "Goomba", engmath.Vec2{300, 100})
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
	addTestObject(e, "Goomba", engmath.Vec2{300, 100})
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

func TestUnsavedTracksSaveAndUndo(t *testing.T) {
	e := newTestEditor(t)
	if e.Unsaved() {
		t.Fatal("a fresh editor must be clean")
	}
	e.AddEmptyObject()
	if !e.Unsaved() {
		t.Fatal("an edit did not mark the scene unsaved")
	}
	if err := e.SaveScene(); err != nil {
		t.Fatal(err)
	}
	if e.Unsaved() {
		t.Fatal("save did not clear the unsaved flag")
	}
	e.captureUndo() // the UI does this through the click journal
	e.AddEmptyObject()
	if !e.Unsaved() {
		t.Fatal("the second edit was not detected")
	}
	if !e.Undo() {
		t.Fatal("undo failed")
	}
	if e.Unsaved() {
		t.Fatal("state equal to the saved scene must be clean")
	}
}

func TestUnsavedPromptFlow(t *testing.T) {
	e := newTestEditor(t)
	e.AddEmptyObject()
	count := len(e.World.Objects())

	e.RequestNew()
	if e.pendingAction != actionNew {
		t.Fatalf("pending = %v, want actionNew", e.pendingAction)
	}
	if got := len(e.World.Objects()); got != count {
		t.Fatal("the world changed before confirmation")
	}
	e.CancelPending()
	if e.pendingAction != actionNone || len(e.World.Objects()) != count {
		t.Fatal("cancel must keep the world and clear the prompt")
	}

	e.RequestNew()
	e.ConfirmDiscard()
	if got := len(e.World.Objects()); got != 0 {
		t.Fatalf("new scene has %d objects", got)
	}
	if e.Unsaved() {
		t.Fatal("a fresh scene must be clean")
	}
}

func TestUnsavedQuitFlow(t *testing.T) {
	e := newTestEditor(t)
	e.AddEmptyObject()
	e.RequestQuit()
	if e.QuitRequested {
		t.Fatal("quit must wait for confirmation")
	}
	e.ConfirmDiscard()
	if !e.QuitRequested {
		t.Fatal("discard did not quit")
	}

	clean := newTestEditor(t)
	clean.RequestQuit()
	if !clean.QuitRequested {
		t.Fatal("a clean editor must quit immediately")
	}
}

func TestConfirmSaveWritesAndContinues(t *testing.T) {
	e := newTestEditor(t)
	e.AddEmptyObject()
	e.RequestNew()
	if !e.ConfirmSave() {
		t.Fatal("confirm save failed")
	}
	if _, err := os.Stat(e.ScenePath); err != nil {
		t.Fatalf("scene file was not written: %v", err)
	}
	if got := len(e.World.Objects()); got != 0 {
		t.Fatalf("new scene has %d objects", got)
	}
}

func TestRequestLoadKeepsPendingPath(t *testing.T) {
	e := newTestEditor(t)
	saveWorld := func(name, objName string) string {
		w := scene.NewWorld()
		w.SetBounds(800, 450)
		w.Add(scene.NewGameObject(objName, engmath.Vec2{}, engmath.Vec2{10, 10}))
		path := filepath.Join(e.SceneDir, name)
		if err := w.Save(path); err != nil {
			t.Fatal(err)
		}
		return path
	}
	pathA := saveWorld("a.json", "A")
	pathB := saveWorld("b.json", "B")

	e.AddEmptyObject() // marks the scene unsaved
	e.RequestLoad(pathA)
	if e.pendingAction != actionLoad {
		t.Fatalf("pending = %v, want actionLoad", e.pendingAction)
	}
	e.RequestLoad(pathB) // must be ignored while the prompt is open
	e.ConfirmDiscard()
	objects := e.World.Objects()
	if len(objects) != 1 || objects[0].Name != "A" {
		t.Fatalf("loaded objects = %v, want the pending scene A", objects)
	}
	if e.ScenePath != pathA {
		t.Fatalf("ScenePath = %q, want %q", e.ScenePath, pathA)
	}
}

func TestSceneBoundsEditable(t *testing.T) {
	h, err := uitest.New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	e.setSelection()
	e.openInspector = true
	h.Frame(nil)
	h.Ctx.SetWindowPosition("Inspector", 20, 20)
	h.Ctx.SetWindowSize("Inspector", 420, 400)
	draw := func(c *ui.UiContext) { e.drawInspector(c) }
	h.Frame(draw)

	w, ok := h.Ctx.GetWidget("scene-bounds-x")
	if !ok {
		t.Fatal("scene bounds field is missing")
	}
	b := w.BoundingBox()
	y := b[1] + b[3]/2
	h.Move(b[0]+b[2]-2, y)
	h.Frame(draw)
	h.Click(b[0]+b[2]-2, y)
	h.Frame(draw)
	h.Move(b[0]+2, y)
	h.Frame(draw)
	h.Release()
	h.Frame(draw)
	if got := e.World.Bounds.X(); got >= 800 {
		t.Fatalf("world width = %v, want below 800 after dragging left", got)
	}
}

func TestAddEmptyObjectAndGroupSelection(t *testing.T) {
	e := newTestEditor(t)
	first := e.AddEmptyObject()
	if first == nil {
		t.Fatal("no object was created")
	}
	if first.Sprite != nil {
		t.Fatalf("empty object has a sprite: %+v", first.Sprite)
	}
	if !e.World.Contains(first) || e.Selected != first {
		t.Fatal("added object is not selected or not in the world")
	}
	if first.Name == "" || first.Name == "Object" {
		t.Fatalf("object was not named: %q", first.Name)
	}

	second := e.AddEmptyObject()
	e.setSelection(first, second)
	pos := first.Transform.Position
	group := e.GroupSelection()
	if group == nil {
		t.Fatal("no group was created")
	}
	if first.Parent() != group || second.Parent() != group {
		t.Fatal("selection was not parented to the group")
	}
	if e.Selected != group {
		t.Fatal("group is not selected")
	}
	if first.Transform.Position != pos {
		t.Fatal("grouping moved the object")
	}
	if group.Sprite != nil {
		t.Fatal("group must not have a sprite")
	}
}

func TestCycleSpriteAndClear(t *testing.T) {
	store := assets.New(t.TempDir(), func(string) (render.Texture, error) {
		return render.Texture{}, nil
	})
	if err := store.Load("mario", "mario.png"); err != nil {
		t.Fatal(err)
	}
	if err := store.Load("goomba", "goomba.png"); err != nil {
		t.Fatal(err)
	}
	e := newTestEditor(t)
	e.Store = store
	obj := e.Selected
	if obj.Sprite == nil || obj.Sprite.Texture != "mario" {
		t.Fatalf("initial sprite = %+v, want mario", obj.Sprite)
	}

	if !e.CycleSprite() {
		t.Fatal("cycle did nothing")
	}
	if obj.Sprite.Texture != "goomba" {
		t.Fatalf("texture = %q, want goomba", obj.Sprite.Texture)
	}
	if !e.CycleSprite() || obj.Sprite.Texture != "mario" {
		t.Fatalf("cycle did not wrap: %q", obj.Sprite.Texture)
	}

	if !e.ClearSprite() {
		t.Fatal("clear did nothing")
	}
	if obj.Sprite != nil {
		t.Fatal("sprite was not removed")
	}
	if !e.CycleSprite() || obj.Sprite == nil || obj.Sprite.Texture != "goomba" {
		t.Fatalf("assigning from nil = %+v, want goomba", obj.Sprite)
	}
}

func TestHierarchyToolsFitPanel(t *testing.T) {
	h, err := uitest.New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	e.openHierarchy = true
	h.Frame(nil)
	h.Ctx.SetWindowPosition("Hierarchy", 20, 20)
	h.Ctx.SetWindowSize("Hierarchy", 300, 480)
	draw := func(c *ui.UiContext) { e.drawHierarchy(c) }
	h.Frame(draw)

	var win *ui.Window
	for _, w := range h.Ctx.Windows {
		if w.Id == "Hierarchy" {
			win = w
		}
	}
	if win == nil {
		t.Fatal("hierarchy window was not created")
	}
	x, _ := win.Position()
	width, _ := win.Size()
	for _, id := range []string{"hierarchy-add", "hierarchy-group", "hierarchy-parent", "hierarchy-detach"} {
		w, ok := h.Ctx.GetWidget(id)
		if !ok {
			t.Fatalf("%s is missing", id)
		}
		b := w.BoundingBox()
		if b[0] < x || b[0]+b[2] > x+width {
			t.Fatalf("%s at %.0f..%.0f is outside the panel %.0f..%.0f",
				id, b[0], b[0]+b[2], x, x+width)
		}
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
	if pasted.Transform.Position != orig.Transform.Position.Add(engmath.Vec2{16, 16}) {
		t.Fatalf("first paste position = %v", pasted.Transform.Position)
	}

	if !e.PasteClipboard() {
		t.Fatal("second paste returned false")
	}
	if e.Selected.Transform.Position != orig.Transform.Position.Add(engmath.Vec2{32, 32}) {
		t.Fatalf("second paste position = %v", e.Selected.Transform.Position)
	}
}

func TestMarqueeRectAndIntersection(t *testing.T) {
	min, size := marqueeRect(engmath.Vec2{40, 50}, engmath.Vec2{10, 20})
	if min != (engmath.Vec2{10, 20}) || size != (engmath.Vec2{30, 30}) {
		t.Fatalf("marquee = %v %v", min, size)
	}

	inside := scene.NewGameObject("in", engmath.Vec2{20, 30}, engmath.Vec2{5, 5})
	outside := scene.NewGameObject("out", engmath.Vec2{100, 100}, engmath.Vec2{5, 5})
	if !objectIntersects(inside, min, size) {
		t.Fatal("object inside the marquee was not selected")
	}
	if objectIntersects(outside, min, size) {
		t.Fatal("object outside the marquee was selected")
	}
}

func TestEditorAlignSelection(t *testing.T) {
	e := newTestEditor(t)
	a := e.Selected
	b := addTestObject(e, "B", engmath.Vec2{300, 50})
	cObj := addTestObject(e, "C", engmath.Vec2{500, 200})
	e.setSelection(a, b, cObj)

	if !e.AlignSelection(alignLeft) {
		t.Fatal("align left returned false")
	}
	for _, obj := range []*scene.GameObject{a, b, cObj} {
		min, _ := obj.Transform.AABB()
		if min.X() != 100 {
			t.Fatalf("%s left = %v", obj.Name, min.X())
		}
	}

	if !e.AlignSelection(alignMiddleY) {
		t.Fatal("align middle y returned false")
	}
	center := float32(0)
	for i, obj := range []*scene.GameObject{a, b, cObj} {
		min, max := obj.Transform.AABB()
		if i == 0 {
			center = (min.Y() + max.Y()) / 2
			continue
		}
		if got := (min.Y() + max.Y()) / 2; math.Abs(float64(got-center)) > 1e-4 {
			t.Fatalf("%s center y = %v, want %v", obj.Name, got, center)
		}
	}
}

func TestEditorAlignMovesChildren(t *testing.T) {
	e := newTestEditor(t)
	parent := e.Selected
	child := addTestObject(e, "Child", engmath.Vec2{300, 400})
	other := addTestObject(e, "Other", engmath.Vec2{500, 50})
	e.World.SetParent(child, parent)
	e.setSelection(parent, other)

	if !e.AlignSelection(alignBottom) {
		t.Fatal("align bottom returned false")
	}
	// Union bottom is Other's 50; Mario and its child move by -50.
	if other.Transform.Position.Y() != 50 || parent.Transform.Position.Y() != 50 || child.Transform.Position.Y() != 350 {
		t.Fatalf("other = %v, parent = %v, child = %v", other.Transform.Position, parent.Transform.Position, child.Transform.Position)
	}
}

func TestEditorDistributeSelection(t *testing.T) {
	e := newTestEditor(t)
	a := addTestObject(e, "A", engmath.Vec2{0, 0})
	b := addTestObject(e, "B", engmath.Vec2{100, 0})
	cObj := addTestObject(e, "C", engmath.Vec2{300, 0})
	e.setSelection(a, b, cObj)

	if !e.DistributeSelection(true) {
		t.Fatal("distribute x returned false")
	}
	if a.Transform.Position.X() != 0 || b.Transform.Position.X() != 150 || cObj.Transform.Position.X() != 300 {
		t.Fatalf("positions = %v %v %v", a.Transform.Position.X(), b.Transform.Position.X(), cObj.Transform.Position.X())
	}
}

func TestEditorDistributeNeedsThreeObjects(t *testing.T) {
	e := newTestEditor(t)
	b := addTestObject(e, "B", engmath.Vec2{300, 0})
	e.setSelection(e.Selected, b)
	if e.DistributeSelection(true) {
		t.Fatal("distribute must need three objects")
	}
	if e.Status != "select three or more objects" {
		t.Fatalf("status = %q", e.Status)
	}
}

func TestObjectBoundsUnion(t *testing.T) {
	a := scene.NewGameObject("a", engmath.Vec2{10, 20}, engmath.Vec2{30, 40})
	b := scene.NewGameObject("b", engmath.Vec2{60, 5}, engmath.Vec2{20, 10})
	min, max := objectBounds([]*scene.GameObject{a, b})
	if min != (engmath.Vec2{10, 5}) || max != (engmath.Vec2{80, 60}) {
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

func TestPaintStampsClonesOnGrid(t *testing.T) {
	e := newTestEditor(t)
	e.ShowGrid, e.GridStep = true, 64
	src := e.Selected
	src.Solid = true
	e.paintSource = src
	e.paintCells = map[[2]int]bool{}
	e.paintCell([2]int{2, 3})
	e.paintCell([2]int{2, 3})

	objects := e.World.Objects()
	if len(objects) != 2 {
		t.Fatalf("objects after paint = %d, want 2", len(objects))
	}
	painted := objects[len(objects)-1]
	if painted == src || painted.ID == src.ID {
		t.Fatal("paint must add a new object")
	}
	if painted.Transform.Position != (engmath.Vec2{128, 192}) {
		t.Fatalf("painted position = %v, want (128,192)", painted.Transform.Position)
	}
	if painted.Sprite == nil || painted.Sprite.Texture != src.Sprite.Texture || !painted.Solid {
		t.Fatalf("painted object lost its data: %+v", painted)
	}
	if painted.Parent() != nil {
		t.Fatal("painted object must be a root")
	}
}

func TestPaintLineFillsCells(t *testing.T) {
	e := newTestEditor(t)
	e.ShowGrid, e.GridStep = true, 64
	e.paintSource = e.Selected
	e.paintCells = map[[2]int]bool{}
	e.paintLine([2]int{0, 0}, [2]int{3, 0})
	if got := len(e.World.Objects()); got != 5 {
		t.Fatalf("objects after line = %d, want 5", got)
	}
}

func TestPaintStrokeIsOneUndoStep(t *testing.T) {
	h, err := uitest.New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	e.ShowGrid, e.GridStep = true, 64
	h.Frame(nil)
	h.Click(10, 10)
	h.Frame(nil) // press frame: Io computes MouseClicked
	e.beginMouseEdit(h.Ctx)
	e.paintSource = e.Selected
	e.paintCells = map[[2]int]bool{}
	e.paintCell([2]int{0, 0})
	e.paintCell([2]int{1, 0})
	h.Release()
	h.Frame(nil)
	e.finishMouseEdit(h.Ctx)

	if got := len(e.World.Objects()); got != 3 {
		t.Fatalf("objects after stroke = %d, want 3", got)
	}
	if !e.Undo() {
		t.Fatal("undo did not restore the stroke")
	}
	if got := len(e.World.Objects()); got != 1 {
		t.Fatalf("objects after undo = %d, want 1", got)
	}
}

func TestTogglePaintMode(t *testing.T) {
	e := newTestEditor(t)
	if e.PaintMode {
		t.Fatal("paint mode must start off")
	}
	e.TogglePaintMode()
	if !e.PaintMode {
		t.Fatal("paint mode did not turn on")
	}
	e.TogglePaintMode()
	if e.PaintMode {
		t.Fatal("paint mode did not turn off")
	}
}

func TestTilemapCreatePaintAndRemove(t *testing.T) {
	e := newTestEditor(t)
	store := assets.New(t.TempDir(), func(string) (render.Texture, error) {
		return render.NewTexture(1, 224, 32, [4]float32{0, 1, 1, 0}), nil
	})
	if err := store.Load("decorations", "decorations.png"); err != nil {
		t.Fatal(err)
	}
	e.Store = store
	e.TileTexture = "decorations"

	if !e.CreateTilemap() {
		t.Fatal("CreateTilemap failed")
	}
	tm := e.activeTilemap()
	if tm == nil || tm.Cols != 50 || tm.Rows != 28 || tm.AtlasCols != 14 || tm.AtlasRows != 2 {
		t.Fatalf("tilemap = %+v", tm)
	}
	if e.TileMode {
		t.Fatal("CreateTilemap must not enable the brush")
	}
	e.ToggleTileMode()
	if !e.TileMode {
		t.Fatal("tile mode did not turn on")
	}

	e.TileIndex = 7
	e.paintTileCell([2]int{2, 1})
	if got := tm.TileAt(2, 1); got != 7 {
		t.Fatalf("painted tile = %d, want 7", got)
	}
	e.TileIndex = -1
	e.paintTileCell([2]int{2, 1})
	if got := tm.TileAt(2, 1); got != -1 {
		t.Fatalf("erased tile = %d, want -1", got)
	}

	if !e.ClearTilemap() {
		t.Fatal("ClearTilemap failed")
	}
	if !e.RemoveTilemap() || e.activeTilemap() != nil || e.TileMode {
		t.Fatal("RemoveTilemap did not drop the layer")
	}
}

func TestTilemapSlopeCycle(t *testing.T) {
	e := newTestEditor(t)
	tm := scene.NewTilemap("decorations", 16, 16, 4, 4, 7, 12)
	e.World.SetTilemap(tm)
	if !e.CycleTilemapSlope() || tm.Slope != 1 || !tm.Solid {
		t.Fatalf("slope = %d solid = %v, want 1/true", tm.Slope, tm.Solid)
	}
	if !e.CycleTilemapSlope() || tm.Slope != -1 {
		t.Fatalf("slope = %d, want -1", tm.Slope)
	}
	if !e.CycleTilemapSlope() || tm.Slope != 0 {
		t.Fatalf("slope = %d, want 0", tm.Slope)
	}
}

func TestTileLayerOrderAndLock(t *testing.T) {
	e := newTestEditor(t)
	a := scene.NewTilemap("a", 16, 16, 4, 4, 7, 12)
	b := scene.NewTilemap("b", 16, 16, 4, 4, 7, 12)
	e.World.Tilemaps = []*scene.Tilemap{a, b}
	e.ActiveLayer = 0
	e.TileIndex = 3

	if !e.MoveTileLayer(1) || e.World.Tilemaps[0] != b || e.World.Tilemaps[1] != a || e.ActiveLayer != 1 {
		t.Fatalf("move up = %v/%v active %d", e.World.Tilemaps[0].Texture, e.World.Tilemaps[1].Texture, e.ActiveLayer)
	}
	if !e.MoveTileLayer(-1) || e.World.Tilemaps[0] != a || e.World.Tilemaps[1] != b || e.ActiveLayer != 0 {
		t.Fatal("move down did not restore the order")
	}
	if e.MoveTileLayer(-1) {
		t.Fatal("moving past the back layer must fail")
	}

	if !e.ToggleTileLayerLock() || !a.Locked {
		t.Fatal("lock did not turn on")
	}
	e.paintTileCell([2]int{0, 0})
	if got := a.TileAt(0, 0); got != -1 {
		t.Fatalf("locked layer accepted a tile: %d", got)
	}
	if e.ClearTilemap() || e.RemoveTilemap() {
		t.Fatal("locked layer was cleared or removed")
	}
	if !e.ToggleTileLayerLock() || a.Locked {
		t.Fatal("lock did not turn off")
	}
	e.paintTileCell([2]int{0, 0})
	if got := a.TileAt(0, 0); got != 3 {
		t.Fatalf("unlocked layer tile = %d, want 3", got)
	}
}

func TestMoveTileLayerTo(t *testing.T) {
	e := newTestEditor(t)
	a := scene.NewTilemap("a", 16, 16, 4, 4, 7, 12)
	b := scene.NewTilemap("b", 16, 16, 4, 4, 7, 12)
	c := scene.NewTilemap("c", 16, 16, 4, 4, 7, 12)
	e.World.Tilemaps = []*scene.Tilemap{a, b, c}
	e.ActiveLayer = 0

	if !e.MoveTileLayerTo(0, 2) || e.ActiveLayer != 2 {
		t.Fatalf("move 0->2 failed: %v active %d", tileTextures(e.World.Tilemaps), e.ActiveLayer)
	}
	if got := tileTextures(e.World.Tilemaps); got != "b,c,a" {
		t.Fatalf("order = %s, want b,c,a", got)
	}
	if !e.MoveTileLayerTo(2, 0) || e.ActiveLayer != 0 {
		t.Fatal("move 2->0 failed")
	}
	if got := tileTextures(e.World.Tilemaps); got != "a,b,c" {
		t.Fatalf("order = %s, want a,b,c", got)
	}
	if e.MoveTileLayerTo(0, 0) || e.MoveTileLayerTo(-1, 0) || e.MoveTileLayerTo(0, 3) {
		t.Fatal("out-of-range reorder was accepted")
	}
}

func tileTextures(layers []*scene.Tilemap) string {
	parts := make([]string, len(layers))
	for i, layer := range layers {
		parts[i] = layer.Texture
	}
	return strings.Join(parts, ",")
}

func TestTilemapOneWayToggle(t *testing.T) {
	e := newTestEditor(t)
	tm := scene.NewTilemap("decorations", 16, 16, 4, 4, 7, 12)
	e.World.SetTilemap(tm)
	if !e.ToggleTilemapOneWay() || !tm.OneWay || !tm.Solid {
		t.Fatalf("one-way = %v solid = %v, want both on", tm.OneWay, tm.Solid)
	}
	if !e.ToggleTilemapOneWay() || tm.OneWay || !tm.Solid {
		t.Fatalf("one-way = %v solid = %v, want one-way off and solid on", tm.OneWay, tm.Solid)
	}
}

func TestAutotileBrushUpdatesNeighbours(t *testing.T) {
	e := newTestEditor(t)
	tm := scene.NewTilemap("decorations", 16, 16, 10, 10, 7, 12)
	e.World.SetTilemap(tm)
	e.TileMode = true
	e.AutoTile = true
	e.TileIndex = 71
	e.AutoCenter = 71

	for _, cell := range [][2]int{{2, 1}, {3, 1}, {2, 2}, {3, 2}} {
		e.paintTileCell(cell)
	}
	want := map[[2]int]int{
		{2, 2}: 63, {3, 2}: 65,
		{2, 1}: 77, {3, 1}: 79,
	}
	for cell, tile := range want {
		if got := tm.TileAt(cell[0], cell[1]); got != tile {
			t.Fatalf("cell %v = %d, want %d", cell, got, tile)
		}
	}

	e.TileIndex = -1
	e.paintTileCell([2]int{2, 2})
	if got := tm.TileAt(2, 2); got != -1 {
		t.Fatalf("erased cell = %d, want -1", got)
	}
	if got := tm.TileAt(3, 2); got != 63 {
		t.Fatalf("neighbour after erase = %d, want 63", got)
	}
	if got := tm.TileAt(2, 1); got != 63 {
		t.Fatalf("lower neighbour after erase = %d, want 63", got)
	}
}

func TestTileFillRegion(t *testing.T) {
	e := newTestEditor(t)
	tm := scene.NewTilemap("atlas", 16, 16, 4, 4, 7, 12)
	e.World.SetTilemap(tm)
	tm.SetTile(0, 0, 1)
	e.TileIndex = 2

	if !e.fillTileCells([2]int{1, 1}) {
		t.Fatal("fill did nothing")
	}
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			want := 2
			if col == 0 && row == 0 {
				want = 1
			}
			if got := tm.TileAt(col, row); got != want {
				t.Fatalf("cell %d,%d = %d, want %d", col, row, got, want)
			}
		}
	}
	if e.fillTileCells([2]int{1, 1}) {
		t.Fatal("filling the same tile must be a no-op")
	}
}

func TestTileFillAutotile(t *testing.T) {
	e := newTestEditor(t)
	tm := scene.NewTilemap("atlas", 16, 16, 6, 6, 7, 12)
	e.World.SetTilemap(tm)
	e.AutoTile = true
	e.TileIndex = 71
	e.AutoCenter = 71

	if !e.fillTileCells([2]int{0, 0}) {
		t.Fatal("autotile fill did nothing")
	}
	if got := tm.TileAt(2, 2); got != 71 {
		t.Fatalf("interior tile = %d, want 71", got)
	}
	if got := tm.TileAt(0, 0); got != 77 {
		t.Fatalf("bottom-left corner = %d, want 77", got)
	}
	if got := tm.TileAt(5, 5); got != 65 {
		t.Fatalf("top-right corner = %d, want 65", got)
	}
}

func TestTileStrokeIsOneUndoStep(t *testing.T) {
	h, err := uitest.New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	e.World.SetTilemap(scene.NewTilemap("decorations", 16, 16, 4, 4, 7, 12))
	h.Frame(nil)
	h.Click(10, 10)
	h.Frame(nil)
	e.beginMouseEdit(h.Ctx)
	e.paintTileCell([2]int{0, 0})
	e.paintTileCell([2]int{1, 0})
	h.Release()
	h.Frame(nil)
	e.finishMouseEdit(h.Ctx)

	if len(e.undo) != 1 {
		t.Fatalf("undo steps = %d, want 1", len(e.undo))
	}
	if !e.Undo() {
		t.Fatal("undo failed")
	}
	if got := e.activeTilemap().TileAt(0, 0); got != -1 {
		t.Fatalf("tile after undo = %d, want -1", got)
	}
}

func TestImportImageDrop(t *testing.T) {
	e := newTestEditor(t)
	root := t.TempDir()
	var loaded string
	store := assets.New(root, func(path string) (render.Texture, error) {
		loaded = path
		return render.NewTexture(3, 24, 16, [4]float32{0, 0, 1, 1}), nil
	})
	e.Store = store
	path := filepath.Join(t.TempDir(), "hero.png")
	if err := os.WriteFile(path, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.ImportFiles([]string{path})

	want := filepath.Join(root, "images", "hero.png")
	if loaded != want {
		t.Fatalf("loader path = %q, want the copied asset %q", loaded, want)
	}
	if data, err := os.ReadFile(want); err != nil || string(data) != "png" {
		t.Fatalf("imported asset = %q, err %v", data, err)
	}
	if _, ok := store.Get("hero"); !ok {
		t.Fatal("dropped texture was not stored")
	}
	obj := e.Selected
	if obj == nil || obj.Sprite == nil || obj.Sprite.Texture != "hero" {
		t.Fatalf("imported object = %+v", obj)
	}
	if obj.Transform.Scale != (engmath.Vec2{48, 32}) {
		t.Fatalf("import size = %v, want 48x32", obj.Transform.Scale)
	}
	if len(e.undo) != 1 {
		t.Fatalf("undo steps = %d, want 1", len(e.undo))
	}
	if !e.Undo() || len(e.World.Objects()) != 1 {
		t.Fatalf("undo did not remove the imported object: %d objects", len(e.World.Objects()))
	}
}

func TestImportUnsupportedDrop(t *testing.T) {
	e := newTestEditor(t)
	e.ImportFiles([]string{"clip.mp4"})
	if !strings.Contains(e.Status, "unsupported") {
		t.Fatalf("status = %q, want an unsupported-file message", e.Status)
	}
	if len(e.World.Objects()) != 1 || len(e.undo) != 0 {
		t.Fatalf("unsupported drop changed the scene: %d objects, %d undo steps",
			len(e.World.Objects()), len(e.undo))
	}
}

func TestImportSceneDrop(t *testing.T) {
	e := newTestEditor(t)
	w := scene.NewWorld()
	w.SetBounds(320, 180)
	path := filepath.Join(t.TempDir(), "other.json")
	if err := w.Save(path); err != nil {
		t.Fatal(err)
	}
	e.ImportFiles([]string{path})
	if e.World.Bounds != (engmath.Vec2{320, 180}) {
		t.Fatalf("bounds after scene drop = %v", e.World.Bounds)
	}
	if e.ScenePath != path {
		t.Fatalf("ScenePath = %q, want %q", e.ScenePath, path)
	}
}

func TestTilesPanelRendersPalette(t *testing.T) {
	h, err := uitest.New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	store := assets.New(t.TempDir(), func(string) (render.Texture, error) {
		return render.NewTexture(1, 112, 192, [4]float32{0, 1, 1, 0}), nil
	})
	if err := store.Load("decorations", "decorations.png"); err != nil {
		t.Fatal(err)
	}
	e.Store = store
	e.World.SetTilemap(scene.NewTilemap("decorations", 16, 16, 10, 5, 7, 12))
	e.TileMode = true
	e.TileIndex = 36

	open := true
	h.Frame(func(c *ui.UiContext) {
		c.BeginWindow("test", &open)
		e.drawTilesPanel(c, 300)
		c.EndWindow()
	})
	for _, id := range []string{
		"tiles-decorations-0", "tiles-decorations-36",
		"tiles-preview-img", "tiles-index", "tiles-layer-row-0", "tiles-layer-dup",
	} {
		if _, ok := h.Ctx.GetWidget(id); !ok {
			t.Fatalf("tile widget %q is missing", id)
		}
	}
	if _, ok := h.Ctx.GetWidget("tiles-selected"); !ok {
		t.Fatal("selected tile label is missing")
	}
}

func TestTilesPanelOpacityAndLayerDrag(t *testing.T) {
	h, err := uitest.New(1000, 800)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	store := assets.New(t.TempDir(), func(string) (render.Texture, error) {
		return render.NewTexture(1, 112, 192, [4]float32{0, 1, 1, 0}), nil
	})
	if err := store.Load("decorations", "decorations.png"); err != nil {
		t.Fatal(err)
	}
	e.Store = store
	a := scene.NewTilemap("decorations", 16, 16, 10, 5, 7, 12)
	b := scene.NewTilemap("decorations", 16, 16, 10, 5, 7, 12)
	a.Opacity = 0.5
	e.World.Tilemaps = []*scene.Tilemap{a, b}
	e.ActiveLayer = 0
	e.TileMode = true

	open := true
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test tiles", &open)
		e.drawTilesPanel(c, 300)
		c.EndWindow()
	}
	h.Frame(nil)
	h.Ctx.SetWindowPosition("test tiles", 20, 20)
	h.Ctx.SetWindowSize("test tiles", 320, 700)
	h.Frame(draw)
	for _, id := range []string{"tiles-opacity", "tiles-opacity-label", "tiles-layer-row-0", "tiles-layer-row-1"} {
		if _, ok := h.Ctx.GetWidget(id); !ok {
			t.Fatalf("tile layer widget %q is missing", id)
		}
	}

	row0, _ := h.Ctx.GetWidget("tiles-layer-row-0")
	row1, _ := h.Ctx.GetWidget("tiles-layer-row-1")
	b0, b1 := row0.BoundingBox(), row1.BoundingBox()
	h.Move(b0[0]+b0[2]/2, b0[1]+b0[3]/2)
	h.Press()
	h.Frame(draw)
	h.Move(b1[0]+b1[2]/2, b1[1]+b1[3]/2)
	h.Frame(draw)
	h.Release()
	h.Frame(draw)

	if e.World.Tilemaps[0] != b || e.World.Tilemaps[1] != a {
		t.Fatalf("layer order after drag = %s", tileTextures(e.World.Tilemaps))
	}
	if e.ActiveLayer != 1 {
		t.Fatalf("active layer after drag = %d, want 1", e.ActiveLayer)
	}
}

func TestGameInputMapping(t *testing.T) {
	h, err := uitest.New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	e.SetupWindows(h.Ctx)

	h.Ctx.NewFrame([2]float32{h.Width, h.Height})
	h.KeyDown(ui.GuiKey_D)
	in := e.gameInput()
	if in.Move != 1 || in.Jump {
		t.Fatalf("D input = %+v", in)
	}
	h.KeyUp(ui.GuiKey_D)
	h.Ctx.EndFrame([2]float32{h.Width, h.Height})

	h.Ctx.NewFrame([2]float32{h.Width, h.Height})
	h.KeyDown(ui.GuiKey_LeftArrow)
	in = e.gameInput()
	if in.Move != -1 {
		t.Fatalf("left input = %+v", in)
	}
	h.KeyUp(ui.GuiKey_LeftArrow)
	h.Ctx.EndFrame([2]float32{h.Width, h.Height})

	h.Ctx.NewFrame([2]float32{h.Width, h.Height})
	h.KeyDown(ui.GuiKey_Space)
	in = e.gameInput()
	if !in.Jump {
		t.Fatalf("space input = %+v", in)
	}
	h.Ctx.EndFrame([2]float32{h.Width, h.Height})
}

func TestPlayHotkeysAreGameplay(t *testing.T) {
	h, err := uitest.New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	e.SetupWindows(h.Ctx)
	e.SetPlaying(true)
	obj := e.Selected
	pos := obj.Transform.Position

	h.Ctx.NewFrame([2]float32{h.Width, h.Height})
	h.KeyDown(ui.GuiKey_RightArrow)
	e.handleHotkeys(h.Ctx)
	h.Ctx.EndFrame([2]float32{h.Width, h.Height})
	if !e.Playing {
		t.Fatal("an arrow key stopped play")
	}
	if obj.Transform.Position != pos {
		t.Fatalf("arrow key nudged the editor world: %v -> %v", pos, obj.Transform.Position)
	}

	h.Ctx.NewFrame([2]float32{h.Width, h.Height})
	h.KeyDown(ui.GuiKey_Escape)
	e.handleHotkeys(h.Ctx)
	h.Ctx.EndFrame([2]float32{h.Width, h.Height})
	if e.Playing {
		t.Fatal("Escape did not stop play")
	}
}

func TestAnimationGridInference(t *testing.T) {
	cases := []struct {
		name             string
		width, height    int
		uv               [4]float32
		frames, rowsWant int
	}{
		{"sheet cell", 224, 32, [4]float32{0, 0.5, 1.0 / 14, 0}, 14, 2},
		{"strip cell", 224, 32, [4]float32{0, 1, 1.0 / 7, 0}, 7, 1},
		{"full sheet", 224, 32, [4]float32{0, 1, 1, 0}, 7, 1},
		{"single sprite", 32, 32, [4]float32{0, 1, 1, 0}, 1, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			frames, rows := animationGrid(tc.width, tc.height, tc.uv)
			if frames != tc.frames || rows != tc.rowsWant {
				t.Fatalf("grid = %dx%d, want %dx%d", frames, rows, tc.frames, tc.rowsWant)
			}
		})
	}
}

func TestAnimationToggles(t *testing.T) {
	e := newTestEditor(t)
	obj := e.Selected
	if obj.Sprite == nil {
		t.Fatal("test object needs a sprite")
	}
	if !e.ToggleAnimation() || obj.Animation == nil {
		t.Fatal("animation was not created")
	}
	if obj.Animation.Frames < 1 || obj.Animation.FPS <= 0 || !obj.Animation.Loop {
		t.Fatalf("animation = %+v", obj.Animation)
	}
	if !e.ToggleAnimationLoop() || obj.Animation.Loop {
		t.Fatal("loop toggle failed")
	}
	if !e.ToggleAnimationStates() || !obj.Animation.States {
		t.Fatal("states were not enabled")
	}
	a := obj.Animation
	if a.Run.Count == 0 || a.Jump.Count == 0 || a.Fall.Count == 0 {
		t.Fatalf("state clips were not filled: %+v", a)
	}
	if !e.ToggleAnimationStates() || obj.Animation.States {
		t.Fatal("states were not disabled")
	}
	obj.Sprite.UV = [4]float32{0.1, 0.9, 0.5, 0.2}
	if !e.ResetUV() || obj.Sprite.UV != [4]float32{0, 1, 1, 0} {
		t.Fatalf("reset UV = %v", obj.Sprite.UV)
	}
	if !e.ToggleAnimation() || obj.Animation != nil {
		t.Fatal("animation was not removed")
	}
}

func TestColliderToggles(t *testing.T) {
	e := newTestEditor(t)
	obj := e.Selected
	scale := obj.Transform.Scale
	if !e.ToggleCollider() || obj.Collider == nil {
		t.Fatal("custom collider was not created")
	}
	if obj.Collider.W != scale.X() || obj.Collider.H != scale.Y() || obj.Collider.OffsetX != 0 {
		t.Fatalf("collider = %+v", obj.Collider)
	}
	if !e.ToggleCollider() || obj.Collider != nil {
		t.Fatal("collider was not reset to auto")
	}
	if !e.ToggleOneWay() || !obj.OneWay || !obj.Solid {
		t.Fatalf("one-way = %v solid = %v", obj.OneWay, obj.Solid)
	}
}

func TestGameplayToggles(t *testing.T) {
	e := newTestEditor(t)
	obj := e.Selected
	if !e.TogglePlayer() || !obj.Player || !obj.Solid || !obj.Gravity || obj.Static {
		t.Fatalf("player toggle = %+v", obj)
	}
	if !e.ToggleCameraTarget() || e.World.Game.CameraTarget != obj.ID {
		t.Fatalf("camera target = %d", e.World.Game.CameraTarget)
	}
	if !e.ToggleCameraTarget() || e.World.Game.CameraTarget != 0 {
		t.Fatalf("camera target was not cleared: %d", e.World.Game.CameraTarget)
	}
	if !e.TogglePatrol() || obj.Patrol == nil {
		t.Fatal("patrol was not added")
	}
	if obj.Patrol.MinX != obj.Transform.Position.X()-100 || obj.Patrol.MaxX != obj.Transform.Position.X()+100 {
		t.Fatalf("patrol range = %+v", obj.Patrol)
	}
	if !e.TogglePatrol() || obj.Patrol != nil {
		t.Fatal("patrol was not removed")
	}
	if !e.ToggleLadder() || !obj.Ladder || obj.Solid || !obj.Static {
		t.Fatalf("ladder toggle = %v solid=%v static=%v", obj.Ladder, obj.Solid, obj.Static)
	}
	if !e.ToggleLadder() || obj.Ladder {
		t.Fatal("ladder was not cleared")
	}
	if !e.CycleTrigger() || obj.Trigger != "coin" {
		t.Fatalf("trigger = %q", obj.Trigger)
	}
	if obj.Solid || !obj.Static {
		t.Fatal("a trigger must be a non-solid marker")
	}
	e.CycleTrigger()
	if obj.Trigger != "goal" {
		t.Fatalf("trigger = %q, want goal", obj.Trigger)
	}
	e.CycleTrigger()
	if obj.Trigger != "hazard" {
		t.Fatalf("trigger = %q, want hazard", obj.Trigger)
	}
	e.CycleTrigger()
	if obj.Trigger != "damage" {
		t.Fatalf("trigger = %q, want damage", obj.Trigger)
	}
	e.CycleTrigger()
	if obj.Trigger != "" {
		t.Fatalf("trigger = %q, want empty", obj.Trigger)
	}
}

func TestEditorPlaySessionCollectsCoin(t *testing.T) {
	e := newTestEditor(t)
	obj := e.Selected
	if !e.TogglePlayer() {
		t.Fatal("player toggle failed")
	}
	coin := scene.NewGameObject("coin", obj.Transform.Position, engmath.Vec2{8, 8})
	coin.Trigger = "coin"
	e.World.Add(coin)
	e.SetPlaying(true)
	if e.Session == nil {
		t.Fatal("play did not start a session")
	}
	e.Update(1.0 / 60)
	if e.Session.Score != 1 {
		t.Fatalf("score = %d, want 1", e.Session.Score)
	}
	if !e.World.Contains(coin) {
		t.Fatal("playing removed the object from the editor world")
	}
	for _, o := range e.Runtime.Objects() {
		if o.ID == coin.ID {
			t.Fatal("collected coin is still in the runtime world")
		}
	}
	e.stopPlay()
	if e.Session != nil {
		t.Fatal("stopPlay did not drop the session")
	}
}

func TestSpawnSnapsToGrid(t *testing.T) {
	e := newTestEditor(t)
	e.ShowGrid, e.GridStep = true, 64
	e.spawnAt("mario", engmath.Vec2{70, 130})
	objects := e.World.Objects()
	if got := objects[len(objects)-1].Transform.Position; got != (engmath.Vec2{64, 128}) {
		t.Fatalf("snapped spawn = %v, want (64,128)", got)
	}
	e.ShowGrid = false
	e.spawnAt("mario", engmath.Vec2{70, 130})
	objects = e.World.Objects()
	if got := objects[len(objects)-1].Transform.Position; got != (engmath.Vec2{70, 130}) {
		t.Fatalf("free spawn = %v, want (70,130)", got)
	}
}

func TestToggleStaticAndGravity(t *testing.T) {
	e := newTestEditor(t)
	obj := e.Selected
	if obj.Static || obj.Gravity {
		t.Fatal("the test object must start dynamic")
	}
	if !e.ToggleStatic() || !obj.Static {
		t.Fatal("static toggle failed")
	}
	if !e.ToggleGravity() || !obj.Gravity {
		t.Fatal("gravity toggle failed")
	}

	second := e.AddEmptyObject()
	e.setSelection(obj, second)
	if !e.ToggleGravity() {
		t.Fatal("gravity toggle for a multi-selection failed")
	}
	if obj.Gravity || second.Gravity {
		t.Fatal("gravity toggle did not apply to every selected object")
	}
}

func TestEditorLockedObjectsIgnoreEdits(t *testing.T) {
	e := newTestEditor(t)
	first := e.Selected
	second := addTestObject(e, "Goomba", engmath.Vec2{300, 100})
	first.Locked = true
	e.setSelection(first, second)

	before := first.Transform.Position
	e.nudgeSelected(10, 0, false)

	if first.Transform.Position != before {
		t.Fatalf("locked object moved: %v -> %v", before, first.Transform.Position)
	}
	if second.Transform.Position == (engmath.Vec2{300, 100}) {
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
	addTestObject(e, "Goomba", engmath.Vec2{300, 100})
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

func TestEditorParentAndDetach(t *testing.T) {
	e := newTestEditor(t)
	mario := e.Selected
	goomba := addTestObject(e, "Goomba", engmath.Vec2{300, 100})
	e.setSelection(mario, goomba)

	if !e.ParentSelection() {
		t.Fatal("parent returned false")
	}
	if goomba.Parent() != mario {
		t.Fatal("goomba was not attached to mario")
	}
	if len(e.Selection()) != 1 || e.Selected != mario {
		t.Fatalf("selection after parenting = %v", e.Selection())
	}

	e.Select(goomba)
	if !e.UnparentSelection() {
		t.Fatal("detach returned false")
	}
	if goomba.Parent() != nil || len(mario.Children()) != 0 {
		t.Fatal("goomba stayed attached")
	}
}

func TestEditorMovingParentMovesChildren(t *testing.T) {
	e := newTestEditor(t)
	parent := e.Selected
	child := addTestObject(e, "Child", engmath.Vec2{300, 100})
	e.World.SetParent(child, parent)
	e.Select(parent)

	e.nudgeSelected(10, 0, false)
	if parent.Transform.Position != (engmath.Vec2{110, 100}) {
		t.Fatalf("parent position = %v", parent.Transform.Position)
	}
	if child.Transform.Position != (engmath.Vec2{310, 100}) {
		t.Fatalf("child position = %v", child.Transform.Position)
	}

	// Rotating the parent by 90 degrees moves the child around the parent
	// center and rotates the child too.
	e.rotateSelected(90)
	if child.Transform.Rotation != 90 {
		t.Fatalf("child rotation = %v", child.Transform.Rotation)
	}
	if child.Transform.Position != (engmath.Vec2{206, 300}) {
		t.Fatalf("rotated child position = %v, want (206,300)", child.Transform.Position)
	}
}

func TestEditorDeleteRemovesChildren(t *testing.T) {
	e := newTestEditor(t)
	parent := e.Selected
	child := addTestObject(e, "Child", engmath.Vec2{300, 100})
	sibling := addTestObject(e, "Sibling", engmath.Vec2{400, 100})
	e.World.SetParent(child, parent)
	e.Select(parent)

	if !e.DeleteSelected() {
		t.Fatal("delete returned false")
	}
	if len(e.World.Objects()) != 1 || e.World.Objects()[0] != sibling {
		t.Fatalf("world after delete = %v", e.World.Objects())
	}
	if e.World.Contains(child) {
		t.Fatal("child survived the parent delete")
	}
}

func TestEditorDuplicateSubtree(t *testing.T) {
	e := newTestEditor(t)
	parent := e.Selected
	child := addTestObject(e, "Child", engmath.Vec2{300, 100})
	grand := addTestObject(e, "Grand", engmath.Vec2{320, 100})
	e.World.SetParent(child, parent)
	e.World.SetParent(grand, child)
	e.Select(parent)

	if !e.DuplicateSelected() {
		t.Fatal("duplicate returned false")
	}
	if len(e.World.Objects()) != 6 {
		t.Fatalf("objects after duplicate = %d", len(e.World.Objects()))
	}
	if len(e.Selection()) != 1 {
		t.Fatalf("selection = %d", len(e.Selection()))
	}
	copyParent := e.Selected
	if copyParent == parent || !strings.HasSuffix(copyParent.Name, " copy") {
		t.Fatalf("copy parent = %q", copyParent.Name)
	}
	if len(copyParent.Children()) != 1 {
		t.Fatalf("copy children = %d", len(copyParent.Children()))
	}
	copyChild := copyParent.Children()[0]
	if copyChild.Transform.Position != (engmath.Vec2{316, 116}) {
		t.Fatalf("copy child position = %v", copyChild.Transform.Position)
	}
	if len(copyChild.Children()) != 1 || copyChild.Children()[0].Transform.Position != (engmath.Vec2{336, 116}) {
		t.Fatalf("copy grandchild is wrong: %v", copyChild.Children())
	}
}

func TestEditorCopyPasteSubtree(t *testing.T) {
	e := newTestEditor(t)
	parent := e.Selected
	child := addTestObject(e, "Child", engmath.Vec2{300, 100})
	e.World.SetParent(child, parent)
	e.Select(parent)

	if !e.CopySelection() || !e.PasteClipboard() {
		t.Fatal("copy/paste failed")
	}
	if len(e.Selection()) != 1 {
		t.Fatalf("pasted selection = %d", len(e.Selection()))
	}
	pasted := e.Selected
	if len(pasted.Children()) != 1 {
		t.Fatalf("pasted children = %d", len(pasted.Children()))
	}
	pastedChild := pasted.Children()[0]
	if pastedChild.Parent() != pasted {
		t.Fatal("pasted child points to the original parent")
	}
	if pastedChild.Transform.Position != (engmath.Vec2{316, 116}) {
		t.Fatalf("pasted child position = %v", pastedChild.Transform.Position)
	}
}

func TestHierarchyCollapseHidesChildren(t *testing.T) {
	h, err := uitest.New(1600, 900)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	parent := e.Selected
	child := addTestObject(e, "Goomba", engmath.Vec2{300, 100})
	e.World.SetParent(child, parent)
	e.SetupWindows(h.Ctx)
	e.collapsed[parent.ID] = true

	h.Frame(e.drawHierarchy)
	if _, ok := h.Ctx.GetWidget(fmt.Sprintf("hierarchy-%d", child.ID)); ok {
		t.Fatal("collapsed parent shows the child row")
	}
	if _, ok := h.Ctx.GetWidget(fmt.Sprintf("hierarchy-%d", parent.ID)); !ok {
		t.Fatal("parent row disappeared")
	}

	e.collapsed[parent.ID] = false
	h.Frame(e.drawHierarchy)
	if _, ok := h.Ctx.GetWidget(fmt.Sprintf("hierarchy-%d", child.ID)); !ok {
		t.Fatal("expanded parent does not show the child row")
	}
}

func TestInspectorEditsPropagateToChildren(t *testing.T) {
	e := newTestEditor(t)
	parent := e.Selected
	child := addTestObject(e, "Child", engmath.Vec2{300, 400})
	e.World.SetParent(child, parent)

	oldPos, oldScale, oldRot := parent.Transform.Position, parent.Transform.Scale, parent.Transform.Rotation
	parent.Transform.Position = parent.Transform.Position.Add(engmath.Vec2{50, 20})
	e.propagateDescendants(parent, oldPos, oldScale, oldRot)
	if child.Transform.Position != (engmath.Vec2{350, 420}) {
		t.Fatalf("child after move = %v", child.Transform.Position)
	}

	oldPos, oldScale, oldRot = parent.Transform.Position, parent.Transform.Scale, parent.Transform.Rotation
	parent.Transform.Rotation = 90
	e.propagateDescendants(parent, oldPos, oldScale, oldRot)
	if child.Transform.Position != (engmath.Vec2{-54, 320}) {
		t.Fatalf("child after rotate = %v, want (-54,320)", child.Transform.Position)
	}
	if child.Transform.Rotation != 90 {
		t.Fatalf("child rotation = %v", child.Transform.Rotation)
	}

	oldPos, oldScale, oldRot = parent.Transform.Position, parent.Transform.Scale, parent.Transform.Rotation
	parent.Transform.Scale = parent.Transform.Scale.Mul(2)
	e.propagateDescendants(parent, oldPos, oldScale, oldRot)
	if child.Transform.Scale != (engmath.Vec2{64, 64}) {
		t.Fatalf("child scale = %v", child.Transform.Scale)
	}
}

func TestEditorPrefabSaveAndSpawn(t *testing.T) {
	e := newTestEditor(t)
	e.PrefabDir = t.TempDir()
	e.prefabName = "My Group"
	parent := e.Selected
	child := addTestObject(e, "Child", engmath.Vec2{300, 400})
	e.World.SetParent(child, parent)
	e.Select(parent)

	if err := e.SavePrefabSelection(); err != nil {
		t.Fatal(err)
	}
	if len(e.prefabs) != 1 || e.prefabs[0] != "My_Group.json" {
		t.Fatalf("prefabs = %v", e.prefabs)
	}

	frag, err := scene.Load(filepath.Join(e.PrefabDir, "My_Group.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(frag.Objects()) != 2 {
		t.Fatalf("fragment objects = %d", len(frag.Objects()))
	}
	if frag.Objects()[0].Transform.Position != (engmath.Vec2{}) {
		t.Fatalf("fragment root = %v, want the origin", frag.Objects()[0].Transform.Position)
	}
	if frag.Objects()[1].Transform.Position != (engmath.Vec2{200, 300}) {
		t.Fatalf("fragment child = %v", frag.Objects()[1].Transform.Position)
	}

	before := len(e.World.Objects())
	if !e.SpawnPrefab("My_Group.json") {
		t.Fatal("spawn returned false")
	}
	if len(e.World.Objects()) != before+2 {
		t.Fatalf("objects after spawn = %d, want %d", len(e.World.Objects()), before+2)
	}
	if len(e.Selection()) != 1 {
		t.Fatalf("spawned selection = %d", len(e.Selection()))
	}
	root := e.Selected
	if len(root.Children()) != 1 {
		t.Fatalf("spawned children = %d", len(root.Children()))
	}
	if delta := root.Children()[0].Transform.Position.Sub(root.Transform.Position); delta != (engmath.Vec2{200, 300}) {
		t.Fatalf("spawned child offset = %v", delta)
	}
}

func TestEditorPrefabRequiresSelection(t *testing.T) {
	e := newTestEditor(t)
	e.PrefabDir = t.TempDir()
	e.setSelection()
	if err := e.SavePrefabSelection(); err == nil {
		t.Fatal("expected an error for an empty selection")
	}
	if e.Status != "select objects to save a prefab" {
		t.Fatalf("status = %q", e.Status)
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
	if e.World.Bounds != (engmath.Vec2{1024, 768}) {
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
	obj.Transform.Position = start.Add(engmath.Vec2{40, 20})
	if !e.Undo() {
		t.Fatal("undo returned false")
	}
	if got := e.Selected.Transform.Position; got != start {
		t.Fatalf("after undo position = %v, want %v", got, start)
	}
	if !e.Redo() {
		t.Fatal("redo returned false")
	}
	if got := e.Selected.Transform.Position; got != start.Add(engmath.Vec2{40, 20}) {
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
	if cp.Transform.Position != orig.Transform.Position.Add(engmath.Vec2{16, 16}) {
		t.Fatalf("position = %v", cp.Transform.Position)
	}
	if !cp.Solid || cp.Sprite == nil || cp.Sprite.Texture != orig.Sprite.Texture {
		t.Fatalf("duplicate lost components: %+v", cp)
	}
}

func TestScaleChildWithDriver(t *testing.T) {
	world := scene.NewWorld()
	driverObj := world.Add(scene.NewGameObject("driver", engmath.Vec2{0, 0}, engmath.Vec2{100, 100}))
	childObj := world.Add(scene.NewGameObject("child", engmath.Vec2{50, 50}, engmath.Vec2{10, 10}))
	driver := objectStart{object: driverObj, pos: driverObj.Transform.Position, scale: driverObj.Transform.Scale}
	child := objectStart{object: childObj, pos: childObj.Transform.Position, scale: childObj.Transform.Scale}

	scaleChildWithDriver(child, driver, engmath.Vec2{0, 0}, engmath.Vec2{200, 200})

	if childObj.Transform.Position != (engmath.Vec2{100, 100}) {
		t.Fatalf("child position = %v", childObj.Transform.Position)
	}
	if childObj.Transform.Scale != (engmath.Vec2{20, 20}) {
		t.Fatalf("child scale = %v", childObj.Transform.Scale)
	}
}

func TestResizeFromAnchor(t *testing.T) {
	pos, size := resizeFromAnchor(engmath.Vec2{100, 100}, engmath.Vec2{140, 160}, 8)
	if pos != (engmath.Vec2{100, 100}) || size != (engmath.Vec2{40, 60}) {
		t.Fatalf("resize = %v %v", pos, size)
	}

	pos, size = resizeFromAnchor(engmath.Vec2{100, 100}, engmath.Vec2{60, 40}, 8)
	if pos != (engmath.Vec2{60, 40}) || size != (engmath.Vec2{40, 60}) {
		t.Fatalf("reverse resize = %v %v", pos, size)
	}

	_, size = resizeFromAnchor(engmath.Vec2{100, 100}, engmath.Vec2{101, 102}, 8)
	if size != (engmath.Vec2{8, 8}) {
		t.Fatalf("minimum size = %v", size)
	}
}

func TestHandleAtCorners(t *testing.T) {
	obj := scene.NewGameObject("box", engmath.Vec2{10, 20}, engmath.Vec2{40, 30})
	corners := objectCorners(obj.Transform.Position, obj.Transform.Scale)
	want := [4]engmath.Vec2{{10, 20}, {50, 20}, {50, 50}, {10, 50}}
	if corners != want {
		t.Fatalf("corners = %v", corners)
	}
	handle, ok := handleAt(obj, engmath.Vec2{50, 50}, 2)
	if !ok || handle != 2 {
		t.Fatalf("handle = %d %v, want 2", handle, ok)
	}
	if _, ok := handleAt(obj, engmath.Vec2{30, 35}, 2); ok {
		t.Fatal("center must not hit a corner handle")
	}
}

func TestResizeObjectRotatedKeepsAnchor(t *testing.T) {
	start := objectStart{
		pos:      engmath.Vec2{0, 0},
		scale:    engmath.Vec2{10, 10},
		rotation: 90,
	}
	startTransform := scene.Transform{Position: start.pos, Scale: start.scale, Rotation: start.rotation}
	anchor := startTransform.Corners()[2]

	pos, size := resizeObject(start, 0, engmath.Vec2{-5, 10}, 8)
	got := scene.Transform{Position: pos, Scale: size, Rotation: 90}.Corners()[2]
	if delta := got.Sub(anchor).Len(); delta > 1e-4 {
		t.Fatalf("anchor moved: %v -> %v (pos=%v size=%v)", anchor, got, pos, size)
	}
}

func TestResizeObjectUnrotatedMatchesAnchorResize(t *testing.T) {
	start := objectStart{pos: engmath.Vec2{10, 20}, scale: engmath.Vec2{40, 60}}
	mouse := engmath.Vec2{80, 110}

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

func TestAngleDeltaWraps(t *testing.T) {
	cases := []struct {
		from, to, want float32
	}{
		{350, 10, 20},
		{10, 350, -20},
		{0, 180, 180},
		{45, 45, 0},
	}
	for _, tc := range cases {
		if got := angleDelta(tc.from, tc.to); got != tc.want {
			t.Fatalf("angleDelta(%v, %v) = %v, want %v", tc.from, tc.to, got, tc.want)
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

func TestDuplicateTileLayer(t *testing.T) {
	e := newTestEditor(t)
	a := scene.NewTilemap("a", 16, 16, 4, 4, 7, 12)
	a.SetTile(1, 1, 5)
	b := scene.NewTilemap("b", 16, 16, 4, 4, 7, 12)
	e.World.Tilemaps = []*scene.Tilemap{a, b}
	e.setActiveLayer(0)
	if !e.DuplicateTileLayer() {
		t.Fatal("duplicate returned false")
	}
	if len(e.World.Tilemaps) != 3 || e.ActiveLayer != 1 {
		t.Fatalf("layers = %d active = %d", len(e.World.Tilemaps), e.ActiveLayer)
	}
	clone := e.World.Tilemaps[1]
	if clone == a || clone.Texture != "a" || clone.TileAt(1, 1) != 5 {
		t.Fatalf("clone = %+v", clone)
	}
	clone.SetTile(1, 1, 7)
	if a.TileAt(1, 1) != 5 {
		t.Fatal("clone shares tile storage with the source")
	}
	if !e.Undo() || len(e.World.Tilemaps) != 2 {
		t.Fatal("duplicate layer was not undoable")
	}
}

func TestSelectTileIndexClamps(t *testing.T) {
	e := newTestEditor(t)
	tm := scene.NewTilemap("a", 16, 16, 4, 4, 7, 12)
	e.World.Tilemaps = []*scene.Tilemap{tm}
	e.setActiveLayer(0)
	e.AutoTile = true
	if !e.selectTileIndex(9999) || e.TileIndex != tm.AtlasTileCount()-1 {
		t.Fatalf("upper clamp = %d, want %d", e.TileIndex, tm.AtlasTileCount()-1)
	}
	if e.AutoCenter != e.TileIndex {
		t.Fatalf("auto center = %d, want %d", e.AutoCenter, e.TileIndex)
	}
	if !e.selectTileIndex(-9) || e.TileIndex != -1 {
		t.Fatalf("lower clamp = %d, want -1", e.TileIndex)
	}
}

func TestAssetFilterIsCaseInsensitive(t *testing.T) {
	keys := []string{"sl_player", "sl_tileset", "goomba", "PlayerIcon"}
	got := filterAssetKeys(keys, "PLAYER")
	want := []string{"sl_player", "PlayerIcon"}
	if len(got) != len(want) {
		t.Fatalf("filter = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("filter = %v, want %v", got, want)
		}
	}
	if got := filterAssetKeys(keys, "  "); len(got) != len(keys) {
		t.Fatalf("blank filter = %v, want all keys", got)
	}
}

func TestAssetUsageCountsSpritesAndLayers(t *testing.T) {
	e := newTestEditor(t)
	if got := e.assetUsageCount("mario"); got != 1 {
		t.Fatalf("mario usage = %d, want 1", got)
	}
	tm := scene.NewTilemap("mario", 16, 16, 2, 2, 2, 2)
	e.World.AddTilemap(tm)
	if got := e.assetUsageCount("mario"); got != 2 {
		t.Fatalf("mario usage after adding a layer = %d, want 2", got)
	}
	if got := e.assetUsageCount("missing"); got != 0 {
		t.Fatalf("missing usage = %d, want 0", got)
	}
}
