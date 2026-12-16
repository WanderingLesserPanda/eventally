// D80b (2026-12-16, categories round, user-approved with the Roboto mockups):
// the + Add Category button sits on the catchphrase line and its inner gaps
// read even. Desktop (item 1): the button's top edge lands on the
// catchphrase's top edge - D80c (round 2) supersedes the level with the
// underline: the button's BOTTOM edge now lands on the catchphrase's
// BASELINE (8.3px nudge, measured on the user's screenshot). Mobile
// (items 1+2, <=760px): the catchphrase drops to 11px so the whole line fits
// next to the button at the user's device width (~380px, Roboto - no
// orphaned word), and the button's BOTTOM edge lands on the catchphrase's
// BASELINE (11.39px nudge), so it reads as an underline for the text. Item 2:
// the button's padding-left drops to 0.92rem so the plus glyph's built-in
// whitespace no longer widens the left gap (20.5px) past the right (17.6px).
// Static shape pins; the geometry is verified against the running app by the
// 2026-12-16 Playwright gate (zero displacement, underline within 0.5px).
package web

import (
	"strings"
	"testing"
)

func TestD80bShape(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// Desktop: the nudge - D80c supersedes the 34.4px top-align with the
	// 8.3px underline (bottom on the baseline), measured on the user's
	// screenshot (the D80c test owns the value; pin the line here too).
	if !strings.Contains(css, ".mainpane:has(> main.container-bleed) .pane-head-action { position: relative; top: 8.3px; }") {
		t.Errorf("D80b/D80c: missing the desktop button nudge (D80c: bottom on the baseline, 8.3px)")
	}
	// Mobile: the underline nudge (button bottom on the Roboto 11px baseline).
	if !strings.Contains(css, ".mainpane:has(> main.container-bleed) .pane-head-action { position: relative; top: 11.39px; }") {
		t.Errorf("D80b: missing the mobile button nudge (11.39px - bottom on the baseline)")
	}
	// Mobile: the 11px catchphrase (scoped, inside the <=760px block).
	if !hasRule(css, ".mainpane:has(> main.container-bleed) .pane-subtitle", "font-size: 11px") {
		t.Errorf("D80b: missing the mobile 11px catchphrase")
	}
	// Item 2: equalised button gaps. The pinned compact-metrics line
	// (padding: 0.45rem 0.85rem) must stay byte-identical, so the fix is a
	// separate rule that wins later in the file.
	if !hasRule(css, ".pane-head-action .btn-primary", "padding-left: 0.92rem") {
		t.Errorf("D80b: missing the equalised button padding-left (0.92rem)")
	}
	if !hasRule(css, ".pane-head-action .btn-primary", "padding: 0.45rem 0.85rem") {
		t.Errorf("D80b: the D63b compact-metrics padding must stay intact")
	}
	// Scope guard: the nudges are Categories-only; the base rule is untouched.
	if !hasRule(css, ".pane-head-action", "align-self: flex-start") {
		t.Errorf("D80b: the base .pane-head-action rule must stay intact")
	}
}
