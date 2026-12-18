// D82c (2026-12-16, merchants revamp round, user greenlit 2026-12-16 with
// 350ms debounce + per-user rows preference + numbered pager + archived
// toggle decisions): the table machinery on top of the D82b layout.
//
//  1. Search - case-insensitive name substring, ?q= (the txns filter bar's
//     own convention), LIVE: HTMX fires the same GET 350ms after typing
//     stops (debounce) and swaps the window body in place - no reloads.
//  2. Sort - all four data columns clickable (?sort=&dir=); the arrow shows
//     the CURRENT direction; total defaults to descending (spend first).
//  3. Pagination - ?page=&per=; a numbered strip (windowed with ellipses:
//     <=7 pages all numbers, beyond that 1 2 ... N-1 N ... last-1 last)
//     plus prev/next; page clamps and resets on any filter change.
//  4. Rows per page - 25/50/75/100 select (default 25), persisted PER USER
//     in household_identity_pref (migration 000026).
//  5. Archived toggle - ?arch=0 hides archived rows (default: shown);
//     rendered as an iOS-style switch (ON = the theme's --ok green).
//  6. Archive naming - "Deactivate" becomes "Archive" (button/confirm/
//     tag); the /deactivate route stays.
//  7. In-page model - HTMX (HX-Request) joins the app's inPage()
//     convention; handlers return the merch_body fragment; the same URLs
//     render full pages (plain <a>/<form> fallbacks keep every control
//     usable without JS).
package web

import (
	"reflect"
	"strings"
	"testing"
)

func TestD82cShape(t *testing.T) {
	tpl := readD82(t, "templates/reference_merchants.html")
	goSrc := readD82(t, "reference_merchants.go")

	// 1. Live search: debounced HTMX on the ?q= input, swapping the body.
	if !strings.Contains(tpl, `hx-trigger="input delay:350ms"`) {
		t.Errorf("D82c: the search input must fire live queries debounced 350ms")
	}
	if !strings.Contains(tpl, `name="q"`) || !strings.Contains(tpl, `hx-target="#merch-body"`) {
		t.Errorf("D82c: the search input must post ?q= into the #merch-body swap target")
	}
	// The no-JS fallback: a real GET form around the input (Enter submits).
	if !strings.Contains(tpl, `<form method="get" action="/merchants" class="merch-search">`) {
		t.Errorf("D82c: the search input must sit in a plain GET form (no-JS Enter-to-search)")
	}

	// 2. Sortable headers on all four columns (the labels live in the
	//    Go merchSortLabels - the header row renders from .Sorts), arrow
	//    on the active one.
	for _, col := range []struct{ key, label string }{
		{"name", "Name"}, {"category", "Default category"},
		{"country", "Country"}, {"total", "Total spent"},
	} {
		if !strings.Contains(goSrc, `{"`+col.key+`", "`+col.label+`"}`) {
			t.Errorf("D82c: the %q column (%s) must be a sortable column", col.label, col.key)
		}
	}
	// D83 re-pin: the sort link's stateful URL now rides the hx-get request
	// only (the address bar stays /merchants, so the href is the bare path -
	// a plain navigation renders the default view).
	if !strings.Contains(tpl, `class="th-sort{{if .Active}} active{{end}}" href="/merchants"`) {
		t.Errorf("D82c: the column headers must be sort links (th-sort, D83: state in the hx-get request, bare href)")
	}
	if !strings.Contains(tpl, `lucide.svg#arrow-up"`) || !strings.Contains(tpl, `lucide.svg#arrow-down"`) {
		t.Errorf("D82c: the active sort column must show its direction arrow (lucide arrow-up/arrow-down)")
	}

	if !strings.Contains(tpl, `hx-get="{{.QStateURL}}"`) {
		t.Errorf("D82c: the live search must carry the current state in its hx-get (htmx GETs serialize only the element itself - sort/dir/per/arch must ride the URL, q is appended by htmx)")
	}
	if !strings.Contains(goSrc, "func merchStateURL(sort, dir string, per int, archHidden bool) string") {
		t.Errorf("D82c: the search state URL must be built server-side (sort/dir/per/arch, no q, no page)")
	}
	if !strings.Contains(goSrc, `"QStateURL":     merchStateURL(sortKey, dir, per, archHidden)`) {
		t.Errorf("D82c: the handler must pass QStateURL to the template")
	}
	// 3. Pagination: numbered strip + prev/next + the range summary.
	if !strings.Contains(tpl, `{{range .PageWindow}}`) {
		t.Errorf("D82c: the pager must render the numbered page window")
	}
	if !strings.Contains(tpl, `merch-page-cur`) || !strings.Contains(tpl, `merch-ellipsis`) {
		t.Errorf("D82c: the numbered strip needs a current-page cell and ellipsis cells")
	}
	if !strings.Contains(tpl, `Showing {{.ShowFrom}}-{{.ShowTo}} of {{.Total}}`) {
		t.Errorf("D82c: the pager must show the Showing X-Y of Z range summary")
	}

	// 4. Rows-per-page select (25/50/75/100), in-page on change.
	if !strings.Contains(tpl, `<select name="per"`) {
		t.Errorf("D82c: the pager must carry the rows-per-page select")
	}
	if !strings.Contains(tpl, `hx-trigger="change"`) {
		t.Errorf("D82c: the rows select must swap in page on change (no reload)")
	}

	// 5. The archived show/hide switch (iOS style, ON = --ok green).
	if !strings.Contains(tpl, `<a class="switch{{if .ArchShown}} on{{end}}"`) {
		t.Errorf("D82c: the toolbar must carry the archived show/hide switch")
	}
	if !strings.Contains(tpl, `role="switch"`) {
		t.Errorf("D82c: the switch must expose role=switch")
	}
	if !strings.Contains(tpl, `.ArchToggleURL`) {
		t.Errorf("D82c: the switch must flip the ?arch= URL param")
	}

	// 6. Archive naming (the app's established term; /deactivate stays).
	if !strings.Contains(tpl, `>Archive</button>`) {
		t.Errorf("D82c: the row action must read Archive")
	}
	if !strings.Contains(tpl, `confirm('This will hide {{.Name}} from the active list. Existing records are unchanged, and you can unarchive it later.')`) {
		// D82fb (2026-12-18): the fallback confirm mirrors the modal body
		// (option A wording) instead of 'It stays in history.'.
		t.Errorf("D82c: the confirm dialog must use the Archive wording")
	}
	if !strings.Contains(tpl, `<span class="tag m-arch-desktop">Archived</span>`) {
		// D82e re-pinned: the tag is capital-A and split desktop/mobile.
		t.Errorf("D82c: inactive rows must carry the Archived tag")
	}
	if strings.Contains(tpl, "Deactivate") {
		t.Errorf("D82c: the 'Deactivate' label must be gone (the /deactivate ROUTE stays)")
	}

	// 7. The in-page fragment + inPage() join the app's convention.
	if !strings.Contains(tpl, `{{define "merch_body"}}`) {
		t.Errorf("D82c: the swappable window body must be the merch_body define")
	}
	if !strings.Contains(tpl, `<div id="merch-body"`) {
		t.Errorf("D82c: the page must carry the #merch-body swap target")
	}
	// The toolbar lives INSIDE the swapped region: its controls carry
	// stateful URLs (the switch href, the hidden sort/dir/per/arch) that
	// must stay fresh after every in-page swap. The search input carries
	// an id so HTMX restores focus to it after each swap.
	defIdx := strings.Index(tpl, `{{define "merch_body"}}`)
	toolbarIdx := strings.Index(tpl, `<div class="merch-toolbar">`)
	if defIdx < 0 || toolbarIdx < 0 || toolbarIdx < defIdx {
		t.Errorf("D82c: the toolbar must render inside the merch_body swap target (fresh state after swaps)")
	}
	if !strings.Contains(tpl, `id="merch-q"`) {
		t.Errorf("D82c: the search input must carry an id (HTMX focus restore after swaps)")
	}
	if !strings.Contains(goSrc, `a.renderFragment(w, r, http.StatusOK, "merch_body", data)`) {
		t.Errorf("D82c: in-page requests must return the merch_body fragment")
	}
	if !strings.Contains(goSrc, "if inPage(r)") {
		t.Errorf("D82c: the handler must branch on inPage() (the app's in-page convention)")
	}
	catSrc := readD82(t, "reference_categories.go")
	if !strings.Contains(catSrc, `r.Header.Get("HX-Request") == "true"`) {
		t.Errorf("D82c: inPage() must also recognise HTMX's HX-Request header")
	}
	mig := readD82(t, "../db/migrations/000026_merchant_page_size.sql")
	if !strings.Contains(mig, "ALTER TABLE household_identity_pref ADD COLUMN merchant_page_size INT") {
		t.Errorf("D82c: migration 000026 must add merchant_page_size to household_identity_pref")
	}

	// The per-user rows preference: explicit ?per= persists, stored value
	// otherwise.
	if !strings.Contains(goSrc, "ON CONFLICT (user_id, household_id)") ||
		!strings.Contains(goSrc, "DO UPDATE SET merchant_page_size = EXCLUDED.merchant_page_size") {
		t.Errorf("D82c: the rows-per-page choice must persist per user (upsert into household_identity_pref)")
	}
	if !strings.Contains(goSrc, "case \"25\", \"50\", \"75\", \"100\":") {
		t.Errorf("D82c: ?per= must be whitelisted to 25/50/75/100")
	}
	// The archived toggle defaults to SHOWN (the user's call 2026-12-16).
	if !strings.Contains(goSrc, `archHidden := qp.Get("arch") == "0"`) {
		t.Errorf("D82c: archived rows must be shown by default (only ?arch=0 hides them)")
	}
}

func TestD82cPageWindow(t *testing.T) {
	cases := []struct {
		pages, cur int
		want       []int
	}{
		{1, 1, []int{1}},                   // single page
		{3, 2, []int{1, 2, 3}},             // few pages: every number
		{7, 4, []int{1, 2, 3, 4, 5, 6, 7}}, // the full-strip edge
		{8, 1, []int{1, 2, -1, 7, 8}},      // windowed at the start
		{8, 8, []int{1, 2, -1, 7, 8}},      // windowed at the end
		{40, 1, []int{1, 2, -1, 39, 40}},
		{40, 2, []int{1, 2, 3, -1, 39, 40}},
		{40, 20, []int{1, 2, -1, 19, 20, 21, -1, 39, 40}},
		{40, 39, []int{1, 2, -1, 38, 39, 40}},
		{40, 40, []int{1, 2, -1, 39, 40}},
	}
	for _, c := range cases {
		got := merchPageWindow(c.pages, c.cur)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("merchPageWindow(%d, %d) = %v, want %v", c.pages, c.cur, got, c.want)
		}
	}
}
