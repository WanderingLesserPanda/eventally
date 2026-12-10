package web

import (
	"strings"
	"testing"
)

// D69 (2026-12-09, user-approved): the Accounts nav row keeps its link to
// the board; the caret becomes a dedicated toggle button on the right edge
// (full-height hit zone) that toggles the nested type list and never
// navigates. The type list server-renders expanded on every /accounts page
// (supersedes D58a's collapsed default). D69a (2026-12-09, user-approved):
// the caret glyph is an inline SVG filled triangle at 1.25em (Line Awesome
// is line-style only - no filled caret exists in the font), and the nav
// scrolls itself when the expanded tree outgrows the sticky pane. These are
// static shape checks - the fixed patterns are present and the superseded
// patterns are gone; the headless-browser gate (d69-gate.mjs) complements
// them with measured geometry, click behaviour, and scroll behaviour.

func TestD69NavShape(t *testing.T) {
	page := shapeRead(t, "templates/layout.html")
	css := shapeRead(t, "static/app.css")

	// The row: board link + dedicated caret button. D69e: the tree's
	// server-side default is open only on the accounts pages; the rendered
	// /accounts output keeps the `open` initial state. D69g: the caret
	// BUTTON carries the same server-rendered initial state (open class +
	// aria-expanded), so a fresh accounts-page load paints the caret
	// already rotated - no right-to-down animation on page change (the
	// class used to be Alpine-applied after first paint).
	for _, want := range []string{
		`<div class="acct-tree" x-data="{ open: {{if hasPrefix .Path "/accounts"}}true{{else}}false{{end}} }">`,
		`<div class="acct-nav-row{{if hasPrefix .Path "/accounts"}} active{{end}}">`,
		`<a href="/accounts" class="acct-nav-link">Accounts</a>`,
		`<button type="button" class="acct-caret-btn{{if hasPrefix .Path "/accounts"}} open{{end}}" :class="{ open: open }" aria-expanded="{{if hasPrefix .Path "/accounts"}}true{{else}}false{{end}}" :aria-expanded="open" aria-label="Toggle account types" @click="open = !open"><span class="caret acct-caret" aria-hidden="true"><svg viewBox="0 0 16 16" aria-hidden="true" focusable="false"><path d="M5 2.5 L11.5 8 L5 13.5 Z" fill="currentColor"/></svg></span></button>`,
		`<div class="acct-type-list{{if hasPrefix .Path "/accounts"}} open{{end}}" :class="{ open: open }">`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("layout.html missing %q", want)
		}
	}

	// D69d: the fallback branch is gone - the tree renders on every daily
	// page, so the plain-link fallback must not come back. D69e: the
	// always-open initial state is gone too. D69g: the always-static caret
	// button is gone - it now carries the conditional open state.
	for _, gone := range []string{
		`<a href="/accounts" class="{{if hasPrefix .Path "/accounts"}}active{{end}}">Accounts</a>`,
		`{{if .TypeCounts}}`,
		`<div class="acct-tree" x-data="{ open: true }">`,
		`<div class="acct-type-list open" :class="{ open: open }">`,
		`<button type="button" class="acct-caret-btn" :class="{ open: open }" :aria-expanded="open"`,
	} {
		if strings.Contains(page, gone) {
			t.Errorf("layout.html still contains the superseded %q", gone)
		}
	}

	// The superseded D58a caret-in-anchor markup is gone.
	for _, gone := range []string{
		"acct-nav-head",
		`@click.stop="open = !open"`,
	} {
		if strings.Contains(page, gone) {
			t.Errorf("layout.html still contains the superseded %q", gone)
		}
	}

	// CSS: the row is a flex row (this selector now wins specificity over
	// .sidenav a's display:block, so the caret is structurally right-
	// aligned); the button owns the right edge with a full-height zone, a
	// distinct hover, and a row-text-sized glyph.
	if !hasRule(css, ".sidenav .acct-nav-row", "display: flex;") {
		t.Error("css: missing the .sidenav .acct-nav-row flex row")
	}
	if !hasRule(css, ".sidenav .acct-nav-row .acct-nav-link", "flex: 1;") {
		t.Error("css: missing the .acct-nav-link flex: 1")
	}
	if !hasRule(css, ".acct-caret-btn", "padding: 0 0.55rem;") {
		t.Error("css: missing the caret button hit-zone padding")
	}
	if !hasRule(css, ".acct-caret-btn", "min-width: 2.1rem;") {
		t.Error("css: missing the caret button minimum zone width")
	}
	if !hasRule(css, ".acct-caret-btn", "display: flex; align-items: center; justify-content: center;") {
		t.Error("css: missing the caret button centered glyph")
	}
	if !hasRule(css, ".acct-caret-btn:hover", "background: var(--beige);") {
		t.Error("css: missing the distinct caret-zone hover")
	}
	if !strings.Contains(css, "--beige: #F0E7D8;") {
		t.Error("css: missing the --beige variable (D69f unselected-row hover tone)")
	}
	if !hasRule(css, ".sidenav .acct-nav-row.active .acct-caret-btn:hover", "background: var(--band);") {
		t.Error("css: missing the active-row caret hover (darker peach --band)")
	}
	if !hasRule(css, ".acct-caret", "font-size: 1.25em;") {
		t.Error("css: missing the 1.25em caret (Option A size)")
	}
	if !hasRule(css, ".acct-caret svg", "display: block; width: 1em; height: 1em;") {
		t.Error("css: missing the SVG caret sizing")
	}
	if !hasRule(css, ".sidenav", "min-height: 0; overflow-y: auto;") {
		t.Error("css: missing the self-scrolling nav (D69a pane-overflow fix)")
	}
	if !hasRule(css, ".acct-caret-btn.open .acct-caret", "transform: rotate(90deg);") {
		t.Error("css: missing the caret rotation")
	}

	for _, gone := range []string{
		"acct-nav-head",
		"font-size: 0.65em",
	} {
		if strings.Contains(css, gone) {
			t.Errorf("app.css still contains the superseded %q", gone)
		}
	}
	if strings.Contains(page, `aria-hidden="true">&#9656;</span>`) {
		t.Error("layout.html still contains the superseded literal-caret markup")
	}

	// D69b: the nav scrollbar must not displace the rows. Same principle as
	// the Categories pane (D60a/D63): the track width is reserved from the
	// start (scrollbar-gutter: stable) out of the pane's existing 0.8rem
	// right whitespace (moved to the nav's padding-right, compensated by the
	// engine-reserved gutter --sbw-el / --sbw), so padding + reserved gutter
	// always equal 0.8rem and the row boxes keep a constant width.
	if !hasRule(css, ".sidenav", "scrollbar-gutter: stable; padding-right: calc(0.8rem - var(--sbw-el, var(--sbw, 0px)));") {
		t.Error("css: missing the D69b gutter-compensated nav strip")
	}
	if !hasRule(css, ".sidepane", "padding: 1rem 0 0.8rem 1rem;") {
		t.Error("css: the pane right padding must be 0 (moved to the nav strip, D69b)")
	}
	if !hasRule(css, ".side-foot", "margin-right: 0.8rem;") {
		t.Error("css: missing the footer's 0.8rem right strip (D69b)")
	}
	for _, gone := range []string{
		"padding: 1rem 0.8rem 0.8rem;",
		".sidenav { display: flex; flex-direction: column; gap: 0.1rem; flex: 1; min-height: 0; overflow-y: auto; }",
	} {
		if strings.Contains(css, gone) {
			t.Errorf("app.css still contains the superseded %q", gone)
		}
	}
	// The nav's real reserved gutter is published as --sbw-el (D63f
	// mechanism) and re-published on box changes and class toggles (the tree
	// open/close flips the overflow state at the same box size).
	for _, want := range []string{
		`nav.style.setProperty('--sbw-el'`,
		`attributeFilter: ['class']`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("layout.html missing the D69b gutter probe %q", want)
		}
	}
}

// TestD69dNavShape pins the D69d (2026-12-09, user-approved) nav fixes:
// (1) the selected Accounts row stays edged (border-radius 0) - the base
// 8px radius is a resting state only, matching every other selected nav
// item; (3) the nested row's highlight is an indented box that starts where
// the parent label starts (margin-left = the base 0.6rem padding + 3px
// transparent border) with the padding shrunk by exactly the same amount so
// the nested text, the right edge and the badge never move; the selected
// nested row uses the darker --band peach so the eye lands on the child -
// the page being viewed - instead of a merged same-colour two-row block.
// The headless gate (d69-gate.mjs W6) measures the rendered geometry.
func TestD69dNavShape(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	if !hasRule(css, ".sidenav .acct-nav-row.active", "border-radius: 0;") {
		t.Error("css: the selected Accounts row must stay edged (D69d issue 1)")
	}
	if !hasRule(css, ".sidenav .acct-type-row", "margin-left: calc(0.6rem + 3px);") {
		t.Error("css: missing the nested box indent (starts at the parent label, D69d)")
	}
	if !hasRule(css, ".sidenav .acct-type-row", "padding-left: calc(1.5rem - 0.6rem - 3px);") {
		t.Error("css: missing the compensating nested padding (text must not move, D69d)")
	}
	if !hasRule(css, ".sidenav .acct-type-row.active", "background: var(--band);") {
		t.Error("css: the selected nested row must use the darker --band peach (D69d, option B)")
	}

	// The superseded D69 shapes are gone: the full-width nested row (no
	// indent) and the same-colour selected nested row.
	for _, gone := range []string{
		"padding-left: 1.5rem;",
		".sidenav .acct-type-row.active { background: var(--sel); border-left-color: var(--accent); color: var(--accent); }",
		".sidenav .acct-nav-row.active { background: var(--sel); border-left-color: var(--accent); }",
	} {
		if strings.Contains(css, gone) {
			t.Errorf("app.css still contains the superseded D69d %q", gone)
		}
	}
}

// TestD69NavRender pins the rendered behaviour: the /accounts page carries
// the row (active) + toggle button with the tree expanded, and D69d: EVERY
// other daily page carries the same row + toggle + tree (the caret is
// visible and clickable regardless of the selected tab; render() supplies
// the type counts) but D69e: with the list COLLAPSED - navigating to a
// different tab closes it; only the accounts pages (the board and the
// type-filtered pages) start open. The superseded plain-link fallback is
// gone.
func TestD69NavRender(t *testing.T) {
	pool := testPool(t, testDSN(t))
	a, err := New(pool, "templates", t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	s := d37SeedBuild(t, pool)
	owner := d37Session(t, a, s.H, s.O)

	accounts := d37Body(t, d37GET(t, a, owner, "/accounts"))
	for _, want := range []string{
		`<div class="acct-nav-row active">`,
		`<a href="/accounts" class="acct-nav-link">Accounts</a>`,
		`<button type="button" class="acct-caret-btn open"`,
		`aria-expanded="true" :aria-expanded="open"`,
		`<div class="acct-type-list open"`,
	} {
		if !strings.Contains(accounts, want) {
			t.Errorf("/accounts missing %q", want)
		}
	}

	// D69d: a non-accounts daily page renders the row (inactive), the caret
	// button and the type tree with per-type counts. D69e: the list itself
	// renders collapsed (no open class) - only the accounts pages start open.
	dash := d37Body(t, d37GET(t, a, owner, "/"))
	for _, want := range []string{
		`<div class="acct-nav-row">`,
		`<a href="/accounts" class="acct-nav-link">Accounts</a>`,
		`<button type="button" class="acct-caret-btn"`,
		`aria-expanded="false" :aria-expanded="open"`,
		`<div class="acct-type-list" :class="{ open: open }">`,
		`class="acct-type-row`,
	} {
		if !strings.Contains(dash, want) {
			t.Errorf("dashboard missing %q (D69d: the tree renders on every daily page)", want)
		}
	}
	if strings.Contains(dash, `<div class="acct-type-list open"`) {
		t.Error("dashboard: the list must start collapsed on non-accounts pages (D69e)")
	}
	if strings.Contains(dash, `class="acct-caret-btn open"`) {
		t.Error("dashboard: the caret button must rest (no open class) on non-accounts pages (D69g)")
	}
	if strings.Contains(dash, `<a href="/accounts" class="">Accounts</a>`) {
		t.Error("dashboard: the superseded plain Accounts link fallback is back")
	}
}
