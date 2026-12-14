package web

import (
	"strings"
	"testing"
)

// D63a (2026-12-07, user-approved) shape pins for the mobile feedback round:
// items 3+5 (parent list capped at ~5 rows, sub-table at ~6 rows, both
// scrolling internally), item 4 (toolbar Add button sized to the class tabs),
// item 6 (sub-table right edge stops at the detail content edge on mobile),
// item 1 (drawer "X" removed). Items 2 (no stray whitespace / scroll with
// little content) is gated at runtime by the headless-browser pass, not by
// a static pin.

func TestD63aNarrowCaps(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// Item 3: the parent list caps at ~5 rows (12.75rem = 201.6px of rows +
	// border slack) and reuses the D62 rtl left-strip scrollbar machinery.
	if !hasRule(css, ".cat-pane", "max-height: 12.75rem") {
		t.Errorf("D63a: .cat-pane missing the 12.75rem narrow cap (~5 rows)")
	}
	// Item 5: the sub-table caps at ~6 rows (17.9rem = sticky header + 6 rows).
	if !hasRule(css, ".cat-subtable-wrap", "max-height: 17.9rem") {
		t.Errorf("D63a: .cat-subtable-wrap missing the 17.9rem narrow cap (~6 rows)")
	}
}

func TestD63aSubtableRightEdge(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// Item 6: on mobile the TABLE's right edge (and its scroll fade) aligns
	// with the "Edit Category" link at the detail pane's content edge.
	// D63c (2026-12-07, fb) superseded the original zero-bleed shape: the
	// D62 gutter bleed is back on the WRAP's box (its white-on-white edge
	// lands on the card's border), so the vertical scrollbar keeps its own
	// strip in the card's right padding and no longer overlaps the reorder
	// grip. The table's edge itself never moves - it stays at the content
	// edge in both shapes - so the alignment the item asked for holds.
	// D63f: the padding reads the per-element measured gutter (--sbw-el),
	// --sbw fallback - see d63f_test.go.
	if !hasRule(css, ".cat-subtable-wrap", "margin-right: calc(-1 * var(--scroll-gutter)); padding-right: calc(var(--scroll-gutter) - var(--sbw-el, var(--sbw))); scrollbar-gutter: stable") {
		t.Errorf("D63a/D63c: .cat-subtable-wrap missing the D62 gutter rule (right bleed + reserved scrollbar strip, now applying at all widths)")
	}
	if strings.Contains(css, "margin-right: 0; padding-right: 0; scrollbar-gutter: auto") {
		t.Errorf("D63c: the D63a zero-bleed narrow override is back - it strips the scrollbar's strip and the scrollbar overlaps the reorder grip")
	}
}

func TestD63aToolbarButton(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// Item 4: the Add Category button matched the class-tab height, scoped
	// to the Categories toolbar only (D63a/D63b). D80 (2026-12-14) moved the
	// button to the page header row, so the sizing re-pins to the header
	// slot at the mobile width; desktop uses the standard .btn-primary.
	if !hasRule(css, ".pane-head-action .btn-primary", "padding: 0.45rem 0.85rem; font-size: 0.9rem") {
		t.Errorf("D63a/D63b (D80 re-pin): .pane-head-action .btn-primary missing the compact sizing")
	}
	// The global .btn-primary keeps its original size (the rule body is the
	// 0.55rem/1.1rem line - hasRule is single-line, so pin the body directly).
	if !strings.Contains(css, "padding: 0.55rem 1.1rem; font: inherit; font-weight: 600;") {
		t.Errorf("D63a: the global .btn-primary must keep its original size (toolbar-scoped change)")
	}
}

func TestD63aNoDrawerClose(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	layout := shapeRead(t, "templates/layout.html")

	// Item 1: the round "X" is gone from markup and CSS. The close paths that
	// remain are the book toggle (m-book) and the scrim tap (m-scrim).
	if strings.Contains(layout, `class="m-close"`) || strings.Contains(layout, "la-times") {
		t.Errorf("D63a: the drawer m-close X button markup is back in layout.html")
	}
	if strings.Contains(css, ".m-close") {
		t.Errorf("D63a: the .m-close CSS rules are back in app.css")
	}
	if !strings.Contains(layout, `class="m-book"`) {
		t.Errorf("D63a: the m-book toggle (a remaining close path) is missing")
	}
	if !strings.Contains(layout, `class="m-scrim"`) {
		t.Errorf("D63a: the m-scrim (a remaining close path) is missing")
	}
}
