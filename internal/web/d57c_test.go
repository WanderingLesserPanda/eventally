// D57c (2026-12-16, categories round, user-approved mockup): desktop item 3 -
// the sub-table's visible height gains 6px (386px -> 380px of chrome offset,
// 24.125rem -> 23.75rem) so the last fully visible row keeps its bottom
// border. At the 514px wrap on the user's 900px-tall window the 6px
// border+gap clipped the row edge and the bottom line looked "missing".
// The cap is viewport-relative (content still scrolls internally), so no
// other cap or page chrome changes. Static shape pins; the live geometry
// (wrap 520px at a 900px window, last row's border fully inside) is verified
// on the :18102 sandbox by the Playwright gate.
package web

import (
	"strings"
	"testing"
)

func TestD57cShape(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	if !hasRule(css, ".cat-subtable-wrap", "max-height: calc(100vh - 23.75rem)") {
		t.Errorf("D57c: missing the +6px subtable cap (100vh - 23.75rem)")
	}
	if strings.Contains(css, "max-height: calc(100vh - 24.125rem)") {
		t.Errorf("D57c: the stale 24.125rem subtable cap must be gone")
	}
	// The mobile override (fixed 17.9rem) is a separate rule and must stand.
	if !hasRule(css, ".cat-subtable-wrap", "max-height: 17.9rem") {
		t.Errorf("D57c: the mobile 17.9rem subtable cap must stay intact")
	}
}
