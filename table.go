package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
	"github.com/muesli/termenv"
)

// TableOptions contains all options for the table.
type TableOptions struct {
	Writer    io.Writer
	Columns   []int
	SortBy    int
	Reverse   bool
	Style     table.Style
	StyleName string
}

type mountTable struct {
	title  string
	mounts []Mount
}

// Column defines a column.
type Column struct {
	ID        string
	Name      string
	SortIndex int
	Width     int
}

// "Mounted on", "Size", "Used", "Avail", "Use%", "Inodes", "IUsed", "IAvail", "IUse%", "Type", "Filesystem"
// mountpoint, size, used, avail, usage, inodes, inodes_used, inodes_avail, inodes_usage, type, filesystem
var columns = []Column{
	{ID: "mountpoint", Name: "Mounted on", SortIndex: 1},
	{ID: "size", Name: "Size", SortIndex: 12, Width: 7},
	{ID: "used", Name: "Used", SortIndex: 13, Width: 7},
	{ID: "avail", Name: "Avail", SortIndex: 14, Width: 7},
	{ID: "usage", Name: "Use%", SortIndex: 15, Width: 6},
	{ID: "inodes", Name: "Inodes", SortIndex: 16, Width: 7},
	{ID: "inodes_used", Name: "IUsed", SortIndex: 17, Width: 7},
	{ID: "inodes_avail", Name: "IAvail", SortIndex: 18, Width: 7},
	{ID: "inodes_usage", Name: "IUse%", SortIndex: 19, Width: 6},
	{ID: "type", Name: "Type", SortIndex: 10},
	{ID: "filesystem", Name: "Filesystem", SortIndex: 11},
}

// Prepare all visible groups using one layout, but leave sorting and
// rendering to each group's own writer.
type tableLayout struct {
	visible               []int
	widths                map[int]int
	minimum               map[int]int
	headers               table.Row
	yellowAvail, redAvail uint64
}

func newTableLayout(opts TableOptions) *tableLayout {
	l := &tableLayout{widths: make(map[int]int), minimum: map[int]int{1: 1, 10: 1, 11: 1}}
	// --output selects columns. Keep their existing display order.
	for i, column := range columns {
		if slices.Contains(opts.Columns, i+1) {
			l.visible = append(l.visible, i+1)
			l.headers = append(l.headers, column.Name)
			l.widths[i+1] = text.StringWidthWithoutEscSequences(column.Name)
		}
	}
	if l.widths[4] > 0 {
		yellow, red, _ := strings.Cut(*availThreshold, ",")
		l.yellowAvail, _ = stringToSize(yellow)
		l.redAvail, _ = stringToSize(red)
	}
	return l
}

// Keep the label with its value. Widths are measured before we know
// how much room is left for a bar.
type usageCell struct {
	value float64
	label string
}

func newUsageCell(used, total uint64) usageCell {
	var value float64
	if total > 0 {
		value = min(1, float64(used)/float64(total))
	}
	return usageCell{value, fmt.Sprintf("%.1f%%", value*100)}
}

// appendRows measures the same cells that go-pretty will render. Widths
// are shared by the visible tables, while rows and sort keys stay local.
func (l *tableLayout) appendRows(tab table.Writer, mounts []Mount, sortBy int) {
	for i := range mounts {
		v := &mounts[i]
		usage := newUsageCell(v.Used, v.Total)
		inodeUsage := newUsageCell(v.InodesUsed, v.Inodes)
		cells := [...]any{
			nil, // column numbers start at one
			termenv.String(v.Mountpoint).Foreground(theme.colorBlue).String(),
			sizeToString(v.Total),
			sizeToString(v.Used),
			formatSpace(v.Free, l.yellowAvail, l.redAvail),
			usage,
			strconv.FormatUint(v.Inodes, 10),
			strconv.FormatUint(v.InodesUsed, 10),
			strconv.FormatUint(v.InodesFree, 10),
			inodeUsage,
			termenv.String(v.Fstype).Foreground(theme.colorGray).String(),
			termenv.String(v.Device).Foreground(theme.colorGray).String(),
			// Sort numeric columns by the original values.
			v.Total, v.Used, v.Free, usage.value,
			v.Inodes, v.InodesUsed, v.InodesFree, inodeUsage.value,
		}

		// go-pretty stringifies even hidden cells. Pass only the visible
		// columns and the one original value needed for sorting.
		row := make(table.Row, len(l.visible)+1)
		for i, col := range l.visible {
			row[i] = cells[col]
			l.measure(col, row[i])
		}
		row[len(l.visible)] = cells[sortBy]
		tab.AppendRow(row)
	}
}

func (l *tableLayout) measure(col int, cell any) {
	var width int
	switch value := cell.(type) {
	case string:
		width = text.LongestLineLen(strings.ReplaceAll(value, "\t", "    "))
		if l.minimum[col] == 1 && strings.IndexFunc(value, func(r rune) bool { return text.RuneWidth(r) > 1 }) >= 0 {
			l.minimum[col] = 2
		}
	case usageCell:
		width = len(value.label)
	}
	l.widths[col] = max(l.widths[col], width)
}

// fitColumns assigns space to the mountpoint, type and device columns
// in a 2:1:2 ratio. Give unused space to the column with the most text
// left to wrap. A negative return means even the fixed cells won't fit.
func (l *tableLayout) fitColumns(limit int) int {
	widths := l.widths
	// One separator per column, two padding cells and a final border.
	available := limit - 3*len(widths) - 1
	for _, w := range widths {
		available -= w
	}
	if available >= 0 {
		return available
	}

	type column struct{ number, weight, need int }
	var flexible []column
	totalWeight, reserved := 0, 0
	for _, col := range []column{{1, 2, widths[1]}, {10, 1, widths[10]}, {11, 2, widths[11]}} {
		if col.need > 0 {
			flexible = append(flexible, col)
			available += col.need
			totalWeight += col.weight
			reserved += l.minimum[col.number]
		}
	}

	left := available
	for _, col := range flexible {
		// Reserve enough room for the widest rune in each remaining column.
		minimum := l.minimum[col.number]
		reserved -= minimum
		share := available * col.weight / totalWeight
		w := max(minimum, min(col.need, share, left-reserved))
		widths[col.number] = w
		left -= w
	}
	for left > 0 {
		best, need := 0, 0
		for _, col := range flexible {
			if missing := col.need - widths[col.number]; missing > need {
				best, need = col.number, missing
			}
		}
		if need == 0 {
			break
		}
		take := min(left, need)
		widths[best] += take
		left -= take
	}
	return left
}

// Fixed min and max widths keep separators aligned in every table.
func (l *tableLayout) columnConfigs(limit int, unicode bool) []table.ColumnConfig {
	widths := l.widths
	// Both percentage columns use the same padding, even without bars.
	percentWidth := max(widths[5], widths[9])
	var bars []int
	for _, ci := range []int{5, 9} {
		if widths[ci] > 0 {
			widths[ci] = percentWidth
			bars = append(bars, ci)
		}
	}
	slack := l.fitColumns(limit)
	barWidth := 0
	if len(bars) > 0 && slack >= 6 {
		barWidth = min(slack/len(bars)-1, 20) // one space before the percentage
		for _, ci := range bars {
			widths[ci] += barWidth + 1
		}
	}

	bar := usageBar(barWidth, percentWidth, unicode)
	cfgs := make([]table.ColumnConfig, len(l.visible)+1)
	for i, n := range l.visible {
		w := l.widths[n]
		cfg := table.ColumnConfig{Number: i + 1, WidthMin: w, WidthMax: w}
		switch n {
		case 5, 9:
			cfg.Transformer = bar
			cfg.AlignHeader = text.AlignCenter
		case 2, 3, 4, 6, 7, 8:
			cfg.Align, cfg.AlignHeader = text.AlignRight, text.AlignRight
		}
		cfgs[i] = cfg
	}
	cfgs[len(l.visible)] = table.ColumnConfig{Number: len(cfgs), Hidden: true} // sort key
	return cfgs
}

// printTables measures all visible groups before distributing space to
// columns and usage bars. Each group still has its own title and sort order.
func printTables(tables []mountTable, opts TableOptions) {
	if len(tables) == 0 {
		return
	}

	style := opts.Style
	style.Size.WidthMax = int(*width)
	layout := newTableLayout(opts)
	writers := make([]table.Writer, len(tables))
	for i, group := range tables {
		tab := table.NewWriter()
		tab.SetStyle(style)
		tab.AppendHeader(layout.headers)
		layout.appendRows(tab, group.mounts, opts.SortBy)
		writers[i] = tab
	}
	cfgs := layout.columnConfigs(style.Size.WidthMax, opts.StyleName == "unicode")
	writer := opts.Writer
	if writer == nil {
		writer = os.Stdout
	}
	for i, group := range tables {
		rendered := renderTable(writers[i], group.title, opts, cfgs)
		_, _ = fmt.Fprintln(writer, rendered)
	}
}

func usageBar(barWidth, percentWidth int, unicode bool) text.Transformer {
	yellow, red, _ := strings.Cut(*usageThreshold, ",")
	yellowUsage, _ := strconv.ParseFloat(yellow, 64)
	redUsage, _ := strconv.ParseFloat(red, 64)
	return func(val interface{}) string {
		cell := val.(usageCell)
		usage := cell.value
		if barWidth <= 0 {
			return fmt.Sprintf("%*s", percentWidth, cell.label)
		}

		bw := barWidth
		var filledChar, halfChar, emptyChar string
		if unicode {
			filledChar = "█"
			halfChar = "▌"
			emptyChar = " "
		} else {
			bw -= 2
			filledChar = "#"
			halfChar = "#"
			emptyChar = "."
		}

		filled := int(usage * float64(bw))
		partial := usage*float64(bw) - float64(filled)
		empty := bw - filled

		var filledStr, emptyStr string
		filledStr = strings.Repeat(filledChar, filled)

		// If we have a sufficiently large partial, render a half block.
		if partial >= 0.5 {
			filledStr += halfChar
			empty--
		}

		if empty < 0 {
			empty = 0
		}
		emptyStr = strings.Repeat(emptyChar, empty)

		var format string
		if unicode {
			format = "%s%s %*s"
		} else {
			format = "[%s%s] %*s"
		}

		// Apply colors
		var fgColor termenv.Color
		switch {
		case usage >= redUsage:
			fgColor = theme.colorRed
		case usage >= yellowUsage:
			fgColor = theme.colorYellow
		default:
			fgColor = theme.colorGreen
		}

		filledPart := termenv.String(filledStr).Foreground(fgColor)
		emptyPart := termenv.String(emptyStr)
		if unicode {
			// Add background to filled part to prevent black spaces in half blocks
			// Use a background color that complements the foreground
			var bgColor termenv.Color
			switch {
			case usage >= redUsage:
				bgColor = theme.colorBgRed
			case usage >= yellowUsage:
				bgColor = theme.colorBgYellow
			default:
				bgColor = theme.colorBgGreen
			}
			filledPart = filledPart.Background(bgColor).Foreground(fgColor)
			// Use a neutral background for empty areas
			emptyPart = emptyPart.Background(bgColor)
		}

		return fmt.Sprintf(format, filledPart, emptyPart, percentWidth, cell.label)
	}
}

// renderTable renders an individual table of mounts.
func renderTable(tab table.Writer, title string, opts TableOptions, cfgs []table.ColumnConfig) string {
	tab.SetColumnConfigs(cfgs)

	suffix := "device"
	if tab.Length() > 1 {
		suffix = "devices"
	}
	// A framed title needs two borders, two spaces and a character.
	if tab.Style().Size.WidthMax >= 5 {
		tab.SetTitle("%d %s %s", tab.Length(), title, suffix)
	}

	sortMode := table.Asc
	if opts.Reverse {
		sortMode = table.Dsc
		if opts.SortBy >= 12 {
			sortMode = table.DscNumeric
		}
	} else {
		if opts.SortBy >= 12 {
			sortMode = table.AscNumeric
		}
	}

	tab.SortBy([]table.SortBy{{Number: len(cfgs), Mode: sortMode}})
	return tab.Render()
}

// formatSpace makes a size human-readable and applies a color coding.
func formatSpace(free, yellowAvail, redAvail uint64) string {
	s := termenv.String(sizeToString(free))
	switch {
	case free < redAvail:
		s = s.Foreground(theme.colorRed)
	case free < yellowAvail:
		s = s.Foreground(theme.colorYellow)
	default:
		s = s.Foreground(theme.colorGreen)
	}

	return s.String()
}

// sizeToString prettifies sizes.
func sizeToString(size uint64) (str string) {
	b := float64(size)

	switch {
	case size >= 1<<60:
		str = fmt.Sprintf("%.1fE", b/(1<<60))
	case size >= 1<<50:
		str = fmt.Sprintf("%.1fP", b/(1<<50))
	case size >= 1<<40:
		str = fmt.Sprintf("%.1fT", b/(1<<40))
	case size >= 1<<30:
		str = fmt.Sprintf("%.1fG", b/(1<<30))
	case size >= 1<<20:
		str = fmt.Sprintf("%.1fM", b/(1<<20))
	case size >= 1<<10:
		str = fmt.Sprintf("%.1fK", b/(1<<10))
	default:
		str = fmt.Sprintf("%dB", size)
	}

	return
}

// stringToSize transforms an SI size into a number.
func stringToSize(s string) (size uint64, err error) {
	regex := regexp.MustCompile(`^(\d+)([KMGTPE]?)$`)
	matches := regex.FindStringSubmatch(s)
	if len(matches) == 0 {
		return 0, fmt.Errorf("'%s' is not valid, must have integer with optional SI prefix", s)
	}

	num, err := strconv.ParseUint(matches[1], 10, 64)
	if err != nil {
		return 0, err
	}
	if matches[2] != "" {
		prefix := matches[2]
		switch prefix {
		case "K":
			size = num << 10
		case "M":
			size = num << 20
		case "G":
			size = num << 30
		case "T":
			size = num << 40
		case "P":
			size = num << 50
		case "E":
			size = num << 60
		default:
			err = fmt.Errorf("prefix '%s' not allowed, valid prefixes are K, M, G, T, P, E", prefix)
			return
		}
	} else {
		size = num
	}
	return
}

// stringToColumn converts a column name to its index.
func stringToColumn(s string) (int, error) {
	s = strings.ToLower(s)

	for i, v := range columns {
		if v.ID == s {
			return i + 1, nil
		}
	}

	return 0, fmt.Errorf("unknown column: %s (valid: %s)", s, strings.Join(columnIDs(), ", "))
}

// stringToSortIndex converts a column name to its sort index.
func stringToSortIndex(s string) (int, error) {
	s = strings.ToLower(s)

	for _, v := range columns {
		if v.ID == s {
			return v.SortIndex, nil
		}
	}

	return 0, fmt.Errorf("unknown column: %s (valid: %s)", s, strings.Join(columnIDs(), ", "))
}

// columnsIDs returns a slice of all column IDs.
func columnIDs() []string {
	s := make([]string, len(columns))
	for i, v := range columns {
		s[i] = v.ID
	}

	return s
}
