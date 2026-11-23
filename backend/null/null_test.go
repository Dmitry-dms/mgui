package null

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/Dmitry-dms/mgui/render"
)

func testList() render.DrawList {
	var list render.DrawList
	list.Frame = render.FrameInfo{Width: 640, Height: 480, DPI: 1, SRGB: true}
	list.AddVertices([]render.Vertex{
		{Pos: [2]float32{0, 0}, UV: [2]float32{0, 0}, Color: render.RGBA(255, 255, 255, 255)},
		{Pos: [2]float32{10, 0}, UV: [2]float32{1, 0}, Color: render.RGBA(255, 255, 255, 255)},
		{Pos: [2]float32{10, 10}, UV: [2]float32{1, 1}, Color: render.RGBA(255, 255, 255, 255)},
		{Pos: [2]float32{0, 10}, UV: [2]float32{0, 1}, Color: render.RGBA(255, 255, 255, 255)},
	})
	idx := list.AddBatch(render.Batch{
		Texture:  1,
		Pipeline: render.PipelineImage,
		Clip:     render.NewRect(0, 0, 640, 480),
	})
	list.AddIndices([]uint32{0, 1, 2, 0, 2, 3})
	list.CloseBatch(idx)
	return list
}

func TestRendererRecordsDeepCopy(t *testing.T) {
	r := New()
	list := testList()
	r.Draw([2]float32{640, 480}, list)

	list.Reset()

	if len(r.Frames) != 1 {
		t.Fatalf("frames = %d, want 1", len(r.Frames))
	}
	frame := r.Frames[0]
	if len(frame.Vertices) != 4 || len(frame.Indices) != 6 || len(frame.Batches) != 1 {
		t.Fatalf("recorded frame = %d vertices, %d indices, %d batches",
			len(frame.Vertices), len(frame.Indices), len(frame.Batches))
	}
	if frame.Frame.Width != 640 || frame.Frame.Height != 480 {
		t.Fatalf("frame info = %+v", frame.Frame)
	}
	if b := frame.Batches[0]; b.IndexOffset != 0 || b.IndexCount != 6 {
		t.Fatalf("batch = %d/%d, want 0/6", b.IndexOffset, b.IndexCount)
	}
}

func TestRendererWriteJSON(t *testing.T) {
	r := New()
	r.Draw([2]float32{640, 480}, testList())

	var buf bytes.Buffer
	if err := r.WriteJSON(&buf); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}

	var frames []render.DrawList
	if err := json.Unmarshal(buf.Bytes(), &frames); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(frames) != 1 {
		t.Fatalf("frames = %d, want 1", len(frames))
	}
	if len(frames[0].Vertices) != 4 || len(frames[0].Indices) != 6 {
		t.Fatalf("round-trip lost geometry: %d vertices, %d indices",
			len(frames[0].Vertices), len(frames[0].Indices))
	}
	if frames[0].Batches[0].Pipeline != render.PipelineImage {
		t.Fatalf("pipeline = %v, want %v", frames[0].Batches[0].Pipeline, render.PipelineImage)
	}
}

func TestRendererReset(t *testing.T) {
	r := New()
	r.Draw([2]float32{10, 10}, testList())
	r.Reset()
	if len(r.Frames) != 0 {
		t.Fatalf("frames = %d, want 0", len(r.Frames))
	}
}
