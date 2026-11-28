package platformglfw

import (
	ui "github.com/Dmitry-dms/mgui"
	"github.com/Dmitry-dms/mgui/platform"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// Init initializes GLFW and applies default window hints.
func Init() error {
	if err := glfw.Init(); err != nil {
		return err
	}
	glfw.DefaultWindowHints()
	return nil
}

// Terminate releases global GLFW resources.
func Terminate() {
	glfw.Terminate()
}

// Window wraps a GLFW window and implements platform.Window.
type Window struct {
	win      *glfw.Window
	io       *ui.Io
	onResize func(width, height int)
	onKey    func(key ui.GuiKey, pressed bool)
	cursors  map[platform.Cursor]*glfw.Cursor
}

// NewWindow creates a window. A current GL context is available after
// MakeContextCurrent.
func NewWindow(title string, width, height int) (*Window, error) {
	gw, err := glfw.CreateWindow(width, height, title, nil, nil)
	if err != nil {
		return nil, err
	}
	return &Window{
		win:     gw,
		cursors: make(map[platform.Cursor]*glfw.Cursor),
	}, nil
}

func (w *Window) ShouldClose() bool           { return w.win.ShouldClose() }
func (w *Window) SetShouldClose(close bool)   { w.win.SetShouldClose(close) }
func (w *Window) PollEvents()                 { glfw.PollEvents() }
func (w *Window) SwapBuffers()                { w.win.SwapBuffers() }
func (w *Window) Size() (int, int)            { return w.win.GetSize() }
func (w *Window) FramebufferSize() (int, int) { return w.win.GetFramebufferSize() }
func (w *Window) ContentScale() (float32, float32) {
	return w.win.GetContentScale()
}

// OnContentScale registers a content-scale (DPI) change callback.
func (w *Window) OnContentScale(f func(x, y float32)) {
	w.win.SetContentScaleCallback(func(_ *glfw.Window, x, y float32) {
		if f != nil {
			f(x, y)
		}
	})
}

// OnCloseRequest registers a callback for the window close button. GLFW sets
// the close flag before the callback, so callers cancel it with
// SetShouldClose(false) to keep the window open.
func (w *Window) OnCloseRequest(f func()) {
	w.win.SetCloseCallback(func(_ *glfw.Window) {
		if f != nil {
			f()
		}
	})
}

// OnDrop registers a callback for files dropped onto the window.
func (w *Window) OnDrop(f func(paths []string)) {
	w.win.SetDropCallback(func(_ *glfw.Window, paths []string) {
		if f != nil {
			f(paths)
		}
	})
}

func (w *Window) SetTitle(title string) { w.win.SetTitle(title) }

// MakeContextCurrent makes this window's OpenGL context current.
func (w *Window) MakeContextCurrent() {
	w.win.MakeContextCurrent()
}

// SetSwapInterval sets vsync (0 disables it).
func (w *Window) SetSwapInterval(interval int) {
	glfw.SwapInterval(interval)
}

// Time returns the GLFW time in seconds.
func (w *Window) Time() float64 {
	return glfw.GetTime()
}

// OnResize registers a window-size callback.
func (w *Window) OnResize(f func(width, height int)) {
	w.onResize = f
	w.win.SetSizeCallback(func(_ *glfw.Window, width, height int) {
		if w.onResize != nil {
			w.onResize(width, height)
		}
	})
}

// OnKey registers an additional normalized key callback.
func (w *Window) OnKey(f func(key ui.GuiKey, pressed bool)) {
	w.onKey = f
}

// BindInput wires window events into the UI input state.
func (w *Window) BindInput(io *ui.Io) {
	w.io = io

	w.win.SetCursorPosCallback(func(_ *glfw.Window, x, y float64) {
		io.MousePosCallback(float32(x), float32(y))
	})
	w.win.SetMouseButtonCallback(func(_ *glfw.Window, button glfw.MouseButton, action glfw.Action, mods glfw.ModifierKey) {
		io.MouseBtnCallback(MouseKey(button), Action(action))
	})
	w.win.SetScrollCallback(func(_ *glfw.Window, xoff, yoff float64) {
		io.ScrollX = xoff
		io.ScrollY = yoff
	})
	w.win.SetKeyCallback(func(_ *glfw.Window, key glfw.Key, _ int, action glfw.Action, mods glfw.ModifierKey) {
		if action != glfw.Press && action != glfw.Release {
			return
		}
		pressed := action == glfw.Press
		guiKey := KeyToGuiKey(key)
		io.KeyCallback(guiKey, ModKey(mods), pressed)
		if w.onKey != nil {
			w.onKey(guiKey, pressed)
		}
	})

	io.SetCursor = func(c ui.CursorType) {
		w.setCursor(c)
	}
}

func (w *Window) setCursor(c ui.CursorType) {
	w.SetCursor(CursorFromUI(c))
}

// SetCursor applies a platform cursor, creating and caching it on first use.
func (w *Window) SetCursor(cursor platform.Cursor) {
	gc, ok := w.cursors[cursor]
	if !ok {
		gc = glfw.CreateStandardCursor(platformCursor(cursor))
		w.cursors[cursor] = gc
	}
	w.win.SetCursor(gc)
}

func platformCursor(cursor platform.Cursor) glfw.StandardCursor {
	switch cursor {
	case platform.IBeam:
		return glfw.IBeamCursor
	case platform.HorizontalResize:
		return glfw.HResizeCursor
	case platform.VerticalResize:
		return glfw.VResizeCursor
	default:
		return glfw.ArrowCursor
	}
}

// CursorFromUI maps a UI cursor type to the platform contract.
func CursorFromUI(c ui.CursorType) platform.Cursor {
	switch c {
	case ui.EditCursor:
		return platform.IBeam
	case ui.HResizeCursor:
		return platform.HorizontalResize
	case ui.VResizeCursor:
		return platform.VerticalResize
	default:
		return platform.Arrow
	}
}

// Close destroys the window and its cursors.
func (w *Window) Close() {
	for _, cursor := range w.cursors {
		cursor.Destroy()
	}
	w.cursors = nil
	w.win.Destroy()
}

// Ensure the common interface stays satisfied.
var _ platform.Window = (*Window)(nil)
