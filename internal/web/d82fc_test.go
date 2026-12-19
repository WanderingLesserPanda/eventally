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

import (
	"strings"
	"testing"
)

func TestD82fcShape(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	m := strings.Index(css, ".merchants td.m-actions .btn {")
	if m == -1 {
		t.Fatalf("D82fc: the .merchants td.m-actions .btn rule is missing")
	}
	end := strings.Index(css[m:], "\n}")
	if end == -1 {
		t.Fatalf("D82fc: the .merchants td.m-actions .btn rule is unterminated")
	}
	block := css[m : m+end]
	for _, want := range []string{
		"display: inline-flex",
		"align-items: center",
		"justify-content: center",
		"line-height: 1.2",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("D82fc: the row-button rule must keep %q (centred text, equal <a>/<button> height)", want)
		}
	}
}
