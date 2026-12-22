package web

// D90 (2026-12-22): the merchant form's category picklist (the user's
// item 6: "implement a similar concept like ezBookKeeping's Category
// Picklist - Parent Category + Subcategory selection, searchable, with
// the icon + colour sets"). Deep-researched against ezbk's source
// (TwoColumnSelect.vue + TwoLevelItemSelectionBase.ts + the mobile
// TwoColumnListItemSelectionSheet.vue) and user-approved 2026-12-22:
//
// Decision A: SUBS ONLY selectable. Parents are navigation only (reveal
// their subs; no ezbk auto-select-first-sub side-effect) - the D89c
// policy ("the parent category is a budget envelope, not a posting
// target"). "-- None --" is the FIRST TAPABLE row at the top of the left
// column (a real clear affordance where ezbk's "None" is display-only
// placeholder text); the field itself shows "-- None --" when empty.
//
// Decision B: the form label is title case ("Default Category") - that is
// D89e #1, pinned in d89e_test.go. The merchant LIST column header already
// reads all caps via the generic th rule, so only the form label changed.
//
// Decision C: ONE SHOT - the control, the search, the keyboard model and
// the a11y wiring ship together (no B1/B2 split).
//
// Decision D: mobile = the TWO-COLUMN BOTTOM SHEET (the user's scalability
// point: a stacked cascade's parent-switch cost grows with the active
// parent's sub count; two columns keep every parent one tap away with an
// independent sub scroll). Desktop = the SAME component anchored as a
// popup below the field at the field's own width - mirroring ezbk's
// TwoColumnSelect (desktop) / TwoColumnListItemSelectionSheet (mobile)
// split. D89e #5 (the native select's popup is browser-sized to its
// widest option, unfixable) is fixed by this: the menu is a div at the
// field's width.
//
// Data: every ACTIVE top-level category (parent) in display order
// (transaction_class, sort_order, name), each with its ACTIVE subs in the
// Subcategory table's order (sort_order, name) - the D89c ordering
// contract, re-pinned. A pre-D89c default pointing at an ACTIVE parent is
// its own left-column row (activeParent opens on it); an ARCHIVED saved
// value (or any other unoffered value) is the lone Legacy row kept
// offerable (the D89c fallback rule, re-pinned). Subs of an archived
// parent are no longer offered (a sub is only reachable through its
// parent in the two-column layout).
//
// The DB-backed test skips unless EVENTALLY_TEST_DSN is set (testDSN).

import (
	"context"
	"strings"
	"testing"
)

func TestD90Shape(t *testing.T) {
	tmpl := shapeRead(t, "templates/reference_merchant_form.html")
	layout := shapeRead(t, "templates/layout.html")
	css := shapeRead(t, "static/app.css")
	gom := shapeRead(t, "reference_merchants.go")

	// The control: field + hidden input + two-column menu.
	for _, want := range []string{
		`<div class="cat-pick" x-data="catPick(`,
		`<button type="button" class="cp-field"`,
		`<input type="hidden" name="category_id" value="{{.F.CategoryID}}" :value="value">`,
		`<div class="cat-pick-menu" x-show="open"`,
		`<div class="cp-search">`,
		`placeholder="Find category"`,
		`<div class="cp-cols">`,
		`<div class="cp-col cp-parents" role="listbox"`,
		`<div class="cp-col cp-subs" role="listbox"`,
		`<button type="button" class="cp-row cp-none"`,
		`-- None --`,
		`@click="cpNone()"`,
		`x-show="cpRowVisible($el)"`,
		`@click="cpParent(`,
		`@click="cpSub(`,
		`data-sub="`,
		`data-parent="`,
		`data-name="`,
		`{{catIcon $g.Icon $g.Colour}}`,
		`lucide.svg#chevron-down`,
		`lucide.svg#chevron-right`,
		`lucide.svg#search`,
		`lucide.svg#check`,
		// The server renders the field's first paint (works with no JS);
		// cpInit reads it back into reactive state.
		`x-show="cpIcon" x-html="cpIcon">{{.F.CatIcon}}</span>`,
		`x-text="cpText">{{.F.CatText}}</span>`,
		// Esc on the field closes only the picklist (stopPropagation keeps
		// the page-level modal handler from closing the whole form).
		`@keydown.escape="cpFieldEsc($event)"`,
	} {
		if !strings.Contains(tmpl, want) {
			t.Errorf("D90: reference_merchant_form.html missing %q", want)
		}
	}
	// D89e #5: the native select (whose popup width was browser-sized and
	// unfixable) is gone.
	if strings.Contains(tmpl, `<select name="category_id">`) {
		t.Error("D90: the native category select should be gone")
	}
	// The Alpine component (the ezbk semantics, client-side).
	for _, want := range []string{
		`Alpine.data('catPick', (value, activeParent) => ({`,
		"cpRowVisible(r)",
		"cpParent(id)",
		"cpSub(id)",
		"cpNone()",
		"cpSetDisplay(id)",
		"cpPlace()",
		"cpKbSet(col, idx)",
		"cpNavOpen()",
		"cpFieldEsc(e)",
		// this.$el is context-dependent inside methods (the element of the
		// calling directive, not the x-data root) - the root is captured
		// once in cpInit and used for every DOM lookup.
		"this.root",
		"e.stopPropagation()",
		".includes(q)",
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("D90: layout.html missing %q", want)
		}
	}
	// The CSS (the field chrome, the D89e #3 chevron padding, the 1:1 grid,
	// the ezbk 310px columns, the mobile bottom sheet).
	for _, want := range []string{
		".cat-form .cat-pick { position: relative; margin-top: 0.25rem; }",
		".cat-form .cp-caret { flex: none; margin-left: auto; margin-right: 0.4rem; color: var(--muted); }",
		".cat-form .cat-pick-menu { position: absolute; top: calc(100% + 0.3rem); left: 0; width: 100%;",
		".cat-form .cp-cols { display: grid; grid-template-columns: 1fr 1fr; }",
		".cat-form .cp-col { max-height: 310px; overflow-y: auto; }",
		".cat-form .cat-pick-menu { position: fixed; top: auto; bottom: 0; left: 0; width: 100%;",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("D90: app.css missing %q", want)
		}
	}
	// The Go: the nested groups + the D90 data contract.
	for _, want := range []string{
		"type MerchantCatGroup struct {",
		"func (a *App) merchantCatGroups(",
		"func (a *App) populateMerchantCat(",
		"func merchantCatDisplay(",
		"parent_id IS NULL",
		"parent_id IS NOT NULL",
		"ORDER BY transaction_class, sort_order, name",
		"g := MerchantCatGroup{Category: p, Subs: byParent[p.ID]}",
	} {
		if !strings.Contains(gom, want) {
			t.Errorf("D90: reference_merchants.go missing %q", want)
		}
	}
	if strings.Contains(gom, "categoryOptionsForMerchants") {
		t.Error("D90: the D89c sub-only function should be retired")
	}
}

// TestD90CatGroups is the DB-backed half: the nested groups, the D89c
// ordering contract (parents: class, sort_order, name; subs per parent:
// sort_order, name), the archived exclusions (subs and subs of archived
// parents), and the saved-value offerability (active parent value = its
// own row; archived value = the lone Legacy row; another household's
// value = not offered at all).
func TestD90CatGroups(t *testing.T) {
	a, pool := d30App(t)
	ctx := context.Background()
	hh := d30Household(t, pool, "D90 cats")
	cat := func(hhID int64, name, class string, parent int64, order int, active bool) int64 {
		t.Helper()
		var pid any
		if parent > 0 {
			pid = parent
		}
		var id int64
		err := pool.QueryRow(ctx,
			`INSERT INTO category (household_id, name, parent_id, transaction_class, sort_order, is_active)
			 VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
			hhID, name, pid, class, order, active).Scan(&id)
		if err != nil {
			t.Fatalf("category %q: %v", name, err)
		}
		return id
	}
	pA := cat(hh, "D90 PA", "expense", 0, 0, true)
	pB := cat(hh, "D90 PB", "expense", 0, 1, true)
	sA1 := cat(hh, "D90 SA1", "expense", pA, 0, true)
	sA2 := cat(hh, "D90 SA2", "expense", pA, 1, true)
	sArch := cat(hh, "D90 SArch", "expense", pA, 2, false) // archived: excluded
	sB1 := cat(hh, "D90 SB1", "expense", pB, 0, true)
	pArch := cat(hh, "D90 PArch", "expense", 0, 2, false) // archived parent
	sPArch := cat(hh, "D90 SPArch", "expense", pArch, 0, true) // active sub of an archived parent
	pC := cat(hh, "D90 PC", "income", 0, 0, true)
	sC1 := cat(hh, "D90 SC1", "income", pC, 0, true)
	sC2 := cat(hh, "D90 SC2", "income", pC, 1, true)

	// Parent display order: expenses (sort 0,1,2) then income; the
	// archived parent is excluded.
	groups, legacy, active := a.merchantCatGroups(ctx, hh, 0)
	if len(groups) != 3 {
		t.Fatalf("groups: %d, want 3: %v", len(groups), names([]Category{groups[0].Category}))
	}
	if groups[0].ID != pA || groups[1].ID != pB || groups[2].ID != pC {
		t.Fatalf("parent order = %v, want [pA pB pC]", []int64{groups[0].ID, groups[1].ID, groups[2].ID})
	}
	// Each parent's subs in the Subcategory table's sort order; archived
	// subs and subs of archived parents excluded.
	if len(groups[0].Subs) != 2 || groups[0].Subs[0].ID != sA1 || groups[0].Subs[1].ID != sA2 {
		t.Fatalf("pA subs = %v, want [sA1 sA2]", names(groups[0].Subs))
	}
	if len(groups[1].Subs) != 1 || groups[1].Subs[0].ID != sB1 {
		t.Fatalf("pB subs = %v, want [sB1]", names(groups[1].Subs))
	}
	if len(groups[2].Subs) != 2 || groups[2].Subs[0].ID != sC1 || groups[2].Subs[1].ID != sC2 {
		t.Fatalf("pC subs = %v, want [sC1 sC2]", names(groups[2].Subs))
	}
	offerable := func(groups []MerchantCatGroup, id int64) bool {
		for _, g := range groups {
			if g.ID == id {
				return true
			}
			for _, s := range g.Subs {
				if s.ID == id {
					return true
				}
			}
		}
		return false
	}
	if offerable(groups, sArch) || offerable(groups, sPArch) || offerable(groups, pArch) {
		t.Error("archived categories (or subs of archived parents) should not be offered")
	}
	if legacy.ID != 0 {
		t.Errorf("no legacy row expected with current=0, got %d", legacy.ID)
	}

	// A sub selection: activeParent opens on its parent, no legacy.
	groups, legacy, active = a.merchantCatGroups(ctx, hh, sA2)
	if active != pA || legacy.ID != 0 {
		t.Errorf("current=sA2: activeParent %d (want pA), legacy %d (want 0)", active, legacy.ID)
	}
	if text, _ := merchantCatDisplay(groups, legacy, sA2); text != "D90 PA > D90 SA2" {
		t.Errorf("display(sA2) = %q, want the breadcrumb", text)
	}
	if text, _ := merchantCatDisplay(groups, legacy, 0); text != "-- None --" {
		t.Errorf("display(0) = %q, want -- None --", text)
	}

	// A pre-D89c default pointing at an ACTIVE parent: its own left-column
	// row (offerable), activeParent opens on it, no legacy row.
	groups, legacy, active = a.merchantCatGroups(ctx, hh, pA)
	if active != pA || legacy.ID != 0 || !offerable(groups, pA) {
		t.Errorf("current=pA: active %d (want pA), legacy %d (want 0), offerable %v", active, legacy.ID, offerable(groups, pA))
	}
	if text, _ := merchantCatDisplay(groups, legacy, pA); text != "D90 PA" {
		t.Errorf("display(pA) = %q, want the bare parent name", text)
	}

	// An ARCHIVED saved value: the lone Legacy row, exactly as D89c kept
	// it offerable.
	groups, legacy, active = a.merchantCatGroups(ctx, hh, sArch)
	if legacy.ID != sArch || active != 0 || offerable(groups, sArch) {
		t.Errorf("current=sArch: legacy %d (want sArch), active %d (want 0)", legacy.ID, active)
	}
	if text, _ := merchantCatDisplay(groups, legacy, sArch); text != "D90 SArch" {
		t.Errorf("display(sArch) = %q, want the legacy name", text)
	}

	// Another household's category: never offered (no cross-household
	// leakage - the legacy fetch is scoped to the form's household).
	hh2 := d30Household(t, pool, "D90 cats other")
	other := cat(hh2, "D90 Other", "expense", 0, 0, true)
	_, legacy, active = a.merchantCatGroups(ctx, hh, other)
	if legacy.ID != 0 || active != 0 {
		t.Errorf("another household's category must not be offered (legacy %d, active %d)", legacy.ID, active)
	}
}
