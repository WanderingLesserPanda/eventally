package web

import (
	"strings"
	"testing"
)

// D63b (2026-12-07, user-approved as a fix on D63a - explicitly NOT a new
// decision) shape pins:
//   1. A one-row parent list was still scrollable: the hidden count tooltip
//      (visibility:hidden keeps its box in the scroll region) extended the
//      pane's scrollable overflow ~26px below the last row, so classic-
//      scrollbar browsers drew a scrollbar with nothing to scroll. The hidden
//      tip is now zero-sized; hover restores the full D59c box.
//   2. The parent row's right edge stopped 19.2px short of the sub-table's
//      divider lines. The narrow pane's right gutter (D62, which stops the
//      tint bridge at the vertical divider - hidden in the narrow layout) is
//      zeroed so rows run to the card's content edge, aligned with the
//      sub-table right edge and the "Edit Category" link.
//   3. The toolbar button + class tabs read a touch short in height; both
//      grew from 0.35rem to 0.45rem vertical padding (36.0px, equal).

func TestD63bTipZeroCollapsed(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// The hidden tip must contribute nothing to layout or the scroll region:
	// zero margin/padding/size. The pins are long enough to match only the
	// base rule (the hover rule carries "margin-top: 9px" / "font-size:
	// 0.69rem", which would otherwise substring-match shorter pins).
	if !hasRule(css, ".cat-count-tip", "margin-top: 0; padding: 0; background: var(--tip)") {
		t.Errorf("D63b: hidden .cat-count-tip must be zero-margin/zero-padding")
	}
	if !hasRule(css, ".cat-count-tip", "font-size: 0; font-weight: 400; line-height: 0; white-space: nowrap") {
		t.Errorf("D63b: hidden .cat-count-tip must be zero-sized")
	}
	// The hidden state must remain hidden.
	if !hasRule(css, ".cat-count-tip", "opacity: 0; visibility: hidden") {
		t.Errorf("D63b: hidden .cat-count-tip must stay opacity 0 / visibility hidden")
	}
	// Hover restores the full D59c box (9px gap, 4/8 padding, 0.69rem/1.25).
	if !hasRule(css, ".cat-count:hover .cat-count-tip", "margin-top: 9px; padding: 4px 8px; font-size: 0.69rem; line-height: 1.25; opacity: 1") {
		t.Errorf("D63b: .cat-count:hover .cat-count-tip must restore the D59c box")
	}
}

func TestD63bRowRightEdge(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// Narrow: the pane's right gutter is zeroed so the row's right edge lands
	// on the card's content edge - the sub-table's right edge (D63a) and the
	// "Edit Category" link. The wide-mode gutter (D62 tint-bridge stop) must
	// stay on the base rule.
	if !hasRule(css, ".cat-pane", "max-height: 12.75rem; padding-right: 0") {
		t.Errorf("D63b: narrow .cat-pane must zero its right gutter (rows reach the divider end)")
	}
	if !hasRule(css, ".cat-pane", "padding-right: var(--scroll-gutter)") {
		t.Errorf("D63b: the D62 wide-mode right gutter is gone from the base .cat-pane rule")
	}
}

func TestD63bTabButtonHeight(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// Button AND tabs shared the same vertical padding -> equal box height
	// (36.0px) in the toolbar. D80 (2026-12-14) moved the button to the page
	// header row (no longer next to the tabs), so the button sizing re-pins
	// to the header slot (mobile compact metrics, same 0.45rem values).
	if !hasRule(css, ".cat-tab", "padding: 0.45rem 0.9rem") {
		t.Errorf("D63b: .cat-tab must keep the 0.45rem vertical padding")
	}
	if !hasRule(css, ".pane-head-action .btn-primary", "padding: 0.45rem 0.85rem; font-size: 0.9rem") {
		t.Errorf("D63b (D80 re-pin): .pane-head-action .btn-primary must keep the 0.45rem compact metrics")
	}
	if !strings.Contains(css, "padding: 0.55rem 1.1rem; font: inherit; font-weight: 600;") {
		t.Errorf("D63b: the global .btn-primary must keep its original size")
	}
}
