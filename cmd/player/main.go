// Command player runs a scene outside the editor: input, physics, triggers and
// a follow camera from engine/game, with a small HUD on top of the game frame.
package main

import (
	"flag"
	"fmt"
	"image"
	_ "image/png" // register the PNG decoder for scene textures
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
	"github.com/Dmitry-dms/mgui/engine/game"
	"github.com/Dmitry-dms/mgui/engine/render2d"
	"github.com/Dmitry-dms/mgui/engine/scene"
	"github.com/Dmitry-dms/mgui/fonts"
	"github.com/Dmitry-dms/mgui/render"
	"github.com/Dmitry-dms/mgui/styles"
	"github.com/go-gl/gl/v4.2-core/gl"
)

var (
	scenePath  = flag.String("scene", "", "scene JSON or legacy txt to play (empty = built-in demo)")
	assetsFlag = flag.String("assets", "", "asset root (default: engine/assets or <exe>/assets)")
	screenshot = flag.String("screenshot", "", "render a few frames, save a PNG and exit")
	frames     = flag.Int("frames", 90, "frames to render before the screenshot")
	width      = flag.Int("width", 1280, "window width")
	height     = flag.Int("height", 720, "window height")
	fontSize   = flag.Int("font-size", 16, "body font size in device pixels")
	monoSize   = flag.Int("mono-font-size", 16, "monospace font size in device pixels")
	uiScale    = flag.Float64("ui-scale", 1, "extra font scale multiplier (1 = follow the monitor DPI)")
)

func init() {
	runtime.LockOSThread()
}

func main() {
	flag.Parse()
	assetsDir := resolveAssetsDir(*assetsFlag)

	if err := platformglfw.Init(); err != nil {
		panic(err)
	}
	defer platformglfw.Terminate()

	win, err := platformglfw.NewWindow("MGUI Player", *width, *height)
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
	mgr, def, err := desktop.LoadFonts(front, baseScale*contentScale(), *fontSize, assetsDir)
	if err != nil {
		panic(err)
	}
	if !def.Texture.IsValid() {
		def.Texture = front.TextureFromImageCoverage(def.Image, render.FilterNearest)
	}
	uiCtx.SetFontManager(mgr)
	uiCtx.AddFont(def)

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

	store := assets.New(assetsDir, func(path string) (render.Texture, error) {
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
		// A trimmed build may only ship the demo textures.
		for _, asset := range demo.Assets() {
			if err := store.Load(asset.Key, asset.Path); err != nil {
				panic(err)
			}
		}
	}

	title := "Sunny Land"
	base := demo.NewSunnyLandWorld()
	if *scenePath != "" {
		loaded, err := scene.Load(*scenePath)
		if err != nil {
			panic(fmt.Sprintf("load %s: %v", *scenePath, err))
		}
		base = loaded
		title = filepath.Base(*scenePath)
	}

	tw, th := targetSize(base)
	target, err := render2d.NewTarget(tw, th)
	if err != nil {
		panic(err)
	}
	defer target.Dispose()

	gfx, err := render2d.NewRenderer()
	if err != nil {
		panic(err)
	}
	defer gfx.Dispose()

	var (
		runtimeWorld *scene.World
		camera       *render2d.Camera
		session      *game.Session
		paused       bool
	)
	restart := func() {
		runtimeWorld = base.Clone()
		camera = render2d.NewCamera()
		session = game.New(runtimeWorld, camera, tw, th)
		paused = false
	}
	restart()

	win.OnResize(func(w, h int) {
		gl.Viewport(0, 0, int32(w), int32(h))
		uiCtx.SetDisplaySize(float32(w), float32(h))
		uiCtx.CancelPointerDrag()
		applyScale()
	})
	win.OnContentScale(func(_, _ float32) { applyScale() })
	win.BindInput(uiCtx.GetIo())

	renderFrame := func() {
		gfx.Begin(target)
		gfx.Draw(runtimeWorld, camera, store)
		gfx.End()
	}

	rendered := 0
	application := &app.App{Window: win, UI: uiCtx}
	application.OnFrame = func(dt float32) {
		io := uiCtx.GetIo()
		if io.KeyPressedThisFrame {
			switch io.PressedKey {
			case ui.GuiKey_Escape:
				paused = !paused
			case ui.GuiKey_R:
				restart()
			case ui.GuiKey_Q:
				if io.IsKeyModPressed(ui.ModCtrl) {
					win.SetShouldClose(true)
				}
			}
		}

		if *screenshot != "" {
			// Fixed steps keep screenshots reproducible.
			dt = 1.0 / 60.0
		} else if dt > 0.05 {
			dt = 0.05
		}
		if !paused {
			session.Update(dt, gameInput(io))
		}

		gl.ClearColor(0.05, 0.06, 0.08, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT)
		renderFrame()
	}
	application.OnUI = func(c *ui.UiContext) {
		drawGameAndHUD(c, session, target, paused)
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

	win.SetTitle("MGUI Player - " + title)
	application.Run()
}

// resolveAssetsDir finds the asset root. In development it is engine/assets
// relative to the working directory; a distributed build keeps assets next to
// the executable.
func resolveAssetsDir(flagValue string) string {
	if flagValue != "" {
		return flagValue
	}
	candidates := []string{"engine/assets"}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, "engine", "assets"),
			filepath.Join(dir, "assets"))
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return "engine/assets"
}

// targetSize picks the camera window (1024x576, 1 world unit = 1 px). Levels
// smaller than the window shrink it so no empty space is shown.
func targetSize(world *scene.World) (int, int) {
	// The offscreen target is the camera window, not the level size: a wide
	// level must scroll instead of shrinking the player to fit the whole map.
	const w, h = 1024, 576
	if world == nil || world.Bounds.X() <= 0 || world.Bounds.Y() <= 0 {
		return w, h
	}
	// Keep small levels fully visible instead of showing empty space.
	bw := int(math.Round(float64(world.Bounds.X())))
	bh := int(math.Round(float64(world.Bounds.Y())))
	if bw < w {
		return bw, minInt(bh, h)
	}
	if bh < h {
		return w, bh
	}
	return w, h
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// gameInput maps keyboard state to the gameplay controls.
func gameInput(io *ui.Io) game.Input {
	if io == nil {
		return game.Input{}
	}
	var in game.Input
	if io.IsKeyPressed(ui.GuiKey_A) || io.IsKeyPressed(ui.GuiKey_LeftArrow) {
		in.Move--
	}
	if io.IsKeyPressed(ui.GuiKey_D) || io.IsKeyPressed(ui.GuiKey_RightArrow) {
		in.Move++
	}
	if io.IsKeyPressed(ui.GuiKey_S) || io.IsKeyPressed(ui.GuiKey_DownArrow) {
		in.MoveY--
		in.Crouch = true
	}
	if io.IsKeyPressed(ui.GuiKey_W) || io.IsKeyPressed(ui.GuiKey_UpArrow) {
		in.MoveY++
	}
	in.JumpHeld = io.IsKeyPressed(ui.GuiKey_Space) ||
		io.IsKeyPressed(ui.GuiKey_W) || io.IsKeyPressed(ui.GuiKey_UpArrow)
	if io.KeyPressedThisFrame {
		switch io.PressedKey {
		case ui.GuiKey_Space, ui.GuiKey_W, ui.GuiKey_UpArrow:
			in.Jump = true
		}
	}
	return in
}

// drawGameAndHUD shows the offscreen frame full-window and paints the HUD in
// screen space above it.
func drawGameAndHUD(c *ui.UiContext, session *game.Session, target *render2d.Target, paused bool) {
	if target == nil {
		return
	}
	disp := c.GetIo().DisplaySize
	if disp.X <= 0 || disp.Y <= 0 {
		return
	}
	c.GlobalWidgetSpace("game-view", 0, 0, disp.X, disp.Y, ui.Resizable|ui.IgnoreClipping, func() {
		c.ImageAspect("game-image", disp.X, disp.Y, target.Texture())
	})

	score := 0
	coins := 0
	deaths := 0
	health, maxHealth := 0, 0
	won := false
	if session != nil {
		score = session.Score
		coins = session.Coins
		deaths = session.Deaths
		health = session.Health
		maxHealth = session.MaxHealth
		won = session.Won
	}
	status := fmt.Sprintf("Score %d", score)
	if coins > 0 {
		status = fmt.Sprintf("Score %d/%d", score, coins)
	}
	status += fmt.Sprintf("    HP %d/%d    Deaths %d", health, maxHealth, deaths)
	if won {
		status += "    LEVEL COMPLETE"
	}

	const margin = 16
	statusW, _ := c.MeasureText(status)
	panelW := statusW + 24
	c.OverlayRect("hud-bg", margin-8, margin-6, panelW, c.ControlHeight()+8, [4]float32{0, 0, 0, 0.72})
	c.GlobalWidgetSpace("hud-status", margin, margin, panelW-16, c.ControlHeight(),
		ui.Resizable|ui.IgnoreClipping, func() {
			c.Text("hud-status-text", status, ui.DefaultTextFlag)
		})

	hint := "A/D move    Space jump    W/Up climb    S/Down crouch    R restart    Esc pause    Ctrl+Q quit"
	hintW, _ := c.MeasureText(hint)
	hx := disp.X - hintW - margin
	if hx > margin+panelW+margin {
		c.OverlayRect("hud-hint-bg", hx-8, margin-6, hintW+16, c.ControlHeight()+8, [4]float32{0, 0, 0, 0.72})
		c.GlobalWidgetSpace("hud-hint", hx, margin, hintW+4, c.ControlHeight(),
			ui.Resizable|ui.IgnoreClipping, func() {
				c.Text("hud-hint-text", hint, ui.DefaultTextFlag)
			})
	}

	if paused {
		c.OverlayRect("hud-pause-bg", 0, 0, disp.X, disp.Y, [4]float32{0, 0, 0, 0.45})
		msg := "PAUSED - Esc to resume"
		w, _ := c.MeasureText(msg)
		c.GlobalWidgetSpace("hud-pause", (disp.X-w)/2, disp.Y/2-c.ControlHeight()/2,
			w+8, c.ControlHeight(), ui.Resizable|ui.IgnoreClipping, func() {
				c.Text("hud-pause-text", msg, ui.DefaultTextFlag)
			})
	}
}
