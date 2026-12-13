// D63e (2026-12-08, user-reported on the D63 Categories series - explicitly a
// fix on that work, same scoping as D63b, NOT a new decision). Shape pins +
// behaviour for the three reported defects:
//  1. The floating reorder card's grip rendered smaller than the row's
//     (the generic .drag-card .la 1rem override outranked .cat-grip's
//     1.25rem; only the sub-card's name icon had a rescue). With the op
//     cluster right-anchored, the narrower cluster left Edit/Archive shifted
//     right of the row beneath. Grips keep the row's 1.25rem in both card
//     types.
//  2. The slot row's 1.5px outline read "much thicker" than the 1px row
//     separators it composites onto (user: previously no change in border
//     thickness). The outline is 1px now - still visible, matches the rows.
//  3. New categories landed at their ALPHABETICAL position (create left
//     sort_order at the column default 0; the display orders by
//     sort_order, name). Creates now assign max+1 at the level
//     (class-scoped for top-level, parent-scoped for subs) so a new
//     category lands on the last row (user's example: Test 1, Test 3, add
//     Test 2 -> last, not between).
package web

import (
	"context"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/WanderingLesserPanda/eventally/internal/auth"
)

func TestD63eDragCardGripKeepsRowSize(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	if !hasRule(css, ".drag-card .cat-grip", "width: 1.25rem") || !hasRule(css, ".drag-card .cat-grip", "height: 1.25rem") {
		t.Errorf("D63e: missing the grip rescue - the .drag-card .cat-grip sprite re-pin keeps the card's grip at 20px, so the right-anchored cluster does not shift Edit/Archive off the row beneath")
	}
}

func TestD63eSlotBorderMatchesRows(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// The per-cell inset shadows (D35a) are removed: each one stacked on the
	// border line ALREADY at that edge (the row's own 1px border-bottom, the
	// table's 1px frame borders), so the slot's border rendered thicker than
	// the normal row separators (1.5px + 1px = 2.5px; the user: "much
	// thicker now, as opposed to the previous no change in border thickness").
	// The rectangle is already enclosed by those existing 1px lines, so the
	// slot keeps only its identification.
	if hasRule(css, ".cat-subtable tr.drag-slot td", "box-shadow") {
		t.Errorf("D63e: the slot td carries a box-shadow - the inset lines stack on the existing 1px border lines and read thicker than the rows")
	}
	if !hasRule(css, ".cat-subtable tr.drag-slot td", "background: transparent") {
		t.Errorf("D63e: the slot td lost its transparent background")
	}
	// 2026-12-13 (user fb: the slot's bottom border read thicker under
	// budget/op than under the name): the dimming moved off the <td> - a
	// td-level opacity faded the cell's own 1px border-bottom, leaving the
	// slot's bottom line faint under the name column but full-strength under
	// budget/operation - to the .cn content wrapper, so the row border stays
	// a uniform 1px.
	if !hasRule(css, ".cat-subtable tr.drag-slot td:first-child .cn", "opacity: 0.5") {
		t.Errorf("D63e: the slot lost the name-cell dimming")
	}
	if hasRule(css, ".cat-subtable tr.drag-slot td:first-child", "opacity:") {
		t.Errorf("D63e: the slot first td must not carry its own opacity - it fades the cell's 1px border-bottom and the slot's bottom line reads uneven (faint under name, full under budget/op)")
	}
	// No 1.5px inset token left anywhere (the top-list slot's spread outline
	// uses a different shape: inset 0 0 0 1.5px).
	for _, s := range []string{"inset 0 1.5px 0 0 var(--line)", "inset 0 -1.5px 0 0 var(--line)", "inset 1.5px 0 0 0 var(--line)", "inset -1.5px 0 0 0 var(--line)"} {
		if strings.Contains(css, s) {
			t.Errorf("D63e: the 1.5px slot outline is back (%s)", s)
		}
	}
}

// d63eCreate posts a minimal create form and returns the created category's
// id (the handler 303-redirects on success, non-in-page).
func d63eCreate(t *testing.T, a *App, ctx context.Context, sess *auth.Session, name, class string, parent int64) int64 {
	t.Helper()
	form := url.Values{}
	form.Set("name", name)
	form.Set("transaction_class", class)
	if parent > 0 {
		form.Set("parent_id", strconv.FormatInt(parent, 10))
	}
	rec := httptest.NewRecorder()
	a.handleCategoryCreate(rec, d30Req(t, ctx, sess, "/settings/categories", 0, form))
	if rec.Code >= 500 {
		t.Fatalf("create %q: HTTP %d body %s", name, rec.Code, rec.Body.String())
	}
	var id int64
	q := `SELECT id FROM category WHERE household_id = $1 AND name = $2 AND transaction_class = $3`
	args := []any{sess.Household, name, class}
	if parent > 0 {
		q += ` AND parent_id = $4`
		args = append(args, parent)
	} else {
		q += ` AND parent_id IS NULL`
	}
	if err := a.Pool.QueryRow(context.Background(), q, args...).Scan(&id); err != nil {
		t.Fatalf("read back created %q: HTTP %d body %s / %v", name, rec.Code, rec.Body.String(), err)
	}
	return id
}

// d63eOrder returns the display order (is_active, sort_order, name) of the
// categories at a level - top level of a class, or a parent's children.
func d63eOrder(t *testing.T, a *App, hh int64, class string, parent int64) []string {
	t.Helper()
	q := `SELECT name FROM category WHERE household_id = $1 AND transaction_class = $2`
	args := []any{hh, class}
	if parent > 0 {
		q += ` AND parent_id = $3`
		args = append(args, parent)
	} else {
		q += ` AND parent_id IS NULL`
	}
	q += ` AND is_active ORDER BY sort_order, name`
	rows, err := a.Pool.Query(context.Background(), q, args...)
	if err != nil {
		t.Fatalf("order query: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatalf("scan order: %v", err)
		}
		out = append(out, n)
	}
	return out
}

func d63eSortOrders(t *testing.T, a *App, ids []int64) []int {
	t.Helper()
	var out []int
	for _, id := range ids {
		var s int
		if err := a.Pool.QueryRow(context.Background(), `SELECT sort_order FROM category WHERE id = $1`, id).Scan(&s); err != nil {
			t.Fatalf("read sort_order %d: %v", id, err)
		}
		out = append(out, s)
	}
	return out
}

// TestD63eCreateAppendsAtEnd: the user's example, verbatim - "Test 1", "Test
// 3" exist; adding "Test 2" must land on the last row, not between them.
func TestD63eCreateAppendsAtEnd(t *testing.T) {
	a, pool, sess := d35App(t)
	ctx := context.Background()

	i1 := d63eCreate(t, a, ctx, sess, "Test 1", "expense", 0)
	i3 := d63eCreate(t, a, ctx, sess, "Test 3", "expense", 0)
	if got := d63eOrder(t, a, sess.Household, "expense", 0); len(got) != 2 || got[0] != "Test 1" || got[1] != "Test 3" {
		t.Fatalf("after two creates the order is %v, want [Test 1 Test 3]", got)
	}
	i2 := d63eCreate(t, a, ctx, sess, "Test 2", "expense", 0)
	if got := d63eOrder(t, a, sess.Household, "expense", 0); len(got) != 3 || got[2] != "Test 2" {
		t.Fatalf("adding Test 2 must land last: order is %v, want [Test 1 Test 3 Test 2]", got)
	}
	// The orders increment 0,1,2 (no gaps, no alphabetical re-slotting).
	if got := d63eSortOrders(t, a, []int64{i1, i2, i3}); got[0] != 0 || got[1] != 2 || got[2] != 1 {
		t.Fatalf("sort_orders for (Test 1, Test 2, Test 3) are %v, want [0 2 1]", got)
	}

	// Subs: same expectation under a parent (parent-scoped max).
	p := d35Cat(t, pool, sess.Household, "Umbrella", "expense", 0, "", 0)
	d63eCreate(t, a, ctx, sess, "Beta", "expense", p)
	d63eCreate(t, a, ctx, sess, "Alpha", "expense", p)
	if got := d63eOrder(t, a, sess.Household, "expense", p); len(got) != 2 || got[0] != "Beta" || got[1] != "Alpha" {
		t.Fatalf("sub order is %v, want [Beta Alpha] (append, not alphabetical)", got)
	}
	d63eCreate(t, a, ctx, sess, "Gamma", "expense", p)
	if got := d63eOrder(t, a, sess.Household, "expense", p); len(got) != 3 || got[2] != "Gamma" {
		t.Fatalf("adding sub Gamma must land last: %v, want [Beta Alpha Gamma]", got)
	}
	// The parent's own top-level order is untouched by sub creates.
	// (Umbrella was seeded with sort_order 0 via d35Cat, so it ties with Test
	// 1 and the name tie-break puts it second - the point is that the sub
	// creates didn't move anything at the top level.)
	if got := d63eOrder(t, a, sess.Household, "expense", 0); len(got) != 4 || got[0] != "Test 1" || got[1] != "Umbrella" || got[2] != "Test 3" || got[3] != "Test 2" {
		t.Fatalf("top order is %v, want [Test 1 Umbrella Test 3 Test 2]", got)
	}
}

// TestD63eCreateMaxScopedPerClass: the top-level max is per-class (reorders
// renumber per class), so an income create must not consume the expense
// sequence - and vice versa.
func TestD63eCreateMaxScopedPerClass(t *testing.T) {
	a, _, sess := d35App(t)
	ctx := context.Background()

	d63eCreate(t, a, ctx, sess, "Exp A", "expense", 0)
	d63eCreate(t, a, ctx, sess, "Inc A", "income", 0)
	e := d63eCreate(t, a, ctx, sess, "Exp B", "expense", 0)
	i := d63eCreate(t, a, ctx, sess, "Inc B", "income", 0)

	if got := d63eSortOrders(t, a, []int64{e, i}); got[0] != 1 || got[1] != 1 {
		t.Fatalf("sort_orders are (Exp B=%d, Inc B=%d), want (1, 1) - the max is class-scoped", got[0], got[1])
	}
	if got := d63eOrder(t, a, sess.Household, "expense", 0); len(got) != 2 || got[1] != "Exp B" {
		t.Fatalf("expense order is %v, want [Exp A Exp B]", got)
	}
	if got := d63eOrder(t, a, sess.Household, "income", 0); len(got) != 2 || got[1] != "Inc B" {
		t.Fatalf("income order is %v, want [Inc A Inc B]", got)
	}
}

// TestD63eCreateAppendsAfterLegacyZeroOrder: rows created before this fix
// (sort_order 0 from the column default) still get a newer row appended
// after them - the fix governs NEW creates, it does not re-sort legacy rows.
func TestD63eCreateAppendsAfterLegacyZeroOrder(t *testing.T) {
	a, pool, sess := d35App(t)
	ctx := context.Background()
	// A legacy row: explicit 0, as the old create would have left it.
	legacy := d35Cat(t, pool, sess.Household, "AAA", "expense", 0, "", 0)
	d63eCreate(t, a, ctx, sess, "ZZZ", "expense", 0)
	if got := d63eOrder(t, a, sess.Household, "expense", 0); len(got) != 2 || got[0] != "AAA" || got[1] != "ZZZ" {
		t.Fatalf("order is %v, want [AAA ZZZ] (the new row appends after the legacy zero-order row)", got)
	}
	var s int
	if err := pool.QueryRow(ctx, `SELECT sort_order FROM category WHERE id = $1`, legacy).Scan(&s); err != nil {
		t.Fatalf("read legacy sort_order: %v", err)
	}
	if s != 0 {
		t.Fatalf("the legacy row's sort_order changed to %d - the fix must not touch existing rows", s)
	}
}
