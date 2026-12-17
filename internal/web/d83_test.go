package web

// D83 (2026-12-17): the merchants page round - items 1-7 of the user's
// feedback batch (item 8, the Categories divider inconsistency, is D84):
//  1. Create + update stop the redirect + ?msg= flash (the .flash banner
//     displaced the table and the message rode the link): the form posts
//     in-page (the modal) and the result is the D82f toast, the message
//     server-side in JSON {ok,msg}.
//  2. The + New Merchant button and the row's Edit link open the form as a
//     modal (the Categories cat_form pattern: fetch the merch_form fragment
//     in, inject, THEN reveal; submit by fetch; re-inject on a validation
//     error). The full form page remains the no-JS fallback.
//  3. Button copy "+ New merchant" -> "+ New Merchant".
//  4. The list's view state (search/sort/rows/page/archived) no longer rides
//     the address bar: no hx-push-url anywhere, every control's href is the
//     bare /merchants, and the server honours the state params only for
//     in-page requests (a plain navigation renders the default view, so a
//     link can neither show nor steer the state). Re-swaps rebuild the state
//     URL from the swapped DOM (listStateURL), not from window.location.
//  5. The search clear (x) hugs the input: the .merch-search wrapper is
//     capped at the input's former max-width, so the right-absolute x no
//     longer floats out beside the Show Archived switch on wide windows.
//  6. The Show Archived switch slides (a transform transition - the light,
//     compositor-friendly approach) and the toggle stays in-page (no
//     reload); the JS replays the slide after each swap when the state
//     changed (the swap re-creates the switch in its final state, so a
//     plain CSS transition would never see a state change).
//
// Supersedes the D82f "re-fetch the current URL" re-swap (the URL no longer
// carries the state), the D82a/D82b row Edit anchor (it gained
// data-merch-edit), and the D82c sort-link href (the stateful URL now rides
// the hx-get request only).

import (
	"strings"
	"testing"
)

func TestD83Shape(t *testing.T) {
	tpl := shapeRead(t, "templates/reference_merchants.html")
	ftpl := shapeRead(t, "templates/reference_merchant_form.html")
	css := shapeRead(t, "static/app.css")
	goSrc := shapeRead(t, "reference_merchants.go")

	// 2. The form modal (outside #merch-body so swaps never wipe it), the
	//    fetch -> inject -> reveal order, and the in-page submit.
	for _, want := range []string{
		`id="merchFormBackdrop"`, `id="merch-form-host"`,
		`hh-modal-backdrop merch-form-backdrop`, `hh-modal cat-form-modal`,
		`openMerchForm(`, `formHost.innerHTML = html`, `formBackdrop.hidden = false`,
	} {
		if !strings.Contains(tpl, want) {
			t.Errorf("D83: template missing %q", want)
		}
	}
	if iFetch := strings.Index(tpl, "fetch(url"); iFetch == -1 ||
		strings.Index(tpl, "formHost.innerHTML = html") < iFetch ||
		strings.Index(tpl, "formBackdrop.hidden = false") < iFetch {
		t.Errorf("D83: openMerchForm must fetch the form before revealing the shell (no empty window flash)")
	}
	if !strings.Contains(tpl, "submitMerchForm") || !strings.Contains(tpl, "application/json") {
		t.Errorf("D83: the form must submit in-page and branch on the JSON (success) answer")
	}
	// The form fragment: shared by the modal and the no-JS full page.
	if !strings.Contains(ftpl, `{{define "merch_form"}}`) || !strings.Contains(ftpl, `{{template "merch_form" .}}`) {
		t.Errorf("D83: the form must be a shared define (merch_form) rendered by the full page")
	}
	if !strings.Contains(ftpl, "Edit Merchant") || !strings.Contains(ftpl, "New Merchant") {
		t.Errorf("D83: the form title must read Edit Merchant / New Merchant")
	}
	// Triggers: the header button (layout, rendered once) + the row Edit link
	// (swapped in, so it rides the delegated body listener).
	if !strings.Contains(tpl, `a[data-merch-new]`) || !strings.Contains(tpl, `data-merch-edit="{{.ID}}"`) {
		t.Errorf("D83: the modal needs the header-button + row-Edit triggers")
	}

	// 1. The server: in-page create/update answer JSON {ok,msg}; the
	//    redirect + flash is the no-JS fallback only. The form render is
	//    fragment-aware (the cat_form pattern).
	for _, want := range []string{
		`a.renderFragment(w, r, http.StatusOK, "merch_form", data)`,
		`msg := "Merchant created."`, `msg := "Merchant saved."`,
	} {
		if !strings.Contains(goSrc, want) {
			t.Errorf("D83: go source missing %q", want)
		}
	}

	// 4. The clean-URL contract: no hx-push-url anywhere; the stateful
	//    controls keep their hx-get state URLs (in-page requests only) with
	//    a bare /merchants href; the re-swap rebuilds the state URL from the
	//    DOM; the server renders the default view for plain navigations.
	if strings.Contains(tpl, `hx-push-url="true"`) {
		t.Errorf("D83: hx-push-url must be gone (the address bar stays /merchants)")
	}
	for _, want := range []string{
		`href="/merchants"`, `hx-get="{{.QStateURL}}"`, `listStateURL`, `reswapList`,
	} {
		if !strings.Contains(tpl, want) {
			t.Errorf("D83: template missing %q", want)
		}
	}
	if strings.Contains(tpl, "fetch(window.location.href") {
		t.Errorf("D83: the re-swap must not re-fetch window.location (the state no longer rides it)")
	}
	if !strings.Contains(goSrc, "if !inPage(r) {") ||
		!strings.Contains(goSrc, `q, sortKey, dir = "", "name", "asc"`) {
		t.Errorf("D83: the server must render the default view for plain navigations (the state params are in-page only)")
	}

	// 3. The button copy (+ New Merchant, capitalised).
	if !strings.Contains(tpl, `<span>New Merchant</span>`) {
		t.Errorf("D83: the header button must read '+ New Merchant' (capitalised)")
	}

	// 5. The clear (x) hugs the input: the wrapper is capped at the input's
	//    former max-width; the input itself no longer carries it.
	if !strings.Contains(css, ".merch-search { position: relative; display: flex; align-items: center; flex: 1 1 auto; max-width: 340px; }") {
		t.Errorf("D83: the .merch-search wrapper must be capped at 340px (the clear sits at its right edge)")
	}
	if m := strings.Index(css, ".merch-search .merch-search-in {"); m != -1 {
		end := strings.Index(css[m:], "\n}")
		block := css[m : m+end]
		if strings.Contains(block, "max-width: 340px") {
			t.Errorf("D83: the input's own max-width must move to the wrapper")
		}
	}

	// D83a: the Show Archived switch sits on the toolbar's right edge. D83's
	//    wrapper cap stopped the search form from growing into the free
	//    space, so the switch no longer lands right of it by flow; the auto
	//    margin pins it (and right-aligns it on its own line when the
	//    toolbar wraps).
	if m := strings.Index(css, ".merch-arch {"); m != -1 {
		end := strings.Index(css[m:], "\n}")
		if end == -1 || !strings.Contains(css[m:m+end], "margin-left: auto") {
			t.Errorf("D83a: the .merch-arch switch must be pinned to the toolbar's right edge (margin-left: auto)")
		}
	}

	// 6. The switch slide: a transform transition (not left), and the
	//    after-swap replay (the toggle itself stays in-page).
	for _, want := range []string{
		"transform: translateX(0); transition: transform 0.18s ease",
		".switch.on .knob { transform: translateX(18px); }",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("D83: css missing %q", want)
		}
	}
	if strings.Contains(css, "transition: left 0.15s ease") ||
		strings.Contains(css, ".switch.on .knob { left: 20px; }") {
		t.Errorf("D83: the old left-based knob rule must be gone (transform transition)")
	}
	for _, want := range []string{`htmx:afterSwap`, `lastArch`} {
		if !strings.Contains(tpl, want) {
			t.Errorf("D83: template missing %q (the slide replay after each swap)", want)
		}
	}
}
