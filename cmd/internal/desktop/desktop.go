// Package desktop holds the small amount of desktop bootstrap shared by the
// editor and the standalone player: bundled fonts and framebuffer screenshots.
// It lives under cmd/internal so only the applications can import it.
package desktop

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	backendgl "github.com/Dmitry-dms/mgui/backend/gl"
	"github.com/Dmitry-dms/mgui/fonts"
	"github.com/Dmitry-dms/mgui/render"
	"github.com/go-gl/gl/v4.2-core/gl"
	"golang.org/x/image/font"
)

// LoadFonts registers the bundled UI fonts. Body/headings use Open Sans,
// fields and values use JetBrains Mono; both are rasterized at whole pixels.
func LoadFonts(front *backendgl.Renderer, scale float32, bodyPx int, assetsDir string) (*fonts.Manager, *fonts.Font, error) {
	if scale <= 0 {
		scale = 1
	}
	fontDir := filepath.Join(assetsDir, "fonts")
	mgr := fonts.NewManager()
	mgr.SetUploader(func(img *image.RGBA, filter render.TextureFilter) render.Texture {
		return front.TextureFromImageCoverage(img, filter)
	})
	mgr.SetHinting(font.HintingFull)
	mgr.SetFilter(render.FilterNearest)
	mgr.SetPadding(1)
	mgr.SetScale(scale)
	mgr.Register("sans", fonts.WeightRegular, filepath.Join(fontDir, "sans.ttf"))
	mgr.Register("sans", fonts.WeightBold, filepath.Join(fontDir, "sans-bold.ttf"))
	mgr.Register("mono", fonts.WeightRegular, filepath.Join(fontDir, "JetBrainsMono-Regular.ttf"))
	mgr.Register("mono", fonts.WeightBold, filepath.Join(fontDir, "JetBrainsMono-Bold.ttf"))
	mgr.SetFallbacks("sans", "mono")

	def := mgr.Font("sans", fonts.WeightRegular, bodyPx)
	if def == nil {
		var err error
		def, err = LoadFont(bodyPx, assetsDir)
		if err != nil {
			return nil, nil, err
		}
	}
	return mgr, def, nil
}

// LoadFont loads the first available TTF as a fallback for a missing bundle.
func LoadFont(bodyPx int, assetsDir string) (*fonts.Font, error) {
	candidates := []string{
		filepath.Join(assetsDir, "fonts", "sans.ttf"),
		"C:/Windows/Fonts/arial.ttf",
		"C:/Windows/Fonts/times.ttf",
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return fonts.Load(fonts.Options{
				Path:    path,
				SizePx:  bodyPx,
				Hinting: font.HintingFull,
				Padding: 1,
				Filter:  render.FilterNearest,
				Family:  "sans",
				Weight:  fonts.WeightRegular,
			})
		}
	}
	return nil, fmt.Errorf("no TTF font found")
}

// SaveScreenshot reads the back buffer and writes it as a top-down PNG.
func SaveScreenshot(path string, width, height int) error {
	if width <= 0 || height <= 0 {
		return fmt.Errorf("invalid framebuffer size %dx%d", width, height)
	}
	pixels := make([]byte, width*height*4)
	gl.PixelStorei(gl.PACK_ALIGNMENT, 1)
	gl.ReadBuffer(gl.BACK)
	gl.ReadPixels(0, 0, int32(width), int32(height), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pixels))

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	row := width * 4
	for y := 0; y < height; y++ {
		copy(img.Pix[y*img.Stride:(y+1)*img.Stride], pixels[(height-1-y)*row:(height-y)*row])
	}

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
