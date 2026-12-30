package main

import "testing"

func TestByteToString(t *testing.T) {
	tests := []struct {
		name  string
		input []byte
		want  string
	}{
		{name: "empty", want: ""},
		{name: "all NUL", input: []byte{0, 0, 0}, want: ""},
		{name: "leading NUL padding", input: []byte("\x00disk\x00"), want: "disk"},
		{name: "terminator", input: []byte("disk\x00unused"), want: "disk"},
		{name: "no terminator", input: []byte("disk"), want: "disk"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := byteToString(tt.input); got != tt.want {
				t.Errorf("byteToString(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
