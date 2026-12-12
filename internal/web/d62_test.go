package web

import (
	"strings"
	"testing"
)

// D62 follow-up (2026-12-13, fb item 5): the sub-table's 1px row separators
// and left/right frame sit at a sub-pixel Y (the detail header + Total line
// above it are fractional), so on a 1x display the anti-aliased 1px lines
// render faint and slightly uneven - the "ever so slightly crooked" read
// (clean at 2x). A pixel-snap in catStripInit nudges the table's top to the
// nearest pixel (a <1px margin-top, re-snapped from up() on wrap scroll +
// resize, since a scroll re-fractionalises the rows).
func TestD62SubtablePixelSnap(t *testing.T) {
	layout := shapeRead(t, "templates/layout.html")
	if !strings.Contains(layout, "const snap = () => {") {
		t.Errorf("D62 follow-up: the sub-table pixel-snap is missing from catStripInit")
	}
	if !strings.Contains(layout, "Math.round(r.top) - r.top") {
		t.Errorf("D62 follow-up: the snap must compute the sub-pixel residual (Math.round(r.top) - r.top)")
	}
	if !strings.Contains(layout, "t.style.marginTop") {
		t.Errorf("D62 follow-up: the snap must apply the residual as a <1px margin-top on the table")
	}
	if !strings.Contains(layout, "snap();") {
		t.Errorf("D62 follow-up: the snap must be invoked (re-run on wrap scroll + resize)")
	}
}
