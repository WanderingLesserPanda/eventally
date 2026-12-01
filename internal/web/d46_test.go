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

	// F2: the pick-chip icon always renders - the la-tag glyph when the icon
	// is Default, so the chip never shows an empty box.
	if strings.Contains(form, `x-show="pKey"`) {
		t.Error("F2: the pick-chip icon must not hide itself in the Default state")
	}
	if !strings.Contains(form, `:class="pStyle + ' ' + (pKey || 'la-tag')"`){
		t.Error("F2: the pick-chip must fall back to the la-tag glyph")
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
		".cat-form form > .form-actions > .btn { border-color: var(--muted); }",
		".cat-form form > .form-actions-add { justify-content: flex-end; }",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("missing D46 footer rule: %s", want)
		}
	}

	// A2: the label-to-control gap is 4px (was 6px).
	if !strings.Contains(css, ".cat-form label > input, .cat-form label > select { margin-top: 0.125rem; }") {
		t.Error("A2: missing the 4px label-to-control rule")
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

	// F2 extension: the account icon-picker's Default cell carries the la-tag
	// glyph (the category cell already had it).
	if !strings.Contains(account, `<i class="la la-tag"></i>No icon (use default)`) {
		t.Error("F2: the account icon-picker Default cell must show the la-tag glyph")
	}
}
