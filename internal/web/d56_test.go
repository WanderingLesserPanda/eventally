// D56 tests: the Saved tab of the colour picker takes the Predefined tab's
// layout (user request 2026-12-03): the same Preview row, six swatches per
// row, the list scrolls internally after three rows (18 swatches) instead
// of growing the popover without bound, "Clear all" is nudged a few pixels
// in from the content edge, and the scrollbar that appears after three rows
// must not displace the swatches - its track is reserved from the start
// (scrollbar-gutter: stable) and the minmax tracks shrink below 36px to
// make room for it.
package web

import (
	"regexp"
	"strings"
	"testing"
)

func TestD56Shape(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	catForm := shapeRead(t, "templates/reference_category_form.html")
	acctForm := shapeRead(t, "templates/reference_account_form.html")

	// --- six per row, Predefined-like, left-aligned ---
	if !blockIn(css, ".colour-saved {", "grid-template-columns: repeat(6, minmax(0, 2.25rem))") {
		t.Error("D56: .colour-saved must be six per row (minmax tracks - the 0 floor lets them shrink below 36px to make room for the reserved scrollbar gutter)")
	}
	if !blockIn(css, ".colour-saved {", "justify-content: flex-start") {
		t.Error("D56: .colour-saved must be left-aligned like the Predefined grid")
	}

	// --- scroll internally after three rows ---
	// 3 x 2.25rem rows + 2 x 0.35rem gaps + 2 x 0.25rem vertical padding =
	// 7.95rem; the shipped value carries a 0.01rem float headroom.
	if !blockIn(css, ".colour-saved {", "max-height: 7.96rem;") {
		t.Error("D56: .colour-saved must cap at exactly three rows (7.96rem)")
	}
	if !blockIn(css, ".colour-saved {", "overflow-y: auto;") {
		t.Error("D56: .colour-saved must still scroll internally")
	}

	// --- the scrollbar must not displace the swatches ---
	if !blockIn(css, ".colour-saved {", "scrollbar-gutter: stable;") {
		t.Error("D56: .colour-saved must reserve the scrollbar's track from the start (scrollbar-gutter: stable), so the columns never shift when the scrollbar appears")
	}

	// --- the same Preview row as the Predefined tab ---
	for name, tpl := range map[string]string{
		"reference_category_form": catForm,
		"reference_account_form":  acctForm,
	} {
		if got := strings.Count(tpl, `class="colour-preview"`); got != 2 {
			t.Errorf("D56: %s must carry the colour-preview row in exactly two tabs (Predefined + Saved), found %d", name, got)
		}
		// The Saved pane (the colour-tabpane holding .colour-saved) must
		// open with its preview row: the two preview rows before the saved
		// grid are the Predefined pane's and the Saved pane's own (the
		// Custom pane has none), and the file carries two in total.
		re := regexp.MustCompile(`<div class="colour-saved" x-show="cSaved\.length > 0">`)
		if !re.MatchString(tpl) {
			t.Fatalf("D56: %s: saved grid anchor not found", name)
		}
		before := tpl[:re.FindStringIndex(tpl)[0]]
		if strings.Count(before, `class="colour-preview"`) != 2 {
			t.Errorf("D56: %s: exactly two preview rows (Predefined pane + the Saved pane's own) must precede the saved grid (found %d)", name, strings.Count(before, `class="colour-preview"`))
		}
	}

	// --- Clear all: a few pixels in from the content edge ---
	if !hasRule(css, ".colour-saved-clear", "padding-right: 0.25rem") {
		t.Error("D56: .colour-saved-clear must be nudged 0.25rem (4px) in from the content edge")
	}
}
