// D60 shape pins: the Categories card is capped to the window height and both
// panes scroll internally instead of the whole page scrolling (fb item 3,
// 2026-12-05). The parent (left) pane gets a LEFT-side scrollbar (direction
// rtl on the pane, ltr on the inner list so rows still run grip-name-count);
// the sub-table gets a right-side scrollbar (overflow both axes + a max-height
// cap). The .cat-body max-height is what keeps the card inside the window.
package web

import (
	"strings"
	"testing"
)

func TestD60InternalScroll(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// (1) The parent pane scrolls internally; direction rtl puts its scrollbar
	// on the LEFT edge, and the inner list is set back to ltr so each row still
	// reads grip - name - count left to right. D63: overflow is now
	// "hidden auto" - vertical scroll kept, horizontal clipped (rows never
	// overflow: the name ellipsizes) so scrollbar-gutter: stable does not
	// reserve a bottom gutter.
	if !hasRule(css, ".cat-pane", "overflow: hidden auto") {
		t.Errorf("D60/D63: .cat-pane missing overflow: hidden auto (internal vertical scroll, no bottom gutter)")
	}
	if !hasRule(css, ".cat-pane", "direction: rtl") {
		t.Errorf("D60: .cat-pane missing direction: rtl (left-side scrollbar)")
	}
	if !hasRule(css, ".cat-pane .cat-list", "direction: ltr") {
		t.Errorf("D60: .cat-pane .cat-list missing direction: ltr (rows stay left-to-right)")
	}

	// (2) The sub-table scrolls vertically inside the right card: both axes
	// auto + a max-height cap (viewport minus the detail header/total/link).
	if !hasRule(css, ".cat-subtable-wrap", "overflow: auto") {
		t.Errorf("D60: .cat-subtable-wrap missing overflow: auto (both-axis internal scroll)")
	}
	if !hasRule(css, ".cat-subtable-wrap", "max-height: calc(100vh - 23.75rem)") {
		t.Errorf("D60: .cat-subtable-wrap missing the max-height cap (D68a: 24.125rem; D57c: +6px -> 23.75rem)")
	}

	// (3) The Categories body is capped at the window height so the panes have
	// real headroom to scroll inside instead of the page scrolling. D60c: the
	// offset rounds the measured chrome (232.6px) up to 233px so the page can
	// never overflow by a sub-pixel (see TestD60c). D68a: +50px app bar
	// (233px -> 283px; 50px at every width). D38a: head -4px, footer -15.2px
	// (283px -> 267px, re-measured).
	if !hasRule(css, ".container-bleed .cat-body", "max-height: calc(100vh - 267px)") {
		t.Errorf("D60/D60c: .container-bleed .cat-body missing the window-height cap")
	}
}

// D60a shape pins (2026-12-06, fb items 1-2 + the grip-centre bugs): the two
// braille grips get a small position nudge so the dot-grid's optical centre
// lands on the text's centre. (The two scrollbars sit in the card's edge
// padding - pinned by TestD62EdgeGutters; D62 replaced D60b's inner-padding
// gutter, which shrank the content.)
func TestD60aGuttersAndGrips(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// (1) + (2) The two scrollbars live in their OWN physical gutters (empty
	// strips) instead of overlapping the rows/table. Pinned in
	// TestD60bOverlayGutter.

	// (3) The left-pane grip is nudged down 1px so the braille dot-grid's
	// optical centre lands on the category name's centre.
	if !hasRule(css, ".cat-row .cat-grip", "position: relative") {
		t.Errorf("D60a: .cat-row .cat-grip missing position: relative (grip nudge)")
	}
	if !hasRule(css, ".cat-row .cat-grip", "top: 1px") {
		t.Errorf("D60a: .cat-row .cat-grip missing the 1px down nudge")
	}

	// (4) The op-cell grip is nudged up 1px (it stays vertical-align: middle)
	// so the dot-grid's mid-row lands on the Edit/Archive text's centre.
	// (The nudge was calibrated at 2px for the old Line Awesome braille glyph;
	// the geometrically-centred Lucide grip-vertical sprite needs only 1px -
	// pixel A/B 2026-12-13: -2px reads 1.4px high, -1px 0.4px, 0px 0.6px low.)
	if !hasRule(css, ".cat-subtable td.cat-op .cat-grip", "vertical-align: middle") {
		t.Errorf("D60a: .cat-subtable td.cat-op .cat-grip missing vertical-align: middle")
	}
	if !hasRule(css, ".cat-subtable td.cat-op .cat-grip", "top: -1px") {
		t.Errorf("D60a: .cat-subtable td.cat-op .cat-grip missing the 1px up nudge")
	}

	// D60d (2026-12-14, fb: "the Edit/Archive look misaligned from the grip
	// after D57b"): the floating sub-card's op cluster is a plain inline line
	// at wide viewports (only flex-centred in the D51b media-query modes), so
	// the card's grip must be centred in its own line - the base .ic
	// vertical-align (-0.125em) left it floating ~2px above the card's text.
	// The card gets vertical-align: middle with NO nudge: its op line box is
	// taller than the table cell's (the grip's 20px margin box extends it),
	// so the table's -1px nudge lands 1px too high (pixel A/B: middle+nudge
	// = -1.0 css, middle alone = 0.0 css, DPR2).
	if !hasRule(css, ".drag-card-sub .dc-op .cat-grip", "vertical-align: middle") {
		t.Errorf("D60d: .drag-card-sub .dc-op .cat-grip missing vertical-align: middle (card grip floats high)")
	}
}

// D62 shape pins (2026-12-06, 7-bug feedback round): the D60b physical inner
// padding shrank the rows / table and clipped the tint bridge, so the gutter
// moves OUT to the card's existing 1.2rem edge padding. Each scroll container
// extends into that padding via a negative margin + matching padding, so an
// overlay scrollbar draws in the existing empty strip while the content keeps
// its original width. This also reworks the sticky-header borders (separate
// collapse) and the focus outline (keyboard-only).
func TestD62EdgeGutters(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// (1) The gutter now equals the card's horizontal padding (1.2rem). The
	// :root block is multi-line, so a plain contains check rather than hasRule.
	if !strings.Contains(css, "--scroll-gutter: 1.2rem") {
		t.Errorf("D62: --scroll-gutter should be 1.2rem (the card's edge padding)")
	}

	// (2) The left pane extends OUT: a negative left margin into the card's left
	// padding plus padding on both sides (rows keep width; right edge reaches
	// the divider so the tint bridge is not clipped). D63: the scrollbar-side
	// (left) padding is reduced by the measured classic scrollbar width
	// (--sbw) so the row width survives Chrome's width-consuming scrollbars.
	if !hasRule(css, ".cat-pane", "margin-left: calc(-1 * var(--scroll-gutter))") {
		t.Errorf("D62: .cat-pane missing the negative left margin (extend into the card's left padding)")
	}
	// D63f: the compensation reads the per-element measured gutter
	// (--sbw-el, published by the Categories JS), with the probe's --sbw as
	// the first-paint fallback.
	if !hasRule(css, ".cat-pane", "padding-left: calc(var(--scroll-gutter) - var(--sbw-el, var(--sbw)))") {
		t.Errorf("D63/D63f: .cat-pane missing the classic-scrollbar-compensated left padding (per-element gutter, --sbw fallback)")
	}
	if !hasRule(css, ".cat-pane", "padding-right: var(--scroll-gutter)") {
		t.Errorf("D62: .cat-pane missing the right edge padding (right edge reaches the divider)")
	}

	// (3) The inner list no longer has an inner left gutter (D60b's shrink).
	if hasRule(css, ".cat-pane .cat-list", "padding-left") {
		t.Errorf("D62: .cat-pane .cat-list should not have an inner left gutter (it shrank the rows)")
	}

	// (4) The divider's left margin is 0 (the pane now reaches it).
	if !hasRule(css, ".cat-div-v", "margin: -0.9rem 1.2rem 0 0") {
		t.Errorf("D62: .cat-div-v should have left margin 0 (the pane reaches the divider)")
	}

	// (5) The sub-table wrap extends OUT: a negative right margin into the
	// card's right padding plus matching right padding (table keeps width /
	// right edge, aligned with Edit Category).
	if !hasRule(css, ".cat-subtable-wrap", "margin-right: calc(-1 * var(--scroll-gutter))") {
		t.Errorf("D62: .cat-subtable-wrap missing the negative right margin (extend into the card's right padding)")
	}
	if !hasRule(css, ".cat-subtable-wrap", "padding-right: calc(var(--scroll-gutter) - var(--sbw-el, var(--sbw)))") {
		t.Errorf("D63: .cat-subtable-wrap missing the classic-scrollbar-compensated right padding (table keeps its right edge)")
	}

	// (6) The focus outline is keyboard-only (:focus-visible), not on click.
	if !hasRule(css, ".cat-subtable-wrap:focus-visible", "outline") {
		t.Errorf("D62: .cat-subtable-wrap should use :focus-visible (keyboard-only focus outline)")
	}
	if strings.Contains(css, ".cat-subtable-wrap:focus {") {
		t.Errorf("D62: .cat-subtable-wrap:focus (click) should not draw an outline")
	}

	// (7) The table uses separate borders so the sticky header's borders travel
	// with it (Firefox drops collapsed sticky borders on scroll) and the row
	// separators stop smearing ("slightly crooked" on scroll).
	if !hasRule(css, ".cat-subtable", "border-collapse: separate") {
		t.Errorf("D62: .cat-subtable missing border-collapse: separate (sticky header borders)")
	}
	if !hasRule(css, ".cat-subtable th", "border-top: 1px solid var(--line)") {
		t.Errorf("D62: .cat-subtable th missing border-top (the header's top line must survive the sticky scroll)")
	}
}

// D63 shape pins (2026-12-06, fb A + C):
//  (A) classic (width-consuming) scrollbars must not shrink the Categories
//      content: --sbw (measured by the <body> script in layout.html) is
//      subtracted from the scrollbar-side gutter padding, and
//      scrollbar-gutter: stable reserves the classic width from the start
//      (a no-op for overlay scrollbars, so the D62 geometry is unchanged
//      there).
//  (C) at narrow widths the layout reverts to the pre-D60 stacked behaviour
//      (content-driven heights, the page scrolls) so the parent list can
//      never collapse away.
func TestD63ClassicScrollbars(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	html := shapeRead(t, "templates/layout.html")

	if !strings.Contains(css, "--sbw: 0px") {
		t.Errorf("D63: :root missing the --sbw default (0px = overlay scrollbars)")
	}
	if !hasRule(css, ".cat-pane", "overflow: hidden auto") {
		t.Errorf("D63: .cat-pane should be overflow: hidden auto (rows never overflow horizontally; no bottom gutter)")
	}
	if !hasRule(css, ".cat-pane", "scrollbar-gutter: stable") {
		t.Errorf("D63: .cat-pane missing scrollbar-gutter: stable (reserve the classic width from the start)")
	}
	if !hasRule(css, ".cat-subtable-wrap", "scrollbar-gutter: stable") {
		t.Errorf("D63: .cat-subtable-wrap missing scrollbar-gutter: stable")
	}
	// The <body> script measures the stable-gutter reservation into --sbw.
	if !strings.Contains(html, "setProperty('--sbw'") {
		t.Errorf("D63: layout.html missing the --sbw scrollbar-width probe")
	}
	if !strings.Contains(html, "100 - p.clientWidth") {
		t.Errorf("D63: layout.html missing the stable-gutter reservation measurement")
	}
	if !strings.Contains(html, "overflow:scroll;width:100px;height:100px;scrollbar-gutter:stable") {
		t.Errorf("D63: layout.html missing the stable-gutter probe box")
	}
}

// TestD63NarrowStack pins the narrow-mode block. D63 made the page
// content-driven (no viewport stretch, body/table caps off); D63a
// (2026-12-07, user-approved) supersedes the uncapped lists: the parent list
// and the sub-table get row-count caps (5 / 6) and scroll internally, so the
// page only grows when the content genuinely exceeds the viewport.
func TestD63NarrowStack(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// The narrow-mode block restores the pre-D60 stacked layout: the
	// viewport-fill chain stops stretching and the body loses its height cap.
	for _, sel := range []string{"main.container-bleed", ".container-bleed .cats", ".container-bleed .cat-body"} {
		if !hasRule(css, sel, "flex: 0 1 auto") {
			t.Errorf("D63: %s missing flex: 0 1 auto in the narrow block (stop stretching to the viewport)", sel)
		}
	}
	if !hasRule(css, ".container-bleed .cat-body", "max-height: none") {
		t.Errorf("D63: .container-bleed .cat-body missing max-height: none in the narrow block")
	}
	// D63a item 5: the D63 uncapped table is superseded - the sub-table now
	// caps at ~6 rows (17.9rem) and scrolls internally.
	if !hasRule(css, ".cat-subtable-wrap", "max-height: 17.9rem") {
		t.Errorf("D63a: .cat-subtable-wrap missing the 17.9rem narrow cap (D63 max-height:none superseded)")
	}
}

// D61 shape pin (2026-12-06, fb item 3): the sub-table header row stays put
// while the rows scroll. Each header cell is sticky-pinned to the top of the
// scroll region (.cat-subtable-wrap), so the labels never scroll out of view.
func TestD61StickyHeader(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	if !hasRule(css, ".cat-subtable th", "position: sticky") {
		t.Errorf("D61: .cat-subtable th missing position: sticky (pinned header)")
	}
	if !hasRule(css, ".cat-subtable th", "top: 0") {
		t.Errorf("D61: .cat-subtable th missing top: 0 (pin to the scroll region's top)")
	}
	if !hasRule(css, ".cat-subtable th", "z-index: 2") {
		t.Errorf("D61: .cat-subtable th missing z-index: 2 (lift above the scrolling rows)")
	}
}

// D60c shape pin (2026-12-06, fb): the capped Categories page still showed a
// spurious document scrollbar (1px overflow: the fixed chrome measures
// 232.6px, the old estimate was 232px). The cap now rounds the chrome up to
// 233px, and a wide-only page-scoped guard guarantees the Categories page can
// never present a document scrollbar - classic-scrollbar browsers otherwise
// turn any overflow, however small, into a visible page scrollbar. Narrow
// mode (<=760px) must keep page-scrolling (D63), so the guard is wide-only.
func TestD60cNoPageScrollbar(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	if !hasRule(css, ".container-bleed .cat-body", "max-height: calc(100vh - 267px)") {
		t.Errorf("D60c: .container-bleed .cat-body missing the 267px cap (233px D60c + 50px D68a app bar - 16px D38a)")
	}
	if !strings.Contains(css, "@media (min-width: 761px)") {
		t.Errorf("D60c: missing the wide-only media block")
	}
	if !hasRule(css, "body:has(main.container-bleed)", "overflow: hidden") {
		t.Errorf("D60c: missing the page-scoped no-document-scrollbar guard (body:has(main.container-bleed) overflow hidden)")
	}
}

// D62a shape pin (2026-12-06, fb): under border-collapse: separate (D62) the
// table's frame border-bottom no longer merges with the last row's
// border-bottom (the global th,td rule) - the two 1px rules stacked into a
// visibly thicker (2px) bottom edge. The frame keeps only the left/right
// edges; the top edge sits on the th (D62) and the bottom edge on the last
// row's border-bottom, so every edge is exactly 1px.
func TestD62aSubtableBottomBorder(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	if hasRule(css, ".cat-subtable", "border: 1px solid var(--line)") {
		t.Errorf("D62a: .cat-subtable still has a full frame border (its border-bottom stacks with the last row's border-bottom)")
	}
	if !hasRule(css, ".cat-subtable", "border-left: 1px solid var(--line)") {
		t.Errorf("D62a: .cat-subtable missing the left frame edge")
	}
	if !hasRule(css, ".cat-subtable", "border-right: 1px solid var(--line)") {
		t.Errorf("D62a: .cat-subtable missing the right frame edge")
	}
	if !hasRule(css, ".cat-subtable", "border-collapse: separate") {
		t.Errorf("D62a: .cat-subtable missing border-collapse: separate")
	}
}

// D60d shape pin (2026-12-06, fb): the empty-state paragraph inside the left
// pane must stay LTR - the pane's direction: rtl (D60's left-side scrollbar
// trick) leaked into it: the text rendered right-aligned and the trailing
// period of "No {class} categories yet." wrapped to the FRONT of the line.
func TestD60dEmptyStateLTR(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	if !hasRule(css, ".cat-pane .cat-empty", "direction: ltr") {
		t.Errorf("D60d: .cat-pane .cat-empty missing direction: ltr (empty state must not inherit the pane's rtl)")
	}
}

// D62 shape pin (2026-12-06, fb item 1): the login page is always rendered
// bare (the form + version footer only), even when a session already exists -
// the layout's chrome guard excludes /login so a failed sign-in does not reload
// the page with the nav pane / household switcher / settings button around the
// form.
func TestD62LoginPageBare(t *testing.T) {
	layout := shapeRead(t, "templates/layout.html")
	if !strings.Contains(layout, `{{if and .Session (ne .Path "/login")}}`) {
		t.Errorf("D62: the layout chrome guard should exclude /login (render the login page bare)")
	}
}
