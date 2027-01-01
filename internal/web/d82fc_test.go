package web

// D82fc (2026-12-19): the merchant row action buttons (Edit / Archive /
// Unarchive) had two visual defects - the <button> (Archive/Unarchive)
// rendered with a ~4.4px TALLER border than the <a> (Edit) because the
// button's inline-box sizing used the inherited 1.5 line-height while the
// anchor's did not, and the extra leading made the text read as sitting low
// inside the border (user report). Fix: the row buttons are inline-flex
// containers that centre their text on a tight line-height:1 line box, so
// both element types get the same border height and the glyphs sit
// optically centred. Scoped to .merchants td.m-actions (the user pointed
// out the Merchants page; .row-actions is shared with other pages and is
// left untouched). The mobile block's font-size/padding/border-radius rules
// for the same selector still win inside the media query (later source
// order, equal specificity).
//
// SUPERSEDED by the D89g follow-up (2026-12-31, user decision on fb C): the
// actions are now flat .btn-link text (the Categories page's family) - the
// D82fc defects (border-height mismatch, low-sitting text) can no longer
// occur without boxes, and the strut rule is gone. This test re-pins the
// replacement: the .btn-link rule for the action cell, whose padding
// keeps the hover highlight's RIGHT edge at the column's content edge
// (padding-right 0) so header text, action text and hover shape share one
// right edge, with the .btn-family 8px radius (not a lozenge).

import (
	"strings"
	"testing"
)

func TestD82fcShape(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	m := strings.Index(css, ".merchants td.m-actions .btn-link {")
	if m == -1 {
		t.Fatalf("D82fc re-pin (D89g follow-up): the .merchants td.m-actions .btn-link rule is missing")
	}
	end := strings.Index(css[m:], "\n}")
	if end == -1 {
		t.Fatalf("D82fc re-pin (D89g follow-up): the .btn-link rule is unterminated")
	}
	block := css[m : m+end]
	for _, want := range []string{
		// D89j (2026-01-01): the highlight is now EVEN - symmetric
		// padding on all sides so the text sits centred in it (the
		// user found the right-pinned, off-centre text unaesthetic).
		// See the CSS comment for the full rationale.
		"padding: 0.3rem 0.5rem;",
		"border-radius: 8px",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("D82fc re-pin (D89g follow-up): the flat-action rule must keep %q", want)
		}
	}
}
