// D38a (2026-12-16, categories round, user-approved mockup): desktop item 5
// (less space above the Categories title: head padding-top 1rem -> 0.75rem,
// page-scoped) and item 7 (slimmer version footer: 1.2rem/1rem -> 0.5rem/
// 0.75rem, shared app-wide per the confirmed uniform metrics). Because the
// footer is part of the fixed chrome, every 100vh cap that counts it is
// re-derived in the same pass (D64 account window 165/164 -> 149, D60/D68
// Categories body 283 -> 264) and re-pinned here and in the D60/D64/D68
// tests. Static shape pins; the fit (page fills the window, no document
// scrollbar) is verified on the :18102 sandbox by the Playwright gate.
package web

import (
	"strings"
	"testing"
)

func TestD38aShape(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// Item 5: 12px padding above the Categories title, page-scoped.
	if !strings.Contains(css, ".mainpane:has(> main.container-bleed) .pane-head { padding-top: 0.75rem; }") {
		t.Errorf("D38a: missing the 0.75rem padding-top on the Categories head")
	}
	// The base head padding stays 1rem for every other page (multi-line
	// rule, so a block check, not hasRule).
	if block := cssBlock(t, css, ".pane-head"); !strings.Contains(block, "padding: 1rem 1.4rem 0.5rem") {
		t.Errorf("D38a: the base .pane-head padding must stay 1rem 1.4rem 0.5rem")
	}
	// Item 7: slimmer footer, shared.
	if !hasRule(css, ".footer", "padding: 0.5rem 0 0.75rem") {
		t.Errorf("D38a: missing the slim footer padding (0.5rem 0 0.75rem)")
	}
	if !strings.Contains(css, ".mainpane:has(.container-bleed) > .footer { padding-top: 0.5rem; }") {
		t.Errorf("D38a: missing the Categories footer padding-top override (0.5rem)")
	}
	// Cap re-derivations (the footer shrank 15.2px and the Categories head
	// 4px; the caps re-derive from re-measured chrome on :18102: 283.0 ->
	// 267.0, 168.5 -> 156.5, 164.0 -> 152.0).
	if !hasRule(css, ".container-bleed .acct-window", "max-height: calc(100vh - 152px)") {
		t.Errorf("D38a: the mobile account window cap must re-derive to 152px")
	}
	if !strings.Contains(css, "max-height: calc(100vh - 157px);") {
		t.Errorf("D38a: the desktop account window cap must re-derive to 157px")
	}
	if !hasRule(css, ".container-bleed .cat-body", "max-height: calc(100vh - 267px)") {
		t.Errorf("D38a: the Categories body cap must re-derive to 267px")
	}
	// Old caps must be gone.
	for _, old := range []string{
		"max-height: calc(100vh - 165px);",
		"max-height: calc(100vh - 164px);",
		"max-height: calc(100vh - 283px);",
	} {
		if strings.Contains(css, old) {
			t.Errorf("D38a: stale cap still present: %s", old)
		}
	}
}
