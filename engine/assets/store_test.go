package assets

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Dmitry-dms/mgui/render"
)

func TestStoreLoadsAndReturnsTextures(t *testing.T) {
	var loaded string
	store := New("root", func(path string) (render.Texture, error) {
		loaded = path
		return render.NewTexture(7, 16, 8, [4]float32{0, 0, 1, 1}), nil
	})

	if err := store.Load("hero", "images/hero.png"); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(loaded, filepath.Join("images", "hero.png")) {
		t.Fatalf("loader path = %q", loaded)
	}
	tex, ok := store.Get("hero")
	if !ok || tex.TextureID() != 7 || tex.Width() != 16 {
		t.Fatalf("texture = %+v, ok=%v", tex, ok)
	}
	if _, ok := store.Get("missing"); ok {
		t.Fatal("missing key must not resolve")
	}
	if keys := store.Keys(); len(keys) != 1 || keys[0] != "hero" {
		t.Fatalf("keys = %v", keys)
	}
}

func TestStoreWithoutLoader(t *testing.T) {
	store := New("root", nil)
	if err := store.Load("x", "x.png"); err == nil {
		t.Fatal("expected an error without a loader")
	}
}
