package web

// D48 colour-picker preview + Cancel hover (user feedback round,
// 2026-12-01), shape pins.
//
// The round fixes three items:
//   1. The Predefined tab's word reads "Preview" (capitalised) in both
//      forms (cross-modal rule).
//   2. The Preview box is exactly swatch-height (2.25rem), the icon and the
//      word are enlarged to fill it.
//   3. The Category/Subcategory modal Cancel (an anchor) shows the picker
//      Cancel's hover indication: ink text at rest, terracotta on hover,
//      border staying muted. The account form's Cancel gets the same
//      treatment (Q1, user-approved 2026-12-01) via the acct-form root class.
//
// Pins the shape so a future template/CSS edit cannot regress it silently;
// the rendered behaviour is verified in the Playwright measured gate.

import (
	"strings"
	"testing"
)

func TestD48PreviewAndCancelHoverShape(t *testing.T) {
	catForm := shapeRead(t, "templates/reference_category_form.html")
	acctForm := shapeRead(t, "templates/reference_account_form.html")
	css := shapeRead(t, "static/app.css")

	// Item 1: capitalised Preview word in both forms; the lowercase word is
	// gone.
	for name, form := range map[string]string{"cat": catForm, "acct": acctForm} {
		if !strings.Contains(form, `<span class="muted small">Preview</span>`) {
			t.Errorf("%s form: missing the capitalised Preview word", name)
		}
		if strings.Contains(form, `>preview<`) {
			t.Errorf("%s form: the lowercase preview word is still present", name)
		}
	}

	// Item 2: the Preview box is pinned to the swatch height; the icon and
	// the word are enlarged.
	for _, want := range []string{
		`height: 2.25rem; }`,
		`.colour-preview .ic { width: 1.75rem; height: 1.75rem; }`,
		`.colour-preview span { font-size: 0.9rem; }`,
	} {
		if !strings.Contains(css, want) {
			t.Errorf("app.css: missing D48 preview rule piece %q", want)
		}
	}
	if !strings.Contains(css, ".colour-preview { display: flex; align-items: center; gap: 0.5rem; padding: 0.2rem 0.3rem; border: 1px dashed var(--line); border-radius: 6px; height: 2.25rem; }") {
		t.Errorf("app.css: the .colour-preview rule must pin height 2.25rem (swatch-matched)")
	}

	// Item 3: the modal Cancel rest/hover pair (cat + account forms) and the
	// acct-form root class the account rule scopes to.
	for _, want := range []string{
		`.cat-form form > .form-actions > .btn { border-color: var(--muted); color: inherit; }`,
		`.cat-form form > .form-actions > .btn:hover { color: var(--accent); }`,
		`.acct-form form > .form-actions > a.btn { color: inherit; }`,
		`.acct-form form > .form-actions > a.btn:hover { color: var(--accent); }`,
	} {
		if !strings.Contains(css, want) {
			t.Errorf("app.css: missing D48 Cancel-hover rule %q", want)
		}
	}
	if !strings.Contains(acctForm, `class="card acct-form"`) {
		t.Errorf("acct form: missing the acct-form root class the hover rule scopes to")
	}
}
