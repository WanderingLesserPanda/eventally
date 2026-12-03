// D35b tests: modals must fit a short window + the colour picker picks its
// side (user feedback 2026-12-03: at a short browser height the modal forms
// get clipped and the page behind scrolls instead; the colour picker runs
// off-screen. User approved Option 2 of two: (1) cap the panel to the
// viewport and let it scroll internally with the wheel contained, (2) the
// colour popover flips above the field when it does not fit below, and
// scrolls inside itself when it fits neither side).
package web

import (
	"strings"
	"testing"
)

// blockIn reports whether `block` occurs after `anchor` in `css` - the
// shape pins for the multi-line D35b rules, which hasRule cannot see (it is
// single-line only). The search starts at the anchor so an identical line
// earlier in the file (e.g. the modal rule's max-height) cannot shadow it.
func blockIn(css, anchor, block string) bool {
	a := strings.Index(css, anchor)
	if a < 0 {
		return false
	}
	return strings.Index(css[a+len(anchor):], block) >= 0
}

func TestD35BShape(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	layout := shapeRead(t, "templates/layout.html")
	catForm := shapeRead(t, "templates/reference_category_form.html")
	acctForm := shapeRead(t, "templates/reference_account_form.html")

	// --- Part 1: the panel is capped to the window and scrolls internally ---
	// The block must sit inside the .hh-modal, .join-modal rule.
	if !blockIn(css, ".hh-modal, .join-modal {", "max-height: calc(100vh - 2rem);") {
		t.Errorf("D35b: modal max-height (vh fallback) missing from the panel rule")
	}
	if !blockIn(css, ".hh-modal, .join-modal {", "max-height: calc(100dvh - 2rem);") {
		t.Errorf("D35b: modal max-height (dvh) missing from the panel rule")
	}
	if !blockIn(css, ".hh-modal, .join-modal {", "overflow-y: auto;") {
		t.Errorf("D35b: modal internal scroll missing from the panel rule")
	}
	if !blockIn(css, ".hh-modal, .join-modal {", "overscroll-behavior: contain;") {
		t.Errorf("D35b: overscroll containment missing (the wheel must not chain to the page behind)")
	}
	// The dvh line must follow the vh fallback (browsers that know dvh take it).
	vh := strings.Index(css, "max-height: calc(100vh - 2rem);")
	dvh := strings.Index(css, "max-height: calc(100dvh - 2rem);")
	if vh < 0 || dvh < 0 || dvh < vh {
		t.Errorf("D35b: the dvh max-height must follow the vh fallback")
	}

	// --- Part 1b: the picker is self-contained (fits-neither-side fallback) ---
	if !blockIn(css, ".colour-pop {", "max-height: calc(100dvh - 2rem);") {
		t.Errorf("D35b: colour-pop max-height missing")
	}
	if !blockIn(css, ".colour-pop {", "overflow-y: auto;") {
		t.Errorf("D35b: colour-pop internal scroll missing")
	}

	// --- Part 2: the flip variant ---
	if !hasRule(css, ".colour-pop.up", "top: auto;") || !hasRule(css, ".colour-pop.up", "bottom: calc(100% + 0.3rem);") {
		t.Errorf("D35b: .colour-pop.up anchor (top: auto + bottom) missing")
	}
	// The category form re-anchors its picker; the .up variant must follow
	// that rule, or its top would win (equal specificity, later wins).
	cf := strings.Index(css, ".cat-form .colour-pop {")
	cfu := strings.Index(css, ".cat-form .colour-pop.up {")
	if cf < 0 || cfu < 0 || cfu < cf {
		t.Errorf("D35b: .cat-form .colour-pop.up must follow .cat-form .colour-pop")
	}

	// --- Part 2: the placement component (layout.html) ---
	for _, want := range []string{
		"cPlace(reveal)",
		"pop.classList.toggle('up', up)",
		"this.cPlace(true)",
		"this.cPlace(false)",
		"window.addEventListener('resize', this.cPlaceResize)",
		"modal.addEventListener('scroll', this.cPlaceScroll, { passive: true })",
		"window.removeEventListener('resize', this.cPlaceResize)",
		"this.cScrollEl.removeEventListener('scroll', this.cPlaceScroll)",
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("D35b: layout.html missing %s", want)
		}
	}
	// D35ba: the flip decision is measured against the WINDOW, not the
	// card's visible edges (which clamped the picker to always-up on a
	// centred card, even on large screens).
	for _, want := range []string{
		"D35ba",
		"const topBound = 0;",
		"const bottomBound = window.innerHeight;",
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("D35ba: layout.html missing %s", want)
		}
	}
	// D35ba reveal: if the picker extends past the panel's visible edge,
	// either scroll a capped panel the minimum amount, or let an uncapped
	// panel overflow visibly (the pre-D35b look on large windows).
	for _, want := range []string{
		"if (reveal) {",
		"const clipped = pr.bottom > mr.bottom + 1 || pr.top < mr.top - 1;",
		"modalEl.scrollTop += pr.bottom - (mr.bottom - 1);",
		"modalEl.scrollTop -= (mr.top + 1) - pr.top;",
		"modalEl.style.overflow = 'visible';",
		"this.cScrollEl.style.overflow = '';",
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("D35ba: layout.html missing reveal logic %s", want)
		}
	}
	// The placement is scoped to modals (the account form is a full page):
	// the closest('.hh-modal') gate must precede the cPlace() call.
	placeIdx := strings.Index(layout, "this.cPlace(true)")
	scopeIdx := strings.Index(layout, "this.$el.closest('.hh-modal')")
	if placeIdx < 0 || scopeIdx < 0 || scopeIdx > placeIdx {
		t.Errorf("D35b: the placement must be gated on the picker being inside a modal")
	}

	// --- Both form templates close the picker through cClose (the single
	// close path, so the open-picker listeners can never leak) ---
	for name, tpl := range map[string]string{
		"reference_category_form": catForm,
		"reference_account_form":  acctForm,
	} {
		const want = "@click.outside=\"if (!$event.target.closest('.hh-modal-backdrop')) cClose()\""
		if !strings.Contains(tpl, want) {
			t.Errorf("D35b: %s must close the colour picker via cClose()", name)
		}
		if strings.Contains(tpl, "closest('.hh-modal-backdrop')) cOpen = false") {
			t.Errorf("D35b: %s still bypasses cClose on outside click", name)
		}
	}
}
