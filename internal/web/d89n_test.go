package web

import (
	"strings"
	"testing"
)

// TestD89nShape pins the D89n fix (2026-01-01, user-reported: scroll the
// merchant table to the very bottom, hover the long name on the second-
// last row, and the table jumps up a few pixels).
//
// Root cause: the at-rest (invisible) bubble carries the entrance
// animation's translateY(4px). A transformed rendered box extends the
// .merch-table-wrap's scrollable overflow, so an at-rest bubble whose
// LAYOUT box sat up to 4px inside the table's bottom edge still
// extended the scroll height by up to 4px. D89d's at-rest flip test
// measured the layout box (margin + offsetHeight), so it let that
// extension through. At max scroll, hovering animates the transform to
// 0, the phantom overflow disappears, and the browser clamps scrollTop
// - the table jumps up by the transform delta (measured 3px in the
// sandbox: scrollHeight 2061 -> 2058 on hover, scrollTop clamped 1549 ->
// 1502... the wrap re-clamps; delta exactly 3px).
//
// Fix: the at-rest flip test now compares the bubble's RENDERED box
// (getBoundingClientRect - transformed, margin-applied, scroll-
// independent) against the table's bottom edge. The at-rest state is
// therefore provably overflow-safe: no phantom scrollable area, no
// clamp on hover.
func TestD89nShape(t *testing.T) {
	tmpl := shapeRead(t, "templates/reference_merchants.html")

	// The rendered-box comparison is the at-rest flip decision,
	// measured with transitions suspended (a mid-animation mouseout
	// must not read an in-between box).
	for _, want := range []string{
		`mn.classList.remove('tip-flip'); // measure the baseline (un-flipped) state`,
		`tip.style.transition = 'none';`,
		`var flip = tip.getBoundingClientRect().bottom > table.getBoundingClientRect().bottom;`,
		`tip.style.transition = '';`,
		`mn.classList.toggle('tip-flip', flip);`,
	} {
		if !strings.Contains(tmpl, want) {
			t.Errorf("D89n: template missing the rendered-box flip test %q", want)
		}
	}

	// The D89d layout-box flip decision inside tipAtRestFlip is
	// superseded (pinned absent). (The hover handler keeps its own
	// layout-box `needed` measurement - a VISIBLE bubble carries no
	// at-rest transform, so for it the layout box IS the rendered
	// box.)
	for _, gone := range []string{
		`(table.getBoundingClientRect().bottom - mn.getBoundingClientRect().bottom) < needed`,
	} {
		if strings.Contains(tmpl, gone) {
			t.Errorf("D89n: the D89d layout-box flip test must be gone, but found %q", gone)
		}
	}

	// The sync wiring (first render / after swap / resize) is untouched -
	// the D89d pins own it; assert the function is still on the same
	// hooks by pinning the call sites.
	for _, want := range []string{
		`for (var i = 0; i < mns.length; i++) tipAtRestFlip(mns[i], wrap);`,
		`body.addEventListener('htmx:afterSwap', syncTipFlips);`,
		`window.addEventListener('resize', syncTipFlips);`,
	} {
		if !strings.Contains(tmpl, want) {
			t.Errorf("D89n: the at-rest sync wiring is missing %q", want)
		}
	}

	// The D63d hover-time visible-area check (the visible bubble has
	// transform 0, so its layout box IS its rendered box - it stays
	// correct as-is) must remain add-only on top.
	for _, want := range []string{
		`if (!n || n.classList.contains('tip-flip')) return;`,
		`var needed = parseFloat(cs.marginTop) + tip.offsetHeight;`,
	} {
		if !strings.Contains(tmpl, want) {
			t.Errorf("D89n: template missing the hover-time check %q", want)
		}
	}
}
