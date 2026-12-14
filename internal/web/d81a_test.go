package web

import (
	"testing"
)

// D81a (2026-12-14, user-approved bug fix): the header-row plus glyphs look
// "blurry". Cause: the 14px sprite plus (D81) renders Lucide's 2-unit
// stroke at 14/24 scale = 1.167px - a non-integer stroke that
// anti-aliases into a soft multi-level gradient at 1x. Measured on the
// :18102 sandbox (DPR2 crops): 58 anti-aliased edge pixels and 4 luminance
// levels inside the icon region before the fix; 0 edge pixels and 1 level
// after. The plus is pure axis-aligned geometry, so pixel snapping is
// safe (no diagonal jaggies); 24px icons are already integer-stroked
// (2.0px) and the other glyphs carry diagonals that crispEdges would
// jag, so the rule is scoped to the three plus surfaces only.
// shape-rendering inherits into the <use> shadow tree, and the sprite
// carries no shape-rendering attribute, so the override lands.

func TestD81aPlusCrisp(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	if !hasRule(css, ".pane-head-action .btn-primary .ic, .cat-add-sub .ic", "shape-rendering: crispEdges") {
		t.Errorf("D81a: the header-row plus glyphs must pixel-snap (shape-rendering: crispEdges)")
	}
	// D81's 14px sizing stays intact on the same rule (crispEdges must
	// not change the geometry the alignment fix was measured on).
	if !hasRule(css, ".pane-head-action .btn-primary .ic, .cat-add-sub .ic", "width: 14px; height: 14px") {
		t.Errorf("D81a: D81's 14px plus sizing must stay intact")
	}
}
