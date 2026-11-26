package fonts

import (
	"fmt"
	"image"
	"math"

	"github.com/Dmitry-dms/mgui/render"
	"golang.org/x/image/font"
)

// Uploader uploads a rasterized atlas to the GPU and returns a texture handle.
type Uploader func(img *image.RGBA, filter render.TextureFilter) render.Texture

type managerKey struct {
	family string
	weight Weight
	sizePx int
}

// Manager caches font atlases by family, weight and pixel size so the same
// face can be used at several sizes without re-rasterizing it every frame.
type Manager struct {
	paths     map[string]string // family + "\x00" + weight -> path
	mono      map[string]bool   // families that advance by one cell
	fallbacks []string
	cache     map[managerKey]*Font
	upload    Uploader
	runes     []rune
	hinting   font.Hinting
	padding   int
	filter    render.TextureFilter
	scale     float32
}

// NewManager creates a manager with UI defaults: full hinting, 1 px padding,
// NEAREST sampling and the default Unicode set.
func NewManager() *Manager {
	return &Manager{
		paths:   make(map[string]string),
		mono:    map[string]bool{"mono": true},
		cache:   make(map[managerKey]*Font),
		runes:   DefaultRunes(),
		hinting: font.HintingFull,
		padding: 1,
		filter:  render.FilterNearest,
		scale:   1,
	}
}

// Register maps a family and weight to a font file.
func (m *Manager) Register(family string, weight Weight, path string) {
	if m == nil || path == "" {
		return
	}
	m.paths[managerPathKey(family, weight)] = path
}

// SetFallbacks sets the family order used when the requested family is not
// registered.
func (m *Manager) SetFallbacks(families ...string) {
	if m == nil {
		return
	}
	m.fallbacks = append(m.fallbacks[:0], families...)
}

// SetMonoFamily marks a family as monospace. Every glyph is then advanced by
// one whole cell width, which keeps columns and the caret aligned.
func (m *Manager) SetMonoFamily(family string) {
	if m == nil || family == "" {
		return
	}
	if m.mono == nil {
		m.mono = make(map[string]bool)
	}
	m.mono[family] = true
	m.cache = make(map[managerKey]*Font)
}

// SetUploader installs the GPU upload hook. Without it fonts have no texture.
func (m *Manager) SetUploader(upload Uploader) {
	if m == nil {
		return
	}
	m.upload = upload
}

// SetRunes overrides the pre-rasterized rune set for new fonts.
func (m *Manager) SetRunes(runes []rune) {
	if m == nil || len(runes) == 0 {
		return
	}
	m.runes = runes
	m.cache = make(map[managerKey]*Font)
}

// SetHinting sets the hinting mode for new fonts.
func (m *Manager) SetHinting(hinting font.Hinting) {
	if m == nil {
		return
	}
	m.hinting = hinting
	m.cache = make(map[managerKey]*Font)
}

// SetPadding sets the atlas padding for new fonts.
func (m *Manager) SetPadding(padding int) {
	if m == nil {
		return
	}
	if padding < 0 {
		padding = 0
	}
	m.padding = padding
	m.cache = make(map[managerKey]*Font)
}

// SetFilter sets the sampler for new font textures.
func (m *Manager) SetFilter(filter render.TextureFilter) {
	if m == nil {
		return
	}
	m.filter = filter
	m.cache = make(map[managerKey]*Font)
}

// SetScale makes logical sizes scale by a DPI factor. Sizes are rounded to
// whole device pixels, which keeps the atlas 1:1 on HiDPI displays.
func (m *Manager) SetScale(scale float32) {
	if m == nil || scale <= 0 {
		return
	}
	m.scale = scale
	m.cache = make(map[managerKey]*Font)
}

// Scale returns the current logical-to-device pixel factor.
func (m *Manager) Scale() float32 {
	if m == nil || m.scale <= 0 {
		return 1
	}
	return m.scale
}

func (m *Manager) pixelSize(sizePx int) int {
	if sizePx <= 0 {
		sizePx = 16
	}
	return int(math.Max(1, math.Round(float64(sizePx)*float64(m.Scale()))))
}

// Font returns a cached font or nil when no file for the family can be loaded.
func (m *Manager) Font(family string, weight Weight, sizePx int) *Font {
	f, _ := m.Load(family, weight, sizePx)
	return f
}

// Load returns a cached font, loading it on first use. The returned font has
// its fallback chain attached, so missing runes can come from another family.
func (m *Manager) Load(family string, weight Weight, sizePx int) (*Font, error) {
	if m == nil {
		return nil, fmt.Errorf("fonts: nil manager")
	}
	size := m.pixelSize(sizePx)
	key := managerKey{family, weight, size}
	if f, ok := m.cache[key]; ok {
		m.attachFallbacks(f, family, size)
		return f, nil
	}

	var lastErr error
	for _, candidate := range m.candidates(family, weight) {
		candKey := managerKey{candidate.family, candidate.weight, size}
		if f, ok := m.cache[candKey]; ok {
			m.attachFallbacks(f, candidate.family, size)
			m.cache[key] = f
			return f, nil
		}
		f, err := m.loadAtlas(candidate, size)
		if err != nil {
			lastErr = err
			continue
		}
		if f == nil {
			continue
		}
		m.attachFallbacks(f, candidate.family, size)
		m.cache[candKey] = f
		m.cache[key] = f
		return f, nil
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("fonts: no %s/%s font registered", family, weight)
}

// loadAtlas rasterizes and uploads one family/weight, without fallbacks.
func (m *Manager) loadAtlas(candidate fontCandidate, size int) (*Font, error) {
	path := m.paths[managerPathKey(candidate.family, candidate.weight)]
	if path == "" {
		return nil, nil
	}
	f, err := Load(Options{
		Path:    path,
		SizePx:  size,
		Hinting: m.hinting,
		Runes:   m.runes,
		Padding: m.padding,
		Filter:  m.filter,
		Mono:    m.mono[candidate.family],
		Family:  candidate.family,
		Weight:  candidate.weight,
	})
	if err != nil {
		return nil, err
	}
	if m.upload != nil {
		f.Texture = m.upload(f.Image, m.filter)
	}
	return f, nil
}

// attachFallbacks builds a flat fallback chain from the registered families in
// m.fallbacks order. Fallback fonts keep their own chain empty, which avoids
// cycles: GetCharacter walks the primary font's chain directly.
func (m *Manager) attachFallbacks(f *Font, family string, size int) {
	if f == nil || f.Fallbacks != nil {
		return
	}
	chain := make([]*Font, 0, len(m.fallbacks))
	seen := map[*Font]bool{f: true}
	for _, fbFamily := range m.fallbacks {
		if fbFamily == "" || fbFamily == family {
			continue
		}
		fbKey := managerKey{family: fbFamily, weight: WeightRegular, sizePx: size}
		fb, ok := m.cache[fbKey]
		if !ok {
			loaded, err := m.loadAtlas(fontCandidate{family: fbFamily, weight: WeightRegular}, size)
			if err != nil || loaded == nil {
				continue
			}
			fb = loaded
			m.cache[fbKey] = fb
		}
		if seen[fb] {
			continue
		}
		seen[fb] = true
		chain = append(chain, fb)
	}
	f.Fallbacks = chain
}

type fontCandidate struct {
	family string
	weight Weight
}

func (m *Manager) candidates(family string, weight Weight) []fontCandidate {
	var out []fontCandidate
	seen := make(map[fontCandidate]bool)
	add := func(f string, w Weight) {
		if f == "" {
			return
		}
		c := fontCandidate{f, w}
		if seen[c] {
			return
		}
		seen[c] = true
		out = append(out, c)
	}

	add(family, weight)
	if weight != WeightRegular {
		add(family, WeightRegular)
	}
	if weight != WeightMedium {
		add(family, WeightMedium)
	}
	for _, fallback := range m.fallbacks {
		add(fallback, weight)
		if weight != WeightRegular {
			add(fallback, WeightRegular)
		}
	}
	return out
}

func managerPathKey(family string, weight Weight) string {
	return family + "\x00" + string(weight)
}
