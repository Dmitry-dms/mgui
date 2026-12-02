package main

import (
	"flag"
	"image"
	"math"
	"os"
	"path/filepath"
	"runtime"

	ui "github.com/Dmitry-dms/mgui"
	backendgl "github.com/Dmitry-dms/mgui/backend/gl"
	platformglfw "github.com/Dmitry-dms/mgui/backend/glfw"
	desktop "github.com/Dmitry-dms/mgui/cmd/internal/desktop"
	"github.com/Dmitry-dms/mgui/engine/app"
	"github.com/Dmitry-dms/mgui/engine/assets"
	"github.com/Dmitry-dms/mgui/engine/demo"
	"github.com/Dmitry-dms/mgui/engine/editor"
	"github.com/Dmitry-dms/mgui/engine/render2d"
	"github.com/Dmitry-dms/mgui/engine/scene"
	"github.com/Dmitry-dms/mgui/fonts"
	"github.com/Dmitry-dms/mgui/render"
	"github.com/Dmitry-dms/mgui/styles"
	"github.com/go-gl/gl/v4.2-core/gl"
)

var (
	scenePath  = flag.String("scene", "", "scene JSON to open (empty = built-in Sunny Land level)")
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
	mgr, def, err := desktop.LoadFonts(front, baseScale*contentScale(), *fontSize, "engine/assets")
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
		return front.TextureFromImageFilter(img, render.ColorSpaceSRGB, render.FilterNearest), nil
	})
	if _, err := store.LoadDir("images"); err != nil {
		// A trimmed build may only ship the built-in textures.
		for _, asset := range demo.Assets() {
			if err := store.Load(asset.Key, asset.Path); err != nil {
				panic(err)
			}
		}
	}

	world := demo.NewSunnyLandWorld()
	sceneFile := "engine/saves/platformer.json"
	if *scenePath != "" {
		loaded, err := scene.Load(*scenePath)
		if err != nil {
			panic(err)
		}
		world = loaded
		sceneFile = *scenePath
	}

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
	ed.ScenePath = sceneFile
	if *screenshot == "" {
		// Screenshot mode must not depend on (or overwrite) local UI state.
		ed.LoadState()
		// The world was built or opened above; keep the matching save path.
		ed.ScenePath = sceneFile
		// Offer the last recovery snapshot if it differs from the scene on disk.
		ed.CheckRecovery()
	}
	if dir := filepath.Dir(sceneFile); dir != "" && dir != "." {
		ed.SceneDir = dir
	}
	if campaign := demo.CampaignFrom(filepath.Base(sceneFile)); len(campaign) > 1 {
		ed.PlayNextScene = filepath.Join(ed.SceneDir, campaign[1].File)
	}
	ed.Select(firstPlayer(world))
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
	win.OnDrop(func(paths []string) {
		ed.ImportFiles(paths)
	})

	rendered := 0
	application := &app.App{Window: win, UI: uiCtx}
	application.OnFrame = func(dt float32) {
		if *screenshot != "" {
			// Park the cursor outside the window so hover highlights do not
			// depend on the real mouse position, and use fixed simulation steps
			// so play-mode screenshots are reproducible.
			io := uiCtx.GetIo()
			io.MousePos.X, io.MousePos.Y = -10000, -10000
			dt = 1.0 / 60.0
		}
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
			if err := ed.SaveState(); err != nil {
				ed.Status = "state save failed: " + err.Error()
			}
			win.SetShouldClose(true)
		}
	}
	application.AfterFrame = func() {
		if *screenshot == "" {
			return
		}
		rendered++
		if rendered >= *frames {
			w, h := win.FramebufferSize()
			if err := desktop.SaveScreenshot(*screenshot, w, h); err != nil {
				panic(err)
			}
			win.SetShouldClose(true)
		}
	}
	application.Run()
}

// firstPlayer returns the playable character, or the first object when the
// scene has none.
func firstPlayer(world *scene.World) *scene.GameObject {
	if world == nil {
		return nil
	}
	objects := world.Objects()
	for _, obj := range objects {
		if obj.Player {
			return obj
		}
	}
	if len(objects) > 0 {
		return objects[0]
	}
	return nil
}
