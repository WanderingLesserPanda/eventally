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
