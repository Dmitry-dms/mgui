package editor

import (
	"os"
	"path/filepath"
	"testing"

	ui "github.com/Dmitry-dms/mgui"
	"github.com/Dmitry-dms/mgui/engine/scene"
	"github.com/Dmitry-dms/mgui/uitest"
)

func TestSaveSceneAs(t *testing.T) {
	e := newTestEditor(t)
	e.Selected.Name = "Renamed"
	path := filepath.Join(t.TempDir(), "nested", "copy.json")
	if err := e.SaveSceneAs(path); err != nil {
		t.Fatal(err)
	}
	if e.ScenePath != path {
		t.Fatalf("ScenePath = %q, want %q", e.ScenePath, path)
	}
	if e.SceneDir != filepath.Dir(path) {
		t.Fatalf("SceneDir = %q, want %q", e.SceneDir, filepath.Dir(path))
	}
	if e.Unsaved() {
		t.Fatal("saved-as scene is still marked unsaved")
	}
	if e.saveAsOpen {
		t.Fatal("Save As prompt stayed open")
	}
	loaded, err := scene.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Objects()) != 1 || loaded.Objects()[0].Name != "Renamed" {
		t.Fatalf("saved objects = %+v", loaded.Objects())
	}

	// A bare file name goes to SceneDir and gains the .json extension.
	e.SceneDir = t.TempDir()
	if err := e.SaveSceneAs("second"); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(e.SceneDir, "second.json")
	if e.ScenePath != want {
		t.Fatalf("bare name saved to %q, want %q", e.ScenePath, want)
	}
}

func TestSaveAsPromptArmsOverwrite(t *testing.T) {
	e := newTestEditor(t)
	existing := filepath.Join(t.TempDir(), "existing.json")
	if err := e.World.Save(existing); err != nil {
		t.Fatal(err)
	}
	e.RequestSaveAs()
	e.saveAsPath = existing
	e.confirmSaveAs()
	if e.saveAsArmedFor != existing {
		t.Fatalf("overwrite was not armed: %q", e.saveAsArmedFor)
	}
	if !e.saveAsOpen {
		t.Fatal("first Save click must keep the prompt open")
	}
	e.confirmSaveAs()
	if e.saveAsOpen {
		t.Fatal("second Save click did not close the prompt")
	}
	if e.ScenePath != existing {
		t.Fatalf("ScenePath = %q, want %q", e.ScenePath, existing)
	}
}

func TestCtrlShiftSOpensSaveAs(t *testing.T) {
	h, err := uitest.New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	h.Ctx.NewFrame([2]float32{h.Width, h.Height})
	h.KeyDownMod(ui.GuiKey_LeftShift, ui.ModShift)
	h.KeyDownMod(ui.GuiKey_S, ui.ModCtrl)
	e.handleHotkeys(h.Ctx)
	h.Ctx.EndFrame([2]float32{h.Width, h.Height})
	if !e.saveAsOpen {
		t.Fatal("Ctrl+Shift+S did not open Save As")
	}
}

func TestSaveAsPromptWidgets(t *testing.T) {
	h, err := uitest.New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	e.RequestSaveAs()
	h.Frame(e.drawSaveAsPrompt)
	for _, id := range []string{"save-as-path", "save-as-save", "save-as-cancel"} {
		if _, ok := h.Ctx.GetWidget(id); !ok {
			t.Fatalf("Save As widget %q is missing", id)
		}
	}
}

func TestAutosaveWritesAndRestores(t *testing.T) {
	e := newTestEditor(t)
	e.Selected.Name = "base"
	if err := e.SaveScene(); err != nil {
		t.Fatal(err)
	}
	e.Selected.Name = "changed"
	if err := e.AutosaveNow(); err != nil {
		t.Fatal(err)
	}
	autoPath := e.AutosavePath()
	if !fileExists(autoPath) {
		t.Fatalf("autosave %q was not written", autoPath)
	}
	if _, err := os.Stat(autoPath + ".tmp"); !os.IsNotExist(err) {
		t.Fatalf("temporary autosave file was left behind: %v", err)
	}
	// A second snapshot must replace the first one.
	e.Selected.Name = "changed again"
	if err := e.AutosaveNow(); err != nil {
		t.Fatalf("second autosave: %v", err)
	}

	r := newTestEditor(t)
	r.ScenePath = e.ScenePath
	r.SceneDir = e.SceneDir
	base, err := scene.Load(e.ScenePath)
	if err != nil {
		t.Fatal(err)
	}
	r.World = base
	r.savedDoc = base.Document()
	if !r.CheckRecovery() || !r.RecoveryPending() {
		t.Fatal("recovery snapshot was not offered")
	}
	if !r.RestoreAutosave() {
		t.Fatal("RestoreAutosave returned false")
	}
	if got := r.World.Objects()[0].Name; got != "changed again" {
		t.Fatalf("recovered name = %q, want changed again", got)
	}
	if !r.Unsaved() {
		t.Fatal("restored snapshot must be unsaved")
	}
	if r.RecoveryPending() {
		t.Fatal("recovery prompt stayed open")
	}
}

func TestCheckRecoveryRemovesIdenticalSnapshot(t *testing.T) {
	e := newTestEditor(t)
	if err := e.SaveScene(); err != nil {
		t.Fatal(err)
	}
	if err := e.AutosaveNow(); err != nil {
		t.Fatal(err)
	}
	if e.CheckRecovery() {
		t.Fatal("identical autosave was offered as recovery")
	}
	if fileExists(e.AutosavePath()) {
		t.Fatal("identical autosave was not removed")
	}
}

func TestAutosaveTimer(t *testing.T) {
	e := newTestEditor(t)
	e.AutosaveInterval = 0.5
	e.Selected.Name = "changed"
	e.Update(0.2)
	e.Update(0.2)
	if fileExists(e.AutosavePath()) {
		t.Fatal("autosave fired too early")
	}
	e.Update(0.2)
	if !fileExists(e.AutosavePath()) {
		t.Fatal("autosave did not fire after the interval")
	}
}

func TestAutosaveSkipsCleanScene(t *testing.T) {
	e := newTestEditor(t)
	e.AutosaveInterval = 0.1
	e.Update(1)
	if fileExists(e.AutosavePath()) {
		t.Fatal("clean scene was autosaved")
	}
}

func TestSaveSceneRemovesAutosave(t *testing.T) {
	e := newTestEditor(t)
	e.Selected.Name = "changed"
	if err := e.AutosaveNow(); err != nil {
		t.Fatal(err)
	}
	if err := e.SaveScene(); err != nil {
		t.Fatal(err)
	}
	if fileExists(e.AutosavePath()) {
		t.Fatal("saving the scene did not remove the autosave")
	}
	if e.Unsaved() {
		t.Fatal("scene is still dirty after Save")
	}
}

func TestDiscardAutosave(t *testing.T) {
	e := newTestEditor(t)
	e.Selected.Name = "changed"
	if err := e.AutosaveNow(); err != nil {
		t.Fatal(err)
	}
	path := e.AutosavePath()
	if !e.CheckRecovery() {
		t.Fatal("autosave was not offered")
	}
	if !e.DiscardAutosave() {
		t.Fatal("DiscardAutosave returned false")
	}
	if fileExists(path) {
		t.Fatal("discarded autosave still exists")
	}
	if e.RecoveryPending() {
		t.Fatal("recovery prompt stayed open")
	}
}

func TestRecoveryPromptWidgets(t *testing.T) {
	h, err := uitest.New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	e.Selected.Name = "changed"
	if err := e.AutosaveNow(); err != nil {
		t.Fatal(err)
	}
	if !e.CheckRecovery() {
		t.Fatal("autosave was not offered")
	}
	h.Frame(e.drawRecoveryPrompt)
	for _, id := range []string{"recovery-restore", "recovery-discard", "recovery-text", "recovery-hint"} {
		if _, ok := h.Ctx.GetWidget(id); !ok {
			t.Fatalf("recovery widget %q is missing", id)
		}
	}
}

func TestRecoveryBlocksDestructiveActions(t *testing.T) {
	e := newTestEditor(t)
	e.Selected.Name = "changed"
	if err := e.AutosaveNow(); err != nil {
		t.Fatal(err)
	}
	if !e.CheckRecovery() {
		t.Fatal("autosave was not offered")
	}
	objects := len(e.World.Objects())
	if err := e.SaveScene(); err == nil {
		t.Fatal("Save must be blocked while recovery is pending")
	}
	e.NewScene()
	if len(e.World.Objects()) != objects {
		t.Fatal("NewScene replaced the world while recovery is pending")
	}
	e.RequestQuit()
	if !e.QuitRequested {
		t.Fatal("quit was not requested")
	}
	if !fileExists(e.AutosavePath()) {
		t.Fatal("quitting removed the recovery snapshot")
	}
}

func TestScenesPanelSaveAsAndAutosaveWidgets(t *testing.T) {
	h, err := uitest.New(800, 600)
	if err != nil {
		t.Skip(err)
	}
	e := newTestEditor(t)
	e.ScenePath = "engine/saves/demo.json"
	open := true
	draw := func(c *ui.UiContext) {
		c.BeginWindow("test scenes", &open)
		e.drawScenesPanel(c, c.ControlHeight())
		c.EndWindow()
	}
	h.Frame(nil)
	h.Ctx.SetWindowPosition("test scenes", 20, 20)
	h.Ctx.SetWindowSize("test scenes", 320, 520)
	h.Frame(draw)

	var win *ui.Window
	for _, w := range h.Ctx.Windows {
		if w.Id == "test scenes" {
			win = w
		}
	}
	if win == nil {
		t.Fatal("scenes window was not created")
	}
	x, _ := win.Position()
	width, _ := win.Size()
	for _, id := range []string{
		"scene-save-as", "scene-snapshot", "scene-autosave",
		"scene-autosave-hint", "scene-path",
	} {
		w, ok := h.Ctx.GetWidget(id)
		if !ok {
			t.Fatalf("scenes panel widget %q is missing", id)
		}
		b := w.BoundingBox()
		if b[0] < x || b[0]+b[2] > x+width {
			t.Fatalf("%s at %.0f..%.0f is outside the panel %.0f..%.0f",
				id, b[0], b[0]+b[2], x, x+width)
		}
	}
}
