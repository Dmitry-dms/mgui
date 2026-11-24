package utils

import "testing"

func TestFitSize(t *testing.T) {
	tests := []struct {
		name                   string
		boxW, boxH, srcW, srcH float32
		wantW, wantH           float32
	}{
		{"wide box", 800, 600, 16, 9, 800, 450},
		{"tall box", 400, 600, 16, 9, 400, 225},
		{"exact", 800, 450, 800, 450, 800, 450},
		{"empty box", 0, 600, 16, 9, 0, 0},
		{"empty source", 800, 600, 0, 9, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, h := FitSize(tt.boxW, tt.boxH, tt.srcW, tt.srcH)
			if w != tt.wantW || h != tt.wantH {
				t.Fatalf("FitSize = %vx%v, want %vx%v", w, h, tt.wantW, tt.wantH)
			}
		})
	}
}
