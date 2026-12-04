// D57 tests: Categories page icon sizing (user feedback 2026-12-03,
// Penpot screenshots A = current view, B = target mock-up on the Feedback
// page): the subcategory row icons grow 1.15rem -> 1.4rem and the text is
// vertically centred against the icon's height, while the text size, the
// 0.4rem icon-to-text gap and the row whitespace stay unchanged. The
// top-level category's icon in the detail-pane header grows at the same
// ratio (1.25rem -> 1.5rem) against the unchanged title.
//
// D57a (2026-12-04, user: "the text is ~1px off-centred (above) against
// the icon"): the centring moved from vertical-align: middle (which
// centres at the parent's x-height midline - ~1.2px below this font's
// text visual centre) to an inline-flex .cn wrapper, so the text centres
// against the icon's height by construction. The 0.4rem gap is the flex
// gap; the name ellipsizes inside .cn-name (the td stays a table cell -
// a flex <td> breaks row borders, B5 item 1).
package web

import (
	"strings"
	"testing"
)

func TestD57Shape(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	cats := shapeRead(t, "templates/reference_categories.html")

	// --- subcategory row icon: larger (D57) ---
	if !blockIn(css, ".cat-subtable .cat-cell-name .la {", "font-size: 1.4rem;") {
		t.Error("D57: sub-row icon must be 1.4rem (up from 1.15rem)")
	}
	if !blockIn(css, ".cat-subtable .cat-cell-name .la {", "line-height: 1;") {
		t.Error("D57: sub-row icon must keep line-height 1")
	}

	// --- D57a: text centred against the icon by construction ---
	if !blockIn(css, ".cat-cell-name .cn, .drag-card-sub .dc-name .cn {", "display: inline-flex;") {
		t.Error("D57a: the sub-row name cell must be an inline-flex row (icon + name + tag share one centre line)")
	}
	if !blockIn(css, ".cat-cell-name .cn, .drag-card-sub .dc-name .cn {", "align-items: center;") {
		t.Error("D57a: the .cn row must be flex-centred so the text centres against the icon's height")
	}
	if !blockIn(css, ".cat-cell-name .cn, .drag-card-sub .dc-name .cn {", "gap: 0.4rem;") {
		t.Error("D57a: the icon-to-text gap must stay 0.4rem (now the flex gap)")
	}
	if !blockIn(css, ".cn-name {", "text-overflow: ellipsis;") {
		t.Error("D57a: the name must ellipsize inside .cn-name (long names never clip the icon or the tag)")
	}
	if !blockIn(css, ".cat-cell-name .cn { height: 1.5em;", "vertical-align: middle;") {
		t.Error("D57a: the table .cn must be pinned to the text's line-box height (1.5em + va middle) so the row stays at the D57 height")
	}
	// the markup carries the wrapper
	if !strings.Contains(cats, `class="cn"`) || !strings.Contains(cats, `class="cn-name"`) {
		t.Error("D57a: the sub-row markup must wrap icon + name in the .cn / .cn-name elements")
	}

	// --- top-level category icon (detail-pane header): same ratio ---
	if !blockIn(css, ".cat-detail-title .la {", "font-size: 1.5rem;") {
		t.Error("D57: detail-pane category icon must be 1.5rem (up from 1.25rem, the sub-row's ratio)")
	}
	if !blockIn(css, ".cat-detail-title {", "align-items: center;") {
		t.Error("D57: the detail title row must stay flex-centred so the icon and name share a centre line")
	}
	if !blockIn(css, ".cat-detail-title .cat-detail-name {", "font-size: 1.25rem;") {
		t.Error("D57: the detail title text size must stay 1.25rem")
	}

	// --- the floating sub-card keeps the row's icon (it clones the cell) ---
	if !blockIn(css, ".drag-card-sub .dc-name .la {", "font-size: 1.4rem;") {
		t.Error("D57: the sub drag-card icon must keep the row's 1.4rem (the generic .drag-card .la 1rem would shrink the lifted row)")
	}
}
