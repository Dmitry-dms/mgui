package null

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/Dmitry-dms/mgui/render"
)

var updateGolden = flag.Bool("update", false, "update golden files")

// goldenFrame is a small, deterministic frame used to freeze the DrawList JSON.
func goldenFrame() render.DrawList {
	var list render.DrawList
	list.Frame = render.FrameInfo{Width: 64, Height: 32, DPI: 1, SRGB: true}

	list.AddVertices([]render.Vertex{
		{Pos: [2]float32{0, 0}, UV: [2]float32{0, 0}, Color: render.RGBA(255, 255, 255, 255)},
		{Pos: [2]float32{10, 0}, UV: [2]float32{1, 0}, Color: render.RGBA(255, 255, 255, 255)},
		{Pos: [2]float32{10, 10}, UV: [2]float32{1, 1}, Color: render.RGBA(255, 255, 255, 255)},
		{Pos: [2]float32{0, 10}, UV: [2]float32{0, 1}, Color: render.RGBA(255, 255, 255, 255)},
	})

	batch := list.AddBatch(render.Batch{
		Texture:  1,
		Pipeline: render.PipelineImage,
		Clip:     render.NewRect(0, 0, 64, 32),
	})
	list.AddIndices([]uint32{0, 1, 2, 0, 2, 3})
	list.CloseBatch(batch)

	return list
}

func TestGoldenFrameJSON(t *testing.T) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(goldenFrame()); err != nil {
		t.Fatalf("encode: %v", err)
	}

	path := filepath.Join("testdata", "frame.json")
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
		return
	}

	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden: %v (run with -update to create it)", err)
	}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("golden frame mismatch\n--- got ---\n%s\n--- want ---\n%s", buf.Bytes(), want)
	}
}
