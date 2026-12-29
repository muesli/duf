package main

import "testing"

func TestStripWindowsVerbatimPrefix(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "verbatim drive path",
			in:   `\\?\D:\wisp-port`,
			want: `D:\wisp-port`,
		},
		{
			name: "verbatim drive root",
			in:   `\\?\D:\`,
			want: `D:\`,
		},
		{
			name: "verbatim lowercase drive",
			in:   `\\?\c:\Users\test`,
			want: `c:\Users\test`,
		},
		{
			name: "verbatim UNC path",
			in:   `\\?\UNC\localhost\D$\wisp-port`,
			want: `\\localhost\D$\wisp-port`,
		},
		{
			name: "verbatim lowercase unc path",
			in:   `\\?\unc\server\share\dir`,
			want: `\\server\share\dir`,
		},
		{
			name: "volume GUID left untouched",
			in:   `\\?\Volume{01234567-89ab-cdef-0123-456789abcdef}\`,
			want: `\\?\Volume{01234567-89ab-cdef-0123-456789abcdef}\`,
		},
		{
			name: "regular Windows path unchanged",
			in:   `D:\wisp-port`,
			want: `D:\wisp-port`,
		},
		{
			name: "regular UNC path unchanged",
			in:   `\\localhost\D$\wisp-port`,
			want: `\\localhost\D$\wisp-port`,
		},
		{
			name: "unix path unchanged",
			in:   `/var/log`,
			want: `/var/log`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := stripWindowsVerbatimPrefix(tc.in); got != tc.want {
				t.Fatalf("stripWindowsVerbatimPrefix(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
