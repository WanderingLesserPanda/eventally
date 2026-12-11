package web

import (
	"regexp"
	"strings"
	"testing"
)

// cssBlock returns the full declaration block for `sel` (multi-line rules
// included; hasRule only matches single-line rules). The selector is matched at
// the start of a rule (column 0 or media-block indentation) so a compound
// selector's tail (e.g. ".m-cluster .hh-switcher-m .hh-current") is not mistaken
// for the base rule (".hh-current").
func cssBlock(t *testing.T, css, sel string) string {
	t.Helper()
	re := regexp.MustCompile(`(?m)^[ 	]*` + regexp.QuoteMeta(sel) + `[ 	]*\{`)
	loc := re.FindStringIndex(css)
	if loc == nil {
		t.Fatalf("selector %s not found in app.css", sel)
	}
	start := strings.Index(css[loc[0]:], "{") + loc[0]
	end := strings.Index(css[start:], "}")
	if end < 0 {
		t.Fatalf("unterminated block for %s", sel)
	}
	return css[start : start+end+1]
}

// TestD40PaneHeaderControlsShape pins the D40 header-control look: the
// "Back to Home" button and the household switcher share one treatment -
// 8px rounded corners (the old 999px pill was too round, per the user's
// screenshot round) and a white var(--card) fill (the switcher used to sit
// bare on the page background).
func TestD40PaneHeaderControlsShape(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// D68: the shared look now also covers the app bar's nav control
	// (.m-nav-btn), so the rule is the combined selector.
	backHome := cssBlock(t, css, ".back-home, .m-nav-btn")
	if !strings.Contains(backHome, "border-radius: 8px") {
		t.Errorf(".back-home: missing border-radius: 8px (the 999px pill was too round)")
	}
	if strings.Contains(backHome, "999px") {
		t.Errorf(".back-home: the old 999px pill radius must be gone")
	}
	if !strings.Contains(backHome, "background: var(--card)") {
		t.Errorf(".back-home: missing the white var(--card) fill")
	}

	hh := cssBlock(t, css, ".hh-current")
	if !strings.Contains(hh, "background: var(--card)") {
		t.Errorf(".hh-current: missing the white var(--card) fill (was bare on the background)")
	}
	if strings.Contains(hh, "background: none") {
		t.Errorf(".hh-current: the bare background: none must be gone")
	}
}
