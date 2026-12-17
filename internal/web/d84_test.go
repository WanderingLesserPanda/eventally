package web

import (
	"os"
	"strings"
	"testing"
)

// D84 (2026-12-17, user feedback A/B/C): at non-integer device pixel ratios
// (125%/150% scaling, mobile emulation) the Categories page's divider lines
// read as different weights - the horizontal line under the tabs vs the
// vertical pane divider (screenshot A), and the toolbar line vs the D63g
// mobile .cat-detail::before strip (screenshot B); at integer DPRs they
// matched (screenshot C). Measured at DPR 1.25, two 1.5px background strips
// of the same colour rasterize to different profiles depending on where
// each lands in the device-pixel grid (toolbar strip: (28,37,28) over three
// rows; pane divider: (19,28) over two) - the rasterizer's sub-pixel
// grid-fitting reshapes fills under ~2 device px in a position-dependent
// way, and a CSS border vs a background fill adds a second, mechanism-level
// difference (the original border-bottom vs .cat-div-v pair). So no 1.5px
// construction is position-stable at fractional DPR. The fix keeps the
// approved 1.5px visual weight but draws every divider line on the page as
// the SAME 2px band at 75% alpha (2 device px or more at every common DPR -
// above the grid-fit range, honest position-stable coverage, constant total
// ink of 1.5px worth: 2 x 0.75 = 1.5). Zoom-out survival (the 2026-11-30
// reason 1px was rejected) is preserved: at 80% zoom the band is 1.6 device
// px at 75% alpha = 1.2 ink, exactly a 1.5px solid line's 1.2.
func TestD84Shape(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatalf("read app.css: %v", err)
	}
	s := string(css)

	band := "color-mix(in srgb, var(--line) 75%, transparent)"
	// The toolbar line must not be a border (border vs background strip
	// rasterize differently at fractional DPR - the mechanism half of the bug).
	if strings.Contains(s, "border-bottom: 1.5px solid var(--line)") {
		t.Errorf("D84: the .cat-toolbar line must not be a border")
	}
	// All three divider lines share one 2px-at-75%-alpha band.
	if !strings.Contains(s, `.cat-toolbar { display: flex; align-items: center; justify-content: space-between; gap: 1rem; flex-wrap: wrap; position: relative; padding-bottom: 0.7rem; margin-bottom: 0.9rem; }`) {
		t.Errorf("D84: the .cat-toolbar rule (position: relative host for the band) changed")
	}
	if !strings.Contains(s, `.cat-toolbar::after { content: ""; position: absolute; left: 0; right: 0; bottom: 0; height: 2px; background: `+band+`; }`) {
		t.Errorf("D84: the .cat-toolbar::after 2px band is missing")
	}
	if !strings.Contains(s, `.cat-div-v { flex: 0 0 2px; background: `+band+`;`) {
		t.Errorf("D84: the .cat-div-v 2px band changed")
	}
	if !strings.Contains(s, `.cat-detail::before { content: ''; display: block; height: 2px; background: `+band+`; margin: 8px 0; }`) {
		t.Errorf("D84: the D63g mobile .cat-detail::before 2px band changed")
	}
}
