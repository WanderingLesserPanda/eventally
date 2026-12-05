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

	// (1) The shared .cat-grip glyph is bumped from 1rem to 20px (1.25rem).
	if !hasRule(css, ".cat-grip", "font-size: 1.25rem") {
		t.Errorf("D35c: .cat-grip missing the 20px (1.25rem) size")
	}

	// (1b) The grip's weight is intentionally left at Line Awesome's default
	// 900: la-braille exists only in the solid font (the regular 400 file has
	// no braille glyph). So .cat-grip must NOT set a font-weight - a 400
	// override would render the grip as an empty box.
	if hasRule(css, ".cat-grip", "font-weight") {
		t.Errorf("D35c: .cat-grip must not set a font-weight (braille has no regular glyph)")
	}

	// (2) The sub-table op-cell grip is centred against the text line.
	if !hasRule(css, ".cat-subtable td.cat-op .cat-grip", "vertical-align: middle") {
		t.Errorf("D35c: sub-table op-cell grip missing vertical-align: middle")
	}

	// (3) The grip stays regular weight: the template classes carry no `las`
	// (solid 900) and no font-weight override.
	if strings.Contains(page, "las cat-grip") || strings.Contains(page, "cat-grip las") {
		t.Errorf("D35c: the grip template class must stay regular (no las)")
	}
	if !strings.Contains(page, `class="la la-braille cat-grip"`) {
		t.Errorf("D35c: the grip must keep its la la-braille cat-grip classes")
	}
}
