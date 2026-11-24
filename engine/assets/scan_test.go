package assets

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Dmitry-dms/mgui/render"
)

func TestLoadDirScansImages(t *testing.T) {
	dir := t.TempDir()
	images := filepath.Join(dir, "images")
	if err := os.MkdirAll(filepath.Join(images, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.png", "sub/b.PNG", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(images, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	store := New(dir, func(string) (render.Texture, error) {
		return render.NewTexture(1, 1, 1, [4]float32{0, 0, 1, 1}), nil
	})
	n, err := store.LoadDir("images")
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("loaded = %d, want 2", n)
	}
	keys := store.Keys()
	if len(keys) != 2 || keys[0] != "a" || keys[1] != "b" {
		t.Fatalf("keys = %v", keys)
	}
}

func TestLoadDirMissingFolder(t *testing.T) {
	store := New(t.TempDir(), func(string) (render.Texture, error) {
		return render.Texture{}, nil
	})
	if _, err := store.LoadDir("missing"); err == nil {
		t.Fatal("expected an error for a missing folder")
	}
}
