package web

import (
	"strings"
	"testing"
)

// D74b (2026-12-14, user-approved bug fix): the household identity icon in
// the mobile app bar must read at the same size as the other nav icons.
// Pre-fix the mobile switcher rendered the D74 "chip dot" - a 22px tinted
// disc wrapping an 11px glyph (householdIdentityCircle renders the svg at
// size/2) - sitting next to 24px line icons in the D81 unified bar, where
// it read as the smallest icon in the bar (screenshot A). Fix: on mobile
// (<=760px) only, the switcher renders the identity as a flat 24px
// coloured glyph - same size, weight and language as the house/bell/book
// icons. The D74 tinted-disc treatment (treatment A) stays on the desktop
// switcher pill and the dropdown menu rows (both keep the name beside the
// dot, where the chip reading is correct).

func TestD74bMobileIdentitySize(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// The mobile switcher's identity drops the disc...
	if !hasRule(css, ".m-cluster .hh-switcher-m .hh-id", "background: none") {
		t.Errorf("D74b: the mobile switcher identity must drop the tinted disc (background: none)")
	}
	// ...and the dot box + the glyph both grow to the 24px nav-icon size.
	if !hasRule(css, ".m-cluster .hh-switcher-m .hh-id", "width: 24px; height: 24px") {
		t.Errorf("D74b: the mobile switcher identity must grow to the 24px nav-icon size")
	}
	if !hasRule(css, ".m-cluster .hh-switcher-m .hh-id svg", "width: 24px; height: 24px") {
		t.Errorf("D74b: the mobile identity glyph must render at 24px (the svg width/height attributes are size/2 = 11px; CSS overrides them)")
	}
	// The rules live inside the <=760px block (two-space indent) - the
	// desktop pill and the menu rows keep the disc.
	if !strings.Contains(css, "\n  .m-cluster .hh-switcher-m .hh-id {") {
		t.Errorf("D74b: the mobile identity rule must live inside the <=760px block")
	}
	// The base chip dot keeps the D74 treatment for desktop/menu use.
	if !strings.Contains(css, "border-radius: 50%; flex: none; color: var(--hh-idc, currentColor)") {
		t.Errorf("D74b: the base .hh-id disc treatment must stay (desktop pill + dropdown rows)")
	}
}
