// Package style holds the Lip Gloss styles that make up mdui's chrome.
//
// Colours are deliberately sparse: ANSI colour 8 (bright black) reads as a
// muted tone on both dark and light terminals, and reverse video lets the
// status bar adapt to the terminal's own foreground/background pair.
package style

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// muted is an ANSI indexed colour understood by every colour-capable terminal.
const muted = "8"

// FocusRailGlyph is drawn in the focused pane's left inset on every row, so
// the user can see which pane receives routed keys after tab.
const FocusRailGlyph = "▌"

var (
	// Frame is the rounded border around the whole application.
	Frame = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(muted))

	// TitleBar is the inset, bold row at the top of the frame.
	TitleBar = lipgloss.NewStyle().
			Bold(true).
			Padding(0, 1)

	// Divider is the one-column rule between the tree and viewer panes.
	Divider = lipgloss.NewStyle().
		Foreground(lipgloss.Color(muted))

	// DividerActive is the brighter rule shown while the splitter is dragged.
	DividerActive = lipgloss.NewStyle().
			Bold(true)

	// FocusRail styles the active-pane rail glyph.
	FocusRail = lipgloss.NewStyle().
			Bold(true)

	// Pane gives pane content a one-cell inset on each side.
	Pane = lipgloss.NewStyle().
		Padding(0, 1)

	// PaneRail is the pane frame while the pane is focused: the rail glyph
	// takes the left inset and only the right inset remains. Blocks render at
	// the same width as Pane, so no text column moves.
	PaneRail = lipgloss.NewStyle().
			PaddingRight(1)

	// PaneScroll keeps the pane's left inset while reserving its right edge for a scrollbar.
	PaneScroll = lipgloss.NewStyle().
			PaddingLeft(1)

	// PaneScrollRail is PaneScroll with the rail in the left inset; the
	// scrollbar keeps the right edge, so no padding remains.
	PaneScrollRail = lipgloss.NewStyle()

	// ScrollTrack is the dim background of a visible scrollbar.
	ScrollTrack = lipgloss.NewStyle().
			Foreground(lipgloss.Color(muted))

	// ScrollThumb is the brighter draggable scrollbar thumb.
	ScrollThumb = lipgloss.NewStyle().
			Bold(true)

	// StatusBar is the reverse-video base for the bottom row.
	StatusBar = lipgloss.NewStyle().
			Reverse(true)

	// StatusLeft is the left status block; it carries the current file info.
	StatusLeft = StatusBar.
			Bold(true).
			Padding(0, 1)

	// StatusRight is the right status block; it carries the key hints.
	StatusRight = StatusBar.
			Padding(0, 1)

	// TooSmall centres the refusal message on terminals below the minimum size.
	TooSmall = lipgloss.NewStyle().
			Foreground(lipgloss.Color(muted))

	// TreeDir emphasises directory rows.
	TreeDir = lipgloss.NewStyle().
		Bold(true)

	// TreeFile is the default style for markdown file rows.
	TreeFile = lipgloss.NewStyle()

	// TreeWarning colours inline scan and symlink warnings.
	TreeWarning = lipgloss.NewStyle().
			Foreground(lipgloss.Color("3"))

	// TreeSelected is the full-row cursor highlight.
	TreeSelected = lipgloss.NewStyle().
			Reverse(true).
			Bold(true)

	// TreeSelectedInactive marks the cursor row while another pane has
	// focus: still findable, but no longer looking like the active selection.
	// The underline covers the padded row so the cursor keeps its full width.
	TreeSelectedInactive = lipgloss.NewStyle().
				Underline(true).
				UnderlineSpaces(true)

	// TreeEmpty is the muted placeholder shown for a folder with no markdown.
	TreeEmpty = lipgloss.NewStyle().
			Italic(true).
			Foreground(lipgloss.Color(muted))
)

// WithRail prepends the one-cell focus glyph to every line. Callers render
// the result through PaneRail or PaneScrollRail so the block keeps its width.
func WithRail(lines []string) []string {
	rail := FocusRail.Render(FocusRailGlyph)
	for i := range lines {
		lines[i] = rail + lines[i]
	}
	return lines
}

// Truncate shortens s to at most width terminal cells, appending an ellipsis
// when it had to cut. It is intended for unstyled single-line text.
func Truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}

	var b strings.Builder
	used := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if used+rw > width-1 {
			break
		}
		b.WriteRune(r)
		used += rw
	}
	b.WriteString("…")
	return b.String()
}
