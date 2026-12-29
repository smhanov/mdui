package app

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/smhanov/mdui/internal/config"
)

// focusLayout renders the shell and returns its stripped body rows plus the
// terminal columns of the tree rail, the divider, and the viewer rail.
func focusLayout(t *testing.T, m Model) (rows []string, treeRail, divider, docRail int) {
	t.Helper()
	treeW, _, _ := SplitWidths(m.innerWidth(), m.ratio)
	left := m.frameLeft()
	lines := strings.Split(ansi.Strip(m.render()), "\n")
	top := m.bodyTop()
	if top+m.paneHeight() > len(lines) {
		t.Fatalf("render has %d rows, body needs %d", len(lines), top+m.paneHeight())
	}
	return lines[top : top+m.paneHeight()], left, left + treeW, left + treeW + 1
}

// assertRailAt requires every body row to carry the rail glyph at column
// want, a blank inset at column blank, and an intact divider rule.
func assertRailAt(t *testing.T, rows []string, divider, want, blank int) {
	t.Helper()
	for i, row := range rows {
		cells := []rune(row)
		if cells[want] != '▌' {
			t.Fatalf("body row %d lacks the focus rail at column %d: %q", i, want, row)
		}
		if cells[blank] != ' ' {
			t.Fatalf("body row %d has %q at column %d, want the blank inactive inset: %q", i, cells[blank], blank, row)
		}
		if cells[divider] != '│' {
			t.Fatalf("body row %d divider column %d = %q, want the idle rule: %q", i, divider, cells[divider], row)
		}
	}
}

func TestFocusRailFollowsTab(t *testing.T) {
	m := sizedTestModel(t)
	if m.focus != FocusTree {
		t.Fatalf("initial focus = %v, want tree", m.focus)
	}

	// (a) Startup: the rail sits on the tree, the viewer inset stays blank,
	// and the status bar names the tree.
	rows, treeRail, divider, docRail := focusLayout(t, m)
	assertRailAt(t, rows, divider, treeRail, docRail)
	if status := ansi.Strip(m.renderStatus(200)); !strings.Contains(status, "tree · f find · ? help · q quit") {
		t.Fatalf("status hint does not name the focused tree pane:\n%s", status)
	}

	// (b) tab moves the rail to the viewer and relabels the status bar.
	m = pressKey(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.focus != FocusViewer {
		t.Fatalf("focus after tab = %v, want viewer", m.focus)
	}
	rows, treeRail, divider, docRail = focusLayout(t, m)
	assertRailAt(t, rows, divider, docRail, treeRail)
	if status := ansi.Strip(m.renderStatus(200)); !strings.Contains(status, "doc · f find · ? help · q quit") {
		t.Fatalf("status hint does not name the focused viewer pane:\n%s", status)
	}

	// (c) shift+tab brings it back.
	m = pressKey(t, m, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	rows, treeRail, divider, docRail = focusLayout(t, m)
	assertRailAt(t, rows, divider, treeRail, docRail)
}

func TestFocusRailKeepsShellSize(t *testing.T) {
	m := sizedTestModel(t)
	for _, size := range [][2]int{{100, 30}, {80, 24}, {60, 15}} {
		next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m = next.(Model)
		out := m.render()
		if got := lipgloss.Width(out); got != size[0] {
			t.Fatalf("%dx%d render width = %d", size[0], size[1], got)
		}
		if got := lipgloss.Height(out); got != size[1] {
			t.Fatalf("%dx%d render height = %d", size[0], size[1], got)
		}
		rows, treeRail, divider, docRail := focusLayout(t, m)
		assertRailAt(t, rows, divider, treeRail, docRail)

		m = pressKey(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
		rows, treeRail, divider, docRail = focusLayout(t, m)
		assertRailAt(t, rows, divider, docRail, treeRail)
		m = pressKey(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	}
}

func TestFocusRailWithMouseOff(t *testing.T) {
	// Mouse off removes a body row for the hint bar; the rail must span
	// exactly the pane rows and leave the hint row untouched.
	m := sizedTestModel(t, WithConfig(config.Config{Mouse: false}))
	rows, treeRail, divider, docRail := focusLayout(t, m)
	assertRailAt(t, rows, divider, treeRail, docRail)
	lines := strings.Split(ansi.Strip(m.render()), "\n")
	if hint := lines[m.bodyTop()+m.paneHeight()]; !strings.Contains(hint, "mouse off") {
		t.Fatalf("row below the body is not the mouse hint: %q", hint)
	}

	m = pressKey(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	rows, treeRail, divider, docRail = focusLayout(t, m)
	assertRailAt(t, rows, divider, docRail, treeRail)
}

func TestFocusRailStaysPutWhileDragging(t *testing.T) {
	// Dragging the divider highlights the divider column with ┃ while the
	// rail stays on the tree; the two glyphs never share a column.
	m := sizedTestModel(t)
	treeW, _, _ := SplitWidths(m.innerWidth(), m.ratio)
	next, _ := m.Update(tea.MouseClickMsg{X: m.frameLeft() + treeW, Y: m.bodyTop() + 2, Button: tea.MouseLeft})
	m = next.(Model)
	if !m.dragging {
		t.Fatal("divider click did not start a drag")
	}
	rows, treeRail, _, docRail := focusLayout(t, m)
	for i, row := range rows {
		cells := []rune(row)
		if cells[treeRail] != '▌' || cells[docRail] != ' ' {
			t.Fatalf("drag moved the rail on body row %d: %q", i, row)
		}
		if cells[m.frameLeft()+treeW] != '┃' {
			t.Fatalf("drag rule missing on body row %d: %q", i, row)
		}
	}
}

func TestTabIgnoredWhileHelpOpen(t *testing.T) {
	m := sizedTestModel(t)
	m = pressKey(t, m, tea.KeyPressMsg{Code: '?', Text: "?"})
	if m.overlay != overlayHelp {
		t.Fatal("? did not open the help overlay")
	}

	m = pressKey(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.focus != FocusTree {
		t.Fatalf("tab under the help overlay moved focus to %v", m.focus)
	}
	// The dimmed base under the overlay still shows the rail on the tree.
	lines := strings.Split(ansi.Strip(m.render()), "\n")
	if cells := []rune(lines[m.bodyTop()]); cells[m.frameLeft()] != '▌' {
		t.Fatalf("rail missing under the help overlay: %q", lines[m.bodyTop()])
	}
}

func TestTabKeepsSelectionAndDemotesCursor(t *testing.T) {
	m := sizedTestModel(t)
	m = clickRow(t, m, 2)
	selected := m.selected
	if selected == "" {
		t.Fatal("clicking a row did not select a file")
	}
	body := func(m Model) string {
		lines := strings.Split(m.render(), "\n")
		return strings.Join(lines[m.bodyTop():m.bodyTop()+m.paneHeight()], "\n")
	}
	if active := body(m); !strings.Contains(active, "\x1b[1;7m") {
		t.Fatalf("tree cursor is not reverse video while the tree is focused:\n%s", active)
	}

	m = pressKey(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.selected != selected {
		t.Fatalf("tab changed the selection from %q to %q", selected, m.selected)
	}
	// The open file is still listed, but only its cursor styling was demoted.
	inactive := body(m)
	if strings.Contains(inactive, "7m") {
		t.Fatalf("tree cursor is still reverse video while the viewer is focused:\n%s", inactive)
	}
	if !strings.Contains(inactive, "\x1b[4m") {
		t.Fatalf("tree cursor is not underlined while the viewer is focused:\n%s", inactive)
	}
	if !strings.Contains(ansi.Strip(inactive), "• "+strings.TrimPrefix(selected, m.root+"/")) {
		t.Fatalf("selected file no longer visible after tab:\n%s", ansi.Strip(inactive))
	}
}
