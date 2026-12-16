// D35d (2026-12-16, categories round, user-approved mockup): desktop items
// 4+6. Item 4: the Save Sort button reads 1.3px taller than the tab pills
// (37.3 vs 36.0) - its top/bottom padding pins to 5.75px so the box is
// exactly 36.0. Item 6: the + Add Subcategory link's margins grow from
// 0.5rem top / 0 bottom to 10px / 12px so the breathing room above and below
// the link reads even. Static shape pins; the live heights (button 36.0 ==
// tab 36.0) are verified on the :18102 sandbox by the Playwright gate.
package web

import (
	"strings"
	"testing"
)

func TestD35dShape(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// Item 4: the pinned Save Sort padding (the shared .btn rule stands).
	if !hasRule(css, ".cat-toolbar-actions .btn", "padding-top: 5.75px") ||
		!hasRule(css, ".cat-toolbar-actions .btn", "padding-bottom: 5.75px") {
		t.Errorf("D35d: missing the 5.75px top/bottom padding on .cat-toolbar-actions .btn")
	}
	if block := cssBlock(t, css, ".btn"); !strings.Contains(block, "padding: 0.4rem 0.8rem") {
		t.Errorf("D35d: the shared .btn padding must stay 0.4rem 0.8rem")
	}
	// Item 6: the Add Sub margins (10px top, 12px bottom).
	if !hasRule(css, ".cat-add-sub", "margin: 10px 0 12px") {
		t.Errorf("D35d: missing the 10px/12px margins on .cat-add-sub")
	}
	if strings.Contains(css, ".cat-add-sub { display: inline-block; margin-top: 0.5rem; }") {
		t.Errorf("D35d: the stale .cat-add-sub margin-top: 0.5rem must be gone")
	}
}
