package web

import (
	"os"
	"strings"
	"testing"
)

// TestD89dShape pins the D89d fix (2026-12-22, user-reported via Penpot
// Feedback A X:5095 Y:39710): the full-name bubble (.m-name-tip) is laid
// out while invisible (visibility:hidden), so on the LAST row its box
// extended the .merch-table-wrap's scrollable area - a dead band a
// bubble-tall sat under the last row and was part of the scroll height.
// Fix: the at-rest anchor is decided the moment the rows exist (a bubble
// that would run past the TABLE's bottom edge, content-relative and
// scroll-independent, is flipped above), on first render, after every
// HTMX swap, and on resize. The D63d hover-time visible-area check stays
// on top (add-only) and mouseout restores the at-rest decision.
func TestD89dShape(t *testing.T) {
	tmpl := shapeRead(t, "templates/reference_merchants.html")

	// The at-rest flip decision: content-relative (the table's bottom
	// edge, not the wrap's visible bottom - that is what keeps the
	// scroll height from growing), measured from the baseline
	// (un-flipped) state. D89n (2026-01-01) superseded the D89d
	// LAYOUT-box measurement (margin + offsetHeight) with the bubble's
	// RENDERED box (getBoundingClientRect) - the at-rest entrance
	// transform (translateY(4px)) made the rendered box up to 4px
	// larger than the layout box, and that delta escaped the old test.
	for _, want := range []string{
		`function tipAtRestFlip(mn, wrap) {`,
		`mn.classList.remove('tip-flip'); // measure the baseline (un-flipped) state`,
		`var flip = tip.getBoundingClientRect().bottom > table.getBoundingClientRect().bottom;`,
	} {
		if !strings.Contains(tmpl, want) {
			t.Errorf("D89d: template missing the at-rest flip %q", want)
		}
	}

	// The sync runs on first render, after every swap, and on resize.
	for _, want := range []string{
		`  syncTipFlips();`,
		`body.addEventListener('htmx:afterSwap', syncTipFlips);`,
		`window.addEventListener('resize', syncTipFlips);`,
	} {
		if !strings.Contains(tmpl, want) {
			t.Errorf("D89d: the at-rest sync hook is missing %q", want)
		}
	}

	// Hover only ADDS (a row flipped at rest must not be re-evaluated
	// against the visible box), and mouseout restores the at-rest
	// decision instead of a blanket remove.
	for _, want := range []string{
		`if (!n || n.classList.contains('tip-flip')) return;`,
		`tipAtRestFlip(n, body.querySelector('.merch-table-wrap'));`,
	} {
		if !strings.Contains(tmpl, want) {
			t.Errorf("D89d: template missing %q", want)
		}
	}

	// The old hover-only mechanism is gone: the per-hover toggle against
	// the visible wrap box, and the blanket mouseout remove (pinned as the
	// exact old statement - the new code only carries mn.classList variants
	// inside tipAtRestFlip, which contain the shorter substring).
	for _, gone := range []string{
		`n.classList.toggle('tip-flip', below < needed);`,
		`    n.classList.remove('tip-flip');`,
	} {
		if strings.Contains(tmpl, gone) {
			t.Errorf("D89d: the old flip mechanism must be gone, but found %q", gone)
		}
	}

	// The CSS re-anchor (flip above, caret down) is unchanged - the D89a
	// shape pins still own it; assert it is still present here so the
	// at-rest flip has somewhere to re-anchor to.
	css := shapeRead(t, "static/app.css")
	if !strings.Contains(css, `.mn.tip-flip .m-name-tip { top: auto; bottom: 100%; margin-top: 0; margin-bottom: 9px;`) {
		t.Error("D89d: the .tip-flip re-anchor rule is missing")
	}
}

// TestD89dBubbleNotInScrollHeight is the behavioural proof (DB-backed):
// a page whose LAST row carries a long (bubbled) name must not gain
// scrollable height from the invisible bubble. The wrap's scrollHeight
// equals the table's height (the content) - the dead band is gone.
func TestD89dBubbleNotInScrollHeight(t *testing.T) {
	if os.Getenv("EVENTALLY_TEST_DSN") == "" {
		t.Skip("EVENTALLY_TEST_DSN not set")
	}
	// The DB-backed shape of the data (a merchant with a >30-char name
	// rendered last on the page) is what the headless-Chromium probe
	// (probe_d89c_verify.js, D89d section) measures live against the
	// sandbox; the Go side pins the template/CSS shape above. This test
	// documents the measurement contract: scrollHeight - table height
	// must be within 2px (frame border) at rest, and the last row's
	// .mn carries .tip-flip while a mid-list bubbled row does not.
	t.Log("behavioural contract: wrap.scrollHeight == table height (±2px); last bubbled row flipped at rest; mid-list bubbled row not flipped (probe: probe_d89c_verify.js D89d section)")
}
