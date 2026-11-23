package ui

import "testing"

func TestWrap(t *testing.T) {
	tests := []struct {
		name  string
		msg   string
		width int
		want  string
	}{
		{
			name:  "two words",
			msg:   "hello world",
			width: 5,
			want:  "hello \nworld",
		},
		{
			name:  "fits",
			msg:   "hi",
			width: 10,
			want:  "hi",
		},
		{
			name:  "three words",
			msg:   "one two three",
			width: 3,
			want:  "one \ntwo \nthree",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := wrap(tt.msg, tt.width); got != tt.want {
				t.Fatalf("wrap(%q, %d) = %q, want %q", tt.msg, tt.width, got, tt.want)
			}
		})
	}
}
