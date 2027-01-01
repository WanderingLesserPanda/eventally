package web

// D89 (2026-12-20): the merchant Name column stopped growing with the
// longest name in the page (the user's "expands exponentially" report).
// Four changes, all app-level (no migration, the column stays TEXT):
//  1. The desktop table switches to table-layout:fixed + a <colgroup> with
//     stable column shares (Name 30 / Category 24 / Country 15 / Total 12 /
//     Actions 19 %) - the Categories sub-table concept.
//  2. Name, Default category and Country ellipsize inside their share (the
//     Categories .cn/.cn-name pattern).
//  3. Merchant names are capped at 200 characters (MerchantNameMax): the
//     form handler and the quick-capture field reject longer input, and
//     both inputs carry maxlength="200".
//  4. Names over 30 chars carry a full-name hover bubble (the D59
//     count-tip recipe) - the template renders it conditionally, so short
//     names have no bubble in the DOM. D89a (2026-12-20, user-approved
//     after the three-panel mockup): the bubble WRAPS at 40ch instead of
//     running one line as wide as the name, and the D63d edge flip is
//     re-added - a wrapped bubble is tall enough to run past the pager's
//     clearance on the last row, where it re-anchors above the name.
//     D89b (2026-12-21, user-reported via the Penpot Feedback shot): an
//     UNBROKEN name (no spaces) had no break points at all, so it punched
//     straight through the bubble's right edge. The bubble and the mobile
//     name/category lines now carry overflow-wrap: anywhere - the MDN
//     best practice for fixed-size boxes: it breaks a word only when the
//     word cannot fit on its own line, so ordinary names are unaffected.
//
// The DB-backed tests skip unless EVENTALLY_TEST_DSN is set.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestD89Shape(t *testing.T) {
	merch := shapeRead(t, "templates/reference_merchants.html")
	mform := shapeRead(t, "templates/reference_merchant_form.html")
	capture := shapeRead(t, "templates/capture.html")
	css := shapeRead(t, "static/app.css")
	gom := shapeRead(t, "reference_merchants.go")
	goc := shapeRead(t, "capture.go")

	// 1. The fixed layout + the five column shares. D89k (2026-01-01):
	// the table carries the frame on ALL four edges (the wrap's border
	// is gone) so no frame line crosses the scrollbar strip.
	for _, want := range []string{
		`.merchants table { width: 100%; table-layout: fixed; border: 1px solid var(--line); }`,
		`.merchants col.c-name { width: 30%; }`,
		`.merchants col.c-cat { width: 24%; }`,
		`.merchants col.c-country { width: 15%; }`,
		`.merchants col.c-total { width: 12%; }`,
		`.merchants col.c-actions { width: 19%; }`,
	} {
		if !strings.Contains(css, want) {
			t.Errorf("D89: app.css missing %q", want)
		}
	}
	for _, want := range []string{
		`<col class="c-name">`,
		`<col class="c-cat">`,
		`<col class="c-country">`,
		`<col class="c-total">`,
		`<col class="c-actions">`,
	} {
		if !strings.Contains(merch, want) {
			t.Errorf("D89: merchants template missing colgroup col %q", want)
		}
	}

	// 2. The name/country wrappers (the Categories .cn pattern). D89l
	// (2026-01-01, user decision) supersedes D89i: the desktop name is
	// back to the D89 single-line ellipsis (D89i's wrapping turned out to
	// target the popup modal, not the table - D89m makes the modal wrap).
	// The mobile rule below still wraps.
	for _, want := range []string{
		`<span class="mn">`,
		`<span class="mn-text">{{.Name}}</span>`,
		`<span class="mc-text">{{.Country}}</span>`,
	} {
		if !strings.Contains(merch, want) {
			t.Errorf("D89: merchants template missing %q", want)
		}
	}
	for _, want := range []string{
		`.merchants .mn-text { flex: 0 1 auto; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }`,
		`.merchants td.m-name .tag { flex: none; }`,
		// D89c: the pill (and .mp-name) has one styling source - the base
		// rule. The mobile-block duplicate it pinned before is gone.
		`.merchants .mp-name { flex: 0 1 auto; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }`,
		`.merchants .mc-text { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }`,
	} {
		if !strings.Contains(css, want) {
			t.Errorf("D89: app.css missing %q", want)
		}
	}
	// D89l: the D89i desktop wrap rule is superseded and must be gone
	// (the mobile rule below keeps wrapping and is pinned separately).
	if strings.Contains(css, `.merchants .mn-text { flex: 0 1 auto; min-width: 0; overflow: visible; text-overflow: clip; white-space: normal; overflow-wrap: anywhere; }`) {
		t.Error("D89l: the D89i desktop name-wrap rule must be gone (the table is back to the ellipsis)")
	}
	// Mobile keeps WRAPPING (the full name stays visible; touch has no
	// hover for the bubble).
	for _, want := range []string{
		`.merchants .mn { display: block; max-width: 100%; }`,
		`.merchants .mn-text { display: block; overflow: visible; text-overflow: clip; white-space: normal; overflow-wrap: anywhere; }`,
		`.merchants .mc-text { display: inline; overflow: visible; text-overflow: clip; white-space: normal; overflow-wrap: anywhere; }`,
	} {
		if !strings.Contains(css, want) {
			t.Errorf("D89: app.css missing mobile override %q", want)
		}
	}

	// 3. The 200-char cap: constant + both handlers + both inputs.
	if !strings.Contains(gom, "const MerchantNameMax = 200") {
		t.Error("D89: reference_merchants.go missing `const MerchantNameMax = 200`")
	}
	if !strings.Contains(gom, "utf8.RuneCountInString(f.Name) > MerchantNameMax") {
		t.Error("D89: the form handler must enforce the cap")
	}
	if !strings.Contains(gom, `"Name must be at most 200 characters."`) {
		t.Error("D89: the form cap error message changed")
	}
	if !strings.Contains(goc, "utf8.RuneCountInString(merchName) > MerchantNameMax") {
		t.Error("D89: the quick-capture handler must enforce the cap")
	}
	if !strings.Contains(goc, `"Merchant name must be at most 200 characters."`) {
		t.Error("D89: the capture cap error message changed")
	}
	if !strings.Contains(mform, `name="name" value="{{.F.Name}}" required maxlength="200"`) {
		t.Error("D89: the merchant form name input is missing maxlength=200")
	}
	if !strings.Contains(capture, `name="merchant" list="capture-merchants" maxlength="200"`) {
		t.Error("D89: the capture merchant input is missing maxlength=200")
	}

	// 4. The full-name bubble: rendered only over the 30-char gate, the
	//    D59 count-tip recipe (constant metrics at rest, shown on hover).
	//    D89a: it wraps at 40ch (a 200-char paste becomes a compact tall
	//    box, not a bar across the table), and the D63d flip re-anchors it
	//    above the name when the space below the last row is insufficient.
	//    The native title attribute is deliberately NOT used.
	if !strings.Contains(merch, `{{if gt (len .Name) 30}}<span class="m-name-tip" aria-hidden="true">{{.Name}}</span>{{end}}`) {
		t.Error("D89: the conditional full-name bubble is missing")
	}
	for _, want := range []string{
		`.merchants .m-name-tip { position: absolute; top: 100%; left: 0; margin-top: 9px; padding: 4px 8px;`,
		`background: var(--tip); color: var(--bg); border-radius: 6px; font-size: 0.69rem; font-weight: 400; line-height: 1.25;`,
		`white-space: normal; width: max-content; max-width: 40ch; overflow-wrap: anywhere;`,
		`.mn:hover .m-name-tip { opacity: 1; visibility: visible; transform: translateY(0);`,
	} {
		if !strings.Contains(css, want) {
			t.Errorf("D89: app.css missing %q", want)
		}
	}
	// D89a: the flip re-anchors the wrapped bubble above the name on the
	// last row, caret down. D89d (2026-12-22): the anchor is decided at
	// REST (the bubble is laid out while invisible, so at-rest its box
	// used to extend the wrap's scroll height under the last row - the
	// sync flips the row on render/swap/resize), hover only ADDS a flip,
	// and mouseout restores the at-rest decision.
	for _, want := range []string{
		`.mn.tip-flip .m-name-tip { top: auto; bottom: 100%; margin-top: 0; margin-bottom: 9px;`,
		`.mn.tip-flip .m-name-tip::before { bottom: auto; top: 100%;`,
		// D89d: the at-rest flip sync (content-relative, on render/swap/
		// resize) and the hover's add-only behaviour.
		`function syncTipFlips() {`,
		`body.addEventListener('htmx:afterSwap', syncTipFlips);`,
		`if (below < needed) n.classList.add('tip-flip');`,
	} {
		if !strings.Contains(merch, want) && !strings.Contains(css, want) {
			t.Errorf("D89a: the flip (CSS or template JS) is missing %q", want)
		}
	}
	if strings.Contains(merch, `title="`) {
		t.Error("D89: the merchant rows must not use the native title attribute")
	}
}

// TestD89NameCap: the cap behaviour. 201 runes is rejected (no row
// created); exactly 200 runes is accepted. Skipped without a test DSN.
func TestD89NameCap(t *testing.T) {
	if os.Getenv("EVENTALLY_TEST_DSN") == "" {
		t.Skip("EVENTALLY_TEST_DSN not set")
	}
	a, pool := d30App(t)
	ctx := context.Background()
	hh := d30Household(t, pool, "D89 Cap")
	owner := d30User(t, pool, hh, "d89capowner", "")
	d30Membership(t, pool, owner, hh, "owner")
	sess := d37Session(t, a, hh, owner)

	long := strings.Repeat("L", MerchantNameMax+1)
	if utf8.RuneCountInString(long) != MerchantNameMax+1 {
		t.Fatalf("test name is %d runes, want %d", utf8.RuneCountInString(long), MerchantNameMax+1)
	}
	rec := httptest.NewRecorder()
	a.handleMerchantCreate(rec, d30Req(t, ctx, sess, "/merchants", 0,
		url.Values{"name": {long}, "country": {"MY"}}))
	if rec.Code != http.StatusOK {
		t.Fatalf("over-cap create: status %d, want 200 (re-rendered form): %s", rec.Code, rec.Body.String()[:min(200, rec.Body.Len())])
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Name must be at most 200 characters.") {
		t.Fatalf("over-cap create: the cap error is missing: %s", body[:min(300, len(body))])
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM merchant WHERE household_id = $1 AND name = $2`, hh, long).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 0 {
		t.Fatal("an over-cap name must not be inserted")
	}

	exact := strings.Repeat("M", MerchantNameMax)
	rec2 := httptest.NewRecorder()
	a.handleMerchantCreate(rec2, d30Req(t, ctx, sess, "/merchants", 0,
		url.Values{"name": {exact}, "country": {"MY"}}))
	if rec2.Code != http.StatusSeeOther {
		t.Fatalf("exactly-200 create: status %d, want 303: %s", rec2.Code, rec2.Body.String()[:min(200, rec2.Body.Len())])
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM merchant WHERE household_id = $1 AND name = $2`, hh, exact).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 1 {
		t.Fatal("an exactly-200-rune name must be accepted")
	}
}

// TestD89ListRender: the list carries the fixed layout, the conditional
// bubble (only the long name), and the wrap-ready name wrapper. Skipped
// without a test DSN.
func TestD89ListRender(t *testing.T) {
	if os.Getenv("EVENTALLY_TEST_DSN") == "" {
		t.Skip("EVENTALLY_TEST_DSN not set")
	}
	a, pool := d30App(t)
	hh := d30Household(t, pool, "D89 Render")
	owner := d30User(t, pool, hh, "d89renderowner", "")
	d30Membership(t, pool, owner, hh, "owner")
	sess := d37Session(t, a, hh, owner)

	// A 60-char real-world shape (the longest DAX company name, 57).
	longName := "Muenchener Rueckversicherungs Gesellschaft in Muenchen AG"
	if utf8.RuneCountInString(longName) <= 30 {
		t.Fatalf("test name is %d runes, want over 30", utf8.RuneCountInString(longName))
	}
	d72Merchant(t, pool, hh, longName, 0)
	d72Merchant(t, pool, hh, "D89 Short Shop", 0)

	rec := d37GET(t, a, sess, "/merchants")
	body := d37Body(t, rec)

	for _, want := range []string{
		`<colgroup>`,
		`<col class="c-name">`,
		`<span class="mn">`,
		`<span class="mn-text">` + longName + `</span>`,
		`<span class="m-name-tip" aria-hidden="true">` + longName + `</span>`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("list render missing %q", want)
		}
	}
	if got := strings.Count(body, `class="m-name-tip"`); got != 1 {
		t.Fatalf("exactly one row (the long name) may carry the bubble, found %d", got)
	}
	shortRow := body[strings.Index(body, `mn-text">D89 Short Shop`):]
	shortCell := shortRow[strings.Index(shortRow, `mn-text`):strings.Index(shortRow, "</tr>")]
	if strings.Contains(shortCell, "m-name-tip") {
		t.Fatal("the short name must not carry a bubble")
	}
}
