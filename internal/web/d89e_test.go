package web

// D89e (2026-12-22): the merchant form fixes from the Penpot Feedback
// screenshots (A: the Edit Merchant modal, B: ezbk's category picklist):
//  1. Relabel "Default category" to "Default Category" - the FORM label
//     only (the merchant list column header already displays all caps via
//     the generic th rule, app.css L470, so no Go/test change there).
//  2. The asterisk on "Name *" is red - the existing D46 A3 pattern
//     (span.req + .cat-form .req, the system red), markup only.
//  3. The chevron-down carries right padding - the new D90 control's
//     custom chevron (a native select's caret is browser-placed and
//     unpadable); pinned here + in d90_test.go.
//  4. "-- None --" instead of "— none —" (the 2026-11-27 em-dash rule) in
//     every occurrence: the merchant form (now the picklist's None row +
//     field text) plus the txn, recurring and sync forms.
//  5. The picklist popup width = the input's width - fixed by the D90
//     custom control (a native select's popup is browser-sized to its
//     widest option, unfixable in CSS); shipped with D90, pinned there.
//
// The user pre-approved the commit + push for this wave (D89e + D90,
// one shot per decision C).

import (
	"strings"
	"testing"
)

func TestD89eShape(t *testing.T) {
	merch := shapeRead(t, "templates/reference_merchant_form.html")

	// 1: the title-case form label (and the old lowercase label is gone).
	if !strings.Contains(merch, "<label>Default Category") {
		t.Error("D89e #1: the form label should be \"Default Category\"")
	}
	if strings.Contains(merch, "<label>Default category") {
		t.Error("D89e #1: the lowercase form label should be gone")
	}
	// 2: the red required asterisk (the D46 A3 pattern).
	if !strings.Contains(merch, `<label>Name <span class="req">*</span>`) {
		t.Error("D89e #2: \"Name\" should carry the span.req red asterisk")
	}
	if strings.Contains(merch, `<label>Name *`) {
		t.Error("D89e #2: the plain \"Name *\" label should be gone")
	}
	// 3: the custom chevron (the native caret could not be padded).
	if !strings.Contains(merch, `lucide.svg#chevron-down`) {
		t.Error("D89e #3: the field should carry the custom chevron-down")
	}
	// 4: the em-dash placeholder is gone from every affected template;
	// "-- None --" is present in each.
	for _, f := range []string{
		"templates/reference_merchant_form.html",
		"templates/txn_form.html",
		"templates/recurring_form.html",
		"templates/sync.html",
	} {
		s := shapeRead(t, f)
		if strings.Contains(s, "— none —") {
			t.Errorf("D89e #4: %s still carries the em-dash placeholder", f)
		}
		if !strings.Contains(s, "-- None --") {
			t.Errorf("D89e #4: %s missing the \"-- None --\" placeholder", f)
		}
	}
}
