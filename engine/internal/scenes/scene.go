package scenes

import (
	"github.com/Dmitry-dms/mgui/engine/internal/components"
	"github.com/Dmitry-dms/mgui/engine/pkg/gogl"
)

// type Scene struct {
// 	renderer renderers.Renderer
// }

type Scene interface {
	Init()
	Start()
	Destroy()
	Update(dt float32)
	AddGameObjectToScene(obj *components.GameObject)
	GetCamera() *gogl.Camera
	Render()
	Load()
}


