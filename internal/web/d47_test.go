package web

// D47 colour-picker follow-up (user feedback round, 2026-12-01), shape pins.
//
// The round fixes four items; all behaviour is measured by the Playwright
// gate (see smoke-d46.sh for the server-side checks):
//   1. A drag release outside the custom picker no longer closes either the
//      picker popover or the form modal (one-shot click swallow).
//   2. The bookmark button toggles: a second click on a saved colour
//      removes it.
//   3. The Category Class read-only box aligns with the Parent Category
//      select (same 4px label gap, vertically centred text).
//   4. Saved swatches: no visible text (hover shows the hex), the
//      Predefined-tab look, 5 per row.
//
// Pins the shape so a future template/CSS edit cannot regress the wiring
// silently; the rendered behaviour is verified in the browser gate.

import (
	"strings"
	"testing"
)

func TestD47ColourPickerFollowupShape(t *testing.T) {
	catForm := shapeRead(t, "templates/reference_category_form.html")
	acctForm := shapeRead(t, "templates/reference_account_form.html")
	layout := shapeRead(t, "templates/layout.html")
	css := shapeRead(t, "static/app.css")

	// Item 1: the vendored drag surface sets cDrag on mousedown; a window
	// mouseup while dragging arms the one-shot click swallow. Both form
	// templates carry the picker (cross-modal rule).
	for name, form := range map[string]string{"cat": catForm, "acct": acctForm} {
		for _, want := range []string{
			`@mousedown="cDrag = true"`,
			`@mouseup.window="if (cDrag) { cDrag = false; cSwallowNextClick(); }"`,
		} {
			if !strings.Contains(form, want) {
				t.Errorf("%s form: missing drag wiring %q", name, want)
			}
		}
	}
	for _, want := range []string{
		`cDrag: false,`,
		`cSwallowNextClick() {`,
		`document.addEventListener('click', swallow, true);`,
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("layout: missing drag-suppression piece %q", want)
		}
	}

	// Item 2: the bookmark button is a toggle - dynamic title + the delete
	// branch posting to the existing per-entry endpoint.
	for name, form := range map[string]string{"cat": catForm, "acct": acctForm} {
		if !strings.Contains(form, `:title="cSavedHas() ? 'Remove from Saved' : 'Save to Saved'"`) {
			t.Errorf("%s form: missing the bookmark toggle title", name)
		}
	}
	for _, want := range []string{
		`const existing = this.cSaved.find(s => s.colour === h);`,
		`'/settings/categories/saved_colours/' + existing.id + '/delete'`,
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("layout: missing bookmark-toggle piece %q", want)
		}
	}

	// Item 3: the 4px label gap rule covers .class-ro and the box centres
	// its content.
	if !strings.Contains(css, ".cat-form label > input, .cat-form label > select, .cat-form label > .class-ro { margin-top: 0.25rem; }") {
		t.Error("item 3: missing the 4px label gap rule incl. .class-ro")
	}
	if !strings.Contains(css, ".cat-form .class-ro { display: flex; flex-direction: column; align-items: flex-start; justify-content: center;") {
		t.Error("item 3: .class-ro must centre its content vertically")
	}

	// Item 4: saved swatches - hex hover, no visible labels, 5 per row,
	// the predefined-tab box.
	for name, form := range map[string]string{"cat": catForm, "acct": acctForm} {
		if !strings.Contains(form, `:title="'#' + s.colour"`) {
			t.Errorf("%s form: saved swatches must hover the hex", name)
		}
		if strings.Contains(form, "saved-label") {
			t.Errorf("%s form: saved swatches must not render visible labels", name)
		}
	}
	if strings.Contains(css, "saved-label") {
		t.Error("item 4: .saved-label styling must be gone from app.css")
	}
	// D47 pinned the 5-per-row grid; D56 supersedes it (six per row,
	// Predefined-like, with the reserved scrollbar gutter) - the pin now
	// asserts the D56 shape (see d56_test.go for the full set).
	if !strings.Contains(css, "grid-template-columns: repeat(6, minmax(0, 2.25rem));") {
		t.Error("item 4: saved swatches must render 6 per row (D56, supersedes the D47 5-per-row pin)")
	}
	if !strings.Contains(css, "width: 2.25rem; height: 2.25rem; border-radius: 4px;") {
		t.Error("item 4: saved swatches must use the predefined-tab box (2.25rem, 4px)")
	}
}
