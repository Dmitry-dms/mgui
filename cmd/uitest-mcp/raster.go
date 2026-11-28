package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"

	"github.com/Dmitry-dms/mgui/render"
)

// texEntry is a CPU-side copy of a texture used for headless screenshots.
type texEntry struct {
	img      image.Image
	coverage bool
}

// rasterize draws a recorded DrawList into an image using the same premultiplied
// alpha math as the GL backend (sRGB values, NEAREST sampling). Text comes from
// the registered font atlases, so screenshots are readable without a GPU.
func rasterize(list render.DrawList, textures map[render.TextureID]texEntry, bg [3]float32) (*image.RGBA, []string, int) {
	w, h := list.Frame.Width, list.Frame.Height
	if w <= 0 || h <= 0 {
		w, h = 1, 1
	}
	// Opaque background; only RGB is needed because alpha stays 1.
	buf := make([]float32, w*h*3)
	for i := 0; i < w*h; i++ {
		buf[i*3] = bg[0]
		buf[i*3+1] = bg[1]
		buf[i*3+2] = bg[2]
	}

	missing := map[render.TextureID]bool{}
	lines := 0
	for _, b := range list.Batches {
		if b.IndexCount <= 0 {
			continue
		}
		if b.Pipeline == render.PipelineLine {
			lines++
			continue
		}
		var entry texEntry
		hasTex := false
		if b.Texture != render.NoTexture {
			entry, hasTex = textures[b.Texture]
			if !hasTex {
				missing[b.Texture] = true
			}
		}

		x0 := int(math.Floor(float64(b.Clip.X)))
		x1 := int(math.Ceil(float64(b.Clip.X + b.Clip.W)))
		// Clip rectangles are top-left based; the vertex space is bottom-up.
		y0 := int(math.Floor(float64(float32(h) - (b.Clip.Y + b.Clip.H))))
		y1 := int(math.Ceil(float64(float32(h) - b.Clip.Y)))
		if x0 < 0 {
			x0 = 0
		}
		if y0 < 0 {
			y0 = 0
		}
		if x1 > w {
			x1 = w
		}
		if y1 > h {
			y1 = h
		}
		if x1 <= x0 || y1 <= y0 {
			continue
		}

		start := b.IndexOffset
		end := start + b.IndexCount
		if start < 0 {
			start = 0
		}
		if end > len(list.Indices) {
			end = len(list.Indices)
		}
		for i := start; i+2 < end; i += 3 {
			i0 := int(list.Indices[i])
			i1 := int(list.Indices[i+1])
			i2 := int(list.Indices[i+2])
			if i0 >= len(list.Vertices) || i1 >= len(list.Vertices) || i2 >= len(list.Vertices) {
				continue
			}
			rasterTriangle(buf, w, h, x0, y0, x1, y1,
				list.Vertices[i0], list.Vertices[i1], list.Vertices[i2],
				b.Pipeline, entry, hasTex)
		}
	}

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		sy := h - 1 - y
		for x := 0; x < w; x++ {
			src := (sy*w + x) * 3
			r := uint8(clamp01(buf[src])*255 + 0.5)
			g := uint8(clamp01(buf[src+1])*255 + 0.5)
			b := uint8(clamp01(buf[src+2])*255 + 0.5)
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}

	ids := make([]string, 0, len(missing))
	for id := range missing {
		ids = append(ids, fmt.Sprint(uint32(id)))
	}
	sort.Strings(ids)
	return img, ids, lines
}

func rasterTriangle(buf []float32, w, h, clipX0, clipY0, clipX1, clipY1 int,
	v0, v1, v2 render.Vertex, pipeline render.PipelineID, tex texEntry, hasTex bool) {
	ax, ay := float64(v0.Pos[0]), float64(v0.Pos[1])
	bx, by := float64(v1.Pos[0]), float64(v1.Pos[1])
	cx, cy := float64(v2.Pos[0]), float64(v2.Pos[1])
	area := (bx-ax)*(cy-ay) - (by-ay)*(cx-ax)
	if area == 0 {
		return
	}

	minX := int(math.Floor(math.Min(ax, math.Min(bx, cx))))
	maxX := int(math.Ceil(math.Max(ax, math.Max(bx, cx))))
	minY := int(math.Floor(math.Min(ay, math.Min(by, cy))))
	maxY := int(math.Ceil(math.Max(ay, math.Max(by, cy))))
	if minX < clipX0 {
		minX = clipX0
	}
	if minY < clipY0 {
		minY = clipY0
	}
	if maxX > clipX1 {
		maxX = clipX1
	}
	if maxY > clipY1 {
		maxY = clipY1
	}
	if maxX <= minX || maxY <= minY {
		return
	}

	tw, th := 0, 0
	if hasTex {
		bounds := tex.img.Bounds()
		tw, th = bounds.Dx(), bounds.Dy()
	}

	for y := minY; y < maxY; y++ {
		py := float64(y) + 0.5
		for x := minX; x < maxX; x++ {
			px := float64(x) + 0.5
			w0 := ((bx-px)*(cy-py) - (by-py)*(cx-px)) / area
			w1 := ((cx-px)*(ay-py) - (cy-py)*(ax-px)) / area
			w2 := 1 - w0 - w1
			if w0 < -1e-4 || w1 < -1e-4 || w2 < -1e-4 {
				continue
			}

			cr := w0*float64(red(v0)) + w1*float64(red(v1)) + w2*float64(red(v2))
			cg := w0*float64(green(v0)) + w1*float64(green(v1)) + w2*float64(green(v2))
			cb := w0*float64(blue(v0)) + w1*float64(blue(v1)) + w2*float64(blue(v2))
			ca := w0*float64(alpha(v0)) + w1*float64(alpha(v1)) + w2*float64(alpha(v2))

			srcR, srcG, srcB, srcA := float32(cr), float32(cg), float32(cb), float32(ca)
			if hasTex {
				u := w0*float64(v0.UV[0]) + w1*float64(v1.UV[0]) + w2*float64(v2.UV[0])
				v := w0*float64(v0.UV[1]) + w1*float64(v1.UV[1]) + w2*float64(v2.UV[1])
				tr, tg, tb, ta := sampleTexel(tex, tw, th, u, v)
				if pipeline == render.PipelineCoverageText {
					srcR, srcG, srcB = float32(cr), float32(cg), float32(cb)
					srcA = float32(ca) * tr
				} else {
					srcR = float32(cr) * tr
					srcG = float32(cg) * tg
					srcB = float32(cb) * tb
					srcA = float32(ca) * ta
				}
			}

			// Match the GL blend: src.rgb * src.a + dst * (1 - src.a).
			idx := (y*w + x) * 3
			for c, src := range [3]float32{srcR, srcG, srcB} {
				dst := buf[idx+c]
				buf[idx+c] = src*srcA + dst*(1-srcA)
			}
		}
	}
}

func sampleTexel(tex texEntry, w, h int, u, v float64) (float32, float32, float32, float32) {
	if w <= 0 || h <= 0 {
		return 1, 1, 1, 1
	}
	tx := int(u * float64(w))
	ty := int(v * float64(h))
	if tx < 0 {
		tx = 0
	}
	if ty < 0 {
		ty = 0
	}
	if tx >= w {
		tx = w - 1
	}
	if ty >= h {
		ty = h - 1
	}
	r, g, b, a := tex.img.At(tex.img.Bounds().Min.X+tx, tex.img.Bounds().Min.Y+ty).RGBA()
	return float32(r) / 65535, float32(g) / 65535, float32(b) / 65535, float32(a) / 65535
}

func red(v render.Vertex) float32   { return float32(v.Color&0xff) / 255 }
func green(v render.Vertex) float32 { return float32((v.Color>>8)&0xff) / 255 }
func blue(v render.Vertex) float32  { return float32((v.Color>>16)&0xff) / 255 }
func alpha(v render.Vertex) float32 { return float32((v.Color>>24)&0xff) / 255 }

func writePNG(path string, img image.Image) error {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
