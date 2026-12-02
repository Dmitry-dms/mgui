package editor

import (
	"testing"

	"github.com/Dmitry-dms/mgui/engine/assets"
	"github.com/Dmitry-dms/mgui/engine/render2d"
	"github.com/Dmitry-dms/mgui/engine/scene"
	"github.com/Dmitry-dms/mgui/render"
	"github.com/Dmitry-dms/mgui/uitest"
)

func TestAssetsPanelPlacesGridBelowTools(t *testing.T) {
	h, err := uitest.New(1600, 900)
	if err != nil {
		t.Skip(err)
	}
	store := assets.New("assets", func(string) (render.Texture, error) {
		return render.NewTexture(1, 1, 1, [4]float32{0, 0, 1, 1}), nil
	})
	for _, key := range []string{"blend1", "blend2", "goomba", "mario"} {
		if err := store.Load(key, key+".png"); err != nil {
			t.Fatal(err)
		}
	}
	e := New(scene.NewWorld(), store, nil, render2d.NewCamera(), nil)
	e.SetupWindows(h.Ctx)
	h.Frame(e.drawAssets)

	rescan, ok := h.Ctx.GetWidget("assets-rescan")
	if !ok {
		t.Fatal("rescan button was not created")
	}
	first, ok := h.Ctx.GetWidget("asset-blend1")
	if !ok {
		t.Fatal("first asset was not created")
	}
	last, ok := h.Ctx.GetWidget("asset-mario")
	if !ok {
		t.Fatal("last asset was not created")
	}

	rb := rescan.BoundingBox()
	fb := first.BoundingBox()
	lb := last.BoundingBox()
	if fb[1] < rb[1]+rb[3] {
		t.Fatalf("asset grid overlaps the tools row: tools=%v first=%v", rb, fb)
	}
	if lb[1] <= fb[1] {
		t.Fatalf("assets did not wrap to a new row: first=%v last=%v", fb, lb)
	}
	if lb[0] != fb[0] {
		t.Fatalf("wrapped asset must start at the first column: first=%v last=%v", fb, lb)
	}
}

func TestAssetsFilterAndSelection(t *testing.T) {
	h, err := uitest.New(1600, 900)
	if err != nil {
		t.Skip(err)
	}
	store := assets.New("assets", func(string) (render.Texture, error) {
		return render.NewTexture(1, 32, 16, [4]float32{0, 0, 1, 1}), nil
	})
	for _, key := range []string{"goomba", "mario", "sl_player"} {
		if err := store.Load(key, key+".png"); err != nil {
			t.Fatal(err)
		}
	}
	e := New(scene.NewWorld(), store, nil, render2d.NewCamera(), nil)
	e.SetupWindows(h.Ctx)
	e.assetFilter = "MAR"
	e.assetSelection = "mario"
	h.Frame(e.drawAssets)

	if _, ok := h.Ctx.GetWidget("assets-filter"); !ok {
		t.Fatal("asset filter field is missing")
	}
	if _, ok := h.Ctx.GetWidget("asset-mario"); !ok {
		t.Fatal("filtered asset is missing")
	}
	if _, ok := h.Ctx.GetWidget("asset-goomba"); ok {
		t.Fatal("filter did not hide goomba")
	}
	for _, id := range []string{"assets-selected", "assets-selected-info", "assets-spawn"} {
		if _, ok := h.Ctx.GetWidget(id); !ok {
			t.Fatalf("selected asset widget %q is missing", id)
		}
	}
}
