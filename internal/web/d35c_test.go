// D35c shape pins: the sub-table reorder grip is enlarged to 20px and
// centred vertically against the Edit/Archive text (it used to sit on the
// text baseline and float ~3px high). The grip glyph is lucide:grip-vertical
// since D75 (the la-braille font glyph was removed in D76); the original
// "kept unbolded" user decision stands for the Lucide grip too. The left-pane
// grip shares the .cat-grip size bump but is already centred by the flex
// .cat-row, so only the sub-table op cell needs the vertical-align rule.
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

// D35c follow-up (2026-12-13, fb A/B X:465/2500 Y:30460): the left-pane grip +
// count are flex items with the default flex-shrink:1, so on a long-name row
// they get squeezed along with the name (measured: the grip's width dropped to
// ~5px on a 74-char name, its height stayed 20px). flex-shrink:0 on the grip +
// count keeps them a fixed size; the name (flex:1 1 auto) absorbs all the
// shrinkage via its ellipsis.
func TestD35cGripNoShrink(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	if !hasRule(css, ".cat-row .cat-grip", "flex-shrink: 0") {
		t.Errorf("D35c follow-up: the left-pane grip must be flex-shrink:0 (it was squeezed to ~5px on long-name rows)")
	}
	if !hasRule(css, ".cat-row .cat-count", "flex-shrink: 0") {
		t.Errorf("D35c follow-up: the left-pane count must be flex-shrink:0 (same squeeze class as the grip)")
	}
}
