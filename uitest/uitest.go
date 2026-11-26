// Package uitest provides a headless harness for driving MGUI with scripted
// input in tests. It records the produced DrawList and lets tests click and
// drag without a GPU or a window.
package uitest

import (
	"errors"
	"os"

	ui "github.com/Dmitry-dms/mgui"
	"github.com/Dmitry-dms/mgui/fonts"
	"github.com/Dmitry-dms/mgui/render"
	"golang.org/x/image/font"
)

// Renderer is a UiRenderer that records frames instead of drawing them.
type Renderer struct {
	Draws int
	Last  render.DrawList
}

func (r *Renderer) NewFrame() {}

func (r *Renderer) Draw(_ [2]float32, list render.DrawList) {
	r.Draws++
	r.Last = cloneDrawList(list)
}

func cloneDrawList(list render.DrawList) render.DrawList {
	out := render.DrawList{Frame: list.Frame}
	out.Vertices = append([]render.Vertex(nil), list.Vertices...)
	out.Indices = append([]uint32(nil), list.Indices...)
	out.Batches = append([]render.Batch(nil), list.Batches...)
	return out
}

// Harness owns a context, a recording renderer and the scripted input state.
type Harness struct {
	Ctx      *ui.UiContext
	Renderer *Renderer
	Width    float32
	Height   float32
}

// New creates a harness with a bitmap font loaded from the first available
// candidate (or MGUI_TEST_FONT). It returns an error when no TTF is found.
func New(width, height float32) (*Harness, error) {
	path, ok := findFont()
	if !ok {
		return nil, errors.New("uitest: no TTF font found; set MGUI_TEST_FONT")
	}
	face, err := fonts.Load(fonts.Options{
		Path:    path,
		SizePx:  16,
		Hinting: font.HintingFull,
		Padding: 1,
		Filter:  render.FilterNearest,
	})
	if err != nil {
		return nil, err
	}
	r := &Renderer{}
	c := ui.NewContext(r)
	c.AddFont(face)
	return &Harness{Ctx: c, Renderer: r, Width: width, Height: height}, nil
}

// Frame runs one complete frame: NewFrame, the caller's widgets, EndFrame.
func (h *Harness) Frame(draw func(*ui.UiContext)) {
	h.Ctx.NewFrame([2]float32{h.Width, h.Height})
	if draw != nil {
		draw(h.Ctx)
	}
	h.Ctx.EndFrame([2]float32{h.Width, h.Height})
}

// Move moves the mouse, mirroring a GLFW cursor callback.
func (h *Harness) Move(x, y float32) {
	h.Ctx.GetIo().MousePosCallback(x, y)
}

// Press presses the left mouse button.
func (h *Harness) Press() {
	h.Ctx.GetIo().MouseBtnCallback(ui.MouseBtnLeft, ui.Press)
}

// Release releases the left mouse button.
func (h *Harness) Release() {
	h.Ctx.GetIo().MouseBtnCallback(ui.MouseBtnLeft, ui.Release)
}

// Click presses the left button at (x, y). The next Frame processes the click.
func (h *Harness) Click(x, y float32) {
	h.Move(x, y)
	h.Press()
}

// KeyDown sends a key press. The next Frame processes it.
func (h *Harness) KeyDown(key ui.GuiKey) {
	h.KeyDownMod(key, ui.UnknownMod)
}

// KeyDownMod sends a key press with the given modifier.
func (h *Harness) KeyDownMod(key ui.GuiKey, mod ui.ModKey) {
	h.Ctx.GetIo().KeyCallback(key, mod, true)
}

// KeyUp releases a key.
func (h *Harness) KeyUp(key ui.GuiKey) {
	h.KeyUpMod(key, ui.UnknownMod)
}

// KeyUpMod releases a key with the given modifier.
func (h *Harness) KeyUpMod(key ui.GuiKey, mod ui.ModKey) {
	h.Ctx.GetIo().KeyCallback(key, mod, false)
}

func findFont() (string, bool) {
	if path := os.Getenv("MGUI_TEST_FONT"); path != "" {
		if _, err := os.Stat(path); err == nil {
			return path, true
		}
	}
	candidates := []string{
		"examples/assets/font.ttf",
		"C:/Windows/Fonts/times.ttf",
		"C:/Windows/Fonts/arial.ttf",
		"/System/Library/Fonts/Supplemental/Arial.ttf",
		"/System/Library/Fonts/Supplemental/Times New Roman.ttf",
		"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
		"/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path, true
		}
	}
	return "", false
}
