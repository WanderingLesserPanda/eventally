// D64 (2026-12-08, user-approved decision - fb 2026-12-08 mockup round):
// the Accounts list page moves to the Categories "white window" treatment
// with option B stats:
//   - ONE full-bleed white window (1px border, 10px radius) around the whole
//     list, filling the pane height; long lists scroll INSIDE it (the last
//     card is cut at the window's bottom edge), with the small gap to the
//     version footer (Categories precedent: D38/D42 B2 + D60's no-page-
//     scrollbar guard, adapted: here the WINDOW scrolls, so no 100vh cap).
//   - Option B: the dark Net worth hero is replaced by THREE separate
//     bordered stat cards, equal width, 14px gaps, no shared dividing line;
//     the + New account button sits at the row's right edge. D80a
//     (2026-12-14) supersedes the button placement: it moves to the page
//     header row (the D80 .pane-head-action slot), leaving a three-card
//     hero.
//   - User pick 2026-12-08: ALL THREE stat cards light (no dark treatment;
//     the dark net-worth row drawn on the mobile board is withdrawn - a
//     negative net worth still reads in the danger colour via .stat-value.neg).
//   - Mobile (<=760px, fb mobile board): the three cards merge into one
//     bordered container of three stacked rows (1px horizontal dividers,
//     label+subline left / value right); + New account full width below
//     (D80a: the button no longer sits in the hero - see the D80a re-pin
//     in d80a_test.go).
//
// Pins: the window height chain (min-height:0 on the flex ancestors so the
// document never grows a scrollbar), the window box, option B's card row,
// the absence of the dark hero, and the mobile container mechanics.
package web

import (
	"strings"
	"testing"
)

func TestD64WhiteWindowHeightChain(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// main must stop growing past the pane, otherwise the page scrolls
	// again (the D60 failure mode) and the window's internal scroll never
	// engages. Scoped to the accounts window so Categories is untouched.
	if !hasRule(css, "main.container-bleed:has(.acct-window)", "min-height: 0;") {
		t.Errorf("D64: main.container-bleed:has(.acct-window) must set min-height: 0 - without it the flex main grows with its content and the page scrolls instead of the window")
	}
	if !strings.Contains(css, "flex: 1 1 auto; min-height: 0; display: flex; flex-direction: column;") {
		t.Errorf("D64: .container-bleed .acct-page must be the flex pass-through (flex:1 1 auto, min-height:0, column) between main and the window")
	}
	if !strings.Contains(css, "flex: 1 1 auto; min-height: 0; overflow-y: auto;") {
		t.Errorf("D64: .container-bleed .acct-window must be flex:1 1 auto + min-height:0 + overflow-y:auto (the window fills the pane and scrolls inside)")
	}
	// The window box: Categories' 1px/10px language + the small footer gap.
	for _, frag := range []string{
		"border-radius: 10px;",
		"background: var(--card); border: 1px solid var(--line);",
		"margin-bottom: 0.25rem;",
	} {
		idx := strings.Index(css, ".container-bleed .acct-window")
		if idx < 0 {
			t.Fatalf("D64: the .container-bleed .acct-window rule is missing entirely")
		}
		if !strings.Contains(css[idx:idx+900], frag) {
			t.Errorf("D64: the window rule is missing %q", frag)
		}
	}
	// The D60-style caps: without them the window (flex:1) sizes to its
	// content and the DOCUMENT scrolls - measured chrome rounded up.
	for _, frag := range []string{
		"max-height: calc(100vh - 157px);", // desktop: pane-head + margins + footer (+ 50px D68a app bar; D38a: re-measured -> 157)
		"max-height: calc(100vh - 152px);", // mobile: + 50px app bar + taller mobile chrome (D38a: re-measured -> 152)
	} {
		if !strings.Contains(css, frag) {
			t.Errorf("D64: missing the window's %s cap - the document would scroll instead of the window", frag)
		}
	}
}

func TestD64OptionBStatCards(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// Option B: three EQUAL separate cards (the dark hero's 1.4fr is gone)
	// with the 14px gap from the decision. D80a re-pin: the fourth column
	// was the + New account button, which moved to the page header row.
	if !strings.Contains(css, "grid-template-columns: 1fr 1fr 1fr; gap: 0.875rem; margin-bottom: 1.4rem;") {
		t.Errorf("D64: .acct-hero must be option B - three equal 1fr cards, 14px (0.875rem) gaps (D80a: no button column)")
	}
	if strings.Contains(css, "1.4fr 1fr 1fr auto") {
		t.Errorf("D64: the old hero grid (1.4fr first column) is still present - option B uses three equal cards")
	}
	// The dark hero treatment must be gone from the CSS entirely.
	if strings.Contains(css, "hero-stat") {
		t.Errorf("D64: the dark .hero-stat treatment is still in app.css - the user chose all three stat cards light")
	}
	// And from the template (the class must not be re-applied).
	html := shapeRead(t, "templates/reference_accounts.html")
	if strings.Contains(html, "hero-stat") {
		t.Errorf("D64: the template still carries the hero-stat class")
	}
	// The light treatment is the shared .acct-stat base (border + radius);
	// a negative net worth colours via .stat-value.neg.
	if !strings.Contains(css, "background: var(--card); border: 1px solid var(--line); border-radius: 12px;") {
		t.Errorf("D64: the light stat card treatment (.acct-stat base) changed - all three cards share it")
	}
	if !strings.Contains(css, ".acct-stat .stat-value.neg { color: var(--danger); }") {
		t.Errorf("D64: the .neg danger colour for a negative net worth value is gone")
	}
}

func TestD64MobileStatContainer(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// <=760px: the cards merge into ONE bordered container of stacked rows.
	if !strings.Contains(css, ".acct-hero .acct-stat + .acct-stat { border-top: 1px solid var(--line); }") {
		t.Errorf("D64: the mobile rows need the 1px horizontal divider (.acct-stat + .acct-stat border-top)")
	}
	if !strings.Contains(css, "border-radius: 10px 10px 0 0;") {
		t.Errorf("D64: the mobile container's top corners (first row) must be rounded 10px 10px 0 0")
	}
	if !strings.Contains(css, "border-radius: 0 0 10px 10px;") {
		t.Errorf("D64: the mobile container's bottom corners (last row) must be rounded 0 0 10px 10px")
	}
	// Row anatomy: label + subline left, value right on the same line.
	if !strings.Contains(css, `grid-template-areas: "label value" "sub value";`) {
		t.Errorf("D64: the mobile stat row must place label+subline left and the value right (grid areas)")
	}
	// The container outline is one unbroken box: every row (including the
	// middle) keeps the side borders - the board shows continuous left/right
	// edges through the middle row.
	if !strings.Contains(css, "border-left: 1px solid var(--line); border-right: 1px solid var(--line);\n    border-top: 0; border-bottom: 0; border-radius: 0;") {
		t.Errorf("D64: the mobile rows must keep the container's side borders (border-left/right 1px, top/bottom 0) so the outline is unbroken through the middle row")
	}
	// D80a: the mobile + New account button no longer sits in the hero
	// (it moved to the page header row), so the full-width-row pin is
	// replaced by an absence check.
	if strings.Contains(css, "grid-column: 1 / -1; width: 100%; justify-self: stretch;") {
		t.Errorf("D64 (D80a re-pin): the mobile hero button row is gone - the button now lives in the page header row")
	}
}

func TestD64WindowAndBleedWiring(t *testing.T) {
	// Template: the list branch is wrapped in the window.
	html := shapeRead(t, "templates/reference_accounts.html")
	if !strings.Contains(html, `<div class="acct-window">`) {
		t.Errorf("D64: the accounts list is not wrapped in <div class=\"acct-window\">")
	}
	// Handler: the list page opts into the bleed like Categories does.
	goSrc := shapeRead(t, "reference_accounts.go")
	if !strings.Contains(goSrc, `"Bleed":         true,`) {
		t.Errorf("D64: listAccounts must render with Bleed: true (the container-bleed class is how the window gets its full-bleed frame)")
	}
}
