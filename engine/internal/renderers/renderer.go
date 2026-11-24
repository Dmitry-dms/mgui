package renderers

import (
	"sort"
	"sync"

	"github.com/Dmitry-dms/mgui/engine/internal/components"
	"github.com/Dmitry-dms/mgui/engine/pkg/gogl"
)

// SceneRenderer is responsible for drawing all game objects of a scene.
type SceneRenderer interface {
	Update(dt float32)
	Render(camera *gogl.Camera)
	AddGameObj(obj *components.GameObject)
}

type Renderer struct {
	maxBatchSize     int
	gameObjetcsCount uint
	batches          []*RenderBatch
	wg               *sync.WaitGroup
}

func NewRenderer(maxBatchSize int) *Renderer {
	r := Renderer{
		maxBatchSize: maxBatchSize,
		batches:      make([]*RenderBatch, 0, 1000),
		wg:           &sync.WaitGroup{},
	}
	return &r
}

func (r *Renderer) Render(camera *gogl.Camera) {
	for _, b := range r.batches {
		b.Render(camera)
	}
}
func (r *Renderer) Update(dt float32) {
	for _, b := range r.batches {
		r.wg.Add(1)
		go b.Update(dt, r.wg)
	}
	r.wg.Wait()
}

func (r *Renderer) AddGameObj(obj *components.GameObject) {
	added := false
	tex := obj.Spr.GetTexture()
	for _, b := range r.batches {
		if b.hasRoom && (b.GetZIndex() == obj.GetZIndex()) {
			if tex == nil || (b.HasTexture(tex) || b.HasTextureRoom()) {
				b.AddGameObject(obj)
				return
			}
		}
	}

	if !added {
		newBatch := NewRenderBatch(r.maxBatchSize, obj.GetZIndex())
		newBatch.Start()
		r.batches = append(r.batches, newBatch)
		newBatch.AddGameObject(obj)
		sort.Slice(r.batches, func(i, j int) bool {
			return r.batches[i].GetZIndex() < r.batches[j].GetZIndex()
		})
	}

}
