// D55 tests: the Saved tab of the colour picker must behave like the
// Predefined tab (user report 2026-12-03, three screenshots: the selected
// saved swatch showed an unneeded tick badge plus a dotted outline
// overlapping a solid one, and hovering a saved swatch displaced the other
// swatches and made the popover appear to expand). Fixes: (1) the tick
// badge + dashed just-saved outline are gone - the list is
// most-recent-first, so a just-bookmarked swatch simply lands at the front;
// (2) a selected saved swatch shows ONE ring on the colour block, exactly
// like Predefined (the generic button-level selection outline is suppressed
// for saved swatches); (3) the Saved row's vertical padding keeps the
// :hover scale(1.12) inside the row, so a hovered swatch can no longer
// create scrollable overflow in the overflow-y:auto container (the 1px
// overflow drew a scrollbar on hover, which reflowed the columns and
// displaced the other swatches).
package web

import (
	"strings"
	"testing"
)

func TestD55Shape(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	layout := shapeRead(t, "templates/layout.html")
	catForm := shapeRead(t, "templates/reference_category_form.html")
	acctForm := shapeRead(t, "templates/reference_account_form.html")

	// --- (2) one ring on the colour block, like the Predefined tab ---
	// The button-level selection ring (the generic .colour-swatch.selected
	// rule) must be suppressed for saved swatches; the ring lives on the
	// colour block instead.
	if !hasRule(css, ".colour-saved .colour-swatch.selected", "outline: none") {
		t.Error("D55: saved swatches must suppress the generic button-level selection outline (one ring, not two)")
	}
	if !hasRule(css, ".colour-saved .colour-swatch.selected .saved-colour", "outline: 2px solid var(--accent)") {
		t.Error("D55: the selected saved swatch must keep its single solid ring on the colour block")
	}

	// --- (1) the tick badge + dashed just-saved outline are gone ---
	for name, content := range map[string]string{
		"app.css":                    css,
		"layout.html":                layout,
		"reference_category_form":    catForm,
		"reference_account_form":     acctForm,
	} {
		for _, gone := range []string{"just-check", "just-saved", "cJustSaved"} {
			if strings.Contains(content, gone) {
				t.Errorf("D55: %s still references %q - the tick badge / just-saved state must be removed", name, gone)
			}
		}
	}

	// --- (3) hover slack: the row keeps the scale(1.12) swatch inside ---
	// The 36px swatch scales to 40.3px on hover; the vertical padding must
	// cover the 2.16px overflow per side (0.25rem = 4px), or the
	// overflow-y:auto row gains a transient scrollbar on hover and the
	// columns reflow (the displacement the user reported).
	if !blockIn(css, ".colour-saved {", "padding: 0.25rem 0.1rem;") {
		t.Error("D55: .colour-saved must keep 0.25rem vertical padding (hover-scale slack inside the row)")
	}
	if !blockIn(css, ".colour-saved {", "max-height: 7.96rem;") {
		// D55 pinned 17rem; D56 supersedes the cap (exactly three rows) -
		// the pin moves here and is asserted in d56_test.go.
		t.Error("D55: .colour-saved must keep its max-height cap (D56: 7.96rem, exactly three rows)")
	}
	if !blockIn(css, ".colour-saved {", "overflow-y: auto;") {
		t.Error("D55: .colour-saved must keep overflow-y: auto")
	}

	// The saved-swatches class binding keeps the selected state (minus the
	// removed just-saved clause) in both forms.
	for name, tpl := range map[string]string{
		"reference_category_form": catForm,
		"reference_account_form":  acctForm,
	} {
		const want = `:class="{ selected: cHex === '#' + s.colour }"`
		if !strings.Contains(tpl, want) {
			t.Errorf("D55: %s must bind the selected class on saved swatches", name)
		}
	}
	// Bookmarking still re-fetches the list (the new swatch lands first,
	// most-recent-first) - the success path must call cLoadSaved.
	if !blockIn(layout, "'Could not save that colour.'", "this.cLoadSaved();") {
		t.Error("D55: cBookmark must still reload the saved list after a successful save")
	}
}
