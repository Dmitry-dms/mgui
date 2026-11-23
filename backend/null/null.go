// Package null is a headless renderer for tests and tooling.
//
// It records every DrawList passed to Draw and can serialize the recorded
// frames to JSON. No GPU or window is required.
package null

import (
	"encoding/json"
	"io"

	"github.com/Dmitry-dms/mgui/render"
)

// Renderer records frames instead of drawing them.
type Renderer struct {
	Frames []render.DrawList
}

// New returns an empty recorder.
func New() *Renderer {
	return &Renderer{}
}

// NewFrame implements ui.UiRenderer.
func (r *Renderer) NewFrame() {}

// Draw records a deep copy of the list. The UI reuses its buffers after Draw,
// so the copy is required.
func (r *Renderer) Draw(size [2]float32, list render.DrawList) {
	r.Frames = append(r.Frames, clone(list))
}

// Reset drops all recorded frames but keeps the slice capacity.
func (r *Renderer) Reset() {
	r.Frames = r.Frames[:0]
}

// WriteJSON encodes the recorded frames as indented JSON.
func (r *Renderer) WriteJSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r.Frames)
}

func clone(list render.DrawList) render.DrawList {
	out := render.DrawList{Frame: list.Frame}
	out.Vertices = append([]render.Vertex(nil), list.Vertices...)
	out.Indices = append([]uint32(nil), list.Indices...)
	out.Batches = append([]render.Batch(nil), list.Batches...)
	return out
}
