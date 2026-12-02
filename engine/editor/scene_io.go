package editor

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	ui "github.com/Dmitry-dms/mgui"
	"github.com/Dmitry-dms/mgui/engine/scene"
	"github.com/Dmitry-dms/mgui/widgets"
)

// defaultAutosaveInterval is the delay between recovery snapshots.
const defaultAutosaveInterval float32 = 30

// autosavePathFor returns the recovery snapshot path for a scene. The double
// extension keeps snapshots out of the scene browser.
func autosavePathFor(scenePath string) string {
	scenePath = strings.TrimSpace(scenePath)
	if scenePath == "" {
		return ""
	}
	return scenePath + ".autosave"
}

// AutosavePath is the recovery file for the current scene.
func (e *Editor) AutosavePath() string {
	if e == nil {
		return ""
	}
	return autosavePathFor(e.ScenePath)
}

// scenePathFromInput normalizes a Save As field. A bare file name is placed in
// SceneDir; a missing extension becomes .json.
func (e *Editor) scenePathFromInput(input string) string {
	input = strings.TrimSpace(input)
	if input == "" {
		return ""
	}
	if input == "." || input == ".." {
		return ""
	}
	switch strings.ToLower(filepath.Ext(input)) {
	case ".json", ".txt":
	default:
		input += ".json"
	}
	if filepath.Dir(input) == "." && e.SceneDir != "" {
		input = filepath.Join(e.SceneDir, input)
	}
	return filepath.Clean(input)
}

// blockedByRecovery stops destructive scene actions while the recovery prompt
// is open, so the snapshot cannot be overwritten or deleted by accident.
func (e *Editor) blockedByRecovery() bool {
	if e != nil && e.recoveryOpen {
		e.Status = "recover or discard the autosave first"
		return true
	}
	return false
}

// RequestSaveAs opens the Save As prompt with the current path prefilled.
func (e *Editor) RequestSaveAs() {
	if e == nil || e.World == nil {
		return
	}
	if e.blockedByRecovery() {
		return
	}
	if e.Runtime != nil {
		e.Status = "stop play to save as"
		return
	}
	e.saveAsOpen = true
	e.openSaveAs = true
	e.saveAsPath = e.ScenePath
	if e.saveAsPath == "" {
		e.saveAsPath = filepath.Join(e.SceneDir, "scene.json")
	}
	e.saveAsArmedFor = ""
}

// CancelSaveAs closes the Save As prompt.
func (e *Editor) CancelSaveAs() {
	e.saveAsOpen = false
	e.openSaveAs = false
	e.saveAsArmedFor = ""
}

// SaveSceneAs writes the world to path and makes it the current scene. The
// caller is responsible for overwrite confirmation.
func (e *Editor) SaveSceneAs(path string) error {
	if e == nil || e.World == nil {
		return fmt.Errorf("editor: no scene")
	}
	if e.blockedByRecovery() {
		return fmt.Errorf("editor: recovery prompt is open")
	}
	path = e.scenePathFromInput(path)
	if path == "" {
		e.Status = "save as: enter a file name"
		return fmt.Errorf("editor: empty scene path")
	}
	oldPath := e.ScenePath
	if err := e.World.Save(path); err != nil {
		e.Status = "save as failed: " + err.Error()
		return err
	}
	e.ScenePath = path
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		e.SceneDir = dir
	}
	e.savedDoc = e.World.Document()
	e.autosaveClock = 0
	e.saveAsOpen = false
	e.openSaveAs = false
	e.saveAsArmedFor = ""
	e.recoveryOpen = false
	e.openRecovery = false
	e.recoveryPath = ""
	e.removeAutosave(oldPath)
	e.removeAutosave(path)
	e.RefreshScenes()
	e.Status = "saved as " + filepath.Base(path)
	return nil
}

// confirmSaveAs handles the Save button, arming a second click when the target
// already exists.
func (e *Editor) confirmSaveAs() {
	path := e.scenePathFromInput(e.saveAsPath)
	if path == "" {
		e.Status = "save as: enter a file name"
		return
	}
	if path != e.ScenePath && e.saveAsArmedFor != path && fileExists(path) {
		e.saveAsArmedFor = path
		e.Status = "save as: file exists, press Overwrite"
		return
	}
	_ = e.SaveSceneAs(path)
}

// drawSaveAsPrompt renders the floating Save As window.
func (e *Editor) drawSaveAsPrompt(c *ui.UiContext) {
	if e == nil || !e.saveAsOpen {
		return
	}
	if !e.openSaveAs {
		e.saveAsOpen = false
		return
	}
	const width, height = 520, 190
	size := c.GetIo().DisplaySize
	c.SetWindowPosition("Save Scene As", (size.X-width)/2, (size.Y-height)/3)
	c.SetWindowSize("Save Scene As", width, height)
	c.BeginWindow("Save Scene As", &e.openSaveAs)
	heading(c, "save-as-title", "Save Scene As")
	c.TextInput("save-as-path", width-40, 0, &e.saveAsPath)
	c.Text("save-as-hint", "A bare name is saved in the scenes folder.", ui.DefaultTextFlag)
	path := e.scenePathFromInput(e.saveAsPath)
	label := "Save"
	if path != "" && path != e.ScenePath && e.saveAsArmedFor == path {
		label = "Overwrite"
	}
	c.Row("save-as-buttons", widgets.NoAlign, func() {
		if textButton(c, "save-as-save", label) {
			e.confirmSaveAs()
		}
		if textButton(c, "save-as-cancel", "Cancel") {
			e.CancelSaveAs()
		}
	}, ui.RowGap(8))
	c.EndWindow()
	if !e.openSaveAs {
		e.saveAsOpen = false
	}
}

// CheckRecovery looks for a recovery snapshot that differs from the scene on
// disk and opens the recovery prompt. Identical snapshots are removed.
func (e *Editor) CheckRecovery() bool {
	if e == nil || e.ScenePath == "" {
		return false
	}
	path := e.AutosavePath()
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	recovered, err := scene.Load(path)
	if err != nil {
		e.Status = "autosave is unreadable: " + err.Error()
		return false
	}
	if base, err := scene.Load(e.ScenePath); err == nil {
		if reflect.DeepEqual(recovered.Document(), base.Document()) {
			_ = os.Remove(path)
			return false
		}
	}
	e.recoveryPath = path
	e.recoveryTime = info.ModTime()
	e.recoveryOpen = true
	e.openRecovery = true
	return true
}

// RecoveryPending reports whether the recovery prompt is open.
func (e *Editor) RecoveryPending() bool {
	return e != nil && e.recoveryOpen
}

// drawRecoveryPrompt renders the floating crash-recovery window.
func (e *Editor) drawRecoveryPrompt(c *ui.UiContext) {
	if e == nil || !e.recoveryOpen {
		return
	}
	if !e.openRecovery {
		e.recoveryOpen = false
		return
	}
	const width, height = 540, 230
	size := c.GetIo().DisplaySize
	c.SetWindowPosition("Recover autosave", (size.X-width)/2, (size.Y-height)/3)
	c.SetWindowSize("Recover autosave", width, height)
	c.BeginWindow("Recover autosave", &e.openRecovery)
	heading(c, "recovery-title", "Recover autosave?")
	msg := fmt.Sprintf("Found an autosave from %s for %s.",
		e.recoveryTime.Format("2006-01-02 15:04:05"), filepath.Base(e.ScenePath))
	c.TextFitted("recovery-text", width-40, msg)
	c.TextWrapped("recovery-hint", width-40,
		"Restore opens the snapshot without saving over the scene.", ui.DefaultTextFlag)
	c.Row("recovery-buttons", widgets.NoAlign, func() {
		if textButton(c, "recovery-restore", "Restore") {
			e.RestoreAutosave()
		}
		if textButton(c, "recovery-discard", "Discard") {
			e.DiscardAutosave()
		}
	}, ui.RowGap(8))
	c.EndWindow()
	if !e.openRecovery {
		e.recoveryOpen = false
	}
}

// RestoreAutosave loads the recovery snapshot as the editor world. The base
// scene stays on disk, so the result is marked as unsaved.
func (e *Editor) RestoreAutosave() bool {
	if e == nil || e.recoveryPath == "" {
		return false
	}
	recovered, err := scene.Load(e.recoveryPath)
	if err != nil {
		e.Status = "recover failed: " + err.Error()
		e.recoveryOpen = false
		e.openRecovery = false
		return false
	}
	if base, err := scene.Load(e.ScenePath); err == nil {
		e.savedDoc = base.Document()
	} else {
		e.savedDoc = scene.Document{}
	}
	e.stopPlay()
	e.World = recovered
	e.setSelection()
	e.ActiveLayer = 0
	e.TileMode = false
	e.FillMode = false
	e.AutoTile = false
	e.Frames = 0
	e.undo = nil
	e.redo = nil
	e.recoveryOpen = false
	e.openRecovery = false
	e.recoveryPath = ""
	e.autosaveClock = 0
	e.FitView()
	e.Status = "recovered autosave (not saved yet)"
	return true
}

// DiscardAutosave deletes the recovery snapshot and closes the prompt.
func (e *Editor) DiscardAutosave() bool {
	if e == nil {
		return false
	}
	path := e.recoveryPath
	if path == "" {
		path = e.AutosavePath()
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		e.Status = "autosave delete failed: " + err.Error()
		return false
	}
	e.recoveryOpen = false
	e.openRecovery = false
	e.recoveryPath = ""
	e.Status = "autosave discarded"
	return true
}

// AutosaveNow writes a recovery snapshot next to the scene. The file is
// written through a temporary name so a crash cannot corrupt it.
func (e *Editor) AutosaveNow() error {
	if e == nil || e.World == nil {
		return fmt.Errorf("editor: no world")
	}
	if e.blockedByRecovery() {
		return fmt.Errorf("editor: recovery prompt is open")
	}
	path := e.AutosavePath()
	if path == "" {
		return fmt.Errorf("editor: no scene path")
	}
	tmp := path + ".tmp"
	if err := e.World.Save(tmp); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// maybeAutosave advances the snapshot timer and writes when the scene is dirty.
func (e *Editor) maybeAutosave(dt float32) {
	if e == nil || !e.AutosaveOn || e.AutosaveInterval <= 0 {
		e.autosaveClock = 0
		return
	}
	if e.ScenePath == "" || e.World == nil || e.Playing || e.Runtime != nil || e.recoveryOpen {
		return
	}
	e.autosaveClock += dt
	if e.autosaveClock < e.AutosaveInterval {
		return
	}
	e.autosaveClock = 0
	// Unsaved builds a whole document; checking it only on timer ticks keeps
	// the per-frame cost at zero while the scene is unchanged.
	if !e.Unsaved() {
		return
	}
	if err := e.AutosaveNow(); err != nil {
		e.Status = "autosave failed: " + err.Error()
		return
	}
	e.Status = "autosaved " + time.Now().Format("15:04")
}

// removeAutosave deletes the snapshot belonging to scenePath. Missing files
// are ignored.
func (e *Editor) removeAutosave(scenePath string) {
	path := autosavePathFor(scenePath)
	if path == "" {
		return
	}
	_ = os.Remove(path)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
