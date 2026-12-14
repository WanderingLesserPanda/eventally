package web

import (
	"strings"
	"testing"
)

// D74e (2026-12-14, user request): "make the disc slightly smaller, just
// slightly. Then enlarge the icon." The D74d 34px disc drops 2px to 32px
// (still hugging the 38px wrapper - 3px from the edge, 2px inside the 1px
// border line) and the glyph grows 17px -> 20px, deliberately breaking the
// strict size/2 ratio so the glyph is the prominent element and the tinted
// disc reads as its backdrop (62% of the disc). D74e supersedes D74d's
// 34px/17px sizing; the disc retention (D74c) and mobile-block placement
// (D74b) stand. Desktop pill (22px disc + 11px glyph) and dropdown rows
// are untouched.

func TestD74eMobileIdentityGlyphProminent(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// The disc is slightly smaller than D74d's 34px: 32px.
	if !hasRule(css, ".m-cluster .hh-switcher-m .hh-id", "width: 32px; height: 32px") {
		t.Errorf("D74e: the mobile switcher identity disc must be 32px (D74d's 34px, slightly smaller)")
	}
	// The glyph is enlarged past the size/2 ratio: 20px (vs D74d's 17px).
	if !hasRule(css, ".m-cluster .hh-switcher-m .hh-id svg", "width: 20px; height: 20px") {
		t.Errorf("D74e: the mobile identity glyph must enlarge to 20px (prominent over the backdrop)")
	}
	// Disc retention stands (D74c).
	if hasRule(css, ".m-cluster .hh-switcher-m .hh-id", "background: none") {
		t.Errorf("D74e: the mobile switcher identity must keep the tinted disc (D74c)")
	}
	// The rules live inside the <=760px block (two-space indent).
	if !strings.Contains(css, "\n  .m-cluster .hh-switcher-m .hh-id {") {
		t.Errorf("D74e: the mobile identity rule must live inside the <=760px block")
	}
}
