package web

// D89c (2026-12-22): the Merchants page fix wave (user-reported via the
// Penpot Feedback board - "fixes, not new changes"):
//  1. The table gets an outer frame (1px border + 10px radius) so it reads
//     as its own contained space, not part of the window.
//  2. The desktop category cell renders the SAME pill as mobile (icon +
//     tint) - the visual aid for identifying the default category.
//  3. The active sort column keeps the header's bold (it dropped to 600
//     while the other columns carry the th's bold 700 - it read as the
//     column losing its bolding).
//  4. The Edit/Archive column gets its header: "Operation".
//  5. Scrolling only moves the rows: the table scrolls inside the framed
//     .merch-table-wrap (the D38 subcategory-table concept), so the
//     window's top spacing is never consumed. The header pins to the
//     wrap's top (D85's offset re-derived: 28px -> 0).
//  6. The default-category picker is limited to SUBCATEGORIES (the parent
//     category is a budget envelope, not a posting target) and respects
//     the sort order set in the Subcategory table (per-parent sort_order,
//     parents grouped in their own display order). A merchant whose saved
//     default is a parent (pre-D89c data) still gets it offerable so an
//     edit form never silently drops the value.
//  7. The rows-per-page picklist height matches the app's standard control
//     inset, so it no longer reads shorter than the pager's page numbers.
//
// (The D89c DB-backed picker test was superseded by TestD90CatGroups in
// d90_test.go; it skips unless EVENTALLY_TEST_DSN is set, as before.)

import (
	"strings"
	"testing"
)

func TestD89cShape(t *testing.T) {
	tmpl := shapeRead(t, "templates/reference_merchants.html")
	css := shapeRead(t, "static/app.css")
	gom := shapeRead(t, "reference_merchants.go")

	// 1+5: the framed scroll wrap wraps the table (one opening tag, the
	// closing </div> right after </table>).
	for _, want := range []string{
		`<div class="merch-table-wrap">`,
		"</table>\n</div>",
	} {
		if !strings.Contains(tmpl, want) {
			t.Errorf("D89c: template missing %q", want)
		}
	}
	// 4: the action column header (the empty th is gone), right-aligned
	// (user review: the buttons in the cell are right-aligned, so the
	// header follows).
	if !strings.Contains(tmpl, `<th class="right">Operation</th>`) {
		t.Error(`D89c: template missing <th class="right">Operation</th>`)
	}
	if strings.Contains(tmpl, `<th></th>`) {
		t.Error("D89c: the headerless <th></th> should be gone")
	}
	// 5: the D89a flip JS measures the wrap (re-queried per event), not the
	// window.
	if !strings.Contains(tmpl, "body.querySelector('.merch-table-wrap')") {
		t.Error("D89c: the flip JS should measure .merch-table-wrap")
	}
	if strings.Contains(tmpl, "body.parentElement") {
		t.Error("D89c: the flip JS still references the window")
	}

	// 1: the wrap's frame. D89g (2026-12-31) supersedes the D89c radius
	// (10px -> 0, square corners mimicking the Category page's table) and
	// adds the scrollbar-gutter strip (the Category page pattern, D60b/
	// D62/D63f): the wrap reserves --scroll-gutter on the right, padding
	// subtracts the engine-reserved gutter, so the vertical scrollbar
	// draws BESIDE the table in either scrollbar model. D89f supersedes
	// the D89c flex-grow pin: the wrap is flex: 0 1 auto - it no longer
	// GROWS to the bottom of the pane-height window (which left the
	// frame's bottom border floating below the last row when the list was
	// short); the shrink half is kept, so long lists still cap at the
	// window height and scroll inside. D89h (2026-01-01, user fb A) moves
	// the frame's RIGHT edge from the wrap to the table and runs the wrap
	// to the card's border edge (negative right margin, the
	// .cat-subtable-wrap shape). D89k (2026-01-01, user fb A follow-up)
	// completes the move: the frame lives ENTIRELY on the table (all four
	// edges) and the desktop wrap carries NO border at all - the old top/
	// bottom lines spanned the wrap's full width and so "capped" the
	// scrollbar, which the user reported. (Mobile restores the wrap's old
	// frame in the media block - see d89k_test.go.)
	for _, want := range []string{
		".merch-table-wrap {",
		"flex: 0 1 auto; min-height: 0; overflow: hidden auto;",
		"margin-right: calc(-1 * var(--scroll-gutter));",
		"padding-right: calc(var(--scroll-gutter) - var(--sbw-el, var(--sbw)));",
		"scrollbar-gutter: stable;",
		".merchants table { width: 100%; table-layout: fixed; border: 1px solid var(--line); }",
		".merchants table tr:last-child td { border-bottom: 0; }",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("D89c: app.css missing %q", want)
		}
	}
	// D89k: the DESKTOP wrap block (first occurrence) carries no frame border.
	wrapM := strings.Index(css, ".merch-table-wrap {")
	if wrapM == -1 {
		t.Fatal("D89k: the .merch-table-wrap block is missing")
	}
	wrapEnd := strings.Index(css[wrapM:], "\n}")
	if wrapEnd == -1 {
		t.Fatal("D89k: the .merch-table-wrap block is unterminated")
	}
	wrapBlock := css[wrapM : wrapM+wrapEnd]
	if !strings.Contains(wrapBlock, "border: 0;") {
		t.Error("D89k: the desktop .merch-table-wrap must carry no border (border: 0)")
	}
	if strings.Contains(wrapBlock, "border: 1px solid var(--line)") {
		t.Error("D89k: the desktop wrap's frame border must be gone (the table owns the frame)")
	}
	if strings.Contains(css, "border: 1px solid var(--line); border-radius: 0;") {
		t.Error("D89h: the wrap's all-around border must be gone (the right edge is the table's)")
	}
	// 1c: D89g follow-up (2026-12-31, same-day user decision on fb C): the
	// "crooked" Operation column is fixed by making the actions flat text
	// (the Categories page's .btn-link family) with a hover highlight.
	// D89j (2026-01-01) supersedes the right-edge-pinned shape: the
	// highlight is now EVEN (symmetric padding, text centred in it) - the
	// user found the off-centre text unaesthetic. The original D89g
	// th.right inset is superseded and must be gone.
	if strings.Contains(css, ".merchants th.right {") {
		t.Error("D89g follow-up: the Operation header must not carry a special inset (flat actions have one right edge)")
	}
	for _, want := range []string{
		".merchants td.m-actions .btn-link {",
		"padding: 0.3rem 0.5rem;",
		".merchants td.m-actions .btn-link:hover {\n  background: var(--band);\n}",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("D89g follow-up: app.css missing %q", want)
		}
	}
	if strings.Contains(css, "padding: 0.3rem 0 0.3rem 0.55rem;") {
		t.Error("D89j: the right-pinned (off-centre) action padding must be gone (the highlight is now even)")
	}
	for _, want := range []string{
		`class="btn-link small" href="/merchants/{{.ID}}" data-merch-edit`,
		`class="btn-link btn-danger small" data-merch-act="deactivate"`,
		`class="btn-link small" data-merch-act="activate"`,
	} {
		if !strings.Contains(tmpl, want) {
			t.Errorf("D89g follow-up: reference_merchants.html missing %q", want)
		}
	}
	// 1d: D89g (2026-12-31, fb A): the page JS publishes --sbw-el on the
	// wrap (the gutter the engine actually reserved) and re-binds on
	// every #merch-body swap (the wrap is re-created by the HTMX swap).
	for _, want := range []string{
		"function pubGutter()",
		"w.style.setProperty('--sbw-el', gut + 'px');",
		"body.addEventListener('htmx:afterSwap', pubGutter);",
	} {
		if !strings.Contains(tmpl, want) {
			t.Errorf("D89g: reference_merchants.html missing %q", want)
		}
	}
	// 1b: D89f follow-up (2026-12-30, user feedback): the pager block (its
	// border-top divider + Showing + Rows + pagination) is pinned to the
	// card's inner bottom - the wrap carries the 0.75rem frame-to-divider
	// spacing (moved from the pager) and the pager's auto top margin
	// absorbs the free space, so with a short list the gap sits between
	// the frame and the divider, never below the pager; with an
	// overflowing list the auto margin is 0 and the wrap's margin keeps
	// the exact D89c gap.
	for _, want := range []string{
		"margin-bottom: 0.75rem;",
		"margin-top: auto; padding-top: 0.6rem; border-top: 1px solid var(--line);",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("D89f: app.css missing %q", want)
		}
	}
	// 5: the window is a non-scrolling flex column; the header pins to the
	// wrap's top edge; the D82c/D85 sticky machinery is gone.
	for _, want := range []string{
		"max-height: calc(100vh - 170px); display: flex; flex-direction: column; overflow: hidden;",
		".merchants .merch-body { flex: 1 1 auto; min-height: 0; display: flex; flex-direction: column; }",
		"position: sticky; top: 0; z-index: 1;",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("D89c: app.css missing %q", want)
		}
	}
	for _, gone := range []string{
		"top: -16px",
		"bottom: -16px",
		"top: 28px",
	} {
		if strings.Contains(css, gone) {
			t.Errorf("D89c: app.css still carries the old sticky offset %q", gone)
		}
	}
	// 2: the pill chrome lives in the base rule (one styling source) and the
	// desktop glyph suppression is gone. User review passes: the text
	// matches the other columns' 15px; the 0.4rem vertical padding makes
	// the pill's box (~30px) fill the row's content area (the action
	// buttons already force ~32px) so the row height is unchanged.
	if !strings.Contains(css, "border: 1px solid var(--line); border-radius: 6px; padding: 0.4rem 0.55rem 0.4rem 0.45rem; font-size: 15px; line-height: 1;") {
		t.Error("D89c: the base .merch-pill rule should carry the pill chrome (15px text, 0.4rem vertical padding)")
	}
	if !strings.Contains(css, "th.right { text-align: right; }") {
		t.Error("D89c: the Operation header should use the right-aligned th")
	}
	if strings.Contains(css, ".merchants .merch-pill svg { display: none; }") {
		t.Error("D89c: the desktop glyph suppression should be gone")
	}
	if n := strings.Count(css, ".merchants .merch-pill {"); n != 1 {
		t.Errorf("D89c: the pill chrome should have one styling source, found %d .merch-pill rules", n)
	}
	// 3: the active sort keeps the header's bold.
	if !strings.Contains(css, "th .th-sort.active { color: var(--accent); font-weight: 700; }") {
		t.Error("D89c: the active sort should keep font-weight 700")
	}
	// 7: the rows picklist's standard control inset.
	if !strings.Contains(css, "padding: 0.45rem 0.6rem;") {
		t.Error("D89c: the .merch-per select should carry the standard control padding")
	}
	// 6 (D90 superseded, 2026-12-22): the D89c sub-only flat list was
	// replaced by the two-column picklist's nested groups (parents for
	// navigation, subs for selection - the D89c ordering contract and the
	// saved-value offerability rule survive and are re-pinned in
	// d90_test.go).
	for _, want := range []string{
		"parent_id IS NULL",
		"ORDER BY transaction_class, sort_order, name",
		"hh, current int64",
		"groups = append(groups, g)",
	} {
		if !strings.Contains(gom, want) {
			t.Errorf("D89c: reference_merchants.go missing %q", want)
		}
	}
}

// TestD89cCategoryOptions - SUPERSEDED 2026-12-22 by TestD90CatGroups
// (d90_test.go): the D89c sub-only flat picker was replaced by the D90
// two-column picklist (parents for navigation, subs for selection, the
// D89c ordering contract and saved-value offerability rule re-pinned
// there).

func names(c []Category) []string {
	out := make([]string, 0, len(c))
	for _, x := range c {
		out = append(out, x.Name)
	}
	return out
}
