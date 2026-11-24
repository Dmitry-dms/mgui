// Package editor implements the MGUI-based editor panels on top of the engine
// scene, assets and render2d packages. It knows nothing about imgui or GLFW.
package editor

import (
	"fmt"

	ui "github.com/Dmitry-dms/mgui"
	"github.com/Dmitry-dms/mgui/engine/assets"
	"github.com/Dmitry-dms/mgui/engine/render2d"
	"github.com/Dmitry-dms/mgui/engine/scene"
	"github.com/Dmitry-dms/mgui/utils"
	"github.com/Dmitry-dms/mgui/widgets"
	"github.com/go-gl/mathgl/mgl32"
)

// Editor holds editor-only state: selection, play mode and panel visibility.
type Editor struct {
	World    *scene.World
	Store    *assets.Store
	Target   *render2d.Target
	Camera   *render2d.Camera
	Renderer *render2d.Renderer

	Selected *scene.GameObject
	Playing  bool
	Frames   int
	// Runtime is a snapshot used by Play/Step. nil means the editor world.
	Runtime *scene.World

	dragAsset    string
	dragStart    mgl32.Vec2
	viewportRect [4]float32

	openToolbar   bool
	openHierarchy bool
	openViewport  bool
	openInspector bool
	openAssets    bool
}

// New creates an editor around an existing world and renderer.
func New(world *scene.World, store *assets.Store, target *render2d.Target, camera *render2d.Camera, renderer *render2d.Renderer) *Editor {
	return &Editor{
		World:         world,
		Store:         store,
		Target:        target,
		Camera:        camera,
		Renderer:      renderer,
		openToolbar:   true,
		openHierarchy: true,
		openViewport:  true,
		openInspector: true,
		openAssets:    true,
	}
}

// SetupWindows places the panels once, before the first frame.
func (e *Editor) SetupWindows(c *ui.UiContext) {
	c.SetWindowPosition("Toolbar", 20, 20)
	c.SetWindowSize("Toolbar", 1560, 84)
	c.SetWindowPosition("Hierarchy", 20, 88)
	c.SetWindowSize("Hierarchy", 300, 500)
	c.SetWindowPosition("Assets", 20, 600)
	c.SetWindowSize("Assets", 300, 260)
	c.SetWindowPosition("Viewport", 332, 88)
	c.SetWindowSize("Viewport", 840, 620)
	c.SetWindowPosition("Inspector", 1184, 88)
	c.SetWindowSize("Inspector", 396, 772)
}

// RenderGame draws the active world (editor world or runtime snapshot).
func (e *Editor) RenderGame() {
	e.Renderer.Begin(e.Target)
	e.Renderer.Draw(e.activeWorld(), e.Camera, e.Store)
	e.Renderer.End()
}

// Update advances the runtime snapshot when Play is active.
func (e *Editor) Update(dt float32) {
	if !e.Playing || e.Runtime == nil {
		return
	}
	e.Frames++
	e.Runtime.Update(dt)
}

func (e *Editor) activeWorld() *scene.World {
	if e.Runtime != nil {
		return e.Runtime
	}
	return e.World
}

func (e *Editor) startPlay() {
	e.Runtime = e.World.Clone()
	e.Playing = true
	e.Frames = 0
}

// SetPlaying switches between the editor world and a fresh runtime snapshot.
func (e *Editor) SetPlaying(playing bool) {
	if playing {
		e.startPlay()
		return
	}
	e.stopPlay()
}

func (e *Editor) stopPlay() {
	e.Playing = false
	e.Runtime = nil
}

func (e *Editor) step() {
	e.Playing = false
	if e.Runtime == nil {
		e.Runtime = e.World.Clone()
	}
	e.Runtime.Update(1.0 / 60.0)
	e.Frames++
}

// DrawUI renders all editor panels for the current frame.
func (e *Editor) DrawUI(c *ui.UiContext) {
	e.drawToolbar(c)
	e.drawHierarchy(c)
	e.drawViewport(c)
	e.drawAssets(c)
	e.drawInspector(c)
}

func (e *Editor) drawToolbar(c *ui.UiContext) {
	c.BeginWindow("Toolbar", &e.openToolbar)
	c.Row("toolbar-row", widgets.NoAlign, func() {
		if e.Playing {
			if actionButton(c, "pause", "Pause") {
				e.stopPlay()
			}
		} else if actionButton(c, "play", "Play") {
			e.startPlay()
		}
		if actionButton(c, "step", "Step") {
			e.step()
		}
		if actionButton(c, "reset", "Reset") {
			e.stopPlay()
			e.Frames = 0
		}
		state := "editor"
		if e.Playing {
			state = "play"
		} else if e.Runtime != nil {
			state = "step preview"
		}
		c.Text("mode", fmt.Sprintf("%s   frames: %d   zoom: %.2f", state, e.Frames, e.Camera.Zoom), ui.DefaultTextFlag)
	}, ui.RowGap(8))
	c.EndWindow()
}

// actionButton draws a fixed-size toolbar button with a centered label.
func actionButton(c *ui.UiContext, id, label string) bool {
	return c.Button(id, ui.Label(label), ui.Size(96, 38))
}

func (e *Editor) drawHierarchy(c *ui.UiContext) {
	c.BeginWindow("Hierarchy", &e.openHierarchy)
	c.Text("hierarchy-title", "Scene objects", ui.DefaultTextFlag)
	for _, obj := range e.World.Objects() {
		label := fmt.Sprintf("%s #%d", obj.Name, obj.ID)
		if c.Button(fmt.Sprintf("hierarchy-%d", obj.ID), ui.Label(label), ui.Size(260, 30)) {
			e.Selected = obj
		}
	}
	c.EndWindow()
}

func (e *Editor) drawViewport(c *ui.UiContext) {
	c.BeginWindow("Viewport", &e.openViewport)
	c.Text("viewport-title", "Game view", ui.DefaultTextFlag)

	_, _, bw, bh := c.ContentRect()
	if bw <= 0 || bh <= 0 {
		c.EndWindow()
		return
	}

	clicked := c.ImageAspect("viewport-image", bw, bh, e.Target.Texture())
	if w, ok := c.GetWidget("viewport-image"); ok {
		b := w.BoundingBox()
		c.BlockWindowDrag(b[0], b[1], b[2], b[3])

		tw, th := e.Target.Size()
		fw, fh := utils.FitSize(b[2], b[3], float32(tw), float32(th))
		e.viewportRect = [4]float32{
			b[0] + (b[2]-fw)/2,
			b[1] + (b[3]-fh)/2,
			fw, fh,
		}
	}

	io := c.GetIo()
	if e.viewportRect[2] > 0 && e.viewportRect[3] > 0 && pointIn(e.viewportRect, io.MousePos.X, io.MousePos.Y) {
		tw, th := e.Target.Size()
		sx := float32(tw) / e.viewportRect[2]
		sy := float32(th) / e.viewportRect[3]

		if io.MouseDown[1] || io.MouseDown[2] {
			e.Camera.Pan(io.MouseDelta.X*sx, io.MouseDelta.Y*sy)
		}
		if io.ScrollY != 0 {
			mx := (io.MousePos.X - e.viewportRect[0]) * sx
			my := (io.MousePos.Y - e.viewportRect[1]) * sy
			e.Camera.ZoomAt(mx, my, tw, th, 1+float32(io.ScrollY)*0.1)
		}
		if clicked && e.Runtime == nil {
			mx := (io.MousePos.X - e.viewportRect[0]) * sx
			my := (io.MousePos.Y - e.viewportRect[1]) * sy
			e.selectAt(e.Camera.ScreenToWorld(mx, my, tw, th))
		}
	}
	c.EndWindow()
}

func pointIn(r [4]float32, x, y float32) bool {
	return x >= r[0] && x <= r[0]+r[2] && y >= r[1] && y <= r[1]+r[3]
}

func (e *Editor) selectAt(world mgl32.Vec2) {
	var best *scene.GameObject
	bestZ := -1 << 31
	for _, obj := range e.World.Objects() {
		if obj.Sprite == nil {
			continue
		}
		p := obj.Transform.Position
		s := obj.Transform.Scale
		if world.X() >= p.X() && world.X() <= p.X()+s.X() && world.Y() >= p.Y() && world.Y() <= p.Y()+s.Y() {
			if obj.Sprite.Z >= bestZ {
				best = obj
				bestZ = obj.Sprite.Z
			}
		}
	}
	e.Selected = best
}

func (e *Editor) drawAssets(c *ui.UiContext) {
	c.BeginWindow("Assets", &e.openAssets)
	c.Text("assets-title", "Assets", ui.DefaultTextFlag)
	c.Row("assets-row", widgets.NoAlign, func() {
		for _, key := range e.Store.Keys() {
			tex, ok := e.Store.Get(key)
			if !ok {
				continue
			}
			if c.Image("asset-"+key, 64, 64, tex) {
				e.dragAsset = key
				e.dragStart = mgl32.Vec2{c.GetIo().MousePos.X, c.GetIo().MousePos.Y}
				e.Selected = nil
			}
			if w, ok := c.GetWidget("asset-" + key); ok {
				b := w.BoundingBox()
				c.BlockWindowDrag(b[0], b[1], b[2], b[3])
			}
		}
	})

	io := c.GetIo()
	if e.dragAsset != "" && io.MouseReleased[0] {
		key := e.dragAsset
		e.dragAsset = ""
		moved := e.dragStart.Sub(mgl32.Vec2{io.MousePos.X, io.MousePos.Y}).LenSqr() > 25
		if e.viewportRect[2] > 0 && pointIn(e.viewportRect, io.MousePos.X, io.MousePos.Y) {
			tw, th := e.Target.Size()
			sx := float32(tw) / e.viewportRect[2]
			sy := float32(th) / e.viewportRect[3]
			mx := (io.MousePos.X - e.viewportRect[0]) * sx
			my := (io.MousePos.Y - e.viewportRect[1]) * sy
			e.spawnAt(key, e.Camera.ScreenToWorld(mx, my, tw, th))
		} else if !moved {
			e.spawn(key)
		}
	}
	c.EndWindow()
}

func (e *Editor) spawn(key string) {
	e.spawnAt(key, mgl32.Vec2{160, 160})
}

func (e *Editor) spawnAt(key string, position mgl32.Vec2) {
	obj := scene.NewGameObject(key, position, mgl32.Vec2{128, 128})
	obj.Sprite = scene.NewSprite(key)
	obj.Velocity = mgl32.Vec2{80, 60}
	e.World.Add(obj)
	e.Selected = obj
}

func (e *Editor) drawInspector(c *ui.UiContext) {
	c.BeginWindow("Inspector", &e.openInspector)
	obj := e.Selected
	if obj == nil {
		c.Text("inspector-empty", "Select an object", ui.DefaultTextFlag)
		c.EndWindow()
		return
	}

	c.Text("inspector-name", obj.Name, ui.DefaultTextFlag)
	c.Text("inspector-pos", "Position", ui.DefaultTextFlag)
	c.DragFloat2("pos", &obj.Transform.Position[0], &obj.Transform.Position[1], 1, 0, 800)
	c.Text("inspector-scale", "Scale", ui.DefaultTextFlag)
	c.DragFloat2("scale", &obj.Transform.Scale[0], &obj.Transform.Scale[1], 1, 1, 300)

	if obj.Sprite != nil {
		c.Text("inspector-color", "Color", ui.DefaultTextFlag)
		c.ColorEdit4("color", &obj.Sprite.Color[0], &obj.Sprite.Color[1], &obj.Sprite.Color[2], &obj.Sprite.Color[3])
		z := float32(obj.Sprite.Z)
		c.Text("inspector-z", "Z index", ui.DefaultTextFlag)
		c.DragFloat("z-index", &z, 0.1, 0, 10)
		obj.Sprite.Z = int(z)
	}
	c.EndWindow()
}
