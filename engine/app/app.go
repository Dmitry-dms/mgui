// Package app wires a platform window, a UI context and a frame callbacks into
// the editor/game main loop. It intentionally knows nothing about GLFW or GL:
// the caller constructs the window and renderers.
package app

import (
	ui "github.com/Dmitry-dms/mgui"
	"github.com/Dmitry-dms/mgui/platform"
)

// App is a minimal frame loop.
type App struct {
	Window platform.Window
	UI     *ui.UiContext

	// OnFrame runs after input is updated and before the UI is drawn. Put game
	// simulation and offscreen rendering here.
	OnFrame func(dt float32)

	// OnUI draws the editor/HUD for the current frame.
	OnUI func(c *ui.UiContext)

	// AfterFrame runs after EndFrame and before SwapBuffers. Use it for
	// screenshots or profiling.
	AfterFrame func()
}

// Run executes frames until the window requests close.
func (a *App) Run() {
	if a.Window == nil || a.UI == nil {
		panic("app: Window and UI must be set")
	}
	for !a.Window.ShouldClose() {
		a.Window.PollEvents()

		w, h := a.Window.Size()
		size := [2]float32{float32(w), float32(h)}
		a.UI.NewFrame(size)

		dt := a.UI.GetIo().DeltaTime
		if a.OnFrame != nil {
			a.OnFrame(dt)
		}
		if a.OnUI != nil {
			a.OnUI(a.UI)
		}

		a.UI.EndFrame(size)
		if a.AfterFrame != nil {
			a.AfterFrame()
		}
		a.Window.SwapBuffers()
	}
}
