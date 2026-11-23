package gl

import (
	"math"
	"testing"
)

func TestSRGBToLinear(t *testing.T) {
	cases := []struct {
		in   float64
		want float64
	}{
		{0, 0},
		{0.04045, 0.04045 / 12.92},
		{0.5, math.Pow((0.5+0.055)/1.055, 2.4)},
		{1, 1},
	}
	for _, c := range cases {
		got := float64(srgbToLinear(float32(c.in)))
		if math.Abs(got-c.want) > 1e-6 {
			t.Fatalf("srgbToLinear(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestSetClearColorWhiteIsIdentity(t *testing.T) {
	r := &Renderer{srgb: true}
	r.SetClearColor([4]float32{255, 255, 255, 1})
	if r.clearColor != [4]float32{1, 1, 1, 1} {
		t.Fatalf("white clear color = %v, want {1,1,1,1}", r.clearColor)
	}
}
