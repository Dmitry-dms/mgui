package render

import "testing"

func TestTextureHandle(t *testing.T) {
	uv := [4]float32{0.25, 0.5, 0.75, 1}
	tex := NewTexture(7, 32, 16, uv)

	if !tex.IsValid() {
		t.Fatal("texture must be valid")
	}
	if tex.TextureID() != 7 {
		t.Fatalf("TextureID = %d, want 7", tex.TextureID())
	}
	if tex.Width() != 32 || tex.Height() != 16 {
		t.Fatalf("size = %dx%d, want 32x16", tex.Width(), tex.Height())
	}
	if tex.UV() != uv {
		t.Fatalf("UV = %v, want %v", tex.UV(), uv)
	}
}

func TestTextureInvalid(t *testing.T) {
	var zero Texture
	if zero.IsValid() {
		t.Fatal("zero texture must be invalid")
	}
	if NewTexture(NoTexture, 10, 10, [4]float32{0, 0, 1, 1}).IsValid() {
		t.Fatal("texture with NoTexture id must be invalid")
	}
	if NewTexture(1, 0, 10, [4]float32{0, 0, 1, 1}).IsValid() {
		t.Fatal("texture with zero width must be invalid")
	}
}

func TestTextureWithUVAndSize(t *testing.T) {
	base := NewTexture(3, 100, 100, [4]float32{0, 0, 1, 1})
	sub := base.WithUV([4]float32{0.1, 0.2, 0.3, 0.4}).WithSize(10, 20)

	if sub.TextureID() != 3 {
		t.Fatalf("TextureID = %d, want 3", sub.TextureID())
	}
	if sub.Width() != 10 || sub.Height() != 20 {
		t.Fatalf("size = %dx%d, want 10x20", sub.Width(), sub.Height())
	}
	if sub.UV() != [4]float32{0.1, 0.2, 0.3, 0.4} {
		t.Fatalf("UV = %v", sub.UV())
	}
	// The original handle must stay unchanged.
	if base.Width() != 100 || base.UV() != [4]float32{0, 0, 1, 1} {
		t.Fatalf("base texture was mutated: %+v", base)
	}
}
