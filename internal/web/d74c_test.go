package web

import (
	"strings"
	"testing"
)

// D74c (2026-12-14, user correction of D74b): the user wants the household
// identity icon grown to nav-icon size WITHOUT dropping the circular
// backdrop - "I still want the circular backdrop colour with the icon size
// increase" (screenshot A). D74b had made the mobile switcher render a flat
// 24px glyph (disc dropped); D74c supersedes that half: the mobile switcher
// identity keeps the D74 tinted-disc treatment (treatment A: 18% wash, 50%
// radius, glyph in full colour) but the disc grows 22px -> 24px to match the
// neighbouring nav icons, and the inner glyph scales with the disc
// (householdIdentityCircle renders the svg at size/2, so 12px at 24px). The
// desktop pill (22px disc) and the dropdown rows are untouched.

func TestD74cMobileIdentityDisc(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// The disc is kept: no background / radius overrides on the mobile
	// switcher identity (D74b's "background: none" / "border-radius: 0" are
	// gone - the base .hh-id wash and 50% radius apply again).
	if hasRule(css, ".m-cluster .hh-switcher-m .hh-id", "background: none") {
		t.Errorf("D74c: the mobile switcher identity must keep the tinted disc (D74b's background: none override must be gone)")
	}
	if hasRule(css, ".m-cluster .hh-switcher-m .hh-id", "border-radius: 0") {
		t.Errorf("D74c: the mobile switcher identity must keep the round disc radius (D74b's border-radius: 0 override must be gone)")
	}

	// The disc grows to the 24px nav-icon size (the D74b goal stands)...
	if !hasRule(css, ".m-cluster .hh-switcher-m .hh-id", "width: 24px; height: 24px") {
		t.Errorf("D74c: the mobile switcher identity disc must grow to the 24px nav-icon size")
	}
	// ...and the glyph scales with the disc (size/2: 11px at 22px -> 12px at 24px).
	if !hasRule(css, ".m-cluster .hh-switcher-m .hh-id svg", "width: 12px; height: 12px") {
		t.Errorf("D74c: the mobile identity glyph must render at 12px (size/2 of the 24px disc; the svg attributes are 11px, CSS overrides them)")
	}

	// The rules live inside the <=760px block (two-space indent) - the
	// desktop pill and the menu rows keep their own sizes.
	if !strings.Contains(css, "\n  .m-cluster .hh-switcher-m .hh-id {") {
		t.Errorf("D74c: the mobile identity rule must live inside the <=760px block")
	}
	// The base chip dot keeps the D74 treatment for desktop/menu use.
	if !strings.Contains(css, "border-radius: 50%; flex: none; color: var(--hh-idc, currentColor)") {
		t.Errorf("D74c: the base .hh-id disc treatment must stay (desktop pill + dropdown rows)")
	}
}
