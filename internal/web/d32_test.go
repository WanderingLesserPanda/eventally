// D32 DB-backed tests (docs/notes/d32-icon-picker.md, ADR-0009), re-keyed by
// D75 (2026-12-11, ADR-0014): the icon registry moved from Line Awesome to
// namespaced Lucide (lucide:<name>) + Simple Icons (si:<slug>). The registry
// and sprite pins live in d75_test.go (TestD75RegistryComplete,
// TestD75BrandRender). Here: the per-key defaults (now lucide: keys), the
// category form accepting any member's icon while rejecting unknown and
// legacy la-* keys, and the account form's icon behind the Edit grant
// (no grant → 403, edit-all grant → 303 + persisted). Skipped unless
// EVENTALLY_TEST_DSN is set (harness: recurring_gate2_test.go).
package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/WanderingLesserPanda/eventally/internal/auth"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func d32App(t *testing.T) (*App, *pgxpool.Pool) {
	t.Helper()
	pool := testPool(t, testDSN(t))
	a, err := New(pool, "templates", t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return a, pool
}

func d32Get(t *testing.T, a *App, sess *auth.Session, h http.HandlerFunc, path string, id int64) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, path, nil)
	if id > 0 {
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", strconv.FormatInt(id, 10))
		r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
	}
	r = r.WithContext(contextWithSession(r.Context(), sess))
	rec := httptest.NewRecorder()
	h(rec, r)
	return rec
}

// --- registry (pure) --------------------------------------------------------

// TestD32Defaults: unknown or empty stored keys never break a surface -
// they render the default (category: lucide:tag; account: the per-type
// map), all now namespaced Lucide keys (D75).
func TestD32Defaults(t *testing.T) {
	if got := resolveCategoryIcon(""); got != "lucide:tag" {
		t.Fatalf("empty category key: %s, want lucide:tag", got)
	}
	if got := resolveCategoryIcon("lucide:bogus"); got != "lucide:tag" {
		t.Fatalf("unknown category key: %s, want lucide:tag", got)
	}
	if got := resolveCategoryIcon("lucide:coffee"); got != "lucide:coffee" {
		t.Fatalf("picked category key: %s, want lucide:coffee", got)
	}
	want := map[string]string{
		"savings":     "lucide:piggy-bank",
		"current":     "lucide:landmark",
		"ewallet":     "lucide:smartphone",
		"credit_card": "lucide:credit-card",
		"loan":        "lucide:file-check",
		"investment":  "lucide:chart-line",
		"cash":        "lucide:banknote",
		"credits":     "lucide:ticket",
		"mystery":     "lucide:tag",
		"":            "lucide:tag",
	}
	for typ, k := range want {
		if got := resolveAccountIcon("", typ); got != k {
			t.Fatalf("account type %q default: %s, want %s", typ, got, k)
		}
	}
	if got := resolveAccountIcon("lucide:coffee", "savings"); got != "lucide:coffee" {
		t.Fatalf("picked account key must beat the type default: %s", got)
	}
	if got := resolveAccountIcon("lucide:ghost", "cash"); got != "lucide:banknote" {
		t.Fatalf("unknown account key: %s, want lucide:banknote", got)
	}
}

// --- forms over HTTP --------------------------------------------------------

// TestD32CategoryIconAnyMember: any household member may set a category's
// icon (no grant gate, unchanged by D32); unknown keys are rejected
// app-side; the form renders the picker with all 265 glyphs (lucide: + si:)
// and the explicit "No icon (use default)" row (D75: the registry re-keyed
// from la-* to namespaced Lucide / Simple Icons, rendered via the sprite).
func TestD32CategoryIconAnyMember(t *testing.T) {
	a, pool := d32App(t)
	ctx := context.Background()
	hh := d30Household(t, pool, "d32hh")
	o := d30User(t, pool, hh, "d32-owner", "")
	m := d30User(t, pool, hh, "d32-member", "")
	d30Membership(t, pool, o, hh, "owner")
	d30Membership(t, pool, m, hh, "member")
	om := &auth.Session{ID: "om", Household: hh, UserID: o}
	mm := &auth.Session{ID: "mm", Household: hh, UserID: m}

	// A PLAIN MEMBER creates a category with a registry icon.
	form := url.Values{"name": {"Coffee"}, "transaction_class": {"expense"}, "icon": {"lucide:coffee"}}
	rec := httptest.NewRecorder()
	a.handleCategoryCreate(rec, d30Req(t, ctx, mm, "/settings/categories", 0, form))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("member category create: %d, want 303; body: %s", rec.Code, rec.Body.String()[:min(len(rec.Body.String()), 300)])
	}
	var catID int64
	var icon *string
	if err := pool.QueryRow(ctx,
		`SELECT id, icon FROM category WHERE household_id = $1 AND name = 'Coffee'`, hh).
		Scan(&catID, &icon); err != nil {
		t.Fatalf("load category: %v", err)
	}
	if icon == nil || *icon != "lucide:coffee" {
		t.Fatalf("icon = %v, want lucide:coffee", icon)
	}

	// An unknown key is rejected: form re-renders, no row is created.
	bad := url.Values{"name": {"Ghost"}, "transaction_class": {"expense"}, "icon": {"lucide:bogus"}}
	recBad := httptest.NewRecorder()
	a.handleCategoryCreate(recBad, d30Req(t, ctx, mm, "/settings/categories", 0, bad))
	if recBad.Code != http.StatusOK || !strings.Contains(recBad.Body.String(), "Unknown icon.") {
		t.Fatalf("unknown icon: code %d, want 200 + 'Unknown icon.'", recBad.Code)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM category WHERE household_id = $1 AND name = 'Ghost'`, hh).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("rejected key still created %d row(s)", n)
	}

	// The same plain member can EDIT the icon (membership, not a grant).
	edit := url.Values{
		"name": {"Coffee"}, "transaction_class": {"expense"}, "icon": {"lucide:leaf"},
		"budgetable": {"on"},
	}
	recEdit := httptest.NewRecorder()
	a.handleCategoryEdit(recEdit, d30Req(t, ctx, mm, "/settings/categories/"+strconv.FormatInt(catID, 10), catID, edit))
	if recEdit.Code != http.StatusSeeOther {
		t.Fatalf("member category edit: %d, want 303", recEdit.Code)
	}
	if err := pool.QueryRow(ctx, `SELECT icon FROM category WHERE id = $1`, catID).Scan(&icon); err != nil {
		t.Fatal(err)
	}
	if icon == nil || *icon != "lucide:leaf" {
		t.Fatalf("edited icon = %v, want lucide:leaf", icon)
	}

	// The form renders the picker: 265 glyph cells (lucide: + si:) + the
	// "No icon" row, preselected with the stored key, rendering the pinned
	// Lucide sprite (D75).
	recGet := d32Get(t, a, om, a.handleCategoryEdit, "/settings/categories/"+strconv.FormatInt(catID, 10), catID)
	if recGet.Code != http.StatusOK {
		t.Fatalf("category form GET: %d", recGet.Code)
	}
	body := recGet.Body.String()
	if !strings.Contains(body, `/static/lucide/lucide.svg#`) {
		t.Fatal("picker does not render the pinned Lucide sprite")
	}
	cells := strings.Count(body, `class="icon-cell" data-key="lucide:`) + strings.Count(body, `class="icon-cell" data-key="si:`)
	if cells != IconCount {
		t.Fatalf("picker renders %d glyph cells, want %d", cells, IconCount)
	}
	if !strings.Contains(body, `data-label="no icon (use default)"`) {
		t.Fatal("picker missing the 'No icon (use default)' row")
	}
	if !strings.Contains(body, `<use href="/static/lucide/lucide.svg#tag"/></svg>(use default)`) {
		t.Fatal("category picker's 'No icon' row missing the default tag glyph")
	}
	if !strings.Contains(body, `iconPicker('lucide:leaf', 'Leaf')`) {
		t.Fatal("picker not preselected with the stored key")
	}
}

// TestD32AccountIconNeedsEditGrant: the account icon follows the account
// Edit gate - a member without it gets 403 (nothing written); the owner and
// an edit-all grantee succeed; unknown and legacy la-* keys are rejected
// (D75: la-* keys are no longer in the registry).
func TestD32AccountIconNeedsEditGrant(t *testing.T) {
	a, pool := d32App(t)
	ctx := context.Background()
	hh := d30Household(t, pool, "d32hh2")
	o := d30User(t, pool, hh, "d32-owner2", "")
	m := d30User(t, pool, hh, "d32-member2", "")
	e := d30User(t, pool, hh, "d32-editor2", "")
	d30Membership(t, pool, o, hh, "owner")
	d30Membership(t, pool, m, hh, "member")
	d30Membership(t, pool, e, hh, "member")
	om := &auth.Session{ID: "om2", Household: hh, UserID: o}
	mm := &auth.Session{ID: "mm2", Household: hh, UserID: m}
	em := &auth.Session{ID: "em2", Household: hh, UserID: e}
	acc := d30Account(t, pool, hh, "Main Savings", 0)
	d30Grant(t, pool, hh, e, acc, "Related", "")
	if _, err := pool.Exec(ctx,
		`INSERT INTO household_grant (user_id, household_id, can_read, can_create,
		 can_edit, can_delete, edit_mode, delete_mode)
		 VALUES ($1,$2,true,true,true,false,'all','created')`, e, hh); err != nil {
		t.Fatalf("editor grant: %v", err)
	}
	full := url.Values{
		"name": {"Main Savings"}, "account_type": {"savings"},
		"balance_type": {"asset"}, "icon": {"lucide:coins"},
	}
	getIcon := func() *string {
		t.Helper()
		var v *string
		if err := pool.QueryRow(ctx, `SELECT icon FROM account WHERE id = $1`, acc).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}

	// No Edit grant: 403, nothing written.
	rec := httptest.NewRecorder()
	a.handleAccountEdit(rec, d30Req(t, ctx, mm, "/accounts/"+strconv.FormatInt(acc, 10), acc, full))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("member without Edit grant: %d, want 403", rec.Code)
	}
	if v := getIcon(); v != nil {
		t.Fatalf("403 still wrote icon %v", *v)
	}

	// Owner: 303, persisted.
	rec = httptest.NewRecorder()
	a.handleAccountEdit(rec, d30Req(t, ctx, om, "/accounts/"+strconv.FormatInt(acc, 10), acc, full))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("owner edit: %d, want 303; body: %s", rec.Code, rec.Body.String()[:min(len(rec.Body.String()), 300)])
	}
	if v := getIcon(); v == nil || *v != "lucide:coins" {
		t.Fatalf("owner icon = %v, want lucide:coins", v)
	}

	// Edit-all grantee: 303, persisted.
	other := url.Values{
		"name": {"Main Savings"}, "account_type": {"savings"},
		"balance_type": {"asset"}, "icon": {"lucide:wallet"},
	}
	rec = httptest.NewRecorder()
	a.handleAccountEdit(rec, d30Req(t, ctx, em, "/accounts/"+strconv.FormatInt(acc, 10), acc, other))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("edit-all grantee: %d, want 303", rec.Code)
	}
	if v := getIcon(); v == nil || *v != "lucide:wallet" {
		t.Fatalf("editor icon = %v, want lucide:wallet", v)
	}

	// A legacy la-* key (dropped from the registry by D75): rejected even
	// for the owner (form error, icon unchanged).
	bad := url.Values{
		"name": {"Main Savings"}, "account_type": {"savings"},
		"balance_type": {"asset"}, "icon": {"la-coins"},
	}
	rec = httptest.NewRecorder()
	a.handleAccountEdit(rec, d30Req(t, ctx, om, "/accounts/"+strconv.FormatInt(acc, 10), acc, bad))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Unknown icon.") {
		t.Fatalf("legacy la-* key: code %d, want 200 + 'Unknown icon.'", rec.Code)
	}
	if v := getIcon(); v == nil || *v != "lucide:wallet" {
		t.Fatalf("rejected key overwrote icon: %v", v)
	}
}

// TestD32SearchFilterShape pins the picker-search fix. In Alpine v3, a method
// called from a child element's directive binds this.$el to that child —
// here the search input, which sits INSIDE the modal — so descending from
// this.$el for the sibling .icon-modal returned null and pFilter threw on
// every keystroke (search silently dead). pFilter must climb UP from the
// calling element via closest, with a root-relative fallback and a null
// guard. End-to-end behaviour (type → grid filters → select → commit) is
// verified with a jsdom harness against the real vendored alpine.min.js.
func TestD32SearchFilterShape(t *testing.T) {
	layout, err := os.ReadFile(filepath.Join("templates", "layout.html"))
	if err != nil {
		t.Fatalf("read layout: %v", err)
	}
	l := string(layout)
	if !strings.Contains(l, `this.$el.closest('.icon-modal')`) {
		t.Fatal("pFilter must resolve the modal via closest('.icon-modal') from the calling element")
	}
	if !strings.Contains(l, `if (!modal) return;`) {
		t.Fatal("pFilter must guard against a missing modal")
	}
	if strings.Contains(l, `const modal = this.$el.querySelector('.icon-modal');`) {
		t.Fatal("pFilter must not descend from this.$el for the modal (Alpine binds $el to the calling element)")
	}

	catForm, err := os.ReadFile(filepath.Join("templates", "reference_category_form.html"))
	if err != nil {
		t.Fatalf("read category form: %v", err)
	}
	// Category "No icon" row: default la-tag glyph + "(use default)" text;
	// the data-label stays machine-stable so search still matches it.
	if !strings.Contains(string(catForm), `{{icon "lucide:tag"}}(use default)`) {
		t.Fatal("category 'No icon' row must show the default tag glyph + '(use default)'")
	}
	if !strings.Contains(string(catForm), `data-label="no icon (use default)"`) {
		t.Fatal("category 'No icon' row lost its data-label")
	}

	acctForm, err := os.ReadFile(filepath.Join("templates", "reference_account_form.html"))
	if err != nil {
		t.Fatalf("read account form: %v", err)
	}
	// Account row: like the category form, the "No icon" row keeps the default
	// tag glyph (re-keyed to Lucide in D75) + "No icon (use default)" text.
	if !strings.Contains(string(acctForm), `{{icon "lucide:tag"}}No icon (use default)`) {
		t.Fatal("account 'No icon' row lost its default tag glyph")
	}
}
