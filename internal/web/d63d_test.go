package web

import (
	"strings"
	"testing"
)

// D63d (2026-12-07, user-approved as a fix on the D63a/D63b/D63c Categories
// series - explicitly NOT a new decision, same scoping as D63b) shape pins:
// the subcategory-count tooltip (.cat-count-tip) is anchored BELOW the count
// cell (top: 100% + 9px gap). For a row near the pane's bottom scroll edge
// the box runs past the pane's overflow clip and gets cut off - reported in
// three Feedback screenshots (Y:23115 A/B/C): the last parent row on desktop
// (A: the box is clipped entirely, C: only its top sliver + caret shows) and
// the last of the five visible rows on mobile (B: top sliver only). The fix
// is a measured flip: catsPage's delegated mouseover handler (layout.html)
// reads the rendered box metrics while :hover is active and adds .tip-flip
// when the space below the cell is insufficient; the .cat-count.tip-flip CSS
// rules re-anchor the same box ABOVE the cell (bottom: 100%) and turn the
// caret from pointing up to pointing down.

func TestD63dTipFlipRules(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// Re-anchored box: same 9px gap, now measured from the cell's TOP edge.
	// (margin-top 0 neutralises the :hover rule's 9px; the specificity is
	// equal, so the later-in-sheet position is what wins - pinned next.)
	if !hasRule(css, ".cat-count.tip-flip .cat-count-tip", "top: auto; bottom: 100%; margin-top: 0; margin-bottom: 9px") {
		t.Errorf("D63d: missing the .tip-flip re-anchor (above the cell, 9px gap)")
	}
	// Caret turns from up (top edge) to down (bottom edge).
	if !hasRule(css, ".cat-count.tip-flip .cat-count-tip::before", "bottom: auto; top: 100%; border-bottom-color: transparent; border-top-color: var(--tip)") {
		t.Errorf("D63d: missing the flipped caret (pointing down from the box's bottom edge)")
	}
	// The flip rules must come AFTER the :hover rule - equal specificity
	// (0,3,0 each), so order in the sheet decides; if the flip rule moved
	// above the hover rule, the below-anchor would win and the clip returns.
	if iFlip := strings.Index(css, ".cat-count.tip-flip .cat-count-tip {"); iFlip < 0 ||
		strings.Index(css, ".cat-count:hover .cat-count-tip {") >= iFlip {
		t.Errorf("D63d: the .tip-flip rules must be declared after the :hover rule (same specificity, order wins)")
	}
	// The non-flipped anchor is unchanged (tooltips that fit below still open
	// below, as before D63d).
	if !hasRule(css, ".cat-count-tip", "top: 100%; right: 0") {
		t.Errorf("D63d: the base below-anchor of .cat-count-tip changed")
	}
}

func TestD63dTipFlipHandler(t *testing.T) {
	layout := shapeRead(t, "templates/layout.html")

	// Delegated on #cat-pane (survives class-tab pane re-fetches).
	if !strings.Contains(layout, `e.target.closest('.cat-count')`) {
		t.Errorf("D63d: the mouseover handler must target .cat-count cells")
	}
	// The measured decision: rendered box height (hover metrics) + the
	// rendered gap vs the space from the cell's bottom to the pane's bottom.
	for _, want := range []string{
		`parseFloat(cs.marginTop) + tip.offsetHeight`,
		`c.classList.toggle('tip-flip', below < needed)`,
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("D63d: the flip decision is missing: %s", want)
		}
	}
	// The class is dropped on mouseout so it can never go stale.
	if !strings.Contains(layout, `c.classList.remove('tip-flip')`) {
		t.Errorf("D63d: the mouseout cleanup (drop .tip-flip) is missing")
	}
}
