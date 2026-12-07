package web

import (
	"strings"
	"testing"
)

// D63c (2026-12-07, user-approved as a fix on the D63a/D63b Categories mobile
// work - explicitly NOT a new decision, same scoping as D63b) shape pins:
//   1. The sub-table's vertical scrollbar overlapped the reorder grip on
//      mobile. D63a item 6 had zeroed the wrap's right bleed (margin/padding
//      0, scrollbar-gutter auto) to align the table's right edge with "Edit
//      Category", but that also removed the scrollbar's strip, so
//      classic-scrollbar browsers drew it inside the content box, over the
//      grip. The D62 gutter (right bleed + reserved strip, mirroring the
//      parent list's left strip) is restored at all widths: the scrollbar
//      takes its own strip in the card's right padding (card padding ==
//      gutter, so the wrap lands on the card's border - no window-edge
//      poke-out, the D63a concern stays fixed) and the table's right edge
//      stays at the content edge, still aligned with "Edit Category".
//   2. The class-tab and "+ Add Category" label ink sat ~1px below the box
//      centre (the font's font-box is top-heavy: 14/4 ascent/descent at
//      14.4px). The labels are wrapped in a span with a -1px positional
//      nudge; the D63b box heights (36.0px, tab == button) are unchanged.

func TestD63cSubtableGutterRestored(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// The D62 gutter rule is the one now governing narrow: right bleed +
	// reserved strip + stable gutter.
	if !hasRule(css, ".cat-subtable-wrap", "margin-right: calc(-1 * var(--scroll-gutter)); padding-right: calc(var(--scroll-gutter) - var(--sbw)); scrollbar-gutter: stable") {
		t.Errorf("D63c: .cat-subtable-wrap missing the D62 gutter rule (the scrollbar needs its own strip)")
	}
	// The D63a zero-bleed override must stay gone.
	if strings.Contains(css, "margin-right: 0; padding-right: 0; scrollbar-gutter: auto") {
		t.Errorf("D63c: the zero-bleed narrow override is back - the scrollbar overlaps the reorder grip")
	}
	// D63a's narrow caps survive (item 3/5 internal scroll behaviour).
	if !hasRule(css, ".cat-subtable-wrap", "max-height: 17.9rem") {
		t.Errorf("D63c: .cat-subtable-wrap lost the 17.9rem narrow cap (D63a item 5)")
	}
	if !hasRule(css, ".cat-pane", "max-height: 12.75rem; padding-right: 0") {
		t.Errorf("D63c: narrow .cat-pane cap/edge rule changed (D63a/D63b, parent list is correct per user)")
	}
}

func TestD63cOpColumnRebalanced(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// Bug 2: the grip sat ~1px from the table's right edge on mobile because
	// the nowrap op row (Edit + Archive + grip, ~110px) overflowed the 25%
	// column (100.3px of content at the 480px min width) and pinned flush to
	// the cell's right border. Narrow rebalances: op 30% (content 124.8px),
	// name takes the slack (ellipsizes), budget untouched.
	if !hasRule(css, ".cat-subtable .col-op", "width: 30%") {
		t.Errorf("D63c: narrow .col-op must widen to 30 percent (the op row overflows the 25 percent column)")
	}
	if !hasRule(css, ".cat-subtable .col-name", "width: 40%") {
		t.Errorf("D63c: narrow .col-name must take the slack (40 percent)")
	}
	// The wide (base) widths are unchanged.
	if !hasRule(css, ".cat-subtable .col-op", "width: 25%") {
		t.Errorf("D63c: the wide .col-op width changed")
	}
	if !hasRule(css, ".cat-subtable .col-name", "width: 45%") {
		t.Errorf("D63c: the wide .col-name width changed")
	}
}

func TestD63cLabelInkCentred(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	tpl := shapeRead(t, "templates/reference_categories.html")

	// The nudge: label span lifted 1px (position-only; box sizes untouched).
	if !hasRule(css, ".cat-tab > span, .cat-toolbar-actions .btn-primary > span", "position: relative; top: -1px") {
		t.Errorf("D63c: missing the toolbar label ink nudge rule")
	}
	// The D63b box sizes survive.
	if !hasRule(css, ".cat-tab", "padding: 0.45rem 0.9rem") {
		t.Errorf("D63c: .cat-tab lost the D63b sizing")
	}
	if !hasRule(css, ".cat-toolbar-actions .btn-primary", "padding: 0.45rem 0.85rem; font-size: 0.9rem") {
		t.Errorf("D63c: the toolbar .btn-primary lost the D63b sizing")
	}
	// The template wraps both labels in a span so the nudge has a target.
	if !strings.Contains(tpl, "<span>{{classLabel .}}</span>") {
		t.Errorf("D63c: the class-tab label must be wrapped in a span (ink nudge target)")
	}
	if !strings.Contains(tpl, "<span>＋ Add Category</span>") {
		t.Errorf("D63c: the Add Category label must be wrapped in a span (ink nudge target)")
	}
}

func TestD63cScrollFadeCoversGutter(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// Round-3 re-report: the wrap's gutter (restored by D63c) pushes the
	// VISIBLE clip edge 1.2rem past the frame's edge, so the fade - which is
	// pinned to the frame - no longer covered the cut. On browsers without a
	// classic scrollbar a crisp fragment ("Ar" of "Archive") sat in the dead
	// strip. The fade now reaches across the strip (right: -gutter, gutter
	// wider); with a classic scrollbar the strip is covered by the bar and
	// the extended part is invisible.
	if !hasRule(css, ".cat-subtable-frame.is-scroll-more::after", "right: calc(-1 * var(--scroll-gutter)); width: calc(2.5rem + var(--scroll-gutter))") {
		t.Errorf("D63c: the sub-table scroll fade must extend across the wrap's gutter strip (a crisp text fragment shows in the dead strip otherwise)")
	}
}
