package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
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
	"github.com/go-gl/gl/v4.2-core/gl"
	"github.com/go-gl/mathgl/mgl32"
)

var (
	screenshot = flag.String("screenshot", "", "render a few frames, save a PNG and exit")
	frames     = flag.Int("frames", 5, "frames to render before the screenshot")
	width      = flag.Int("width", 1600, "window width")
	height     = flag.Int("height", 900, "window height")
	play       = flag.Bool("play", false, "start in play mode")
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

	uiCtx := ui.NewContext(front)
	font, err := loadFont()
	if err != nil {
		panic(err)
	}
	font.Texture = front.TextureFromImage(font.Image, render.ColorSpaceLinear)
	uiCtx.AddFont(font)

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
	} {
		if err := store.Load(asset.key, asset.path); err != nil {
			panic(err)
		}
	}

	world := scene.NewWorld()
	world.SetBounds(800, 450)
	obj := scene.NewGameObject("Mario", mgl32.Vec2{100, 100}, mgl32.Vec2{128, 128})
	obj.Sprite = scene.NewSprite("mario")
	obj.Velocity = mgl32.Vec2{80, 60}
	obj.Solid = true
	world.Add(obj)

	goomba := scene.NewGameObject("Goomba", mgl32.Vec2{320, 150}, mgl32.Vec2{96, 96})
	goomba.Sprite = scene.NewSprite("goomba")
	goomba.Velocity = mgl32.Vec2{-60, 40}
	goomba.Solid = true
	world.Add(goomba)

	// A group shows the hierarchy: moving it moves both actors.
	actors := scene.NewGameObject("Actors", mgl32.Vec2{80, 80}, mgl32.Vec2{400, 250})
	world.Add(actors)
	world.SetParent(obj, actors)
	world.SetParent(goomba, actors)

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
	})
	win.BindInput(uiCtx.GetIo())
	win.OnKey(func(key ui.GuiKey, pressed bool) {
		if pressed && key == ui.GuiKey_Escape {
			win.SetShouldClose(true)
		}
	})

	rendered := 0
	application := &app.App{Window: win, UI: uiCtx}
	application.OnFrame = func(dt float32) {
		gl.ClearColor(0.05, 0.06, 0.08, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT)

		ed.Update(dt)
		ed.RenderGame()
	}
	application.OnUI = ed.DrawUI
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

func loadFont() (*fonts.Font, error) {
	candidates := []string{
		"C:/Windows/Fonts/times.ttf",
		"C:/Windows/Fonts/arial.ttf",
		"engine/assets/fonts/sans.ttf",
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return fonts.NewFont(path, 17, 157, 32, 256), nil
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
