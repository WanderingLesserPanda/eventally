package web

// D82d (2026-12-16): the polish wave on top of D82c, from the user's review
// of the shipped page:
//  1. Page-strip chevrons: chevron-left before the first number and
//     chevron-right after the last (replacing the arrow characters); at the
//     boundary (page 1 / last page) the chevron renders DISABLED - a plain
//     span, not a link.
//  2. Unarchive: on an archived row the Archive button is replaced by an
//     Unarchive button (with a confirm). This needed a real inverse
//     endpoint - /merchants/{id}/activate - because deactivate was one-way
//     (the old mockup sheet had parked "Re-activate" for exactly this).
//  3. The switch label reads "Show Archived".
//  4. Search bar: placeholder "Search Merchants...", the placeholder is
//     italic (typed text is not), a leading search icon inside the field
//     (the HIG norm - Apple HIG search fields + Material Design put the
//     magnifier on the left; the right edge is reserved for functional
//     controls like a clear button), and a clear (×) button on that
//     right edge that appears while the field has a value and re-fires
//     the debounced in-page search when clicked.

import (
	"strings"
	"testing"
)

func TestD82dShape(t *testing.T) {
	tpl := readD82(t, "templates/reference_merchants.html")
	css := readD82(t, "static/app.css")
	goSrc := readD82(t, "reference_merchants.go")
	webGo := readD82(t, "web.go")

	// 1. Chevron prev/next around the numbered strip, disabled at the
	//    boundary (a span, not a link).
	for _, want := range []string{
		`/static/lucide/lucide.svg#chevron-left`,
		`/static/lucide/lucide.svg#chevron-right`,
		`class="merch-nav merch-nav-disabled"`,
	} {
		if !strings.Contains(tpl, want) {
			t.Errorf("D82d: template missing %q", want)
		}
	}
	if !strings.Contains(tpl, `{{if .PrevURL}}`) || !strings.Contains(tpl, `{{if .NextURL}}`) {
		t.Errorf("D82d: both chevrons must be conditional (disabled span at the boundary)")
	}
	if strings.Contains(tpl, "&larr;") || strings.Contains(tpl, "&rarr;") {
		t.Errorf("D82d: the old arrow characters must be gone (chevrons replace them)")
	}

	// 2. Unarchive: the row action flips on archived rows, backed by a real
	//    endpoint + confirm.
	if !strings.Contains(tpl, `action="/merchants/{{.ID}}/activate"`) {
		t.Errorf("D82d: archived rows must offer the /activate endpoint")
	}
	// D82f wrapped the button in data-merch-* (the confirm-modal hook), so the
	// bare <button class="btn small"> no longer matches; the Unarchive label
	// (plus the /activate action above) is what D82d pinned.
	if !strings.Contains(tpl, `>Unarchive</button>`) {
		t.Errorf("D82d: the Unarchive button must replace Archive on archived rows")
	}
	if !strings.Contains(tpl, "Unarchive {{.Name}}?") {
		t.Errorf("D82d: Unarchive must confirm before acting")
	}
	if !strings.Contains(tpl, `action="/merchants/{{.ID}}/deactivate"`) {
		t.Errorf("D82d: active rows must keep the Archive (deactivate) form")
	}
	if !strings.Contains(goSrc, "func (a *App) handleMerchantActivate(") {
		t.Errorf("D82d: the activate handler must exist")
	}
	// D82f parameterised is_active ($1) in the shared setMerchantActive toggle,
	// so the literal `= true` no longer matches; the household scoping is what
	// D82d pinned.
	if !strings.Contains(goSrc, `UPDATE merchant SET is_active = $1 WHERE id = $2 AND household_id = $3`) {
		t.Errorf("D82d: the handler must restore is_active (household-scoped)")
	}
	if !strings.Contains(webGo, `"/merchants/{id}/activate"`) {
		t.Errorf("D82d: the /activate route must be registered")
	}

	// 3. "Show Archived" label.
	if !strings.Contains(tpl, `<span>Show Archived</span>`) {
		t.Errorf("D82d: the switch label must read 'Show Archived'")
	}

	// 4. Search bar treatment.
	if !strings.Contains(tpl, `placeholder="Search Merchants..."`) {
		t.Errorf("D82d: the placeholder must read 'Search Merchants...'")
	}
	if !strings.Contains(tpl, `class="merch-search-ic"`) || !strings.Contains(tpl, `lucide.svg#search"`) {
		t.Errorf("D82d: the search bar must carry the leading search icon")
	}
	if !strings.Contains(tpl, `class="merch-clear"`) || !strings.Contains(tpl, `lucide.svg#x"`) {
		t.Errorf("D82d: the search bar must carry the clear (×) button with its x icon")
	}
	if !strings.Contains(tpl, "dispatchEvent(new Event('input'))") {
		t.Errorf("D82d: clearing must re-fire the debounced htmx search (in-place, no reload)")
	}
	if !strings.Contains(css, ".merch-search-in::placeholder { font-style: italic") {
		t.Errorf("D82d: the placeholder must be italic (typed text is not)")
	}
	if !strings.Contains(css, ".merch-search .merch-search-in") {
		t.Errorf("D82d: the input rule must carry the wrapper (the global input[type=text] rule out-specificifies a bare class)")
	}
	if !strings.Contains(css, ".merch-clear {") || !strings.Contains(css, ".merch-search:has(.merch-search-in:not(:placeholder-shown)) .merch-clear") {
		t.Errorf("D82d: the clear button needs its base rule + the :has value-driven show rule (scoped to the text input, not the hidden sort/dir/per inputs)")
	}
	if !strings.Contains(css, ".merch-search-ic") {
		t.Errorf("D82d: the icon needs its positioning rule")
	}
}
