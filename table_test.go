package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/jedib0t/go-pretty/v6/text"
	"github.com/muesli/termenv"
)

func testTableOptions(t *testing.T, style string, columns []int, limit uint) (TableOptions, *bytes.Buffer) {
	t.Helper()
	oldWidth := *width
	t.Cleanup(func() { *width = oldWidth })
	*width = limit
	tableStyle, err := parseStyle(style)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	return TableOptions{Writer: &out, Style: tableStyle, StyleName: style, Columns: columns, SortBy: 1}, &out
}

func TestSharedTableLayout(t *testing.T) {
	groups := []mountTable{
		{title: "local", mounts: []Mount{
			{Mountpoint: "C:", Device: "disk", Fstype: "NTFS", Total: 1 << 30, Used: 1 << 29, Free: 1 << 29},
			{Mountpoint: "E:", Device: "backup", Fstype: "NTFS", Total: 2 << 30, Used: 1 << 30, Free: 1 << 30},
		}},
		{title: "network", mounts: []Mount{
			{Mountpoint: "D:/archives/2026", Device: "//server/team-files", Fstype: "SMB", Total: 2 << 40, Used: 1 << 40, Free: 1 << 40},
		}},
	}
	for _, style := range []string{"ascii", "unicode"} {
		t.Run(style, func(t *testing.T) {
			opts, out := testTableOptions(t, style, []int{1, 2, 3, 4, 5, 10, 11}, 88)
			opts.SortBy, opts.Reverse = 12, true
			printTables(groups, opts)
			rendered := text.StripEscape(out.String())
			var headers []string
			for _, line := range strings.Split(rendered, "\n") {
				if strings.Contains(line, "MOUNTED ON") {
					headers = append(headers, line)
				}
			}
			if len(headers) != 2 || headers[0] != headers[1] {
				t.Fatalf("misaligned headers:\n%s", rendered)
			}
			if !strings.Contains(rendered, "2 local devices") || !strings.Contains(rendered, "1 network device") ||
				!strings.Contains(rendered, "C:") || !strings.Contains(rendered, "E:") ||
				strings.Index(rendered, "E:") > strings.Index(rendered, "C:") {
				t.Fatalf("group labels or sort order changed:\n%s", rendered)
			}
			if strings.Count(rendered, "50.0%") != 3 || !strings.Contains(rendered, "1.0T") {
				t.Fatalf("missing usage or size values:\n%s", rendered)
			}
		})
	}
}

func TestSharedTableNarrowWidth(t *testing.T) {
	groups := []mountTable{
		{title: "local", mounts: []Mount{{Mountpoint: "C:", Fstype: "NTFS", Device: "disk", Total: 1 << 30, Used: 1 << 29, Free: 1 << 29}}},
		{title: "network", mounts: []Mount{{Mountpoint: "D:/项目目录/路径难题/测试数据/2026", Fstype: "SMB", Device: "//server/team-files"}}},
	}
	for _, style := range []string{"ascii", "unicode"} {
		for _, limit := range []uint{85, 45, 21, 3} {
			opts, out := testTableOptions(t, style, []int{1, 2, 3, 4, 5, 10, 11}, limit)
			printTables(groups, opts)
			for _, line := range strings.Split(out.String(), "\n") {
				if got := text.StringWidthWithoutEscSequences(line); got > int(limit) {
					t.Fatalf("%s limit %d, got width %d for %q", style, limit, got, line)
				}
			}
		}
	}
}

func TestSharedTableHiddenColumns(t *testing.T) {
	opts, out := testTableOptions(t, "ascii", []int{9, 1, 5}, 64)
	groups := []mountTable{
		{title: "local", mounts: []Mount{{Mountpoint: "C:", Total: 4, Used: 1, Inodes: 10, InodesUsed: 1}}},
		{title: "network", mounts: []Mount{{Mountpoint: "N:", Total: 4, Used: 4, Inodes: 10, InodesUsed: 2}}},
	}
	printTables(groups, opts)
	want := out.String()
	groups[1].mounts[0].Device = strings.Repeat("shared", 100)
	out.Reset()
	printTables(groups, opts)
	if out.String() != want || strings.Count(want, "100.0%") != 1 || strings.Count(want, "IUSE%") != 2 {
		t.Fatalf("unexpected output for selected columns:\n%s", out.String())
	}
}

func TestNarrowTablePreservesCells(t *testing.T) {
	for _, tc := range []struct {
		columns []int
		limit   uint
		mount   Mount
		want    []string
	}{
		{[]int{1}, 5, Mount{Mountpoint: "/abcd"}, []string{"/abcd"}},
		{[]int{1, 10, 11}, 15, Mount{Mountpoint: "/path", Fstype: "ext4", Device: "disk"}, []string{"/path", "ext4", "disk"}},
		{[]int{1, 10, 11}, 15, Mount{Mountpoint: "/a", Fstype: "云盘", Device: "disk"}, []string{"/a", "云盘", "disk"}},
	} {
		opts, out := testTableOptions(t, "ascii", tc.columns, tc.limit)
		printTables([]mountTable{{title: "local", mounts: []Mount{tc.mount}}}, opts)
		got := make([]string, len(tc.want))
		// Skip the title and wrapped header above the last row.
		lines := strings.Split(strings.TrimSpace(text.StripEscape(out.String())), "\n")
		for i := len(lines) - 2; i > 0 && strings.HasPrefix(lines[i], "|"); i-- {
			fields := strings.Split(lines[i], "|")
			if len(fields) != len(got)+2 {
				t.Fatalf("clipped cells:\n%s", out.String())
			}
			for j := range got {
				got[j] = strings.TrimSpace(fields[j+1]) + got[j]
			}
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("got %q, want %q\n%s", got, tc.want, out.String())
		}
	}
}

func TestColoredMountpointWrap(t *testing.T) {
	color := termenv.ANSIColor(4)
	paint := func(s string) string { return termenv.String(s).Foreground(color).String() }
	// A wide rune crosses the last cell. A combining mark must stay
	// with the preceding letter. Every line resets its own color.
	previous := theme
	t.Cleanup(func() { theme = previous })
	theme.colorBlue = color
	opts, out := testTableOptions(t, "ascii", []int{1}, 7)
	printTables([]mountTable{{title: "local", mounts: []Mount{{Mountpoint: "ab界e\u0301雪"}}}}, opts)
	for _, part := range []string{"ab", "界e\u0301", "雪"} {
		if !strings.Contains(out.String(), paint(part)) {
			t.Fatalf("expected independently colored %q in %q", part, out.String())
		}
	}
}

func TestHiddenNumericSort(t *testing.T) {
	opts, out := testTableOptions(t, "ascii", []int{11, 1, 11}, 60)
	opts.SortBy = 12
	printTables([]mountTable{{title: "local", mounts: []Mount{
		{Mountpoint: "/a", Device: "large", Total: 1 << 40},
		{Mountpoint: "/z", Device: "small", Total: 900 << 20},
	}}}, opts)
	got := text.StripEscape(out.String())
	if strings.Count(got, "FILESYSTEM") != 1 || strings.Contains(got, "SIZE") ||
		!strings.Contains(got, "MOUNTED ON") || strings.Index(got, "MOUNTED ON") > strings.Index(got, "FILESYSTEM") ||
		!strings.Contains(got, "/z") || strings.Index(got, "/z") > strings.Index(got, "/a") {
		t.Fatalf("column selection or sort order changed:\n%s", got)
	}
}
