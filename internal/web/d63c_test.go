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
	// reserved strip + stable gutter. D63f: the padding reads the
	// per-element measured gutter (--sbw-el), --sbw fallback.
	if !hasRule(css, ".cat-subtable-wrap", "margin-right: calc(-1 * var(--scroll-gutter)); padding-right: calc(var(--scroll-gutter) - var(--sbw-el, var(--sbw))); scrollbar-gutter: stable") {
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

	// D63c bug 2: the grip sat ~1px from the table's right edge on mobile
	// because the nowrap op row overflowed its column. D63c rebalanced to
	// op 30% / name 40%. (D66 re-split to 36/34 to shrink the table to the
	// user's port; the user rejected that and D66a restores D63c's split.)
	// The wide (base) widths are unchanged.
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
	// D80 (2026-12-14): the button moved to the header row, so the nudge
	// re-pins to the header slot's label span (same shape: the span only).
	if !hasRule(css, ".cat-tab > span, .pane-head-action .btn-primary > span", "position: relative; top: -1px") {
		t.Errorf("D63c (D80 re-pin): missing the header label ink nudge rule")
	}
	// The D63b box sizes survive (the button's compact metrics re-pinned to
	// the header slot by D80).
	if !hasRule(css, ".cat-tab", "padding: 0.45rem 0.9rem") {
		t.Errorf("D63c: .cat-tab lost the D63b sizing")
	}
	if !hasRule(css, ".pane-head-action .btn-primary", "padding: 0.45rem 0.85rem; font-size: 0.9rem") {
		t.Errorf("D63c (D80 re-pin): the header .btn-primary lost the D63b sizing")
	}
	// The template wraps both labels in a span so the nudge has a target.
	if !strings.Contains(tpl, "<span>{{classLabel .}}</span>") {
		t.Errorf("D63c: the class-tab label must be wrapped in a span (ink nudge target)")
	}
	if !strings.Contains(tpl, "<span>Add Category</span>") {
		t.Errorf("D63c (D80 re-pin): the Add Category label must be wrapped in a span (ink nudge target)")
	}
}

func TestD63cScrollFadeAndStrip(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// Round-3 re-report (1): the wrap's gutter (restored by D63c) pushes the
	// VISIBLE clip edge 1.2rem past the frame's edge, so the table's band
	// (header + row backgrounds) bled into the dead strip.
	// Round-3 re-report (2): extending the GRADIENT across the strip ate the
	// approved D63b "spacing" (clean white band between the fade and the card
	// border).
	// Round-3 re-report (3): a single ::after with a solid card-colour tail
	// failed in the HEADER row - the sticky header (z-index 2, D61) paints
	// over the tail (z auto), so its --band background showed through and the
	// spacing vanished again. The strip is now TWO pseudo-elements:
	//   ::before = the 2.5rem fade at the content edge (right: 0), at the
	//     frame's natural stacking (z auto, BELOW the sticky header), so the
	//     header band stays solid to the content edge - the D63b look.
	//   ::after = a solid card-colour strip across the gutter (z-index 3,
	//     ABOVE the sticky header). Its right edge stops at the scroll port's
	//     right edge (gutter - sbw past the content edge), so a classic
	//     vertical scrollbar - when present - stays visible to its right;
	//     with overlay scrollbars (sbw 0) it runs the full 1.2rem to the card
	//     border, restoring the D63b spacing band pixel-for-pixel.
	if !hasRule(css, ".cat-subtable-frame.is-scroll-more::before", "right: 0; width: 2.5rem; background: linear-gradient(to right, transparent, var(--card))") {
		t.Errorf("D63c: the scroll fade must be a ::before at the content edge (2.5rem, transparent to card colour) so the sticky header stays solid over it (D63b look)")
	}
	if !hasRule(css, ".cat-subtable-frame.is-scroll-more::after", "right: calc(var(--sbw-el, var(--sbw)) - var(--scroll-gutter)); width: calc(var(--scroll-gutter) - var(--sbw-el, var(--sbw))); background: var(--card)") {
		t.Errorf("D63c/D63f: the solid gutter strip must span exactly the gutter minus the reserved scrollbar width and be solid card colour (it hides the band bleed; a crisp text fragment shows otherwise)")
	}
	if !hasRule(css, ".cat-subtable-frame.is-scroll-more::after", "z-index: 3") {
		t.Errorf("D63c: the gutter strip needs z-index 3 (above the sticky header's z 2) - at z auto the header band paints over it and the spacing disappears")
	}
	// The old single-pseudo design must be gone (its solid tail lost to the
	// sticky header's stacking).
	if strings.Contains(css, "right: calc(-1 * var(--scroll-gutter)); width: calc(2.5rem + var(--scroll-gutter))") {
		t.Errorf("D63c: the single ::after extended fade is back - its solid tail is painted over by the sticky header (z 2)")
	}
}
