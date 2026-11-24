// Package editor implements the MGUI-based editor panels on top of the engine
// scene, assets and render2d packages. It knows nothing about imgui or GLFW.
package editor

import (
	"fmt"

	ui "github.com/Dmitry-dms/mgui"
	"github.com/Dmitry-dms/mgui/engine/assets"
	"github.com/Dmitry-dms/mgui/engine/render2d"
	"github.com/Dmitry-dms/mgui/engine/scene"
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

// RenderGame draws the world into the offscreen target.
func (e *Editor) RenderGame() {
	e.Renderer.Begin(e.Target)
	e.Renderer.Draw(e.World, e.Camera, e.Store)
	e.Renderer.End()
}

// Update advances the simulation when Play is active.
func (e *Editor) Update(dt float32) {
	if !e.Playing {
		return
	}
	e.Frames++
	e.World.Update(dt)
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
			if c.TextButton("pause", "Pause") {
				e.Playing = false
			}
		} else if c.TextButton("play", "Play") {
			e.Playing = true
		}
		if c.TextButton("step", "Step") {
			e.Playing = false
			e.World.Update(1.0 / 60.0)
			e.Frames++
		}
		c.Text("mode", fmt.Sprintf("Play: %v   frames: %d", e.Playing, e.Frames), ui.DefaultTextFlag)
	})
	c.EndWindow()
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
	if c.Image("viewport-image", 800, 450, e.Target.Texture()) {
		if w, ok := c.GetWidget("viewport-image"); ok {
			b := w.BoundingBox()
			mx := c.GetIo().MousePos.X - b[0]
			my := 450 - (c.GetIo().MousePos.Y - b[1])
			e.selectAt(mx, my)
		}
	}
	c.EndWindow()
}

func (e *Editor) selectAt(x, y float32) {
	var best *scene.GameObject
	bestZ := -1 << 31
	for _, obj := range e.World.Objects() {
		if obj.Sprite == nil {
			continue
		}
		p := obj.Transform.Position
		s := obj.Transform.Scale
		if x >= p.X() && x <= p.X()+s.X() && y >= p.Y() && y <= p.Y()+s.Y() {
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
				e.spawn(key)
			}
		}
	})
	c.EndWindow()
}

func (e *Editor) spawn(key string) {
	name := key
	obj := scene.NewGameObject(name, mgl32.Vec2{160, 160}, mgl32.Vec2{128, 128})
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
	c.Slider("pos-x", &obj.Transform.Position[0], 0, 800)
	c.Slider("pos-y", &obj.Transform.Position[1], 0, 450)
	c.Text("inspector-scale", "Scale", ui.DefaultTextFlag)
	c.Slider("scale-x", &obj.Transform.Scale[0], 1, 300)
	c.Slider("scale-y", &obj.Transform.Scale[1], 1, 300)

	if obj.Sprite != nil {
		c.Text("inspector-color", "Color", ui.DefaultTextFlag)
		c.Slider("color-r", &obj.Sprite.Color[0], 0, 1)
		c.Slider("color-g", &obj.Sprite.Color[1], 0, 1)
		c.Slider("color-b", &obj.Sprite.Color[2], 0, 1)
		c.Slider("color-a", &obj.Sprite.Color[3], 0, 1)
		z := float32(obj.Sprite.Z)
		c.Text("inspector-z", "Z index", ui.DefaultTextFlag)
		c.Slider("z-index", &z, 0, 10)
		obj.Sprite.Z = int(z)
	}
	c.EndWindow()
}
