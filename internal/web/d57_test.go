// D57 tests: Categories page icon sizing (user feedback 2026-12-03,
// Penpot screenshots A = current view, B = target mock-up on the Feedback
// page): the subcategory row icons grow 1.15rem -> 1.4rem and the text is
// vertically centred against the icon's height (vertical-align: middle),
// while the text size, the 0.4rem icon-to-text gap and the row whitespace
// stay unchanged. The top-level category's icon in the detail-pane header
// grows at the same ratio (1.25rem -> 1.5rem) against the unchanged title.
package web

import (
	"testing"
)

func TestD57Shape(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// --- subcategory row icon: larger, text centred against it ---
	if !blockIn(css, ".cat-subtable .cat-cell-name .la {", "font-size: 1.4rem;") {
		t.Error("D57: sub-row icon must be 1.4rem (up from 1.15rem)")
	}
	if !blockIn(css, ".cat-subtable .cat-cell-name .la {", "vertical-align: middle;") {
		t.Error("D57: sub-row icon must use vertical-align: middle so the text centres against the icon's height")
	}
	// gap and line box unchanged
	if !blockIn(css, ".cat-subtable .cat-cell-name .la {", "margin-right: 0.4rem;") {
		t.Error("D57: sub-row icon-to-text gap must stay 0.4rem")
	}
	if !blockIn(css, ".cat-subtable .cat-cell-name .la {", "line-height: 1;") {
		t.Error("D57: sub-row icon must keep line-height 1 so it fits the text's line box")
	}

	// --- top-level category icon (detail-pane header): same ratio ---
	if !blockIn(css, ".cat-detail-title .la {", "font-size: 1.5rem;") {
		t.Error("D57: detail-pane category icon must be 1.5rem (up from 1.25rem, the sub-row's ratio)")
	}
	if !blockIn(css, ".cat-detail-title {", "align-items: center;") {
		t.Error("D57: the detail title row must stay flex-centred so the icon and name share a centre line")
	}
	if !blockIn(css, ".cat-detail-title .cat-detail-name {", "font-size: 1.25rem;") {
		t.Error("D57: the detail title text size must stay 1.25rem")
	}

	// --- the floating sub-card keeps the row's icon (it clones the cell) ---
	if !blockIn(css, ".drag-card-sub .dc-name .la {", "font-size: 1.4rem;") {
		t.Error("D57: the sub drag-card icon must keep the row's 1.4rem (the generic .drag-card .la 1rem would shrink the lifted row)")
	}
	if !blockIn(css, ".drag-card-sub .dc-name .la {", "vertical-align: middle;") {
		t.Error("D57: the sub drag-card icon must stay centred like the row")
	}
	if !blockIn(css, ".drag-card-sub .dc-name .la {", "margin-right: 0.4rem;") {
		t.Error("D57: the sub drag-card icon must keep the row's 0.4rem gap")
	}
}
