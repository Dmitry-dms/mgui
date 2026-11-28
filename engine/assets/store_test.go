package assets

import (
	"os"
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

func TestStoreLoadsAbsoluteFile(t *testing.T) {
	var loaded string
	store := New("root", func(path string) (render.Texture, error) {
		loaded = path
		return render.NewTexture(9, 32, 16, [4]float32{0, 0, 1, 1}), nil
	})
	path := filepath.Join("other", "tiles.png")
	if err := store.LoadFile("tiles", path); err != nil {
		t.Fatal(err)
	}
	if loaded != path {
		t.Fatalf("loader path = %q, want %q", loaded, path)
	}
	tex, ok := store.Get("tiles")
	if !ok || tex.Width() != 32 || tex.Height() != 16 {
		t.Fatalf("texture = %+v, ok=%v", tex, ok)
	}
}

func TestStoreImportsFile(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(t.TempDir(), "tile.png")
	if err := os.WriteFile(src, []byte("tiles"), 0o644); err != nil {
		t.Fatal(err)
	}
	var loaded string
	store := New(root, func(path string) (render.Texture, error) {
		loaded = path
		return render.NewTexture(9, 32, 16, [4]float32{0, 0, 1, 1}), nil
	})
	if err := store.ImportFile("tile", src, "images"); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "images", "tile.png")
	if loaded != want {
		t.Fatalf("loader path = %q, want %q", loaded, want)
	}
	if data, err := os.ReadFile(want); err != nil || string(data) != "tiles" {
		t.Fatalf("copied file = %q, err %v", data, err)
	}
	if _, ok := store.Get("tile"); !ok {
		t.Fatal("imported key is missing")
	}
	// Importing the same file again is a no-op copy and still loads.
	if err := store.ImportFile("tile", want, "images"); err != nil {
		t.Fatal(err)
	}
}

func TestStoreWithoutLoader(t *testing.T) {
	store := New("root", nil)
	if err := store.Load("x", "x.png"); err == nil {
		t.Fatal("expected an error without a loader")
	}
}
