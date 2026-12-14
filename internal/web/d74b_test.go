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
// mobile switcher identity; D74c (same day) kept the tinted disc; D74d
// (same day) grew the disc to 34px (hugging the 38px wrapper). The size
// pins follow D74d (d74d_test.go); what stands here is the mobile-block
// placement and the base disc treatment.

func TestD74bMobileIdentitySize(t *testing.T) {
	css := shapeRead(t, "static/app.css")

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
