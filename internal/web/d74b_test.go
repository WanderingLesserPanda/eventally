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
// it read as the smallest icon in the bar (screenshot A). D74b grew the
// mobile switcher identity to the 24px nav-icon size; D74c (same day, user
// correction) supersedes D74b's flat-glyph half - the tinted disc comes
// back, grown to 24px with a 12px glyph. The pins here cover what stands:
// the 24px box and the disc treatment on the base rule (desktop pill +
// dropdown rows). The disc-retention pins live in d74c_test.go.

func TestD74bMobileIdentitySize(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// The mobile switcher identity grows to the 24px nav-icon size (the D74b
	// goal; the disc keeps it - see D74c).
	if !hasRule(css, ".m-cluster .hh-switcher-m .hh-id", "width: 24px; height: 24px") {
		t.Errorf("D74b: the mobile switcher identity must grow to the 24px nav-icon size")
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
