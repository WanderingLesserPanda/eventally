package web

import (
	"strings"
	"testing"
)

// D74d (2026-12-14, user request): the mobile household identity disc is
// still "rather small" at D74c's 24px - grow it, backdrop included, "big
// enough that it's close to the border/wrapper radius". The mobile switcher
// button is a 38px (2.375rem, D81) box with a 1px border and 8px radius,
// leaving a 36px inner area. The disc grows 24px -> 34px (1px inside the
// border line, i.e. hugging the wrapper) and the glyph scales with it
// (12px -> 17px, householdIdentityCircle's size/2 ratio). D74d supersedes
// D74c's 24px size; the disc retention (D74c) and the mobile-block placement
// (D74b) stand. Desktop pill (22px disc) and dropdown rows are untouched.

func TestD74dMobileIdentityLargeDisc(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// The disc hugs the 38px wrapper: 34px (1px inside the 1px border).
	if !hasRule(css, ".m-cluster .hh-switcher-m .hh-id", "width: 34px; height: 34px") {
		t.Errorf("D74d: the mobile switcher identity disc must grow to 34px (close to the wrapper border; supersedes D74c's 24px)")
	}
	// The glyph scales with the disc (size/2: 34/2 = 17px).
	if !hasRule(css, ".m-cluster .hh-switcher-m .hh-id svg", "width: 17px; height: 17px") {
		t.Errorf("D74d: the mobile identity glyph must render at 17px (size/2 of the 34px disc; the svg attributes are 11px, CSS overrides them)")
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
