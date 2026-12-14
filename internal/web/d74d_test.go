package web

import (
	"strings"
	"testing"
)

// D74d (2026-12-14, user request): the mobile household identity disc is
// still "rather small" at D74c's 24px - grow it, backdrop included, "big
// enough that it's close to the border/wrapper radius". The mobile switcher
// button is a 38px (2.375rem, D81) box with a 1px border and 8px radius,
// leaving a 36px inner area. D74d grew the disc to 34px (1px inside the
// border line) with a 17px glyph; D74e (same day) supersedes the sizing -
// 32px disc, 20px glyph (the disc drops slightly, the glyph is the
// prominent element). What stands from D74d: the "close to the wrapper"
// geometry goal and the disc; the size pins track D74e. Desktop pill
// (22px disc) and dropdown rows are untouched.

func TestD74dMobileIdentityLargeDisc(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// The disc hugs the 38px wrapper (D74e: 32px - 3px from the edge,
	// 2px inside the 1px border line).
	if !hasRule(css, ".m-cluster .hh-switcher-m .hh-id", "width: 32px; height: 32px") {
		t.Errorf("D74d: the mobile switcher identity disc must sit close to the wrapper border (D74e: 32px)")
	}
	// The glyph is enlarged past the size/2 ratio (D74e: 20px).
	if !hasRule(css, ".m-cluster .hh-switcher-m .hh-id svg", "width: 20px; height: 20px") {
		t.Errorf("D74d: the mobile identity glyph must be enlarged (D74e: 20px; the svg attributes are 11px, CSS overrides them)")
	}
	// Still no flat-glyph override (D74c's disc retention stands).
	if hasRule(css, ".m-cluster .hh-switcher-m .hh-id", "background: none") {
		t.Errorf("D74d: the mobile switcher identity must keep the tinted disc (D74c)")
	}
	// The rules live inside the <=760px block (two-space indent).
	if !strings.Contains(css, "\n  .m-cluster .hh-switcher-m .hh-id {") {
		t.Errorf("D74d: the mobile identity rule must live inside the <=760px block")
	}
}
