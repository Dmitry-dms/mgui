package render2d

import (
	"testing"

	"github.com/Dmitry-dms/mgui/engine/scene"
)

func TestSpriteUVMirrorsHorizontally(t *testing.T) {
	sprite := &scene.Sprite{UV: [4]float32{0.25, 0.5, 0.5, 0.25}}
	if got := spriteUV(sprite); got != sprite.UV {
		t.Fatalf("plain UV = %v, want %v", got, sprite.UV)
	}

	sprite.FlipX = true
	want := [4]float32{0.5, 0.5, 0.25, 0.25}
	if got := spriteUV(sprite); got != want {
		t.Fatalf("flipped UV = %v, want %v", got, want)
	}
}
