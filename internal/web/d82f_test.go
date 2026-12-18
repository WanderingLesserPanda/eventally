package web

// D82f (2026-12-17): the mobile-view bug fixes from the user's on-device
// review of the shipped D82e page (supersedes part of the D82d shape - the
// row button gained data-merch-* and the is_active UPDATE was parameterised
// into the shared toggle):
//  1. Archive/Unarchive confirm moves off the browser confirm() to the app's
//     own modal (the Categories style, .hh-modal + .cat-arch-*). The row
//     buttons carry data-merch-*; a delegated listener on the stable
//     #merch-body node opens it, and confirming POSTs in-page (CSRF +
//     X-Requested-With) then re-swaps the list from the current URL.
//  2. The result is no longer the hard-coded .flash banner: the in-page client
//     shows it as a Salesforce-style dismissible toast that floats at the top
//     (position:fixed, so it displaces nothing), auto-closes after 5s, and
//     closes early on its x. The message stays server-side (JSON {ok,msg}).
//  3. The search icon / × sat 2px high: the global input rule's 0.25rem top
//     margin leaked into the label-less search input, inflating the flex
//     wrapper and bottom-aligning the input. .merch-search-in now carries
//     margin-top:0 so the wrapper hugs the input and the centres match.
//  4. Edit/Archive sat flush-left on ACTIVE rows: the bottom line used
//     justify-content:space-between, which left-aligns a single child (active
//     rows have no Archived tag). It is now flex-end, with the tag keeping the
//     left slot via margin-right:auto (archived rows unchanged).

import (
	"strings"
	"testing"
)

func TestD82fShape(t *testing.T) {
	tpl := shapeRead(t, "templates/reference_merchants.html")
	css := shapeRead(t, "static/app.css")
	goSrc := shapeRead(t, "reference_merchants.go")

	// 1. The confirm modal (outside #merch-body so HTMX swaps never wipe it) +
	//    the data-merch-* row hooks + the delegated listener.
	for _, want := range []string{
		`id="merchActBackdrop"`, `id="merchActTitle"`, `id="merchActBody"`,
		`id="merchActCancel"`, `id="merchActOk"`,
		`data-merch-act="deactivate"`, `data-merch-act="activate"`,
		`data-merch-id="{{.ID}}"`, `data-merch-name="{{.Name}}"`,
	} {
		if !strings.Contains(tpl, want) {
			t.Errorf("D82f: template missing %q", want)
		}
	}
	// The modal reuses the shared .hh-modal + the Categories .cat-arch-* styling.
	for _, want := range []string{`hh-modal-backdrop merch-act-backdrop`, `hh-modal cat-arch-modal`} {
		if !strings.Contains(tpl, want) {
			t.Errorf("D82f: the confirm modal must reuse the shared modal styling: %q", want)
		}
	}
	// Delegated on the stable #merch-body node (survives every innerHTML swap).
	if !strings.Contains(tpl, `button[data-merch-act]`) || !strings.Contains(tpl, `body.addEventListener('click'`) {
		t.Errorf("D82f: the confirm must be triggered by a delegated listener on #merch-body")
	}
	// In-page POST (CSRF token + X-Requested-With) and the list re-swap.
	if !strings.Contains(tpl, `X-CSRF-Token`) || !strings.Contains(tpl, `X-Requested-With': 'fetch'`) {
		t.Errorf("D82f: the confirm must POST in-page with the CSRF token")
	}
	// D83 re-pin: the re-swap rebuilds the state URL from the swapped DOM
	// (the address bar no longer carries the view state), so the old
	// window.location re-fetch is gone; the in-place innerHTML swap stays.
	if !strings.Contains(tpl, `reswapList()`) || !strings.Contains(tpl, `body.innerHTML = html`) {
		t.Errorf("D82f: after the action the list must re-swap in place (D83: via listStateURL, not window.location)")
	}

	// 2. The Salesforce-style dismissible toast (floating, non-displacing,
	//    auto-close + early-close x) replaces the hard-coded .flash banner.
	for _, want := range []string{
		`id="merchToasts"`, `aria-live="polite"`,
		`className = 'merch-toast'`, `merch-toast-msg`, `merch-toast-x`,
		`setAttribute('role', 'status')`,
		`TOAST_MS = 5000`,
	} {
		if !strings.Contains(tpl, want) {
			t.Errorf("D82f: template missing %q", want)
		}
	}
	if !strings.Contains(css, ".merch-toasts, .cat-toasts {") || !strings.Contains(css, "position: fixed") {
		t.Errorf("D82f: the toast must float (position:fixed) so it displaces nothing")
	}
	// D86: the selector is grouped with the cat- variant (the Categories
	// toasts reuse this exact rule - one styling source).
	if !strings.Contains(css, "z-index: 50") {
		t.Errorf("D82f: the toast must float above the content (z-index)")
	}
	if !strings.Contains(css, "border-left: 3px solid var(--ok)") {
		t.Errorf("D82f: the toast must carry the success (green) accent")
	}
	if !strings.Contains(css, ".merch-toast-x") {
		t.Errorf("D82f: the toast needs its early-close (x) control")
	}
	if !strings.Contains(css, ".merch-act-backdrop[hidden]") {
		t.Errorf("D82f: the confirm backdrop needs a [hidden] rule (the UA rule loses to .hh-modal-backdrop)")
	}

	// 3. Search-bar centring: the leaked label margin is neutralised.
	if !strings.Contains(css, "margin-top 0 - the global input rule") {
		t.Errorf("D82f: the search input must drop the leaked label margin (margin-top:0, documented)")
	}

	// 4. Active-row buttons right-aligned; the tag keeps the left slot.
	if !strings.Contains(css, "justify-content: flex-end; align-items: center") {
		t.Errorf("D82f: the mobile action line must be flex-end (a lone button under space-between sat left)")
	}
	if !strings.Contains(css, ".merchants .m-arch-mobile { display: inline-block; margin-right: auto; }") {
		t.Errorf("D82f: the Archived tag keeps the left slot via margin-right:auto")
	}

	// Server: the shared toggle returns JSON {ok,msg} for in-page clients and
	// keeps the redirect+flash fallback for a plain form POST.
	if !strings.Contains(goSrc, "func (a *App) setMerchantActive(") {
		t.Errorf("D82f: the shared setMerchantActive toggle must exist")
	}
	if !strings.Contains(goSrc, `"ok": true, "msg": msg`) {
		t.Errorf("D82f: the in-page response must carry the message as JSON (single source of truth)")
	}
	if !strings.Contains(goSrc, "json.NewEncoder(w).Encode") {
		t.Errorf("D82f: the JSON response must be marshalled (not hand-built)")
	}
	for _, want := range []string{"a.setMerchantActive(w, r, false)", "a.setMerchantActive(w, r, true)"} {
		if !strings.Contains(goSrc, want) {
			t.Errorf("D82f: the handler must delegate to the shared toggle: %q", want)
		}
	}
}
