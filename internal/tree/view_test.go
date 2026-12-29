package tree

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestViewScrollbar(t *testing.T) {
	root := t.TempDir()
	for i := range 20 {
		writeNote(t, root, fmt.Sprintf("note-%02d.md", i))
	}
	m := New(root)
	m.SetHeight(5)
	got := ansi.Strip(m.View(20, 5))
	lines := strings.Split(got, "\n")
	if len(lines) != 5 || lipgloss.Width(lines[0]) != 20 {
		t.Fatalf("render dimensions = %d lines, width %d", len(lines), lipgloss.Width(lines[0]))
	}
	for _, line := range lines {
		if last := []rune(line)[len([]rune(line))-1]; last != '│' && last != '▐' {
			t.Fatalf("last cell %q is not a scrollbar glyph in %q", last, line)
		}
	}
	short := New(t.TempDir())
	if line := ansi.Strip(short.View(20, 5)); strings.HasSuffix(strings.Split(line, "\n")[0], "│") {
		t.Fatalf("short tree unexpectedly rendered a scrollbar: %q", line)
	}
}

func TestViewRendersMarkers(t *testing.T) {
	m := treeFixture(t)

	out := m.View(40, 10)
	if got := lipgloss.Width(out); got != 40 {
		t.Fatalf("width = %d, want 40", got)
	}
	if got := lipgloss.Height(out); got != 10 {
		t.Fatalf("height = %d, want 10", got)
	}
	// The cursor row carries per-run SGR sequences; compare plain text.
	plain := ansi.Strip(out)
	for _, want := range []string{"▾ ", "▸ dir/", "• first.md", "• second.md"} {
		if !strings.Contains(plain, want) {
			t.Errorf("view missing %q:\n%s", want, plain)
		}
	}

	m = press(t, m, "down")
	m = press(t, m, "right")
	if out := ansi.Strip(m.View(40, 10)); !strings.Contains(out, "• nested.md") {
		t.Fatalf("expanded view missing nested file:\n%s", out)
	}
}

// railLines strips styling from a rendered pane and returns its rows.
func railLines(t *testing.T, out string, width, height int) []string {
	t.Helper()
	if got := lipgloss.Width(out); got != width {
		t.Fatalf("rendered width = %d, want %d", got, width)
	}
	lines := strings.Split(ansi.Strip(out), "\n")
	if len(lines) != height {
		t.Fatalf("rendered %d lines, want %d", len(lines), height)
	}
	return lines
}

func TestViewActiveRailSpansShortPane(t *testing.T) {
	root := t.TempDir()
	writeNote(t, root, "alpha.md")
	writeNote(t, root, "beta.md")
	m := New(root)
	m.SetHeight(6)
	m.SetActive(true)

	lines := railLines(t, m.View(30, 6), 30, 6)
	for i, line := range lines {
		if !strings.HasPrefix(line, "▌") {
			t.Fatalf("row %d does not start with the focus rail: %q", i, line)
		}
	}
	// Rows: the root directory, then the two files with their depth indent.
	// Text keeps its column: the rail replaces the inset space, nothing else
	// moves.
	for i, want := range []string{"▌▾ ", "▌  • alpha.md", "▌  • beta.md"} {
		if !strings.HasPrefix(lines[i], want) {
			t.Fatalf("row %d = %q, want prefix %q", i, lines[i], want)
		}
	}
	for _, line := range lines[3:] {
		if line != "▌"+strings.Repeat(" ", 29) {
			t.Fatalf("padded row = %q, want rail then blanks", line)
		}
	}

	m.SetActive(false)
	for i, line := range railLines(t, m.View(30, 6), 30, 6) {
		if strings.Contains(line, "▌") {
			t.Fatalf("inactive row %d still carries the rail: %q", i, line)
		}
	}
}

func TestViewActiveRailWithScrollbar(t *testing.T) {
	root := t.TempDir()
	for i := range 20 {
		writeNote(t, root, fmt.Sprintf("note-%02d.md", i))
	}
	m := New(root)
	m.SetHeight(5)
	m.SetActive(true)

	for i, line := range railLines(t, m.View(20, 5), 20, 5) {
		runes := []rune(line)
		if runes[0] != '▌' {
			t.Fatalf("row %d does not start with the focus rail: %q", i, line)
		}
		if last := runes[len(runes)-1]; last != '│' && last != '▐' {
			t.Fatalf("last cell %q is not a scrollbar glyph in %q", last, line)
		}
	}
}

func TestViewCursorStyleFollowsActive(t *testing.T) {
	m := treeFixture(t)
	m.SetHeight(10)

	inactive := m.View(40, 10)
	if strings.Contains(inactive, "7m") {
		t.Fatalf("inactive cursor is still reverse video:\n%s", inactive)
	}
	if !strings.Contains(inactive, "\x1b[4m") {
		t.Fatalf("inactive cursor is not underlined:\n%s", inactive)
	}

	m.SetActive(true)
	active := m.View(40, 10)
	if !strings.Contains(active, "\x1b[1;7m") {
		t.Fatalf("active cursor is not bold reverse video:\n%s", active)
	}
	if strings.Contains(active, "\x1b[4m") {
		t.Fatalf("active cursor is still underlined:\n%s", active)
	}
}

func TestViewEmptyState(t *testing.T) {
	root := t.TempDir()
	writeNote(t, root, "photo.png")
	writeNote(t, root, "notes.txt")

	m := New(root)
	out := m.View(30, 6)
	if !strings.Contains(out, "no markdown files found") {
		t.Fatalf("empty state missing:\n%s", out)
	}
	if strings.Contains(out, "•") {
		t.Fatalf("empty state rendered file rows:\n%s", out)
	}
	if got := lipgloss.Width(out); got != 30 {
		t.Fatalf("width = %d, want 30", got)
	}
	if got := lipgloss.Height(out); got != 6 {
		t.Fatalf("height = %d, want 6", got)
	}
}
func TestViewTruncatesLongNames(t *testing.T) {
	root := t.TempDir()
	writeNote(t, root, strings.Repeat("long", 30)+".md")
	m := New(root)
	m.SetHeight(5)

	out := m.View(24, 5)
	if got := lipgloss.Width(out); got != 24 {
		t.Fatalf("width = %d, want 24", got)
	}
	if !strings.Contains(out, "…") {
		t.Fatalf("long name was not truncated:\n%s", out)
	}
}

func TestViewSanitizesControlCharacters(t *testing.T) {
	root := t.TempDir()
	writeNote(t, root, "line\nbreak\x1b.md")
	m := New(root)
	m.SetHeight(5)

	out := m.View(30, 5)
	if got := lipgloss.Height(out); got != 5 {
		t.Fatalf("height = %d, want 5; control characters broke the row", got)
	}
	if strings.Contains(out, "\x1b.md") {
		t.Fatalf("raw escape sequence in rendered row:\n%q", out)
	}
	if !strings.Contains(out, "?") {
		t.Fatalf("control character was not made visible:\n%s", out)
	}
}

func TestLazyStartupReadsOnlyRootAndViewIsWindowed(t *testing.T) {
	root := t.TempDir()
	bulk := mkdir(t, root, "bulk")
	for i := range 2000 {
		writeNote(t, bulk, fmt.Sprintf("note-%04d.md", i))
	}

	counter := &scanCounter{}
	m := newModel(root, counter.scan)
	m.SetHeight(10)

	if counter.calls != 1 {
		t.Fatalf("startup scans = %d, want 1", counter.calls)
	}
	if counter.paths[0] != root {
		t.Fatalf("startup scanned %q, want root", counter.paths[0])
	}

	m = press(t, m, "down") // bulk
	m = press(t, m, "right")
	if counter.calls != 2 {
		t.Fatalf("expanding bulk scans = %d, want 2", counter.calls)
	}
	if got := len(m.rows); got != 2002 {
		t.Fatalf("expanded rows = %d, want 2002", got)
	}

	out := m.View(40, 10)
	if got := lipgloss.Width(out); got != 40 {
		t.Fatalf("width = %d, want 40", got)
	}
	if got := lipgloss.Height(out); got != 10 {
		t.Fatalf("height = %d, want 10", got)
	}
	plain := ansi.Strip(out)
	if got := strings.Count(plain, "•"); got > 10 {
		t.Fatalf("rendered %d file rows in a 10-row pane:\n%s", got, plain)
	}
	if !strings.Contains(plain, "note-0000.md") {
		t.Fatalf("first visible note missing:\n%s", plain)
	}
	if strings.Contains(plain, "note-0100.md") {
		t.Fatalf("view rendered far-away row:\n%s", plain)
	}

	m = press(t, m, "G")
	plain = ansi.Strip(m.View(40, 10))
	if !strings.Contains(plain, "note-1999.md") {
		t.Fatalf("bottom row missing after G:\n%s", plain)
	}
	if strings.Contains(plain, "note-0000.md") {
		t.Fatalf("view still renders top row after G:\n%s", plain)
	}
}
