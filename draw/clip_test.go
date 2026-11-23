package draw

import (
	"testing"

	"github.com/Dmitry-dms/mgui/render"
	"github.com/Dmitry-dms/mgui/utils"
)

func TestComposeClipRect(t *testing.T) {
	tests := []struct {
		name string
		clip ClipRectCompose
		want render.Rect
	}{
		{
			name: "no inner clip",
			clip: NewClip(EmptyClip, [4]float32{0, 0, 100, 100}),
			want: render.NewRect(0, 0, 100, 100),
		},
		{
			name: "inner inside main",
			clip: NewClip([4]float32{10, 10, 20, 20}, [4]float32{0, 0, 100, 100}),
			want: render.NewRect(10, 10, 20, 20),
		},
		{
			name: "inner crosses main",
			clip: NewClip([4]float32{-10, -10, 50, 50}, [4]float32{0, 0, 100, 100}),
			want: render.NewRect(0, 0, 40, 40),
		},
		{
			name: "disjoint clips",
			clip: NewClip([4]float32{200, 200, 10, 10}, [4]float32{0, 0, 100, 100}),
			want: render.Rect{},
		},
		{
			name: "inner empty",
			clip: NewClip([4]float32{10, 10, 0, 20}, [4]float32{0, 0, 100, 100}),
			want: render.Rect{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := composeClipRect(tt.clip); got != tt.want {
				t.Fatalf("composeClipRect = %v, want %v", got, tt.want)
			}
		})
	}
}

func newTestBuffer() *CmdBuffer {
	return NewBuffer(&utils.Vec2{X: 1920, Y: 1080})
}

func addRect(buf *CmdBuffer, x, y float32) {
	v, ind := buf.CreateRect(x, y, 10, 10, [4]float32{255, 255, 255, 1})
	buf.SendToBuffer(v, ind)
}

func TestSeparateBufferMergesSameState(t *testing.T) {
	buf := newTestBuffer()
	clip := NewClip(EmptyClip, [4]float32{0, 0, 1920, 1080})

	for i := 0; i < 10; i++ {
		addRect(buf, float32(i)*12, 0)
		buf.SeparateBuffer(render.Texture{}, clip, render.PipelineImage)
	}

	if got := len(buf.List.Batches); got != 1 {
		t.Fatalf("batches = %d, want 1 (identical state must merge)", got)
	}
	if got := buf.List.Batches[0].IndexCount; got != 60 {
		t.Fatalf("IndexCount = %d, want 60", got)
	}
}

func TestSeparateBufferSplitsOnStateChange(t *testing.T) {
	buf := newTestBuffer()
	clip := NewClip(EmptyClip, [4]float32{0, 0, 1920, 1080})
	texA := render.NewTexture(1, 10, 10, [4]float32{0, 0, 1, 1})
	texB := render.NewTexture(2, 10, 10, [4]float32{0, 0, 1, 1})

	addRect(buf, 0, 0)
	buf.SeparateBuffer(texA, clip, render.PipelineImage)
	addRect(buf, 20, 0)
	buf.SeparateBuffer(texA, clip, render.PipelineBitmapText)
	addRect(buf, 40, 0)
	buf.SeparateBuffer(texB, clip, render.PipelineBitmapText)

	if got := len(buf.List.Batches); got != 3 {
		t.Fatalf("batches = %d, want 3", got)
	}
}

func TestSeparateBufferDropsEmptyClip(t *testing.T) {
	buf := newTestBuffer()
	clip := NewClip([4]float32{200, 200, 10, 10}, [4]float32{0, 0, 100, 100})

	addRect(buf, 0, 0)
	buf.SeparateBuffer(render.Texture{}, clip, render.PipelineImage)

	if got := len(buf.List.Batches); got != 0 {
		t.Fatalf("batches = %d, want 0 (fully clipped geometry)", got)
	}
}

func Test10kRectsProduceOneBatch(t *testing.T) {
	buf := newTestBuffer()
	clip := NewClip(EmptyClip, [4]float32{0, 0, 1920, 1080})

	for i := 0; i < 10000; i++ {
		addRect(buf, float32(i%200)*8, float32(i/200)*8)
		buf.SeparateBuffer(render.Texture{}, clip, render.PipelineImage)
	}

	if got := len(buf.List.Batches); got != 1 {
		t.Fatalf("batches = %d, want 1", got)
	}
	if got := len(buf.List.Vertices); got != 40000 {
		t.Fatalf("vertices = %d, want 40000", got)
	}
	if got := len(buf.List.Indices); got != 60000 {
		t.Fatalf("indices = %d, want 60000", got)
	}
}

func Test5kGlyphsOneBatch(t *testing.T) {
	buf := newTestBuffer()
	clip := NewClip(EmptyClip, [4]float32{0, 0, 1920, 1080})

	glyphs := make([]Glyph, 5000)
	for i := range glyphs {
		glyphs[i] = Glyph{
			X:     float32(i%100) * 10,
			Y:     float32(i/100) * 12,
			W:     8,
			H:     10,
			U1:    1,
			V1:    1,
			Color: [4]float32{255, 255, 255, 1},
		}
	}

	verts, indices := buf.CreateTextGlyphs(glyphs)
	buf.SendToBuffer(verts, indices)
	buf.SeparateBuffer(render.Texture{}, clip, render.PipelineBitmapText)

	if got := len(buf.List.Batches); got != 1 {
		t.Fatalf("batches = %d, want 1", got)
	}
	if got := len(buf.List.Vertices); got != 20000 {
		t.Fatalf("vertices = %d, want 20000", got)
	}
	if got := len(buf.List.Indices); got != 30000 {
		t.Fatalf("indices = %d, want 30000", got)
	}
}

func BenchmarkGlyphs5k(b *testing.B) {
	buf := newTestBuffer()
	clip := NewClip(EmptyClip, [4]float32{0, 0, 1920, 1080})
	glyphs := make([]Glyph, 5000)
	for i := range glyphs {
		glyphs[i] = Glyph{
			X:     float32(i%100) * 10,
			Y:     float32(i/100) * 12,
			W:     8,
			H:     10,
			U1:    1,
			V1:    1,
			Color: [4]float32{255, 255, 255, 1},
		}
	}
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		buf.Clear()
		verts, indices := buf.CreateTextGlyphs(glyphs)
		buf.SendToBuffer(verts, indices)
		buf.SeparateBuffer(render.Texture{}, clip, render.PipelineBitmapText)
	}
}

func BenchmarkRects10k(b *testing.B) {
	buf := newTestBuffer()
	clip := NewClip(EmptyClip, [4]float32{0, 0, 1920, 1080})
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		buf.Clear()
		for j := 0; j < 10000; j++ {
			addRect(buf, float32(j%200)*8, float32(j/200)*8)
			buf.SeparateBuffer(render.Texture{}, clip, render.PipelineImage)
		}
	}
}
