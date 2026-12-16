// D80c (2026-12-16, categories round 2, user-approved mockup from their own
// screenshots): the D80b desktop nudge (top 34.4px) put the + Add Category
// button's TOP on the catchphrase line; the 40px button then hung 18px
// below the text and 9px past the head's bottom edge, straddling the card
// gap - "a very weird spot". The user wants the mobile treatment: button
// BOTTOM on the catchphrase's BASELINE (the "underline" look).
//
// Measured on the user's screenshot B (scale 1.0 - img px == CSS px,
// verified against the same build in the sandbox): button box y 92-131
// (h 40.09), catchphrase baseline ~105.5, static top 57.6 (== title
// line-box top, exact in the sandbox: btnTop - titleTop = 34.39). New
// nudge = 105.5 - 40.09 - 57.6 = 8.3px (range 7.3-9.3 with the +/- 1px
// baseline uncertainty). The value is calibrated against the user's own
// rendered pixels, not a font-metrics assumption.
//
// Desktop only: the base rule changes 34.4px -> 8.3px; the mobile <=760px
// override (11.39px, Roboto-calibrated) is untouched. Zero displacement:
// the button (top 65.9, bottom 105.9) stays inside the head (bottom
// 123.5); toolbar, card and body positions unchanged.
package web

import (
	"strings"
	"testing"
)

func TestD80cShape(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	const rule = ".mainpane:has(> main.container-bleed) .pane-head-action { position: relative; top: 8.3px; }"
	if !strings.Contains(css, rule) {
		t.Errorf("D80c: missing the underline nudge (button bottom on the baseline, 8.3px)")
	}
	// The old top-aligned nudge is gone as a live rule (it still appears in
	// historical comments - assert on the full rule line, not the number).
	const old = ".mainpane:has(> main.container-bleed) .pane-head-action { position: relative; top: 34.4px; }"
	if strings.Contains(css, old) {
		t.Errorf("D80c: the stale 34.4px top-aligned nudge must be gone")
	}
	// The mobile override must stand (bottom on the Roboto 11px baseline).
	if !strings.Contains(css, ".mainpane:has(> main.container-bleed) .pane-head-action { position: relative; top: 11.39px; }") {
		t.Errorf("D80c: the mobile 11.39px underline nudge must stay intact")
	}
}
