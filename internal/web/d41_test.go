package web

import (
	"strings"
	"testing"
)

// TestD41CategoryFormShape pins the D41 category-form restyle (signed-off
// mock-up 2026-11-28, round 4) in the shared cat_form template: the wider
// single-column layout, Icon + Colour on one row as two full-width composite
// fields, checkboxes AFTER the pickers, and the left-aligned
// Archive / Unarchive button in the footer of BOTH edit states.
func TestD41CategoryFormShape(t *testing.T) {
	form := shapeRead(t, "templates/reference_category_form.html")

	// Root x-data passes the value-word state (server-rendered label + preset
	// name, so the initial paint before Alpine init is already correct).
	if !strings.Contains(form, "iconPicker('{{.F.Icon}}', '{{iconStyle .F.Icon}}', '{{iconLabel .F.Icon}}')") {
		t.Error("root x-data: iconPicker must receive the icon label as 3rd arg (D41 value word)")
	}
	if !strings.Contains(form, "colourPicker('{{.F.Colour}}', '{{colourName .F.Colour}}')") {
		t.Error("root x-data: colourPicker must receive the preset name as 2nd arg (D41 value word)")
	}

	// The composite row: exactly two halves, each a bordered box whose whole
	// area is the trigger (chip + value word + caret inside).
	if got := strings.Count(form, `class="pick-field"`); got != 2 {
		t.Errorf("pick-field count %d, want 2 (Icon + Colour halves)", got)
	}
	if got := strings.Count(form, `class="pick-box"`); got != 2 {
		t.Errorf("pick-box count %d, want 2", got)
	}
	if !strings.Contains(form, `class="cat-pickers"`) {
		t.Error("cat-pickers row wrapper missing")
	}
	if !strings.Contains(form, `x-text="pWord()"`) || !strings.Contains(form, `x-text="cWord()"`) {
		t.Error("composite value words (pWord/cWord) missing")
	}
	for _, gone := range []string{"icon-field", "colour-field", "colour-chip", "icon-chip", "Choose…"} {
		if strings.Contains(form, gone) {
			t.Errorf("old D32/D36 trigger %q must be gone from the category form", gone)
		}
	}

	// Field order (round 2 feedback): Name/Class/[Parent]/budget grid, then the
	// pickers row, then both checkboxes, then the footer.
	grid := strings.Index(form, `class="form-grid"`)
	pick := strings.Index(form, `class="cat-pickers"`)
	mode := strings.Index(form, `name="budget_mode"`)
	bud := strings.Index(form, `name="budgetable"`)
	submit := strings.Index(form, `type="submit" class="btn-primary"`)
	seq := []int{grid, pick, mode, bud, submit}
	names := []string{"form-grid", "cat-pickers", "budget_mode", "budgetable", "submit"}
	for i, p := range seq {
		if p < 0 {
			t.Fatalf("anchor %q not found in cat_form", names[i])
		}
		if i > 0 && p <= seq[i-1] {
			t.Errorf("field order broken: %s (pos %d) must come after %s (pos %d)", names[i], p, names[i-1], seq[i-1])
		}
	}

	// The pickers stay wired to the existing D32/D36 UI (content unchanged);
	// each selection now hands its label/name to the value word.
	if !strings.Contains(form, `pSel('{{.Key}}', '{{iconStyle .Key}}', '{{.Label}}')`) {
		t.Error("icon cells must pass their label to pSel (D41 value word)")
	}
	// (D42 revision 2026-11-30: the preset swatch click no longer applies -
	// it selects the pending value via cPick; Confirm writes the field. The
	// D41 requirement - the swatch passes its name for the value word -
	// survives in the pending selection.)
	if !strings.Contains(form, `cPick('{{.Hex}}', '{{.Name}}')`) {
		t.Error("preset swatches must pass their name to cPick (D41 value word)")
	}

	// Footer archive: the .cat-form-archive divider + text-link block is gone;
	// both edit states carry the footer button (Archive when active,
	// Unarchive when archived) - the old top-level-only condition is gone.
	if strings.Contains(form, `class="cat-form-archive"`) {
		t.Error("retired .cat-form-archive block must be gone")
	}
	if strings.Contains(form, "Archive this category") {
		t.Error("old 'Archive this category' text link must be gone")
	}
	if strings.Contains(form, "and .Editing (eq .F.ParentID 0)") {
		t.Error("the top-level-only archive condition must be gone (D41: both edit states)")
	}
	if got := strings.Count(form, `class="cat-archive-btn"`); got != 2 {
		t.Errorf("cat-archive-btn count %d, want 2 (Archive + Unarchive branches)", got)
	}
	arch := strings.Index(form, `class="cat-archive-btn"`)
	if arch < 0 || arch >= submit {
		t.Error("archive button must sit in the footer row, before the submit button")
	}
	if strings.Index(form, `{{if .F.Active}}`) < 0 {
		t.Error("archive/unarchive branch on .F.Active missing")
	}

	// Standing rule: no em dash in any copy.
	if strings.Contains(form, "—") {
		t.Error("em dash found in the category form (standing rule)")
	}
}

// TestD41CategoryFormCSS pins the D41 geometry in app.css, scoped so the
// account forms (which keep the old .icon-field/.colour-field rows) are
// untouched.
func TestD41CategoryFormCSS(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	if strings.Contains(css, ".cat-form-archive") {
		t.Error("retired .cat-form-archive rule must be gone from app.css")
	}

	modal := cssBlock(t, css, ".cat-form-modal")
	if !strings.Contains(modal, "max-width: 33.75rem") {
		t.Error(".cat-form-modal: missing the 540px (33.75rem) width")
	}
	for _, want := range []string{
		".cat-form .form-grid { grid-template-columns: 1fr; }",
		".cat-form label { margin-bottom: 1.75rem; }",
		".cat-form label > input, .cat-form label > select, .cat-form label > .class-ro { margin-top: 0.25rem; }",
		".cat-form .cat-pickers { display: grid; grid-template-columns: 1fr 1fr; gap: 1rem; }",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("missing D41 rule: %s", want)
		}
	}
	box := cssBlock(t, css, ".cat-form .pick-box")
	for _, want := range []string{"min-height: 2.5rem", "border-radius: 8px", "width: 100%"} {
		if !strings.Contains(box, want) {
			t.Errorf(".pick-box: missing %s", want)
		}
	}
	arc := cssBlock(t, css, ".cat-archive-btn")
	for _, want := range []string{"margin-right: auto", "border: 1px solid var(--danger)", "color: var(--danger)", "min-width: 5.5rem"} {
		if !strings.Contains(arc, want) {
			t.Errorf(".cat-archive-btn: missing %s", want)
		}
	}
	pop := cssBlock(t, css, ".cat-form .colour-pop")
	if !strings.Contains(pop, "left: auto") || !strings.Contains(pop, "right: 0") {
		t.Error(".cat-form .colour-pop: the popover must right-align under its own box")
	}
	// The account form's rows keep their existing treatment (shared CSS).
	if !strings.Contains(css, ".icon-field {") {
		t.Error(".icon-field (account form) rule must remain")
	}
}

// TestD41AlpineState pins the layout.html component changes: the value-word
// state (icon label, colour preset name) and the currentTarget read in the
// modal archive handlers.
func TestD41AlpineState(t *testing.T) {
	layout := shapeRead(t, "templates/layout.html")

	if !strings.Contains(layout, "pLabel: pickedLabel || ''") {
		t.Error("iconPicker: missing pLabel state")
	}
	if !strings.Contains(layout, "pSel(key, style, label)") {
		t.Error("iconPicker: pSel must accept the label")
	}
	if !strings.Contains(layout, "pWord() { return this.pLabel || 'Default'; }") {
		t.Error("iconPicker: missing pWord()")
	}
	if !strings.Contains(layout, "cName: pickedName || ''") {
		t.Error("colourPicker: missing cName state")
	}
	if !strings.Contains(layout, "cSel(hex, close, name)") {
		t.Error("colourPicker: cSel must accept the preset name")
	}
	if !strings.Contains(layout, "cWord() { return this.cKey ? (this.cName || '#' + this.cKey) : 'Default'; }") {
		t.Error("colourPicker: missing cWord() (preset name, hex for custom, 'Default' when none)")
	}
	// D42 B4 (revised fb 06): the Custom tab keeps its edits PENDING -
	// cOnPick updates only cHex (never the applied cKey), and cSel clears
	// the preset name for custom colours so the value word falls back to the
	// hex. Only cConfirm applies (via cSel) and closes.
	if !strings.Contains(layout, "this.cHex = (evt.detail.value || '').toLowerCase()") {
		t.Error("colourPicker: cOnPick must update only the pending cHex")
	}
	if !strings.Contains(layout, "this.cName = name || ''") {
		t.Error("colourPicker: cSel must clear the preset name for custom colours")
	}
	// The modal archive handlers read currentTarget - the button's inner
	// spans would otherwise absorb the click.
	if strings.Count(layout, "evt.currentTarget.dataset.name") < 2 {
		t.Error("archiveFromModal/unarchiveFromModal must read currentTarget.dataset.name")
	}
}

// TestD41LabelHelpers pins the new template functions the value words render
// from (O2: a custom colour shows its hex; presets show their name).
func TestD41LabelHelpers(t *testing.T) {
	if got := iconLabel("la-utensils"); got != "Utensils" {
		t.Errorf("iconLabel(la-utensils) = %q, want Utensils", got)
	}
	if got := iconLabel(""); got != "" {
		t.Errorf("iconLabel(\"\") = %q, want empty (default)", got)
	}
	if got := iconLabel("la-bogus"); got != "" {
		t.Errorf("iconLabel(unknown) = %q, want empty", got)
	}
	if got := colourName("b84810"); got != "Terracotta" {
		t.Errorf("colourName(b84810) = %q, want Terracotta", got)
	}
	if got := colourName(""); got != "" {
		t.Errorf("colourName(\"\") = %q, want empty (default)", got)
	}
	if got := colourName("123abc"); got != "" {
		t.Errorf("colourName(custom) = %q, want empty (the field shows the hex instead)", got)
	}
}
