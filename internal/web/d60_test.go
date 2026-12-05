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
	// reads grip - name - count left to right.
	if !hasRule(css, ".cat-pane", "overflow-y: auto") {
		t.Errorf("D60: .cat-pane missing overflow-y: auto (internal scroll)")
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
	if !hasRule(css, ".cat-subtable-wrap", "max-height: calc(100vh - 21rem)") {
		t.Errorf("D60: .cat-subtable-wrap missing the max-height cap")
	}

	// (3) The Categories body is capped at the window height so the panes have
	// real headroom to scroll inside instead of the page scrolling.
	if !hasRule(css, ".container-bleed .cat-body", "max-height: calc(100vh - 232px)") {
		t.Errorf("D60: .container-bleed .cat-body missing the window-height cap")
	}
}

// D60a shape pins (2026-12-06, fb items 1-2 + the grip-centre bugs): the two
// braille grips get a small position nudge so the dot-grid's optical centre
// lands on the text's centre. (The two scrollbars sit in their OWN physical
// gutters - pinned by TestD60bOverlayGutter; D60b replaced the earlier
// scrollbar-gutter: stable attempt, which was a no-op for the user's overlay
// scrollbars.)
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

	// (4) The op-cell grip is nudged up 2px (it stays vertical-align: middle)
	// so the dot-grid's mid-row lands on the Edit/Archive text's centre.
	if !hasRule(css, ".cat-subtable td.cat-op .cat-grip", "vertical-align: middle") {
		t.Errorf("D60a: .cat-subtable td.cat-op .cat-grip missing vertical-align: middle")
	}
	if !hasRule(css, ".cat-subtable td.cat-op .cat-grip", "top: -2px") {
		t.Errorf("D60a: .cat-subtable td.cat-op .cat-grip missing the 2px up nudge")
	}
}

// D60b shape pins (2026-12-06): the user is on a Firefox fork with OVERLAY
// scrollbars, for which scrollbar-gutter: stable is a no-op - the overlay
// scrollbar still drew over the rows / table. D60b adds a physical padding
// gutter (a reserved empty strip, --scroll-gutter) so the overlay scrollbar
// draws in its own space.
func TestD60bOverlayGutter(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// (1) The gutter width variable is defined (the :root block is multi-line,
	// so a plain contains check rather than hasRule).
	if !strings.Contains(css, "--scroll-gutter: 0.9375rem") {
		t.Errorf("D60b: --scroll-gutter missing (reserved scrollbar gutter width)")
	}

	// (2) The left pane's inner list has a physical left gutter so the left
	// (rtl) overlay scrollbar draws over empty space, not the rows.
	if !hasRule(css, ".cat-pane .cat-list", "padding-left: var(--scroll-gutter)") {
		t.Errorf("D60b: .cat-pane .cat-list missing the physical left gutter")
	}

	// (3) The sub-table wrap has a physical right gutter so the right overlay
	// scrollbar draws over empty space, not the last column.
	if !hasRule(css, ".cat-subtable-wrap", "padding-right: var(--scroll-gutter)") {
		t.Errorf("D60b: .cat-subtable-wrap missing the physical right gutter")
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
