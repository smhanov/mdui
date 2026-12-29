# T019: Visual indication of the active pane
Readiness: ready

## Outcome and scope
GitHub issue #7: pressing `tab` switches which pane receives keys, but nothing
on screen changes. The user cannot tell whether `pgdn` will move the file
list or scroll the document, because the tree's reverse-video cursor row looks
"active" even while the viewer has focus.

Desired behavior:
- Pressing `tab` or `shift+tab` produces an immediate, unmistakable visual
  change: the focused pane is marked, the other pane is not.
- The mark is persistent (not a flash), costs no layout space, and survives
  every existing state (overlays, prompts, scrollbars, mouse-off hint bar,
  narrow terminals down to the hard minimum).
- The tree's cursor row no longer looks like an active selection while the
  viewer is focused, but the selected file stays visible.
- The status bar names the focused pane so the cue does not depend on
  noticing a glyph.
- `?` help and the README describe the cue.

Expected versus actual today: `Model.focus` toggles correctly
(`internal/app/app.go:521-528`) and keys are routed by it (`:532-544`), but
`render()` (`:562-607`) never reads `m.focus`; the only divider state is
`m.dragging`, and the tree always paints the cursor with the reverse-video
`style.TreeSelected` (`internal/tree/view.go:135-136`).

Explicit non-goals (follow-up candidates, record separately if wanted):
- Mouse clicks or wheel events moving focus. Today a click selects a row and
  the wheel scrolls the hovered pane without changing `m.focus`
  (`handleTreeClick` `:1005`, `handleMouseWheel` `:1109-1112`); the spec's
  mouse table (`specs.md:287-297`) does not ask for focus changes.
- Making `shift+tab` reverse direction (with two panes both keys toggle).
- Dimming the inactive viewer's rendered markdown (see rejected options).
- Pane borders or per-pane title rows (cost a row and move every hit-test).
- Any change to key routing, scroll behaviour, or divider dragging.

## Context and prerequisites
Verified current state (2026-12-29, checkout at `033893d`, lipgloss v2.0.6,
bubbletea v2.1.1):
- Focus state: `type Focus` at `internal/app/app.go:71-79`, field `focus` at
  `:89`, initialised to `FocusTree` in `New` (`:302`). Only the `tab` /
  `shift+tab` case (`:521-528`) writes it. While an overlay, the search
  prompt, the command prompt, or tree type-to-search is active, keys are
  consumed before that case, so focus cannot change underneath them.
- Shell render: `render()` joins `m.tree.View(treeW, panesH)`,
  `renderDivider(divW, panesH, m.dragging)`, and `m.viewer.View(viewerW,
  panesH)` horizontally (`:576-581`) inside `style.Frame` (one-cell rounded
  border). Content starts at terminal column `frameLeft()` = 1
  (`:620-622`); the divider is at column `frameLeft()+treeW`.
- Each pane already has a one-cell left inset: `style.Pane` is
  `Padding(0, 1)` (`internal/style/styles.go:37-38`) and the scrollbar
  variant `style.PaneScroll` is `PaddingLeft(1)` (`:41-42`). Text width in
  both panes is therefore `width-2` today, and the left inset cell is always
  blank. That cell is the focus rail's home; no width changes.
- lipgloss v2 facts checked in the pinned module source:
  - `Style.Width(i)` is the **total** block width including padding and
    borders ("your styled content will exactly equal the size set here",
    `set.go:283-285`), which is why `style.Pane.Width(width)` renders exactly
    `width` cells with `width-2` text columns.
  - `Style.Render` applies padding **before** `Height` (`style.go` Render:
    padLeft/padRight, then `alignTextVertical`). Rows that lipgloss adds to
    reach `Height` get no padding. The tree's `visibleLines`
    (`internal/tree/view.go:63-78`) returns fewer rows than `height` for a
    short tree, so the tree must pad its own rows to draw a continuous rail.
    The viewer is safe: `viewport.FillHeight = true`
    (`internal/viewer/model.go:114`) and the scrollbar path pads explicitly.
- Tree cursor: `renderRow` picks `rowStyle` in `internal/tree/view.go:133-143`
  (`selected` → `style.TreeSelected`, reverse + bold, `styles.go:81-83`).
  `tree.Model` (`internal/tree/model.go:32-42`) has no focus notion;
  `SetHeight` (`:100-108`) is the existing setter pattern to mirror.
- Viewer render: `View` at `internal/viewer/model.go:398-431`, two paths
  (`PaneScroll` at `:425`, `Pane` at `:430`). Value receiver; `View` already
  works on a copy (`m.viewport.SetWidth` mutates only the copy).
- Status bar: `statusRight()` (`internal/app/app.go:1235-1272`) is a
  precedence chain; the default hint is built at `:1267`
  (`"f find · ? help · q quit"`). `renderStatus` (`:1163-1202`) drops the
  right block first when the left label leaves no room.
- Palette: the chrome is deliberately sparse (`styles.go:1-6`): ANSI 8
  "muted" for rules, bold for "active" (`DividerActive`, `ScrollThumb`),
  reverse for the status bar and tree cursor. Glyphs in use: `│` divider and
  scrollbar track, `┃` divider while dragging, `▐` scrollbar thumb.
- Tests that pin the areas touched here and must stay green:
  `internal/app/app_test.go:15-41` (`TestRenderShell`: exact 100×30,
  contains `"│"`, `"? help · q quit"`, `"no file selected"`),
  `:112-146` (`TestTreeKeysUpdateStatusBar`, tab at `:138`),
  `internal/app/mouse_test.go:140,199` (assert `┃` present while dragging
  and absent after release — the rail must not reuse `┃`),
  `internal/app/interaction_test.go:17-59` (fails if the help overlay
  truncates at the default window), `:61-77` (80×24), `:97` (hint
  substring), `internal/tree/view_test.go` (exact pane sizes),
  `internal/viewer/model_test.go:15-55` (scrollbar render).
- Spec: `specs.md:281-282` and `:308` define `Tab`/`Shift+Tab` as pane
  focus switching but prescribe no indicator.
- `.plans/` is ignored by `.gitignore` (verified with `git check-ignore`).

## Implementation overview
Three cues, all derived from the existing `m.focus`, none of which change
any pane's width, height, text column, or hit-test column:

1. **Focus rail (primary cue).** The focused pane draws a bold `▌` (left
   half block) in its existing one-cell left inset on every body row; the
   unfocused pane leaves that cell blank as today. The rail hugs the frame
   (tree) or the divider (viewer), so the eye reads "the stripe is on the
   active pane". Both panes gain a tiny focus API — `SetActive(bool)` on
   `tree.Model` and `viewer.Model` — and the root `render()` passes focus
   into copies of the children right before calling `View`. Deriving focus at
   render time (instead of storing it in the children when `tab` is pressed)
   means no future focus change can forget to sync the children. Children
   default to inactive so every existing tree/viewer unit test renders
   byte-for-byte as before.
2. **Tree cursor demoted when inactive.** `renderRow` uses a new
   `style.TreeSelectedInactive` (underline, no reverse) when the tree is not
   focused, so the reverse-video "selected" look means "this pane takes your
   keys". The open file stays visible and identifiable.
3. **Status bar names the pane.** The default right-block hint becomes
   `tree · f find · ? help · q quit` or `doc · f find · ? help · q quit`,
   giving an explicit textual cue on the high-contrast reverse-video row and
   a fallback for terminals that render bold poorly.

Plus one sentence each in `internal/style/help.md` and `README.md`.

Design decisions and rejected alternatives:
- Rail glyph `▌` (U+258C), styled bold like `DividerActive`/`ScrollThumb`.
  Rejected: `┃` — it already means "divider is being dragged" and
  `mouse_test.go:140,199` assert on it; a leaning divider (`▌`/`▐` on the
  divider column) — half a cell is too subtle and `▐` is the scrollbar
  thumb; pane borders or title rows — cost a row and shift `bodyTop()`,
  `paneHeight()`, and `regionAt`; dimming the inactive viewer — Glamour
  output contains SGR resets that would defeat a wrapper style, leaving a
  half-dimmed document. `▎`/`▍` are thinner variants of the same idea if
  `▌` reads too heavy next to the muted rule; it is one constant.
- Inactive cursor = underline. Bold-only would collide with bold directory
  rows; muted foreground would hide the open file.
- Status names `tree` / `doc`: short enough not to push the hint block out
  at 80 columns, matching the codebase's "tree" and the README's "document".
  Only the default hint is prefixed; transient hints (table clipped, resize)
  keep priority, and the rail remains visible in those states.

## Implementation steps
Working directory: `/Users/smhanov/mdui`. Run `go test ./...` after each step.

1. Styles and glyph — `internal/style/styles.go`:
   - Add `const FocusRailGlyph = "▌"` beside the package doc.
   - Add `FocusRail = lipgloss.NewStyle().Bold(true)` (active rail glyph).
   - Add `PaneRail = lipgloss.NewStyle().PaddingRight(1)`: the pane frame
     while active, when the rail occupies the left inset.
   - Add `PaneScrollRail = lipgloss.NewStyle()`: the scrollbar variant; the
     rail takes the left inset and the bar the right edge, so no padding.
   - Add `TreeSelectedInactive = lipgloss.NewStyle().Underline(true)`.
   - Leave `Pane`, `PaneScroll`, and `TreeSelected` untouched for other
     callers. Checkpoint: `go build ./...`; no behaviour change yet.

2. Tree focus API and rail — `internal/tree/model.go`, `internal/tree/view.go`:
   - Add `active bool` to `Model` (zero value false = today's look) and
     `func (m *Model) SetActive(active bool)` beside `SetHeight`
     (`model.go:100-108`).
   - In `View` (`view.go:13-40`), keep `innerWidth := width-2`. When
     `m.active`: append `""` to `lines` until `len(lines) == height` (so the
     rail spans the full pane even for a short or empty tree — lipgloss's
     `Height` padding would otherwise add bare rows without the rail), then
     prefix every line with `style.FocusRail.Render(style.FocusRailGlyph)`
     and render through `style.PaneRail.Width(width).Height(height).
     MaxHeight(height)`. When inactive, keep the current `style.Pane` path
     byte-for-byte.
   - In `viewWithScrollbar` (`view.go:42-61`), lines are already padded to
     `height`; when `m.active` prefix the rail the same way and render
     through `style.PaneScrollRail` instead of `style.PaneScroll`. Text
     width stays `width-2`, bar stays in the last cell.
   - In `renderRow` (`view.go:133-143`), use `style.TreeSelectedInactive`
     for the cursor row when `!m.active`.
   - Checkpoint: add to `internal/tree/view_test.go`:
     (a) a 2-file tree at 30×6 with `SetActive(true)` renders exactly 6 lines
     of width 30, every line starting with `▌`, text still starting at
     column 2 (`"  • alpha.md"`-style content unchanged);
     (b) the same tree with `SetActive(false)` contains no `▌`;
     (c) a 20-file tree at 20×5 with the scrollbar and `SetActive(true)`:
     width 20, first cell `▌`, last cell `│`/`▐`;
     (d) inactive cursor row output contains `\x1b[4m` and not `\x1b[7m`;
     active contains `\x1b[7m`.

3. Viewer focus API and rail — `internal/viewer/model.go`:
   - Add `active bool` and `SetActive(bool)` next to `SetSize`.
   - In `View` (`model.go:398-431`), both paths: when `m.active`, prefix
     each of the `height` lines with the rail glyph and render through
     `style.PaneScrollRail` (scrollbar path, `:425`) or `style.PaneRail`
     (`:430`). `viewport.FillHeight` already yields exactly `height` lines
     on the plain path; the scrollbar path pads explicitly.
   - Checkpoint: add to `internal/viewer/model_test.go`: with
     `SetActive(true)`, a long document at 40×5 renders 5 lines of width 40
     starting with `▌` and ending in `│`/`▐`; a short document at 40×3
     renders 3 lines starting with `▌`; `SetActive(false)` output is
     identical to today (no `▌`).

4. Root render and status — `internal/app/app.go`:
   - In `render()` (`:576-581`) render through copies so focus is always
     derived from `m.focus`:
     `tv := m.tree; tv.SetActive(m.focus == FocusTree)` and
     `vv := m.viewer; vv.SetActive(m.focus == FocusViewer)`, then
     `tv.View(treeW, panesH)` / `vv.View(viewerW, panesH)`. `renderDivider`
     and `JoinHorizontal` are unchanged.
   - Add `func (m Model) focusName() string` returning `"tree"` or `"doc"`.
     In `statusRight()` (`:1267`) build the default hint as
     `m.focusName() + " · f find · ? help · q quit"`. Leave every earlier
     branch of the precedence chain as is.
   - Checkpoint: new `internal/app/focus_test.go` using the existing helpers
     (`sizedTestModel`, `pressKey` from `mouse_test.go`/`app_test.go`):
     (a) fresh model at 100×30: in `ansi.Strip(m.render())`, every body row
     (`bodyTop() .. bodyTop()+paneHeight()-1`) has `▌` at column
     `frameLeft()` and a space at column `frameLeft()+treeW+1`; status
     contains `"tree · f find"`;
     (b) after `tab`: the two columns swap and status contains
     `"doc · f find"`; `m.focus == FocusViewer`;
     (c) after `shift+tab`: back to (a);
     (d) pressing `tab` with the help overlay open leaves focus and the rail
     unchanged;
     (e) the whole render is still exactly 100×30 and 80×24 with the rail
     present, and the divider column still reads `│`;
     (f) with `WithConfig(config.Config{Mouse: false})` the rail still spans
     the pane above the mouse hint row.

5. Docs — `internal/style/help.md`, `README.md`:
   - `help.md` prose (lines 17-23): add a short clause such as "The active
     pane shows a bright stripe on its left edge." Keep it inside the
     existing paragraph so no extra wrapped line appears at the overlay
     width; `TestHelpOverlayOpensAndDismisses` fails if the overlay starts
     truncating, and `TestHelpMarkdownListsImplementedKeys` must still find
     every listed key.
   - `README.md` Keys table row `Tab` / `Shift+Tab` (`:72`) stays; add one
     sentence to the paragraph after the table (`:90-94`) naming the stripe
     and the status-bar label.

6. Run the gates in Verification, do the manual terminal check, record
   evidence below, then complete per the skill (plan-ID grep gate, move to
   Done).

## Verification
From `/Users/smhanov/mdui`:
- `gofmt -l .` prints nothing.
- `go vet ./...` exits 0.
- `go test ./...` passes, including the new tree, viewer, and app focus
  tests and every test listed under Context.
- `go test ./internal/tree ./internal/viewer ./internal/app -run 'View|Focus|Scroll|Status|Help|Render' -v`
  shows the rail, cursor, status, and unchanged-size cases passing.
- `git diff --check` is clean.
- Manual check in a real terminal (unit tests cannot judge the glyph):
  `go run . /path/to/docs` at ≥80×24. Verify: the stripe sits on the tree at
  startup; `tab` moves it to the document and the tree cursor becomes an
  underline; `shift+tab` moves it back; the status bar says `tree` / `doc`;
  the stripe spans the full pane height for a one-file folder and for a
  short document, with and without scrollbars; dragging the divider still
  shows `┃` in the divider column while the stripe stays put; `?` overlay
  still fits without the "resize" truncation line; `m` (mouse off) keeps
  the stripe; the help text and README mention the cue. If `▌` reads too
  heavy beside the muted frame rule, switch `FocusRailGlyph` to `▎` and
  re-check.
- Plan-ID gate at the checkout root prints nothing:
  `git grep -nIE '(^|[^A-Za-z0-9_])T[0-9]{3,}([^0-9]|$)' -- . ':!.plans' | grep -v 'repo-todo:ignore'`

## Acceptance criteria
- [x] AC1: Given a fresh model, when it renders, the focused (tree) pane's
      left inset cell is `▌` on every body row, the other pane's is a space,
      and the rendered shell is exactly `width×height` with the same text
      columns as before. (focus_test a, e)
- [x] AC2: Given the tree is focused, when `tab` is pressed, the rail moves
      to the viewer on the very next render, `m.focus == FocusViewer`, and
      `shift+tab` returns it. (focus_test b, c)
- [x] AC3: Given the viewer is focused, the tree's cursor row is rendered
      with underline and without reverse video, and with reverse + bold when
      the tree is focused; the selected path is unchanged by `tab`.
      (tree view_test d)
- [x] AC4: Given a tree or document shorter than its pane, the rail still
      spans the full pane height, with and without a visible scrollbar.
      (tree view_test a, c; viewer model_test)
- [x] AC5: Given the default status hint is showing, it starts with the
      focused pane's name (`tree` or `doc`); transient hints and search
      feedback still take precedence and existing status tests pass.
      (focus_test a, b)
- [x] AC6: All existing tests pass unchanged, including divider `┃`
      drag assertions, 80×24 help overlay, and exact pane sizes; the
      divider, scrollbars, and hit-testing columns are unchanged.
- [x] AC7: `?` help and the README describe the active-pane cue, and the
      help overlay is not truncated at the default window size.

## Risks and recovery
- Risk: lipgloss pads short blocks to `Height` without padding, which would
  leave gaps in the rail. Mitigate by padding rows inside `tree.View` before
  rendering (step 2) and asserting a short-tree full-height rail (AC4).
  (Confirmed during implementation: the explicit padding is required.)
- Risk: a bold half-block beside the muted frame/divider rule may look like a
  doubled border on some fonts. The glyph is one constant; `▎`/`▍` are
  thinner alternatives, and the status-bar label is the fallback cue.
- Risk: terminals without bold show an unchanged-colour `▌`; it is still a
  solid block distinct from the thin `│` rules, and the status label covers
  the remainder.
- Risk: the 7-character status prefix drops the hint block slightly earlier
  on long paths at 80 columns. That is the existing drop-right behaviour; the
  rail remains. Shorten to `t`/`d` only if the manual check shows a problem.
- Risk: help prose grows the overlay past the default height and trips the
  truncation test. (Confirmed during implementation: at 100×30 the overlay is
  exactly at its 28-row limit, so the sentence was appended to the final
  paragraph, whose last line had room, instead of the paragraph near the
  `tab` row.)
- Rollback: every change is additive (new styles, `active` fields defaulting
  to false, prefix on one hint string). Reverting the two `SetActive` lines
  in `render()` and the hint prefix restores the previous look entirely.

## Progress and handoff
- Completed: implementation steps 1–6 (2026-12-29). Changed files:
  `internal/style/styles.go` (`FocusRailGlyph`, `FocusRail`, `PaneRail`,
  `PaneScrollRail`, `TreeSelectedInactive` with `UnderlineSpaces(true)`,
  `WithRail`), `internal/tree/model.go` (`active`, `SetActive`),
  `internal/tree/view.go` (rail on both paths with explicit row padding,
  inactive cursor style), `internal/viewer/model.go` (`active`, `SetActive`,
  rail on both paths), `internal/app/app.go` (focus derived onto child
  copies in `render()`, `focusName()` prefix on the default hint),
  `internal/style/help.md` and `README.md` (cue documented).
- Tests added: `internal/tree/view_test.go`
  (`TestViewActiveRailSpansShortPane`, `TestViewActiveRailWithScrollbar`,
  `TestViewCursorStyleFollowsActive`), `internal/viewer/model_test.go`
  (`TestViewerActiveRailKeepsLayout`), `internal/app/focus_test.go`
  (`TestFocusRailFollowsTab`, `TestFocusRailKeepsShellSize` at 100×30,
  80×24, 60×15, `TestFocusRailWithMouseOff`,
  `TestFocusRailStaysPutWhileDragging`, `TestTabIgnoredWhileHelpOpen`,
  `TestTabKeepsSelectionAndDemotesCursor`).
- Test adjustments (no weakening): three tree tests compared raw styled
  output for the cursor row; lipgloss emits per-run SGR sequences for any
  underline (reverse is one run), so those content checks now use
  `ansi.Strip` first. Shift+tab in bubbletea v2 is `KeyTab` + `ModShift`;
  there is no `KeyShiftTab`.
- Evidence (2026-12-29, from `/Users/smhanov/mdui`): `gofmt -l .` empty;
  `go vet ./...` ok; `go test ./...` all packages ok (incl. pty suite and
  `TestHelpOverlayOpensAndDismisses`); `git diff --check` clean; plan-ID
  grep gate printed nothing. Stripped frames at 100×30 dumped before and
  after `tab` show the rail on column 1 for every body row (including the
  padded rows of a two-file tree), then on the viewer's inset column after
  the divider, with the status hint reading `tree · f find …` / `doc · f
  find …`.
- Not run: a human looking at a real terminal to judge the `▌` glyph's
  weight next to the frame rule (geometry and placement are covered by the
  dumped frames and tests).
- Release (v0.1.1, chosen by the user over v0.2.0; 2026-12-29): feature
  committed as `728b491`, README pin as `0a9beb5`, annotated tag `v0.1.1`
  on `0a9beb5`, master and tag pushed. `GONOSUMDB='github.com/smhanov/*'
  GOPROXY=direct go list -m github.com/smhanov/mdui@v0.1.1` and the default
  proxy both printed `github.com/smhanov/mdui v0.1.1`; a direct `go install`
  into a temp `GOBIN` followed by `--version` printed `mdui v0.1.1`.
  GitHub release: https://github.com/smhanov/mdui/releases/tag/v0.1.1 (not
  draft, not prerelease). Issue #7 closed with a comment linking the
  release (`closedAt` 2026-12-29T17:26:08Z).
- Installs updated to v0.1.1 via `go install github.com/smhanov/mdui@v0.1.1`
  on each host, placed where v0.1.0 already lived (2026-12-29): steve-air
  `/opt/homebrew/bin/mdui`; e14 `/usr/local/bin/mdui` (via passwordless
  `sudo install`) and `~/go/bin/mdui`; aorus `~/go/bin/mdui`. Each prints
  `mdui v0.1.1`. On aorus `~/go/bin` is only on PATH in interactive shells
  (`.bashrc:146`), which is unchanged from before.
- Remaining/blocker: none.
- Next action: none. Optional follow-up candidates (not captured): mouse
  click / wheel moving focus; context-aware status hints per pane.
