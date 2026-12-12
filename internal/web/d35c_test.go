// D35c shape pins: the sub-table reorder grip (la-braille) is enlarged to
// 20px and centred vertically against the Edit/Archive text (it used to sit
// on the text baseline and float ~3px high). Regular line-awesome weight is
// kept - the solid 900 (las) was offered in the mockup and declined by the
// user. The left-pane grip shares the .cat-grip size bump but is already
// centred by the flex .cat-row, so only the sub-table op cell needs the
// vertical-align rule.
package web

import (
	"strings"
	"testing"
)

func TestD35CGripShape(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	page := shapeRead(t, "templates/reference_categories.html")

	// (1) The shared .cat-grip glyph is a sprite svg sized at 20px (1.25rem)
	// (D75: the font-size rule is re-pinned as width/height on the .ic).
	if !hasRule(css, ".cat-grip", "width: 1.25rem") || !hasRule(css, ".cat-grip", "height: 1.25rem") {
		t.Errorf("D35c: .cat-grip missing the 20px (1.25rem) size")
	}

	// (2) The sub-table op-cell grip is centred against the text line.
	if !hasRule(css, ".cat-subtable td.cat-op .cat-grip", "vertical-align: middle") {
		t.Errorf("D35c: sub-table op-cell grip missing vertical-align: middle")
	}

	// (3) D75: the grip renders as the Lucide grip-vertical sprite - the Line
	// Awesome la-braille font (and its font-weight gotcha) is gone.
	if strings.Contains(page, "la-braille") || strings.Contains(page, "las cat-grip") {
		t.Errorf("D35c: the grip must not render as a Line Awesome font glyph")
	}
	if !strings.Contains(page, `class="ic cat-grip"`) || !strings.Contains(page, `#grip-vertical"`) {
		t.Errorf("D35c: the grip must be the lucide grip-vertical sprite")
	}
}

// D35c follow-up (2026-12-12, fb items 1+2): the selected row's grip reads
// ever-so-slightly larger because the accent grip bleeds on the warm-cream
// selected-row background (the grip box is an identical 20x20 on every row;
// only the background differs). A 1px optical compensation keeps it reading
// the same size selected or not.
func TestD35cGripSelectedCompensation(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	if !hasRule(css, ".cat-row.selected .cat-grip", "width: 19px; height: 19px;") {
		t.Errorf("D35c follow-up: the selected row's grip must be optically compensated to 19px (the accent grip bleeds on the cream --sel background)")
	}
}
