package web

import (
	"strings"
	"testing"
)

// D81 (2026-12-14, user-approved wave) shape pins. Two user-approved
// changes (mockup sheets: Inbox/2026-12-14_book-toggle-border-mockup/):
//
// 1. Option E - bar-wide unification (the user's pick from the mockup
//    sheet): every control in the mobile bar (<=760px) shares one frame
//    language, a 38px (2.375rem) box hugging a 24px icon. The book toggle
//    gets the 38px hugging frame as a ::before inside its unchanged 44px
//    hit area (the 24px icon is kept, per the user's round-2 feedback).
//    The right cluster grows from 33.6px (2.1rem) boxes with 18px icons
//    to 38px boxes with 24px line icons, lifting the switcher's 2.1rem
//    max-width cap in step. Measured on the :18102 sandbox (DPR2): the
//    right-edge padding is unchanged (381.2px at 390, 351.2px at 360)
//    with no overflow at either width, because the right-anchored
//    cluster grows into the mascot-to-cluster gap. The desktop bar is
//    untouched (its controls carry labels; this is a mobile decision).
//
// 2. Plus shrink: the header-row plus glyphs (Add Category / New Account
//    buttons + Add Subcategory link) go 16px -> 14px with NO vertical
//    nudge. The icon box is bottom-anchored (vertical-align: -0.125em),
//    so the 2px box shrink lowers the glyph centre by 1px, landing each
//    surface midway between the two states the user bracketed: current
//    16px = "floating slightly higher" (1.75px above the text x-height
//    centre) vs the 14px + 1px mockup = "sinking below".

func TestD81BookHugFrame(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// The 44px touch target stays (the frame lives inside it)...
	if !strings.Contains(css, "width: 44px; height: 44px; flex: none") {
		t.Errorf("D81: the book toggle must keep its 44px touch target")
	}
	// ...as a 38px hugging frame: card fill, 1px line border, 8px radius,
	// centred in the hit area via ::before.
	if !hasRule(css, ".m-book::before", "width: 38px; height: 38px") {
		t.Errorf("D81: missing the .m-book::before 38px hugging frame")
	}
	if !strings.Contains(css, "background: var(--card); border: 1px solid var(--line); border-radius: 8px") {
		t.Errorf("D81: the book frame must match the header controls' language (card fill / 1px line / 8px radius)")
	}
	// The icon keeps its 24px size (the frame hugs it; the icon does not
	// shrink) and paints above the frame layer (the pseudo-element paints
	// after the plain in-flow icon otherwise covers it).
	if !hasRule(css, ".m-book .ic", "width: 24px; height: 24px; position: relative") {
		t.Errorf("D81: the book icon must stay 24px and sit above the frame (position: relative)")
	}
	// Hover: the accent goes to colour + frame border; the old background
	// wash on the button itself is gone (the frame is the visual).
	if !hasRule(css, ".m-book:hover", "color: var(--accent)") {
		t.Errorf("D81: the book hover must keep the accent colour")
	}
	if !hasRule(css, ".m-book:hover::before", "border-color: var(--accent)") {
		t.Errorf("D81: the book hover must accent the frame border")
	}
	if strings.Contains(css, ".m-book:hover { background: var(--bg); color: var(--accent); }") {
		t.Errorf("D81: the old background-wash hover must be gone (the frame is the visual)")
	}
}

func TestD81UnifiedCluster(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	sel := ".m-cluster .m-nav-btn, .m-cluster .cbtn, .m-cluster .hh-switcher-m .hh-current, .m-cluster .avatar-btn"
	// The rule line is indented with two leading spaces: it must live
	// inside the <=760px block (the desktop bar keeps its labelled pills
	// and 33.6px cluster).
	if !strings.Contains(css, "\n  "+sel+" {") {
		t.Errorf("D81: the unified mobile-bar frame rule is missing (or not inside the <=760px block)")
	}
	if !hasRule(css, sel, "width: 2.375rem; height: 2.375rem; max-width: 2.375rem") {
		t.Errorf("D81: the mobile bar controls must grow to 38px (2.375rem) hugging frames")
	}
	// The line icons grow 18px -> 24px, matching the book...
	if !hasRule(css, ".m-cluster .m-nav-btn .ic, .m-cluster .cbtn .ic", "width: 24px; height: 24px") {
		t.Errorf("D81: the mobile bar line icons must grow to 24px (same size as the book)")
	}
	// ...and the base .cbtn stays 2.1rem for the desktop cluster.
	if !strings.Contains(css, "width: 2.1rem; height: 2.1rem; display: inline-flex") {
		t.Errorf("D81: the desktop .cbtn must stay 2.1rem")
	}
	// The switcher's 2.1rem max-width cap (D73a) is lifted in step, or it
	// clamps the 38px box back down.
	if !strings.Contains(css, "max-width: 2.375rem") {
		t.Errorf("D81: the switcher's 2.1rem max-width cap must lift to 2.375rem")
	}
}

func TestD81PlusShrink(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	if !hasRule(css, ".pane-head-action .btn-primary .ic, .cat-add-sub .ic", "width: 14px; height: 14px") {
		t.Errorf("D81: the header-row plus glyphs must shrink 16px -> 14px")
	}
	// No vertical nudge anywhere in the add-surface icon rules: the
	// bottom-anchored 2px box shrink IS the fix.
	for _, line := range strings.Split(css, "\n") {
		if (strings.Contains(line, ".cat-add-sub .ic") || strings.Contains(line, ".pane-head-action .btn-primary .ic")) &&
			(strings.Contains(line, "top:") || strings.Contains(line, "position:")) {
			t.Errorf("D81: no vertical nudge - the 14px box shrink is the fix: %s", line)
		}
	}
	// The D80 gap rule stays intact.
	if !hasRule(css, ".pane-head-action .btn-primary .ic, .cat-add-sub .ic, .acct-new .ic", "margin-right: 0.35rem") {
		t.Errorf("D81: the D80 plus-icon gap rule must stay intact")
	}
}
