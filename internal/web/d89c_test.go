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
// The DB-backed test skips unless EVENTALLY_TEST_DSN is set (testDSN).

import (
	"context"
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

	// 1: the wrap's frame (the app card family: 1px line, 10px radius).
	for _, want := range []string{
		".merch-table-wrap {",
		"flex: 1 1 auto; min-height: 0; overflow: hidden auto;",
		"border: 1px solid var(--line); border-radius: 10px;",
		".merchants table tr:last-child td { border-bottom: 0; }",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("D89c: app.css missing %q", want)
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
	// 6: sub-only picker, the Subcategory table's order, the current value
	// kept offerable.
	for _, want := range []string{
		"JOIN category p ON p.id = c.parent_id",
		"ORDER BY c.transaction_class, p.sort_order, p.name, c.sort_order, c.name",
		"hh, current int64",
		"out = append([]Category{c}, out...)",
	} {
		if !strings.Contains(gom, want) {
			t.Errorf("D89c: reference_merchants.go missing %q", want)
		}
	}
}

// TestD89cCategoryOptions is the DB-backed half of item 6: the picker lists
// subcategories only, parents grouped in their display order (class, then
// top-level sort_order, then name), each parent's subs in the user's
// Subcategory-table sort order (sort_order, then name), archived subs
// excluded, and a parent that is the current selection kept offerable.
func TestD89cCategoryOptions(t *testing.T) {
	a, pool := d30App(t)
	ctx := context.Background()
	hh := d30Household(t, pool, "D89c cats")
	cat := func(name, class string, parent int64, order int, active bool) int64 {
		t.Helper()
		var pid any
		if parent > 0 {
			pid = parent
		}
		var id int64
		err := pool.QueryRow(ctx,
			`INSERT INTO category (household_id, name, parent_id, transaction_class, sort_order, is_active)
			 VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
			hh, name, pid, class, order, active).Scan(&id)
		if err != nil {
			t.Fatalf("category %q: %v", name, err)
		}
		return id
	}
	pA := cat("D89c PA", "expense", 0, 0, true)
	pB := cat("D89c PB", "expense", 0, 1, true)
	sA1 := cat("D89c SA1", "expense", pA, 0, true)
	sA2 := cat("D89c SA2", "expense", pA, 1, true)
	sArch := cat("D89c SArch", "expense", pA, 2, false) // archived: excluded
	sB1 := cat("D89c SB1", "expense", pB, 0, true)
	pC := cat("D89c PC", "income", 0, 0, true)
	sC1 := cat("D89c SC1", "income", pC, 0, true)
	sC2 := cat("D89c SC2", "income", pC, 1, true)

	want := []int64{sA1, sA2, sB1, sC1, sC2}
	got := a.categoryOptionsForMerchants(ctx, hh, 0)
	if len(got) != len(want) {
		t.Fatalf("picker: %d options, want %d: %v", len(got), len(want), names(got))
	}
	for i := range want {
		if got[i].ID != want[i] {
			t.Fatalf("picker[%d] = %d, want %d", i, got[i].ID, want[i])
		}
	}
	for _, c := range got {
		for _, p := range []int64{pA, pB, pC} {
			if c.ID == p {
				t.Errorf("picker must not offer parent categories (offered %d)", p)
			}
		}
	}
	if sArch != 0 {
		for _, c := range got {
			if c.ID == sArch {
				t.Error("archived subcategory should not be offered")
			}
		}
	}
	// A pre-D89c default pointing at a parent stays offerable (first), so
	// the edit form never silently drops it.
	got = a.categoryOptionsForMerchants(ctx, hh, pA)
	if len(got) != len(want)+1 || got[0].ID != pA {
		t.Fatalf("picker with current parent: %d options, first %d; want %d, first %d",
			len(got), firstID(got), len(want)+1, pA)
	}
}

func firstID(c []Category) int64 {
	if len(c) == 0 {
		return 0
	}
	return c[0].ID
}

func names(c []Category) []string {
	out := make([]string, 0, len(c))
	for _, x := range c {
		out = append(out, x.Name)
	}
	return out
}
