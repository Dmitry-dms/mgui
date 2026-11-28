package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"

	ui "github.com/Dmitry-dms/mgui"
	backendgl "github.com/Dmitry-dms/mgui/backend/gl"
	platformglfw "github.com/Dmitry-dms/mgui/backend/glfw"
	"github.com/Dmitry-dms/mgui/engine/app"
	"github.com/Dmitry-dms/mgui/engine/assets"
	"github.com/Dmitry-dms/mgui/engine/editor"
	"github.com/Dmitry-dms/mgui/engine/render2d"
	"github.com/Dmitry-dms/mgui/engine/scene"
	"github.com/Dmitry-dms/mgui/fonts"
	"github.com/Dmitry-dms/mgui/render"
	"github.com/Dmitry-dms/mgui/styles"
	"github.com/go-gl/gl/v4.2-core/gl"
	"github.com/go-gl/mathgl/mgl32"
	"golang.org/x/image/font"
)

var (
	screenshot = flag.String("screenshot", "", "render a few frames, save a PNG and exit")
	frames     = flag.Int("frames", 5, "frames to render before the screenshot")
	width      = flag.Int("width", 1600, "window width")
	height     = flag.Int("height", 900, "window height")
	play       = flag.Bool("play", false, "start in play mode")
	fontSize   = flag.Int("font-size", 16, "body font size in device pixels")
	monoSize   = flag.Int("mono-font-size", 16, "monospace font size in device pixels")
	uiScale    = flag.Float64("ui-scale", 1, "extra font scale multiplier (1 = follow the monitor DPI)")
)

func init() {
	runtime.LockOSThread()
}

func main() {
	flag.Parse()

	if err := platformglfw.Init(); err != nil {
		panic(err)
	}
	defer platformglfw.Terminate()

	win, err := platformglfw.NewWindow("MGUI Editor", *width, *height)
	if err != nil {
		panic(err)
	}
	defer win.Close()
	win.MakeContextCurrent()
	win.SetSwapInterval(1)

	if err := gl.Init(); err != nil {
		panic(err)
	}

	front, err := backendgl.NewRenderer()
	if err != nil {
		panic(err)
	}
	defer front.Close()

	baseScale := float32(*uiScale)
	if baseScale <= 0 {
		baseScale = 1
	}
	// UI text follows the monitor DPI; -ui-scale is an extra multiplier on top.
	contentScale := func() float32 {
		x, y := win.ContentScale()
		if y > x {
			x = y
		}
		if x <= 0 {
			return 1
		}
		return x
	}

	uiCtx := ui.NewContext(front)
	mgr, def, err := loadFonts(front, baseScale*contentScale())
	if err != nil {
		panic(err)
	}
	if !def.Texture.IsValid() {
		def.Texture = front.TextureFromImageCoverage(def.Image, render.FilterNearest)
	}
	uiCtx.SetFontManager(mgr)
	uiCtx.AddFont(def)

	// applyScale rebuilds atlases for a new DPI bucket and refreshes the default
	// font used when no manager family matches.
	applyScale := func() {
		scale := baseScale * contentScale()
		if scale <= 0 || math.Abs(float64(scale-mgr.Scale())) < 0.01 {
			return
		}
		mgr.SetScale(scale)
		if f := mgr.Font("sans", fonts.WeightRegular, *fontSize); f != nil {
			uiCtx.AddFont(f)
		}
	}

	style := styles.DefaultStyle
	style.FontFamily = "sans"
	style.MonoFontFamily = "mono"
	style.FontSize = *fontSize
	style.MonoFontSize = *monoSize
	style.HeadingFontSize = *fontSize + 4
	style.FontScale = 1
	uiCtx.PushStyle(style)

	store := assets.New("engine/assets", func(path string) (render.Texture, error) {
		f, err := os.Open(path)
		if err != nil {
			return render.Texture{}, err
		}
		defer f.Close()
		img, _, err := image.Decode(f)
		if err != nil {
			return render.Texture{}, err
		}
		return front.TextureFromImage(img, render.ColorSpaceSRGB), nil
	})
	for _, asset := range []struct{ key, path string }{
		{"mario", "images/mario.png"},
		{"goomba", "images/goomba.png"},
		{"blend1", "images/blend1.png"},
		{"blend2", "images/blend2.png"},
		{"spritesheet", "images/spritesheet.png"},
	} {
		if err := store.Load(asset.key, asset.path); err != nil {
			panic(err)
		}
	}

	world := scene.NewWorld()
	world.SetBounds(800, 450)
	world.Gravity = mgl32.Vec2{0, -900}
	obj := scene.NewGameObject("Mario", mgl32.Vec2{60, 0}, mgl32.Vec2{96, 96})
	obj.Sprite = scene.NewSprite("mario")
	obj.Solid = true
	obj.Gravity = true
	obj.Player = true
	world.Add(obj)

	goomba := scene.NewGameObject("Goomba", mgl32.Vec2{260, 0}, mgl32.Vec2{96, 96})
	goomba.Sprite = scene.NewSprite("goomba")
	goomba.Solid = true
	goomba.Gravity = true
	goomba.Patrol = &scene.PatrolData{MinX: 220, MaxX: 380, Speed: 60, Dir: 1}
	world.Add(goomba)

	// A group shows the hierarchy: moving it moves both actors.
	actors := scene.NewGameObject("Actors", mgl32.Vec2{80, 80}, mgl32.Vec2{400, 250})
	world.Add(actors)
	world.SetParent(obj, actors)
	world.SetParent(goomba, actors)

	addPlatform := func(x, y, w, h float32, oneWay bool) {
		platform := scene.NewGameObject("Platform", mgl32.Vec2{x, y}, mgl32.Vec2{w, h})
		platform.Sprite = scene.NewSprite("")
		if oneWay {
			platform.Sprite.Color = mgl32.Vec4{0.85, 0.7, 0.3, 1}
		} else {
			platform.Sprite.Color = mgl32.Vec4{0.55, 0.58, 0.62, 1}
		}
		platform.Solid = true
		platform.Static = true
		platform.OneWay = oneWay
		world.Add(platform)
	}
	addPlatform(250, 110, 150, 16, true)
	addPlatform(470, 150, 150, 16, false)

	addCoin := func(x, y float32) {
		coin := scene.NewGameObject("Coin", mgl32.Vec2{x, y}, mgl32.Vec2{24, 24})
		coin.Sprite = scene.NewSprite("")
		coin.Sprite.Color = mgl32.Vec4{1, 0.85, 0.2, 1}
		coin.Trigger = "coin"
		coin.Static = true
		world.Add(coin)
	}
	addCoin(290, 160)
	addCoin(510, 200)
	addCoin(680, 60)

	goal := scene.NewGameObject("Goal", mgl32.Vec2{740, 0}, mgl32.Vec2{48, 120})
	goal.Sprite = scene.NewSprite("")
	goal.Sprite.Color = mgl32.Vec4{0.3, 0.95, 0.5, 1}
	goal.Trigger = "goal"
	goal.Static = true
	world.Add(goal)

	// A floating sprite-sheet animation: 7 frames of 32x32 in one row.
	spinner := scene.NewGameObject("Spinner", mgl32.Vec2{560, 260}, mgl32.Vec2{64, 64})
	spinner.Sprite = scene.NewSprite("spritesheet")
	spinner.Sprite.UV = [4]float32{0, 1, 1.0 / 7, 0}
	spinner.Animation = &scene.Animation{Frames: 7, FPS: 8, Loop: true}
	spinner.Static = true
	world.Add(spinner)

	gfx, err := render2d.NewRenderer()
	if err != nil {
		panic(err)
	}
	defer gfx.Dispose()

	target, err := render2d.NewTarget(800, 450)
	if err != nil {
		panic(err)
	}
	defer target.Dispose()
	camera := render2d.NewCamera()

	ed := editor.New(world, store, target, camera, gfx)
	ed.Select(obj)
	ed.SetPlaying(*play)
	ed.SetupWindows(uiCtx)

	win.OnResize(func(w, h int) {
		gl.Viewport(0, 0, int32(w), int32(h))
		uiCtx.SetDisplaySize(float32(w), float32(h))
		uiCtx.CancelPointerDrag()
		applyScale()
	})
	win.OnContentScale(func(_, _ float32) { applyScale() })
	// The close button goes through the editor so unsaved changes are not lost.
	win.OnCloseRequest(func() {
		win.SetShouldClose(false)
		ed.RequestQuit()
	})
	win.BindInput(uiCtx.GetIo())

	rendered := 0
	application := &app.App{Window: win, UI: uiCtx}
	application.OnFrame = func(dt float32) {
		gl.ClearColor(0.05, 0.06, 0.08, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT)

		ed.Update(dt)
		ed.RenderGame()
	}
	title := ""
	application.OnUI = func(c *ui.UiContext) {
		ed.DrawUI(c)
		wantTitle := "MGUI Editor"
		if ed.Unsaved() {
			wantTitle += " *"
		}
		if wantTitle != title {
			win.SetTitle(wantTitle)
			title = wantTitle
		}
		if ed.QuitRequested {
			win.SetShouldClose(true)
		}
	}
	application.AfterFrame = func() {
		if *screenshot == "" {
			return
		}
		rendered++
		if rendered >= *frames {
			if err := saveScreenshot(*screenshot, win); err != nil {
				panic(err)
			}
			win.SetShouldClose(true)
		}
	}
	application.Run()
}

// loadFonts registers the bundled UI fonts. Body/headings use Open Sans,
// fields and values use JetBrains Mono; both are rasterized at whole pixels.
func loadFonts(front *backendgl.Renderer, scale float32) (*fonts.Manager, *fonts.Font, error) {
	if scale <= 0 {
		scale = 1
	}
	mgr := fonts.NewManager()
	mgr.SetUploader(func(img *image.RGBA, filter render.TextureFilter) render.Texture {
		return front.TextureFromImageCoverage(img, filter)
	})
	mgr.SetHinting(font.HintingFull)
	mgr.SetFilter(render.FilterNearest)
	mgr.SetPadding(1)
	mgr.SetScale(scale)
	mgr.Register("sans", fonts.WeightRegular, "engine/assets/fonts/sans.ttf")
	mgr.Register("sans", fonts.WeightBold, "engine/assets/fonts/sans-bold.ttf")
	mgr.Register("mono", fonts.WeightRegular, "engine/assets/fonts/JetBrainsMono-Regular.ttf")
	mgr.Register("mono", fonts.WeightBold, "engine/assets/fonts/JetBrainsMono-Bold.ttf")
	mgr.SetFallbacks("sans", "mono")

	def := mgr.Font("sans", fonts.WeightRegular, *fontSize)
	if def == nil {
		var err error
		def, err = loadFont()
		if err != nil {
			return nil, nil, err
		}
	}
	return mgr, def, nil
}

func loadFont() (*fonts.Font, error) {
	candidates := []string{
		"engine/assets/fonts/sans.ttf",
		"C:/Windows/Fonts/arial.ttf",
		"C:/Windows/Fonts/times.ttf",
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return fonts.Load(fonts.Options{
				Path:    path,
				SizePx:  *fontSize,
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

func saveScreenshot(path string, win *platformglfw.Window) error {
	w, h := win.FramebufferSize()
	if w <= 0 || h <= 0 {
		return fmt.Errorf("invalid framebuffer size %dx%d", w, h)
	}
	pixels := make([]byte, w*h*4)
	gl.PixelStorei(gl.PACK_ALIGNMENT, 1)
	gl.ReadBuffer(gl.BACK)
	gl.ReadPixels(0, 0, int32(w), int32(h), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pixels))

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	row := w * 4
	for y := 0; y < h; y++ {
		copy(img.Pix[y*img.Stride:(y+1)*img.Stride], pixels[(h-1-y)*row:(h-y)*row])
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
