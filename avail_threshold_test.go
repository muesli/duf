package main

import (
	"math"
	"testing"
)

func TestStringToSizeRange(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  uint64
	}{
		{"0E", 0},
		{"15E", 15 << 60},
		{"18014398509481983K", math.MaxUint64 &^ 1023},
		{"18446744073709551615", math.MaxUint64},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := stringToSize(tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("stringToSize(%q) = %d, %v; want %d, nil", tc.input, got, err, tc.want)
			}
		})
	}

	for _, input := range []string{"16E", "17E", "18014398509481984K", "18446744073709551616"} {
		t.Run(input, func(t *testing.T) {
			if got, err := stringToSize(input); err == nil {
				t.Fatalf("stringToSize(%q) = %d, nil; want a range error", input, got)
			}
		})
	}
}
