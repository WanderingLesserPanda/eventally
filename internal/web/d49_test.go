package web

// D49 nav typography (user feedback round, 2026-12-01), shape pins.
//
// The round makes two weight changes:
//   1. The "Back to Home" pill drops from bold (700) to semibold (600) so it
//      matches the household switcher's "Current Household" weight - D40
//      equalised their fill/border/radius, this completes the shared look.
//   2. The left-pane nav links get a slight weight bump (inherited 400 to
//      500), covering BOTH the daily and the settings pane (one shared
//      .sidenav rule).
//
// Pins the shape so a future CSS edit cannot regress it silently; the
// rendered weights are verified in the Playwright measured gate.

import (
	"strings"
	"testing"
)

func TestD49NavTypographyShape(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// D68: the shared look now also covers the app bar's nav control
	// (.m-nav-btn), so the rule is the combined selector.
	backHome := cssBlock(t, css, ".back-home, .m-nav-btn")
	if !strings.Contains(backHome, "font-weight: 600") {
		t.Errorf(".back-home: must be font-weight 600 (matching the household switcher), got block:\n%s", backHome)
	}
	if strings.Contains(backHome, "font-weight: 700") {
		t.Errorf(".back-home: the old bold 700 weight must be gone")
	}

	switcher := cssBlock(t, css, ".hh-current")
	if !strings.Contains(switcher, "font-weight: 600") {
		t.Errorf(".hh-current: expected its 600 weight (the Back to Home target reference)")
	}

	sidenav := cssBlock(t, css, ".sidenav a")
	if !strings.Contains(sidenav, "font-weight: 500") {
		t.Errorf(".sidenav a: missing the slight weight bump to 500")
	}
}
