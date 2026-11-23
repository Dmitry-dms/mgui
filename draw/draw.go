package draw

import (
	"math"

	"github.com/Dmitry-dms/mgui/render"
	"github.com/Dmitry-dms/mgui/utils"
)

const vertexStride = 8

type CmdBuffer struct {
	displaySize *utils.Vec2
	List        render.DrawList
	batchStart  int
}

type ClipRectCompose struct {
	ClipRect     [4]float32 // only used in sub widget spaces
	MainClipRect [4]float32 // main window clipping rectangle
}

var EmptyClip = [4]float32{0, 0, 0, 0}

func NewClip(inner, main [4]float32) ClipRectCompose {
	c := ClipRectCompose{
		ClipRect:     inner,
		MainClipRect: main,
	}
	return c
}

func NewBuffer(size *utils.Vec2) *CmdBuffer {
	return &CmdBuffer{displaySize: size}
}

func (c *CmdBuffer) Clear() {
	c.List.Reset()
	c.batchStart = 0
}

// BatchCount returns the number of batches recorded for the current frame.
func (c *CmdBuffer) BatchCount() int {
	return len(c.List.Batches)
}

// BatchOptions carries per-batch parameters that are not part of the draw state.
type BatchOptions struct {
	// ScreenPxRange is used by the MSDF text pipeline.
	ScreenPxRange float32
}

func (c *CmdBuffer) SeparateBuffer(tex render.Texture, clip ClipRectCompose, pipeline render.PipelineID) {
	c.SeparateBufferWith(tex, clip, pipeline, BatchOptions{})
}

func (c *CmdBuffer) SeparateBufferWith(tex render.Texture, clip ClipRectCompose, pipeline render.PipelineID, opts BatchOptions) {
	indexCount := len(c.List.Indices) - c.batchStart
	if indexCount == 0 {
		return
	}

	texID := textureID(tex)
	clipRect := composeClipRect(clip)
	if clipRect.Empty() {
		// Nothing inside this clip can be visible; drop the batch.
		c.batchStart = len(c.List.Indices)
		return
	}

	// Merge with the previous batch when the draw state is identical.
	if n := len(c.List.Batches); n > 0 {
		last := &c.List.Batches[n-1]
		if last.Texture == texID && last.Pipeline == pipeline &&
			last.Clip == clipRect && last.ScreenPxRange == opts.ScreenPxRange {
			last.IndexCount += indexCount
			c.batchStart = len(c.List.Indices)
			return
		}
	}

	c.List.Batches = append(c.List.Batches, render.Batch{
		Texture:       texID,
		Pipeline:      pipeline,
		Clip:          clipRect,
		ScreenPxRange: opts.ScreenPxRange,
		IndexOffset:   c.batchStart,
		IndexCount:    indexCount,
	})
	c.batchStart = len(c.List.Indices)
}

func textureID(tex render.Texture) render.TextureID {
	if !tex.IsValid() {
		return render.NoTexture
	}
	return tex.TextureID()
}

// composeClipRect intersects the window clip with the current widget-space clip.
func composeClipRect(clip ClipRectCompose) render.Rect {
	main := rectFromArray(clip.MainClipRect)
	if checkSliceForNull(clip.ClipRect) {
		return main
	}
	return main.Intersect(rectFromArray(clip.ClipRect))
}

func rectFromArray(a [4]float32) render.Rect {
	return render.NewRect(a[0], a[1], a[2], a[3])
}

// Glyph is a single text quad in draw space.
//
// X/Y are the top-left corner after the Y axis has been flipped for the
// backend; W/H are already scaled. The four UV values address the font atlas.
type Glyph struct {
	X, Y, W, H     float32
	U0, V0, U1, V1 float32
	Color          [4]float32
}

// CreateTextGlyphs builds quads for pre-laid-out glyphs.
func (c *CmdBuffer) CreateTextGlyphs(glyphs []Glyph) ([]float32, []int32) {
	vert := make([]float32, 0, len(glyphs)*vertexStride*4)
	ind := make([]int32, 0, len(glyphs)*6)

	for _, g := range glyphs {
		x0, y0 := g.X, g.Y
		x1, y1 := g.X+g.W, g.Y+g.H

		base := int32(len(vert) / vertexStride)
		vert = appendVertex(vert, x1, y0, g.U1, g.V0, g.Color)
		vert = appendVertex(vert, x1, y1, g.U1, g.V1, g.Color)
		vert = appendVertex(vert, x0, y1, g.U0, g.V1, g.Color)
		vert = appendVertex(vert, x0, y0, g.U0, g.V0, g.Color)

		ind = append(ind, base, base+1, base+2, base, base+2, base+3)
	}

	return vert, ind
}

func (c *CmdBuffer) CreateTexturedRect(x, y, w, h float32, coords, clr [4]float32) ([]float32, []int32) {
	vert, ind, _ := c.rectangle(x, c.displaySize.Y-y, w, h, coords, clr)
	return vert, ind
}

func (c *CmdBuffer) CreateRoundedRect(x, y, w, h float32, radius int, shape RoundedRectShape, clr [4]float32) ([]float32, []int32) {
	info := c.roundedRectangle(x, c.displaySize.Y-y, w, h, radius, shape, clr)
	return info.Vertices, info.Indices
}

//func (c *CmdBuffer) DrawRect(x, y, w, h float32, clr [4]float32) {
//	vert, ind, count := c.rectangle(x, c.displaySize.Y-y, w, h, 0, [4]float32{}, clr)
//	c.SendToBuffer(vert, ind, count, c.Indices)
//}

func (c *CmdBuffer) CreateRect(x, y, w, h float32, clr [4]float32) ([]float32, []int32) {
	vert, ind, _ := c.rectangle(x, c.displaySize.Y-y, w, h, [4]float32{}, clr)
	return vert, ind
}
func checkSliceForNull(s [4]float32) bool {
	return (s[0] == 0) && (s[1] == 0) && (s[2] == 0) && (s[3] == 0)
}

func (c *CmdBuffer) SendToBuffer(vert []float32, indices []int32) {
	base := uint32(len(c.List.Vertices))
	for i := 0; i+vertexStride <= len(vert); i += vertexStride {
		c.List.Vertices = append(c.List.Vertices, render.Vertex{
			Pos:   [2]float32{vert[i], vert[i+1]},
			UV:    [2]float32{vert[i+6], vert[i+7]},
			Color: packColor(vert[i+2], vert[i+3], vert[i+4], vert[i+5]),
		})
	}
	for _, idx := range indices {
		c.List.Indices = append(c.List.Indices, uint32(idx)+base)
	}
}

// packColor converts the legacy 0..1 float RGBA used by draw primitives into
// the packed RGBA8 vertex color.
func packColor(r, g, b, a float32) uint32 {
	return render.RGBA(byteFromUnit(r), byteFromUnit(g), byteFromUnit(b), byteFromUnit(a))
}

func byteFromUnit(v float32) uint8 {
	switch {
	case v <= 0:
		return 0
	case v >= 1:
		return 255
	default:
		return uint8(math.Round(float64(v) * 255))
	}
}

func (c *CmdBuffer) CreateBorderBox(x, y, w, h, lineWidth float32, clr [4]float32) {
	sendRect := func(rx, ry, rw, rh float32) {
		v, i := c.CreateRect(rx, ry, rw, rh, clr)
		c.SendToBuffer(v, i)
	}
	sendRect(x, y, w, lineWidth)
	sendRect(x+w-lineWidth, y, lineWidth, h)
	sendRect(x, y, lineWidth, h)
	sendRect(x, y+h-lineWidth, w, lineWidth)
}

func (c *CmdBuffer) rectangle(x, y, w, h float32, coords [4]float32, clr [4]float32) ([]float32, []int32, int) {

	vert := make([]float32, vertexStride*4)
	ind := make([]int32, 6)

	var ux0, uy0, ux1, uy1 float32
	ux0, uy0 = coords[2], coords[3]
	ux1, uy1 = coords[0], coords[1]

	ind0 := int32(0)
	ind1 := ind0 + 1
	ind2 := ind1 + 1
	offset := 0

	fillVertices(vert, &offset, x, y, ux1, uy0, clr)
	fillVertices(vert, &offset, x, y-h, ux1, uy1, clr)
	fillVertices(vert, &offset, x+w, y-h, ux0, uy1, clr)

	ind[0] = ind0
	ind[1] = ind1
	ind[2] = ind2

	last := ind2 + 1

	fillVertices(vert, &offset, x+w, y, ux0, uy0, clr)

	ind[3] = ind0
	ind[4] = ind2
	ind[5] = last

	//fmt.Println(ind)
	//c.Render(vert, ind, 6)
	return vert, ind, 6
}

func appendVertex(dst []float32, x, y, uv0, uv1 float32, clr [4]float32) []float32 {
	return append(dst,
		x, y,
		clr[0]/255, clr[1]/255, clr[2]/255, clr[3],
		uv0, uv1,
	)
}

func fillVertices(vert []float32, startOffset *int, x, y, uv0, uv1 float32, clr [4]float32) {
	offset := *startOffset
	vert[offset] = x
	vert[offset+1] = y

	vert[offset+2] = clr[0] / 255
	vert[offset+3] = clr[1] / 255
	vert[offset+4] = clr[2] / 255
	vert[offset+5] = clr[3]

	vert[offset+6] = uv0
	vert[offset+7] = uv1

	*startOffset += vertexStride
}

type CircleSector int
type RoundedRectShape int

const (
	TopLeftRect RoundedRectShape = 1 << iota
	TopRightRect
	BotLeftRect
	BotRightRect
	OnlyBorders
	StraightCorners

	TopRect = TopLeftRect | TopRightRect
	BotRect = BotLeftRect | BotRightRect

	AllRounded = TopRect | BotRect
)

const (
	BotLeft CircleSector = iota
	BotRight
	TopLeft
	TopRight
)

func (c *CmdBuffer) Arc(x, y, radius float32, steps int, sector CircleSector, clr [4]float32) ([]float32, []int32, int) {
	ind0 := int32(0)
	ind1 := ind0 + 1
	ind2 := ind1 + 1
	offset := 0
	indOffset := 0

	angle := math.Pi * 2 / float32(steps)

	numV := int(math.Floor(1.57 / float64(angle)))

	ind := make([]int32, 3*(numV+1))               // 3 - triangle
	vert := make([]float32, vertexStride*(3+numV)) //polygon

	var prevX, prevY, lastX, lastY float32

	var ang float32 = angle
	var sX func(x, radius float32) float32
	var sY func(y, radius float32) float32
	// counterTriangles := 0
	switch sector {
	case BotLeft:
		sX = func(x, ang float32) float32 {
			return x - float32(radius)*float32(math.Sin(float64(ang)))
		}
		sY = func(y, ang float32) float32 {
			return y - float32(radius)*float32(math.Cos(float64(ang)))
		}
		prevX = x
		prevY = y - radius
		lastX = x - radius
		lastY = y
	case BotRight:
		sX = func(x, ang float32) float32 {
			return x + float32(radius)*float32(math.Sin(float64(ang)))
		}
		sY = func(y, ang float32) float32 {
			return y - float32(radius)*float32(math.Cos(float64(ang)))
		}
		prevX = x
		prevY = y - radius
		lastX = x + radius
		lastY = y
	case TopLeft:
		sX = func(x, ang float32) float32 {
			return x - float32(radius)*float32(math.Sin(float64(ang)))
		}
		sY = func(y, ang float32) float32 {
			return y + float32(radius)*float32(math.Cos(float64(ang)))
		}
		prevX = x
		prevY = y + radius
		lastX = x - radius
		lastY = y
	case TopRight:
		sX = func(x, ang float32) float32 {
			return x + float32(radius)*float32(math.Sin(float64(ang)))
		}
		sY = func(y, ang float32) float32 {
			return y + float32(radius)*float32(math.Cos(float64(ang)))
		}
		prevX = x
		prevY = y + radius
		lastX = x + radius
		lastY = y
	}

	fillVertices(vert, &offset, x, y, 0, 0, clr)
	fillVertices(vert, &offset, prevX, prevY, 0, 0, clr)
	newx := sX(x, ang)
	newY := sY(y, ang)
	fillVertices(vert, &offset, newx, newY, 0, 0, clr)
	ind[indOffset] = int32(ind0)
	ind[indOffset+1] = int32(ind1)
	ind[indOffset+2] = int32(ind2)
	indOffset += 3

	ind1++
	ind2++
	ang += angle

	vertC := 1
	for ang <= 1.57 { // 90 degress ~= 1.57 radians
		newx := sX(x, ang)
		newY := sY(y, ang)

		fillVertices(vert, &offset, newx, newY, 0, 0, clr)

		ind[indOffset] = int32(ind0)
		ind[indOffset+1] = int32(ind1)
		ind[indOffset+2] = int32(ind2)
		indOffset += 3
		ind1++
		ind2++

		ang += angle
		vertC++
	}
	fillVertices(vert, &offset, lastX, lastY, 0, 0, clr)

	ind[indOffset] = ind0
	ind[indOffset+1] = ind1
	ind[indOffset+2] = ind2

	return vert, ind, (numV + 1) * 3
}
func (c *CmdBuffer) lineArc(x, y, radius, steps float32, sector CircleSector, clr [4]float32) (vert []float32, ind []int32, cnt int) {
	switch sector {
	case BotLeft:
		vert, ind, cnt = c.bezierQuad(x, y+radius, x-radius, y+radius, x-radius, y, steps, clr)
	case BotRight:
		vert, ind, cnt = c.bezierQuad(x+radius, y, x+radius, y+radius, x, y+radius, steps, clr)
	case TopLeft:
		vert, ind, cnt = c.bezierQuad(x, y-radius, x-radius, y-radius, x-radius, y, steps, clr)
	case TopRight:
		vert, ind, cnt = c.bezierQuad(x, y-radius, x+radius, y-radius, x+radius, y, steps, clr)
	}
	return
}

func (c *CmdBuffer) CreateLineStrip(p []utils.Vec2, clr [4]float32) ([]float32, []int32) {
	vert, ind, _ := c.lineStrip(p, clr)
	return vert, ind
}

func (c *CmdBuffer) CreateLine(startX, startY, endX, endY float32, clr [4]float32) ([]float32, []int32) {
	vert, ind, _ := c.line(startX, startY, endX, endY, clr)
	return vert, ind
}
func (c *CmdBuffer) CreateBezierQuad(startX, startY, supportX, supportY, endX, endY, steps float32, clr [4]float32) ([]float32, []int32) {
	vert, ind, _ := c.bezierQuad(startX, startY, supportX, supportY, endX, endY, steps, clr)
	return vert, ind
}

// TODO: line drawing needs an optimization because now, each line takes 1 draw call. Maybe one buffer that will hold all lines?
func (c *CmdBuffer) line(startX, startY, endX, endY float32, clr [4]float32) ([]float32, []int32, int) {
	ind0 := int32(0)
	offset := 0
	ind := make([]int32, 2)                 // 1 - point
	vert := make([]float32, vertexStride*2) //polygon

	fillVertices(vert, &offset, startX, startY, 0, 0, clr)
	ind[0] = ind0
	ind0++
	fillVertices(vert, &offset, endX, endY, 0, 0, clr)
	ind[1] = ind0

	return vert, ind, 2
}
func (c *CmdBuffer) lineStrip(points []utils.Vec2, clr [4]float32) ([]float32, []int32, int) {
	ind0 := int32(0)
	offset := 0
	pointsLen := len(points)
	ind := make([]int32, pointsLen)                 // 1 - point
	vert := make([]float32, vertexStride*pointsLen) //polygon
	for i, point := range points {
		fillVertices(vert, &offset, point.X, point.Y, 0, 0, clr)
		ind[i] = ind0
		ind0++
	}
	return vert, ind, pointsLen
}

func (c *CmdBuffer) bezierQuad(startX, startY, supportX, supportY, endX, endY, steps float32, clr [4]float32) ([]float32, []int32, int) {
	bezierQuad := func(t float32) (float32, float32) {
		v1 := float32(math.Pow(float64(1-t), 2))
		v2 := 2 * t * (1 - t)
		v3 := float32(math.Pow(float64(t), 2))
		return v1*startX + v2*supportX + v3*endX, v1*startY + v2*supportY + v3*endY
	}
	acc := float64(1 / steps)
	points := make([]utils.Vec2, int(steps)+1)
	ind := 0
	for t := .0; t < 1.0; t += acc {
		x, y := bezierQuad(float32(t))
		points[ind] = utils.Vec2{x, y}
		ind++
	}
	points[ind] = utils.Vec2{endX, endY}
	return c.lineStrip(points, clr)
}

const arcSteps = 30

func (c *CmdBuffer) CreateRoundedBorderRectangle(x, y, w, h float32, radius int, clr [4]float32) ([]float32, []int32) {
	info := c.roundedLineRectangle(x, y, w, h, 10, radius, AllRounded, clr)
	return info.Vertices, info.Indices
}
func (c *CmdBuffer) roundedLineRectangle(x, y, w, h, steps float32, radius int, shape RoundedRectShape, clr [4]float32) (info primitiveInfo) {

	topLeft := utils.Vec2{x + float32(radius), y + float32(radius)} //origin of arc
	topRight := utils.Vec2{x + w - float32(radius), y + float32(radius)}
	botLeft := utils.Vec2{x + float32(radius), y + h - float32(radius)}
	botRight := utils.Vec2{x + w - float32(radius), y + h - float32(radius)}

	switch shape {
	case TopLeftRect:
		vert, ind, cnt := c.lineArc(topLeft.X, topLeft.Y, float32(radius), steps, TopLeft, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.lineStrip([]utils.Vec2{
			{topLeft.X, y},
			{x + w, y},
			{x + w, y + h},
			{x, y + h},
			{x, topLeft.Y},
		}, clr)
		info.update(vert, ind, cnt)
	case TopRightRect:
		vert, ind, cnt := c.lineArc(topRight.X, topRight.Y, float32(radius), steps, TopRight, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.lineStrip([]utils.Vec2{
			{topRight.X + float32(radius), y + float32(radius)},
			{topRight.X + float32(radius), topRight.Y + h - float32(radius)},
			{x, y + h},
			{x, y},
			{topRight.X, y},
		}, clr)
		info.update(vert, ind, cnt)
	case BotLeftRect:
		vert, ind, cnt := c.lineArc(botLeft.X, botLeft.Y, float32(radius), steps, BotLeft, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.lineStrip([]utils.Vec2{
			{x, botLeft.Y},
			{x, y},
			{x + w, y},
			{x + w, y + h},
			{botLeft.X, botLeft.Y + float32(radius)},
		}, clr)
		info.update(vert, ind, cnt)
	case BotRightRect:
		vert, ind, cnt := c.lineArc(botRight.X, botRight.Y, float32(radius), steps, BotRight, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.lineStrip([]utils.Vec2{
			{botRight.X, botRight.Y + float32(radius)},
			{x, y + h},
			{x, y},
			{x + w, y},
			{x + w, y + h - float32(radius)},
		}, clr)
		info.update(vert, ind, cnt)
	case TopRect:
		vert, ind, cnt := c.lineArc(topLeft.X, topLeft.Y, float32(radius), steps, TopLeft, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.line(topLeft.X, y, topRight.X, y, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.lineArc(topRight.X, topRight.Y, float32(radius), steps, TopRight, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.lineStrip([]utils.Vec2{
			{x + w, topRight.Y},
			{x + w, y + h},
			{x, y + h},
			{x, y + float32(radius)},
		}, clr)
		info.update(vert, ind, cnt)
	case BotRect:
		vert, ind, cnt := c.lineArc(botRight.X, botRight.Y, float32(radius), steps, BotRight, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.line(botRight.X, y+h, botLeft.X, y+h, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.lineArc(botLeft.X, botLeft.Y, float32(radius), steps, BotLeft, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.lineStrip([]utils.Vec2{
			{x, botLeft.Y},
			{x, y},
			{x + w, y},
			{x + w, botRight.Y},
		}, clr)
		info.update(vert, ind, cnt)
	case AllRounded:
		vert, ind, cnt := c.lineArc(topLeft.X, topLeft.Y, float32(radius), steps, TopLeft, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.line(topLeft.X, y, topRight.X, y, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.lineArc(topRight.X, topRight.Y, float32(radius), steps, TopRight, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.line(x+w, topRight.Y, x+w, botRight.Y, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.lineArc(botRight.X, botRight.Y, float32(radius), steps, BotRight, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.line(botRight.X, y+h, botLeft.X, y+h, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.lineArc(botLeft.X, botLeft.Y, float32(radius), steps, BotLeft, clr)
		info.update(vert, ind, cnt)
		vert, ind, cnt = c.line(x, botLeft.Y, x, topLeft.Y, clr)
		info.update(vert, ind, cnt)
	}
	return
}

// TODO(@Dmitry-dms): Is there is a better way to handle this?
// primitiveInfo was created as a helper. It helps to prevent boilerplate append().
type primitiveInfo struct {
	Vertices []float32
	Indices  []int32
}

func (i *primitiveInfo) update(v []float32, ind []int32, cnt int) {
	base := int32(len(i.Vertices) / vertexStride)
	i.Vertices = append(i.Vertices, v...)
	for _, idx := range ind {
		i.Indices = append(i.Indices, idx+base)
	}
}

func (c *CmdBuffer) roundedRectangle(x, y, w, h float32, radius int, shape RoundedRectShape, clr [4]float32) (info primitiveInfo) {
	topLeft := utils.Vec2{X: x + float32(radius), Y: y - float32(radius)} //origin of arc
	topRight := utils.Vec2{X: x + w - float32(radius), Y: y - float32(radius)}
	botLeft := utils.Vec2{X: x + float32(radius), Y: y - h + float32(radius)}
	botRight := utils.Vec2{X: x + w - float32(radius), Y: y - h + float32(radius)}
	switch shape {
	case TopLeftRect:
		v, i, cnt := c.Arc(topLeft.X, topLeft.Y, float32(radius), arcSteps, TopLeft, clr)
		info.update(v, i, cnt)
		v, i, cnt = c.rectangle(x, y-float32(radius), w, h-float32(radius), [4]float32{}, clr) //main rect
		info.update(v, i, cnt)
		v, i, cnt = c.rectangle(x+float32(radius), y, w-float32(radius), float32(radius), [4]float32{}, clr) //top rect
		info.update(v, i, cnt)
	case TopRightRect:
		v, i, cnt := c.Arc(topRight.X, topRight.Y, float32(radius), arcSteps, TopRight, clr)
		info.update(v, i, cnt)
		v, i, cnt = c.rectangle(x, y-float32(radius), w, h-float32(radius), [4]float32{}, clr) //main
		info.update(v, i, cnt)
		v, i, cnt = c.rectangle(x, y, w-float32(radius), float32(radius), [4]float32{}, clr)
		info.update(v, i, cnt)
	case BotLeftRect:
		v, i, cnt := c.Arc(botLeft.X, botLeft.Y, float32(radius), arcSteps, BotLeft, clr)
		info.update(v, i, cnt)
		v, i, cnt = c.rectangle(x, y, w, h-float32(radius), [4]float32{}, clr) //main
		info.update(v, i, cnt)
		v, i, cnt = c.rectangle(botLeft.X, botLeft.Y, w-float32(radius), float32(radius), [4]float32{}, clr)
		info.update(v, i, cnt)
	case BotRightRect:
		v, i, cnt := c.Arc(botRight.X, botRight.Y, float32(radius), arcSteps, BotRight, clr)
		info.update(v, i, cnt)
		v, i, cnt = c.rectangle(x, y, w, h-float32(radius), [4]float32{}, clr) //main
		info.update(v, i, cnt)
		v, i, cnt = c.rectangle(x, botLeft.Y, w-float32(radius), float32(radius), [4]float32{}, clr)
		info.update(v, i, cnt)
	case TopRect:
		v, i, cnt := c.Arc(topLeft.X, topLeft.Y, float32(radius), arcSteps, TopLeft, clr)
		info.update(v, i, cnt)
		v, i, cnt = c.Arc(topRight.X, topRight.Y, float32(radius), arcSteps, TopRight, clr)
		info.update(v, i, cnt)
		v, i, cnt = c.rectangle(x, y-float32(radius), w, h-float32(radius), [4]float32{}, clr)
		info.update(v, i, cnt)
		v, i, cnt = c.rectangle(x+float32(radius), y, w-float32(radius)*2, float32(radius), [4]float32{}, clr)
		info.update(v, i, cnt)
	case BotRect:
		v, i, cnt := c.Arc(botLeft.X, botLeft.Y, float32(radius), arcSteps, BotLeft, clr)
		info.update(v, i, cnt)
		v, i, cnt = c.Arc(botRight.X, botRight.Y, float32(radius), arcSteps, BotRight, clr)
		info.update(v, i, cnt)
		v, i, cnt = c.rectangle(x, y, w, h-float32(radius), [4]float32{}, clr) //main
		info.update(v, i, cnt)
		v, i, cnt = c.rectangle(botLeft.X, botLeft.Y, w-float32(radius)*2, float32(radius), [4]float32{}, clr)
		info.update(v, i, cnt)
	case AllRounded:
		v, i, cnt := c.Arc(topLeft.X, topLeft.Y, float32(radius), arcSteps, TopLeft, clr)
		info.update(v, i, cnt)
		v, i, cnt = c.Arc(topRight.X, topRight.Y, float32(radius), arcSteps, TopRight, clr)
		info.update(v, i, cnt)
		v, i, cnt = c.Arc(botLeft.X, botLeft.Y, float32(radius), arcSteps, BotLeft, clr)
		info.update(v, i, cnt)
		v, i, cnt = c.Arc(botRight.X, botRight.Y, float32(radius), arcSteps, BotRight, clr)
		info.update(v, i, cnt)

		v, i, cnt = c.rectangle(topLeft.X, topLeft.Y+float32(radius), w-float32(radius)*2, float32(radius), [4]float32{}, clr) //top
		info.update(v, i, cnt)
		v, i, cnt = c.rectangle(x, topLeft.Y, w, h-float32(radius)*2, [4]float32{}, clr) //center
		info.update(v, i, cnt)
		v, i, cnt = c.rectangle(botLeft.X, botLeft.Y, w-float32(radius)*2, float32(radius), [4]float32{}, clr) //bottom
		info.update(v, i, cnt)
	}
	return
}
