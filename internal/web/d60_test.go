// D60 shape pins: the Categories card is capped to the window height and both
// panes scroll internally instead of the whole page scrolling (fb item 3,
// 2026-12-05). The parent (left) pane gets a LEFT-side scrollbar (direction
// rtl on the pane, ltr on the inner list so rows still run grip-name-count);
// the sub-table gets a right-side scrollbar (overflow both axes + a max-height
// cap). The .cat-body max-height is what keeps the card inside the window.
package web

import (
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
