package main

import (
	"strings"
	"testing"

	"github.com/jedib0t/go-pretty/v6/table"
)

// Mount metadata comes from the kernel's mount table, and an unprivileged user
// can put arbitrary bytes there with a FUSE mount. Those bytes must not reach
// the terminal as escape sequences.
func TestSanitizeText(t *testing.T) {
	for _, tc := range []struct {
		name, in, want string
	}{
		{"plain", "/mnt/data", "/mnt/data"},
		{"esc", "\x1b[31m/mnt/\x1b[0m", "[31m/mnt/[0m"},
		{"osc", "\x1b]8;;http://evil\x07/mnt", "]8;;http://evil/mnt"},
		{"c1", "\u009b31m/mnt", "31m/mnt"},
		{"nul and del", "a\x00b\x7fc", "abc"},
		{"utf8 kept", "/mnt/данные/データ", "/mnt/данные/データ"},
	} {
		if got := sanitizeText(tc.in); got != tc.want {
			t.Errorf("%s: sanitizeText(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
}

// The rendered table must not contain the injected control bytes.
func TestAppendRowsStripsControlBytes(t *testing.T) {
	tab := table.NewWriter()
	tab.AppendHeader(table.Row{"Mounted on", "Type", "Filesystem"})
	appendRows(tab, []Mount{
		{
			Mountpoint: "/mnt/\x1b]8;;http://evil.example\x07ok",
			Fstype:     "fuse\x1b[2J",
			Device:     "evil\x00device",
		},
	})

	out := tab.Render()
	for _, bad := range []string{"\x1b]", "\x07", "\x1b[2J", "\x00"} {
		if strings.Contains(out, bad) {
			t.Errorf("rendered table still contains %q:\n%s", bad, out)
		}
	}
	for _, want := range []string{"/mnt/", "ok", "fuse", "evil", "device"} {
		if !strings.Contains(out, want) {
			t.Errorf("rendered table lost %q:\n%s", want, out)
		}
	}
}
