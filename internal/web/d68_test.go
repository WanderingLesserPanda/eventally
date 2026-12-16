// D68 shape pins (2026-12-09): the desktop app bar.
//
// The mobile bar (.m-bar) becomes the app bar at every width: desktop
// (>=761px) is desktop-first in the base rules - full-width 56px strip,
// icon slot + "Eventally" wordmark left, .m-nav control ("Settings" on
// daily, "Back to Home" on settings) + household switcher right, a grid
// shell (bar row 1, sidepane/mainpane row 2), the sidepane brand and the
// pane-head controls dropped; the <=760px media block restores the 44px
// mobile shape (book toggle back, .m-nav hidden, empty mascot slot,
// pane-tools row back). The desktop 100vh caps gain the 56px bar.
package web

import (
	"strings"
	"testing"
)

func TestD68DesktopBar(t *testing.T) {
	layout := shapeRead(t, "templates/layout.html")
	css := shapeRead(t, "static/app.css")

	// --- Template: the bar carries icon + wordmark + cluster (setup/bell/
	//     switcher/avatar) ---
	for _, want := range []string{
		`lucide.svg#wallet`,
		`class="m-cluster"`,
		`lucide.svg#settings`,
		`>Settings</a>`,
		`class="m-nav-btn" href="/"`,
		`>Back to Home</span></a>`,
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("D68: layout missing %q", want)
		}
	}
	// The cluster sits inside the bar (before the switcher) - the
	// pane-head copies are the mobile ones.
	start := strings.Index(layout, `<header class="m-bar">`)
	bar := layout[start:]
	bar = bar[:strings.Index(bar, `</header>`)]
	if i := strings.Index(bar, `class="m-cluster"`); i < 0 {
		t.Errorf("D68: the m-bar is missing the .m-cluster")
	} else if j := strings.Index(bar, `hh-switcher-m`); j < 0 || i > j {
		t.Errorf("D68: .m-cluster must precede the household switcher in the bar")
	}

	// --- CSS: desktop-first bar ---
	if !blockIn(css, ".m-bar {", "height: 50px;") {
		t.Errorf("D68/D68a: the .m-bar base rule must be the 50px app bar (50px at every width)")
	}
	if !blockIn(css, ".shell {", "grid-template-columns: 220px 1fr; grid-template-rows: 50px 1fr;") {
		t.Errorf("D68: the .shell must be a grid (bar row + pane row)")
	}
	if !blockIn(css, ".sidepane {", "top: 50px; height: calc(100vh - 50px);") {
		t.Errorf("D68: the sidepane must start under the 50px bar")
	}
	if !blockIn(css, ".m-bar {", "grid-row: 1; grid-column: 1 / -1;") {
		t.Errorf("D68: the .m-bar must span row 1 of the shell grid")
	}
	if !blockIn(css, ".sidepane {", "grid-row: 2; grid-column: 1;") {
		t.Errorf("D68: the sidepane must sit at grid row 2 col 1")
	}
	if !blockIn(css, ".mainpane {", "grid-row: 2; grid-column: 2;") {
		t.Errorf("D68: the mainpane must sit at grid row 2 col 2")
	}
	if !hasRule(css, ".sidepane .brand", "display: none;") {
		t.Errorf("D68: the left-pane brand must be dropped (the wordmark lives in the bar)")
	}
	if !blockIn(css, ".m-mascot {", "width: 42px; height: 42px;") {
		t.Errorf("D68a: the desktop mascot slot must be 42px (48px in the 56px bar -> 42px in the 50px bar)")
	}
	if !hasRule(css, ".m-mascot .m-icon", "color: var(--accent);") {
		t.Errorf("D68: the placeholder icon must render in the accent colour")
	}
	if !hasRule(css, ".m-wordmark", "font-size: 1.5rem;") {
		t.Errorf("D68 (re-pinned D78): the bar wordmark must be desktop-sized (1.5rem - grew from 1.125rem so it reads taller next to the 24px flanking icons)")
	}
	if !hasRule(css, ".avatar-btn", "font: inherit;") {
		t.Errorf("D73a: the avatar button must inherit the baseline font (the initial was rendering in the browser default button font)")
	}
	if !blockIn(css, ".m-book {", "display: none;") {
		t.Errorf("D68: the drawer toggle must be hidden on desktop")
	}
	if !hasRule(css, ".m-cluster", "margin-left: auto;") {
		t.Errorf("D73: the .m-cluster must group at the right edge")
	}
	if !hasRule(css, ".hh-switcher-m", "margin-left: 0;") {
		t.Errorf("D68: the bar switcher must drop its own right margin (.m-cluster auto-groups)")
	}
	if !hasRule(css, ".pane-tools", "display: none;") {
		t.Errorf("D68: the pane-head controls must be hidden on desktop (the bar carries them)")
	}

	// --- CSS: the <=760px media block restores the mobile shape ---
	if !hasRule(css, ".m-bar", "height: 50px; padding: 0 0.55rem; gap: 0.5rem;") {
		t.Errorf("D68a: the mobile media block must be the 50px bar (was 44px)")
	}
	if !hasRule(css, ".shell", "flex-direction: column;") {
		t.Errorf("D68: the mobile media block must restore the flex-column shell")
	}
	if !hasRule(css, ".m-mascot", "width: 44px; height: 44px;") {
		t.Errorf("D73b: the mobile mascot slot is 44px and shows the D68 wallet placeholder (no longer empty - the real mascot replaces it)")
	}
	if !hasRule(css, ".m-book", "display: flex;") {
		t.Errorf("D68: the mobile media block must restore the book toggle")
	}
	// D37 follow-up (2026-12-13, supersedes the D73 mobile hide): on mobile the
	// Back-to-Home sits in the bar as an icon-only 2.1rem button (same
	// footprint as the bell/Setup .cbtn) with the label hidden, and the
	// pane-tools copy is dropped.
	if !hasRule(css, ".m-cluster .m-nav-btn", "width: 2.1rem;") {
		t.Errorf("D37: the mobile Back-to-Home must be a 2.1rem icon-only button in the bar (same footprint as the .cbtn controls)")
	}
	if !hasRule(css, ".m-cluster .m-nav-btn > span", "display: none;") {
		t.Errorf("D37: the mobile Back-to-Home label must be hidden (icon-only)")
	}
	if !hasRule(css, ".shell .pane-tools .back-home", "display: none;") {
		t.Errorf("D37: the pane-tools Back-to-Home copy must be hidden on mobile (the bar carries it)")
	}
	if !hasRule(css, ".m-cluster .cluster-item.bell", "order: 3;") {
		t.Errorf("D73: the mobile media block must move the bell right of the switcher (order 3)")
	}
	if !hasRule(css, ".pane-tools", "display: flex;") {
		t.Errorf("D68: the mobile media block must restore the pane-head controls")
	}
	// D73a: the household switcher is icon-only on mobile - the name + caret are
	// hidden so the identity dot stands in (a long household name can never clip
	// the 50px bar; the D73 single-line ellipsis is retired).
	if !hasRule(css, ".m-cluster .hh-switcher-m .hh-current .hh-name", "display: none;") {
		t.Errorf("D73a: the mobile switcher must hide the name (icon-only on mobile)")
	}
	if !hasRule(css, ".m-cluster .hh-switcher-m .hh-current .caret", "display: none;") {
		t.Errorf("D73a: the mobile switcher must hide the caret (icon-only on mobile)")
	}
	if !hasRule(css, ".m-cluster .hh-switcher-m .hh-current", "width: 2.1rem; height: 2.1rem; padding: 0;") {
		t.Errorf("D73a: the mobile switcher must be a 2.1rem square (like the notification bell)")
	}

	// --- CSS: the desktop 100vh caps gain the 56px bar ---
	if !blockIn(css, ".container-bleed .acct-window {", "max-height: calc(100vh - 157px);") {
		t.Errorf("D68a: the account window cap must carry the 50px bar (115px -> 165px; D38a: re-measured -> 157px desktop / 152px mobile)")
	}
	if !hasRule(css, ".cat-subtable-wrap", "max-height: calc(100vh - 23.75rem)") {
		t.Errorf("D68a: the subtable cap must carry the 50px bar (21rem -> 24.125rem; D57c: +6px -> 23.75rem)")
	}
	if !hasRule(css, ".container-bleed .cat-body", "max-height: calc(100vh - 267px);") {
		t.Errorf("D68a: the Categories body cap must carry the 50px bar (233px -> 283px; D38a: re-measured -> 267px)")
	}
	for _, gone := range []string{
		"calc(100vh - 115px)",
		"calc(100vh - 158px)",
		"calc(100vh - 21rem)",
		"calc(100vh - 233px)",
		"calc(100vh - 171px)",
		"calc(100vh - 24.5rem)",
		"calc(100vh - 289px)",
	} {
		if strings.Contains(css, gone) {
			t.Errorf("D68: the superseded cap %q must be gone from app.css", gone)
		}
	}
}
