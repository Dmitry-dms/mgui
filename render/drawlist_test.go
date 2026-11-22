package render

import "testing"

func TestRGBA(t *testing.T) {
	got := RGBA(0x11, 0x22, 0x33, 0x44)
	want := uint32(0x44332211)
	if got != want {
		t.Fatalf("RGBA = %#x, want %#x", got, want)
	}
}

func TestDrawListAddAndBatches(t *testing.T) {
	var l DrawList
	l.Frame = FrameInfo{Width: 800, Height: 600, DPI: 1, SRGB: true}

	quad := []Vertex{
		{Pos: [2]float32{0, 0}, UV: [2]float32{0, 0}, Color: RGBA(255, 255, 255, 255)},
		{Pos: [2]float32{10, 0}, UV: [2]float32{1, 0}, Color: RGBA(255, 255, 255, 255)},
		{Pos: [2]float32{10, 10}, UV: [2]float32{1, 1}, Color: RGBA(255, 255, 255, 255)},
		{Pos: [2]float32{0, 10}, UV: [2]float32{0, 1}, Color: RGBA(255, 255, 255, 255)},
	}
	for i := 0; i < 2; i++ {
		idx := l.AddBatch(Batch{
			Texture:  TextureID(i + 1),
			Pipeline: PipelineImage,
			Clip:     NewRect(0, 0, 800, 600),
		})
		first := l.AddVertices(quad)
		if want := uint32(i * 4); first != want {
			t.Fatalf("batch %d: first vertex = %d, want %d", i, first, want)
		}
		l.AddIndices([]uint32{
			first, first + 1, first + 2,
			first, first + 2, first + 3,
		})
		l.CloseBatch(idx)
	}

	if len(l.Vertices) != 8 {
		t.Fatalf("vertices = %d, want 8", len(l.Vertices))
	}
	if len(l.Indices) != 12 {
		t.Fatalf("indices = %d, want 12", len(l.Indices))
	}
	if len(l.Batches) != 2 {
		t.Fatalf("batches = %d, want 2", len(l.Batches))
	}

	if b := l.Batches[0]; b.IndexOffset != 0 || b.IndexCount != 6 {
		t.Fatalf("batch 0 = offset %d count %d, want 0/6", b.IndexOffset, b.IndexCount)
	}
	if b := l.Batches[1]; b.IndexOffset != 6 || b.IndexCount != 6 {
		t.Fatalf("batch 1 = offset %d count %d, want 6/6", b.IndexOffset, b.IndexCount)
	}
	if got := l.Indices[l.Batches[1].IndexOffset]; got != 4 {
		t.Fatalf("second batch must start at vertex 4, got %d", got)
	}
}

func TestDrawListZeroValueIsEmpty(t *testing.T) {
	var l DrawList
	if len(l.Vertices) != 0 || len(l.Indices) != 0 || len(l.Batches) != 0 {
		t.Fatal("zero DrawList must be empty")
	}
	l.Reset() // must not panic and must stay empty
	if len(l.Vertices) != 0 || len(l.Indices) != 0 || len(l.Batches) != 0 {
		t.Fatal("Reset on zero DrawList must leave it empty")
	}
}

func TestDrawListReset(t *testing.T) {
	var l DrawList
	l.Frame = FrameInfo{Width: 1280, Height: 720}
	l.AddVertices([]Vertex{{Pos: [2]float32{1, 2}}})
	l.AddIndices([]uint32{0, 1, 2})
	l.AddBatch(Batch{Texture: 1})
	l.CloseBatch(0)

	vcap, icap, bcap := cap(l.Vertices), cap(l.Indices), cap(l.Batches)

	l.Reset()

	if len(l.Vertices) != 0 || len(l.Indices) != 0 || len(l.Batches) != 0 {
		t.Fatal("Reset must truncate all slices")
	}
	if l.Frame != (FrameInfo{}) {
		t.Fatalf("Reset must clear frame info, got %+v", l.Frame)
	}
	if cap(l.Vertices) != vcap || cap(l.Indices) != icap || cap(l.Batches) != bcap {
		t.Fatal("Reset must preserve capacity")
	}
}

func TestDrawListCloseBatchOutOfRange(t *testing.T) {
	var l DrawList
	l.CloseBatch(-1)
	l.CloseBatch(0)
	l.CloseBatch(100)
}

func TestDrawListReuseDoesNotAllocate(t *testing.T) {
	vertices := make([]Vertex, 4)
	indices := []uint32{0, 1, 2, 0, 2, 3}
	var l DrawList

	grow := func() {
		for i := 0; i < 100; i++ {
			idx := l.AddBatch(Batch{Texture: 1, Pipeline: PipelineImage, Clip: NewRect(0, 0, 100, 100)})
			l.AddVertices(vertices)
			l.AddIndices(indices)
			l.CloseBatch(idx)
		}
	}

	grow() // warm up capacities
	allocs := testing.AllocsPerRun(10, func() {
		l.Reset()
		grow()
	})
	if allocs != 0 {
		t.Fatalf("steady-state frame allocated %v times, want 0", allocs)
	}
}

func BenchmarkDrawListResetAndFill(b *testing.B) {
	vertices := make([]Vertex, 4)
	indices := []uint32{0, 1, 2, 0, 2, 3}
	var l DrawList
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		l.Reset()
		for j := 0; j < 100; j++ {
			idx := l.AddBatch(Batch{Texture: 1, Pipeline: PipelineImage, Clip: NewRect(0, 0, 100, 100)})
			l.AddVertices(vertices)
			l.AddIndices(indices)
			l.CloseBatch(idx)
		}
	}
}
