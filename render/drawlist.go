package render

// TextureID is an opaque texture identifier owned by the rendering backend.
// The zero value means "no texture": geometry is drawn with a solid color.
type TextureID uint32

// NoTexture is the texture used by solid-color geometry.
const NoTexture TextureID = 0

// PipelineID selects the shader/blend state a batch must be drawn with.
type PipelineID uint8

const (
	// PipelineImage draws textured geometry, including solid rects (NoTexture).
	PipelineImage PipelineID = iota
	// PipelineBitmapText draws a bitmap font atlas.
	PipelineBitmapText
	// PipelineMSDFText draws an MSDF font atlas.
	PipelineMSDFText
	// PipelineLine draws GL-style lines (gizmos, debug helpers).
	PipelineLine
)

// Vertex is a single 2D vertex.
//
// Color is packed as RGBA8: R in the low byte, then G, B and A.
// Use RGBA to build it.
type Vertex struct {
	Pos   [2]float32
	UV    [2]float32
	Color uint32
}

// Batch is a contiguous range of indices that share texture, pipeline and clip.
type Batch struct {
	Texture     TextureID
	Pipeline    PipelineID
	Clip        Rect
	IndexOffset int
	IndexCount  int
}

// FrameInfo describes the frame the draw list belongs to.
type FrameInfo struct {
	Width  int
	Height int
	DPI    float32
	SRGB   bool
}

// DrawList is the complete set of geometry and batches for one frame.
//
// The slices are owned by the list and are only valid until Reset.
type DrawList struct {
	Frame    FrameInfo
	Vertices []Vertex
	Indices  []uint32
	Batches  []Batch
}

// Reset clears the list while keeping the allocated capacity.
func (l *DrawList) Reset() {
	l.Frame = FrameInfo{}
	l.Vertices = l.Vertices[:0]
	l.Indices = l.Indices[:0]
	l.Batches = l.Batches[:0]
}

// AddVertices appends vertices and returns the index of the first one.
func (l *DrawList) AddVertices(vertices []Vertex) uint32 {
	first := uint32(len(l.Vertices))
	l.Vertices = append(l.Vertices, vertices...)
	return first
}

// AddIndices appends indices to the list.
func (l *DrawList) AddIndices(indices []uint32) {
	l.Indices = append(l.Indices, indices...)
}

// AddBatch starts a new batch at the current end of the index buffer.
// The returned value is the batch index to pass to CloseBatch.
func (l *DrawList) AddBatch(b Batch) int {
	b.IndexOffset = len(l.Indices)
	b.IndexCount = 0
	l.Batches = append(l.Batches, b)
	return len(l.Batches) - 1
}

// CloseBatch finishes the batch at batchIndex, recording how many indices it
// covers. Out-of-range indices are ignored.
func (l *DrawList) CloseBatch(batchIndex int) {
	if batchIndex < 0 || batchIndex >= len(l.Batches) {
		return
	}
	b := &l.Batches[batchIndex]
	b.IndexCount = len(l.Indices) - b.IndexOffset
}

// Append appends another draw list, rebasing its indices and batch offsets.
// The source list is left untouched.
func (l *DrawList) Append(other *DrawList) {
	if other == nil || len(other.Vertices) == 0 && len(other.Indices) == 0 {
		return
	}
	vertexBase := uint32(len(l.Vertices))
	indexBase := len(l.Indices)

	l.Vertices = append(l.Vertices, other.Vertices...)
	for _, idx := range other.Indices {
		l.Indices = append(l.Indices, idx+vertexBase)
	}
	for _, b := range other.Batches {
		b.IndexOffset += indexBase
		l.Batches = append(l.Batches, b)
	}
}

// RGBA packs an 8-bit RGBA color into the Vertex color format.
func RGBA(r, g, b, a uint8) uint32 {
	return uint32(r) | uint32(g)<<8 | uint32(b)<<16 | uint32(a)<<24
}
