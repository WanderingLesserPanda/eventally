package web

import (
	"strings"
	"testing"
)

// D46 (2026-12-01 feedback round, screenshots A-F on the Penpot Feedback
// page): batch B1 pins - the form, footer and copy changes. Batch B2 adds the
// colour-picker shape pins (TestD46ColourPicker*) to this file.
func TestD46CategoryFormShape(t *testing.T) {
	form := shapeRead(t, "templates/reference_category_form.html")
	account := shapeRead(t, "templates/reference_account_form.html")
	layout := shapeRead(t, "templates/layout.html")
	css := shapeRead(t, "static/app.css")

	// A1: the "read-only - shown for reference only" sub-text is gone; the
	// .class-ro box and the hidden class input remain.
	if strings.Contains(form, "read-only · shown for reference only") {
		t.Error("A1: the muted read-only sub-text must be gone")
	}
	if !strings.Contains(form, `class="class-ro"`) ||
		!strings.Contains(form, `<input type="hidden" name="transaction_class"`) {
		t.Error("A1: the .class-ro box and hidden class input must remain")
	}

	// A3: red required asterisks - Name always, top-level Category Class only
	// (exactly two .req spans; the subcategory modal has no Class field).
	if !strings.Contains(form, `Name <span class="req">*</span>`) {
		t.Error("A3: Name must carry the .req asterisk")
	}
	if !strings.Contains(form, `Category Class <span class="req">*</span>`) {
		t.Error("A3: the top-level Category Class must carry the .req asterisk")
	}
	if got := strings.Count(form, `class="req"`); got != 2 {
		t.Errorf("A3: req span count %d, want 2 (Name + top-level Category Class)", got)
	}
	if !strings.Contains(css, ".cat-form .req { color: var(--danger); }") {
		t.Error("A3: missing the red .req rule (var(--danger), the system red)")
	}

	// F2: the pick-chip icon always renders - the lucide:tag glyph when the
	// icon is Default, so the chip never shows an empty box.
	if strings.Contains(form, `x-show="pKey"`) {
		t.Error("F2: the pick-chip icon must not hide itself in the Default state")
	}
	if !strings.Contains(form, `x-html="pIconSVG(cKey)"`) {
		t.Error("F2: the pick-chip must render via pIconSVG (falls back to the tag glyph)")
	}

	// A4/F3: Cancel precedes the Save/Create button in the shared footer
	// (all four modals render it).
	cancel := strings.Index(form, `<a class="btn" href="/settings/categories">Cancel</a>`)
	submit := strings.Index(form, `type="submit" class="btn-primary"`)
	if cancel < 0 || submit < 0 || cancel > submit {
		t.Error("A4/F3: Cancel must sit in the footer, before the Save/Create button")
	}

	// F4: the Add modals (no Archive) right-hug the row via .form-actions-add.
	if !strings.Contains(form, `class="form-actions{{if .Editing}}{{else}} form-actions-add{{end}}"`) {
		t.Error("F4: the footer must carry .form-actions-add in the Add states")
	}
	for _, want := range []string{
		".cat-form form > .form-actions > .btn, .cat-form form > .form-actions > .btn-primary { min-width: 5.5rem; height: 2.5rem; display: inline-flex; align-items: center; justify-content: center; }",
		".cat-form form > .form-actions > .btn { border-color: var(--muted); color: inherit; }",
		".cat-form form > .form-actions-add { justify-content: flex-end; }",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("missing D46 footer rule: %s", want)
		}
	}

	// A2: the label-to-control gap is 4px (was 6px).
	if !strings.Contains(css, ".cat-form label > input, .cat-form label > select, .cat-form label > .class-ro { margin-top: 0.25rem; }") {
		t.Error("A2: missing the 4px label-to-control rule (D47 I3: incl. .class-ro)")
	}

	// R2: capitalised Default - the value words in layout.html and the
	// account form's inline words.
	if !strings.Contains(layout, "pWord() { return this.pLabel || 'Default'; }") {
		t.Error("R2: pWord must return Default")
	}
	if !strings.Contains(layout, "cWord() { return this.cKey ? (this.cName || '#' + this.cKey) : 'Default'; }") {
		t.Error("R2: cWord must return Default")
	}
	if !strings.Contains(account, `<span class="muted small" x-show="!cKey" x-cloak>Default</span>`) {
		t.Error("R2: the account colour word must read Default")
	}
	if !strings.Contains(account, `<span class="muted small" x-show="!pKey" x-cloak>Default for type</span>`) {
		t.Error("R2: the account icon word must read Default for type")
	}

	// F2 extension: the account icon-picker's Default cell carries the
	// lucide:tag glyph (the category cell already had it).
	if !strings.Contains(account, `{{icon "lucide:tag"}}No icon (use default)`) {
		t.Error("F2: the account icon-picker Default cell must show the default tag glyph")
	}
}

// D46 batch B2 pins: the colour picker (screenshots B/C/D/E, rule R3).
func TestD46ColourPickerShape(t *testing.T) {
	cat := shapeRead(t, "templates/reference_category_form.html")
	acc := shapeRead(t, "templates/reference_account_form.html")
	layout := shapeRead(t, "templates/layout.html")
	css := shapeRead(t, "static/app.css")
	icons := shapeRead(t, "icons.go")

	// B: Black leads the palette as the app default, Cocoa closes it.
	if !strings.Contains(icons, "var iconColours = []struct{ Name, Hex string }{\n\t{\"Black\", \"000000\"},") {
		t.Error("B: iconColours must start with Black #000000")
	}
	if !strings.Contains(icons, "\t{\"Cocoa\", \"6f4e37\"},\n}") {
		t.Error("B: iconColours must end with Cocoa #6f4e37")
	}

	for name, form := range map[string]string{"category": cat, "account": acc} {
		// C/B: no "No colour" swatch anywhere in the picker.
		if strings.Contains(form, "colour-swatch-none") {
			t.Errorf("%s: the No-colour swatch must be gone", name)
		}
		// B: the Black ring while the field is empty (Q1).
		if !strings.Contains(form, `:class="{ selected: cHex === '#' + '{{.Hex}}' || (cHex === '' && '{{.Hex}}' === '000000') }"`) {
			t.Errorf("%s: the Predefined ring must sit on Black while the field is empty (Q1)", name)
		}
		// C: the Saved grid hides itself while empty (placeholder only).
		if !strings.Contains(form, `<div class="colour-saved" x-show="cSaved.length > 0">`) {
			t.Errorf("%s: the Saved grid must hide while empty", name)
		}
		// E1: the hex field defaults to #000000.
		if !strings.Contains(form, `<hex-input prefixed :color="cHex || '#000000'" @color-changed="cOnPick($event)">`) {
			t.Errorf("%s: the hex input must default to #000000", name)
		}
		// D4: the bookmark button highlights the saved state.
		if !strings.Contains(form, `class="colour-bookmark" :class="{ saved: cSavedHas() }"`) {
			t.Errorf("%s: the bookmark must carry the saved-state highlight", name)
		}
		// The preview icon displays black by default (Q1 display rule).
		if !strings.Contains(form, `x-html="pIconSVG(cHex || '000000')"`) {
			t.Errorf("%s: the preview icon must display black by default", name)
		}
	}

	// layout.html: the saved list is current on open; cSelNone is retired.
	if strings.Contains(layout, "cSelNone") {
		t.Error("the retired cSelNone method must be gone")
	}
	if !strings.Contains(layout, "cSavedHas() {") {
		t.Error("colourPicker: missing cSavedHas()")
	}
	if !strings.Contains(layout, "return !!h && this.cSaved.some(s => s.colour === h);") {
		t.Error("colourPicker: cSavedHas must match the pending hex against the Saved list")
	}
	if !strings.Contains(layout, "this.cLoadSaved();") {
		t.Error("colourPicker: the Saved list must load on open (bookmark highlight)")
	}

	// B/C/D: the picker footer - Cancel beside Confirm, equal widths, a
	// visible Cancel outline.
	for _, want := range []string{
		".colour-actions { display: flex; gap: 0.4rem; justify-content: flex-end; }",
		".colour-actions > * { flex: 1 1 0; min-width: 0; padding: 0.5rem 0.8rem; }",
		".colour-actions .btn { border-color: var(--muted); }",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("missing D46 picker-footer rule: %s", want)
		}
	}
	if strings.Contains(css, ".colour-swatch-none") {
		t.Error("the .colour-swatch-none rules must be gone from app.css")
	}

	// D1/E2: the pending chip is a 2rem square with the 6px radius, black by
	// default; the hex field is pinned to the same 2rem height.
	if !strings.Contains(css, ".hex-chip { width: 2rem; height: 2rem; border-radius: 6px; border: 1px solid var(--line); background: #000000; display: inline-block; flex: none; }") {
		t.Error("D1/E2: missing the 2rem/6px/black .hex-chip rule")
	}
	if !strings.Contains(css, "height: 2rem; padding: 0 0.55rem; border: 1px solid var(--line); border-radius: 6px;") {
		t.Error("D1: the hex field must be pinned to the 2rem height (border-box)")
	}
	// D3/D4: the bigger bookmark glyph + the saved-state highlight.
	if !strings.Contains(css, ".colour-bookmark .ic { width: 1.3rem; height: 1.3rem; }") {
		t.Error("D3: missing the enlarged bookmark glyph rule")
	}
	if !strings.Contains(css, ".colour-bookmark.saved, .colour-bookmark.saved:hover { background: var(--accent); border-color: var(--accent); color: #fff; }") {
		t.Error("D4: missing the saved-state bookmark highlight")
	}
	// R3: the composite Colour chip displays the app default as black.
	if !strings.Contains(css, ".cat-form .pick-swatch { background: #000000; }") {
		t.Error("R3: missing the black .pick-swatch default")
	}
}
