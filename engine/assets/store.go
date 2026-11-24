// Package assets loads game resources and keeps them addressable by key.
// It is backend-agnostic: the caller provides a texture loader.
package assets

import (
	"fmt"
	"path/filepath"
	"sort"
	"sync"

	"github.com/Dmitry-dms/mgui/render"
)

// TextureLoader uploads an image file and returns a renderer texture handle.
type TextureLoader func(path string) (render.Texture, error)

// Source is the read-only texture lookup used by renderers. Store implements
// it; tests and headless renderers can provide their own implementation.
type Source interface {
	Get(key string) (render.Texture, bool)
}

// Store maps logical keys to loaded textures.
type Store struct {
	root   string
	load   TextureLoader
	mu     sync.RWMutex
	images map[string]render.Texture
}

// New creates a store rooted at dir.
func New(dir string, load TextureLoader) *Store {
	return &Store{
		root:   dir,
		load:   load,
		images: make(map[string]render.Texture),
	}
}

// Load resolves relPath against the asset root, uploads it and stores it under key.
func (s *Store) Load(key, relPath string) error {
	if s.load == nil {
		return fmt.Errorf("assets: no texture loader configured")
	}
	tex, err := s.load(filepath.Join(s.root, filepath.FromSlash(relPath)))
	if err != nil {
		return fmt.Errorf("assets: load %q: %w", relPath, err)
	}
	s.mu.Lock()
	s.images[key] = tex
	s.mu.Unlock()
	return nil
}

// Get returns the texture stored under key.
func (s *Store) Get(key string) (render.Texture, bool) {
	s.mu.RLock()
	tex, ok := s.images[key]
	s.mu.RUnlock()
	return tex, ok
}

// Keys returns the loaded asset keys in sorted order.
func (s *Store) Keys() []string {
	s.mu.RLock()
	keys := make([]string, 0, len(s.images))
	for key := range s.images {
		keys = append(keys, key)
	}
	s.mu.RUnlock()
	sort.Strings(keys)
	return keys
}
