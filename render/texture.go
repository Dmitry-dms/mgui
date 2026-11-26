package render

import "image"

// TextureID is an opaque texture identifier owned by the rendering backend.
// The zero value means "no texture": geometry is drawn with a solid color.
type TextureID uint32

// NoTexture is the texture used by solid-color geometry.
const NoTexture TextureID = 0

// Texture is a UI-side handle to a backend texture.
//
// It carries the opaque backend ID plus the logical size and the atlas region
// (UV) that the UI needs. The backend maps ID to a real GPU object.
type Texture struct {
	id       TextureID
	width    int
	height   int
	uv       [4]float32
	coverage bool
}

// NewTexture builds a texture handle. uv is the atlas region in 0..1 units;
// pass {0, 0, 1, 1} for a standalone texture.
func NewTexture(id TextureID, width, height int, uv [4]float32) Texture {
	return Texture{id: id, width: width, height: height, uv: uv}
}

// NewCoverageTexture builds a handle to a single-channel coverage texture.
// Font atlases rasterized at their final size use this to store only the
// coverage mask in the red channel.
func NewCoverageTexture(id TextureID, width, height int, uv [4]float32) Texture {
	return Texture{id: id, width: width, height: height, uv: uv, coverage: true}
}

// IsCoverage reports whether the texture stores a coverage mask in red.
func (t Texture) IsCoverage() bool { return t.coverage }

// TextureID returns the opaque backend identifier.
func (t Texture) TextureID() TextureID { return t.id }

// IsValid reports whether the handle refers to a sized texture.
func (t Texture) IsValid() bool {
	return t.id != NoTexture && t.width > 0 && t.height > 0
}

// Width returns the logical width in pixels.
func (t Texture) Width() int { return t.width }

// Height returns the logical height in pixels.
func (t Texture) Height() int { return t.height }

// UV returns the atlas region in 0..1 units.
func (t Texture) UV() [4]float32 { return t.uv }

// WithUV returns a copy of the texture with a different atlas region.
func (t Texture) WithUV(uv [4]float32) Texture {
	t.uv = uv
	return t
}

// WithSize returns a copy of the texture with different logical dimensions.
func (t Texture) WithSize(width, height int) Texture {
	t.width = width
	t.height = height
	return t
}

// TextureFilter selects how the backend samples a texture.
type TextureFilter uint8

const (
	FilterNearest TextureFilter = iota
	FilterLinear
)

// TextureWrap selects how the backend handles coordinates outside 0..1.
type TextureWrap uint8

const (
	WrapClamp TextureWrap = iota
	WrapRepeat
)

// ColorSpace describes how texture RGB values are encoded.
type ColorSpace uint8

const (
	// ColorSpaceLinear stores values as-is (data textures: MSDF atlases,
	// coverage masks, lookup tables).
	ColorSpaceLinear ColorSpace = iota
	// ColorSpaceSRGB means the RGB channels are sRGB-encoded. The backend
	// decodes them on sampling so that blending happens in linear space.
	ColorSpaceSRGB
)

// TextureDesc describes a texture to create on the backend.
type TextureDesc struct {
	Width      int
	Height     int
	Filter     TextureFilter
	Wrap       TextureWrap
	ColorSpace ColorSpace
}

// TextureManager creates and owns backend textures.
type TextureManager interface {
	CreateTexture(desc TextureDesc) (Texture, error)
	UpdateTexture(tex Texture, img image.Image) error
	DestroyTexture(tex Texture)
}
