// D78 shape pins (2026-12-12): two small size tweaks from one feedback
// round (Penpot "Feedback" board; screenshot A = the app bar, B = the
// Categories page).
//
// Item 1 - the desktop app-bar wordmark ("Eventally") reads short/stubby
// next to the ~24px icons flanking it (the 1.125rem font has ~13px caps).
// It grows to 1.5rem (24px, ~17px caps) so it reads taller. The .m-bar is
// a fixed 50px strip with centred content and the .m-cluster is
// margin-left:auto right-anchored, so the bar height and both flanking
// icons stay put - only the wordmark's centred line box grows and the auto
// gap before the cluster shrinks. D78 follow-up (2026-12-13, fb: "the
// height increase did not apply to the mobile version"): the <=760px 1rem
// override is removed - the 1.5rem wordmark now reads at the same height
// on mobile too. D80 (2026-12-14) supersedes the mobile part: the wordmark
// is HIDDEN at <=760px (it caused the bar overflow that clipped the
// avatar's right padding); desktop keeps 1.5rem. The pins below stay true:
// no 1rem override exists at any width.
//
// Item 2 - the category-page icons render at the 24px sprite default: the
// top-level category's icon in the detail-pane header (.cat-detail-title)
// and the subcategory row icons (.cn in the sub-table, plus the drag-card
// clone .dc-name). The user found them a touch big: the parent shrinks
// "ever so slightly" to 22px and the subcategory "a bit" to 20px (the
// D77-parked 24px->20px category/subcategory icon item). Scoped to those
// display spots only - the modal icon picker keeps its own size.
package web

import (
	"strings"
	"testing"
)

func TestD78WordmarkTaller(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	if !hasRule(css, ".m-wordmark", "font-size: 1.5rem;") {
		t.Errorf("D78: the desktop bar wordmark must grow to 1.5rem (24px) so it reads taller next to the 24px flanking icons")
	}
	if strings.Contains(css, ".m-wordmark { font-size: 1rem; }") {
		t.Errorf("D78: the <=760px 1rem wordmark override must be removed (D78 follow-up 2026-12-13: the 1.5rem wordmark now applies on mobile too)")
	}
}

func TestD78CategoryIcons(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	if !hasRule(css, ".cat-detail-title .ic", "width: 22px; height: 22px; position: relative; top: 2px;") {
		t.Errorf("D78: the detail-header parent category icon must be 22px with a 2px optical down-nudge (the glyph sits a touch high in its box)")
	}
	if !hasRule(css, ".cat-cell-name .ic", "width: 20px; height: 20px;") {
		t.Errorf("D78: the sub-table subcategory icon must be 20px (24px -> 20px, 'a bit' - the D77-parked target)")
	}
	if !hasRule(css, ".drag-card-sub .dc-name .ic", "width: 20px; height: 20px;") {
		t.Errorf("D78: the drag-card subcategory icon must match the sub-table row (20px parity during a drag)")
	}
}
