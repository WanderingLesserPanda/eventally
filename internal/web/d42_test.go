// D42 tests: the Categories-page feedback round (cats fb 01-05) and the
// colour picker P1 + per-household Saved tab (revised fb 06).
//
// Shape tests (no DB): picker template wiring, the archive-confirm modal
// replacing the browser confirm(), the class display labels, and the B1
// form fixes.
// DB-backed tests (skipped unless EVENTALLY_TEST_DSN is set, the
// recurring_gate2_test.go convention): saved_colour add/label/duplicate-
// moves-to-front/cap-25/clear/delete/household isolation, the subcategory
// parent-options class filter, and verifyParent.
package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/WanderingLesserPanda/eventally/internal/auth"
)

// --- shape tests ------------------------------------------------------------

// TestD42PickerWiring pins the P1 Custom tab + Saved tab in both form
// templates and the layout component: the vendored vanilla-colorful
// elements replace the hand-rolled hex row, the vendor scripts load as
// ES modules BEFORE the deferred Alpine script (custom elements register
// first), and no native <input type="color"> survives anywhere.
func TestD42PickerWiring(t *testing.T) {
	catForm := shapeRead(t, "templates/reference_category_form.html")
	acctForm := shapeRead(t, "templates/reference_account_form.html")
	layout := shapeRead(t, "templates/layout.html")

	for name, form := range map[string]string{"category": catForm, "account": acctForm} {
		for _, want := range []string{
			`<hex-color-picker`,
			`<hex-input prefixed`,
			`class="colour-bookmark"`,
			`class="colour-saved"`,
			`:title="'#' + s.colour"`, // D47 I4: hex hover, no visible text
			`No saved colours yet. Bookmark one from the Custom tab.`,
			`Clear all`,
		} {
			if !strings.Contains(form, want) {
				t.Errorf("%s form: missing %q", name, want)
			}
		}
		if strings.Contains(form, `type="color"`) {
			t.Errorf("%s form: the native <input type=\"color\"> must be gone (P1 replaces it)", name)
		}
		if !strings.Contains(form, `@click="cTab = 'saved'; cLoadSaved()"`) {
			t.Errorf("%s form: the Saved tab must load the household list on switch", name)
		}
		if strings.Contains(form, `class="saved-label"`) {
			t.Errorf("%s form: saved swatches must not render visible labels (D47 I4)", name)
		}
		// Pending semantics (user revision 2026-11-30): every tab edits the
		// PENDING value only; Confirm writes the hidden input. The popover
		// trigger is cToggle() (pending resets on open).
		if !strings.Contains(form, `@click="cToggle()"`) {
			t.Errorf("%s form: the pick-box trigger must use cToggle()", name)
		}
		// Swatch clicks select the pending value (cPick) - never apply and
		// never close on their own. (D46 B: the No-colour cPick('', '') cell
		// is gone, so the count is the single range-swatch source line.)
		if n := strings.Count(form, `@click="cPick(`); n != 1 {
			t.Errorf("%s form: the Predefined tab must select pending swatches via cPick (got %d)", name, n)
		}
		// Every tab carries its own Cancel/Confirm footer.
		if n := strings.Count(form, `@click="cConfirm()">`); n != 3 {
			t.Errorf("%s form: all three tabs must carry a Confirm button (got %d)", name, n)
		}
		if n := strings.Count(form, `@click="cCancel()">`); n != 3 {
			t.Errorf("%s form: all three tabs must carry a Cancel button (got %d)", name, n)
		}
		// Tab order: Predefined, Saved, Custom (user revision 2026-11-30
		// swapped Custom and Saved).
		iPre := strings.Index(form, `cTab = 'preset'`)
		iSav := strings.Index(form, `cTab = 'saved'; cLoadSaved()`)
		iCus := strings.Index(form, `cTab = 'custom'`)
		if iPre < 0 || iSav < 0 || iCus < 0 || iPre >= iSav || iSav >= iCus {
			t.Errorf("%s form: tab order must be Predefined, Saved, Custom (preset=%d saved=%d custom=%d)",
				name, iPre, iSav, iCus)
		}
		// Pending semantics: the Custom pane keeps edits in cHex; only
		// Confirm (cConfirm) writes the hidden input.
		if !strings.Contains(form, `:color="cHex || '#000000'" @color-changed="cOnPick($event)"`) {
			t.Errorf("%s form: the vendored picker must bridge colour changes into cHex", name)
		}
		// Right-click / long-press delete on saved swatches.
		if !strings.Contains(form, `@contextmenu.prevent="cDelSaved(s)"`) {
			t.Errorf("%s form: right-click delete on saved swatches missing", name)
		}
	}

	// The layout component: the three tabs and the Saved-tab machinery.
	for _, want := range []string{
		"cTab: 'preset'",
		"cSaved: []",
		"cLoadSaved()",
		"cSelSaved(s)",
		"cBookmark()",
		"cClearAsk",
		// User revision 2026-11-30: pending model for the swatch tabs.
		"cPick(hex, name)",
		"cToggle()",
		"cPendName",
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("layout.html colourPicker: missing %q", want)
		}
	}
	// Vendor module scripts, before the deferred Alpine script so the custom
	// elements are defined before first render.
	modPick := strings.Index(layout, `/static/vendor/vanilla-colorful/hex-color-picker.js`)
	modIn := strings.Index(layout, `/static/vendor/vanilla-colorful/hex-input.js`)
	alu := strings.Index(layout, `/static/alpine.min.js`)
	if modPick < 0 || modIn < 0 || alu < 0 {
		t.Fatalf("vendor module scripts / alpine script missing (pick=%d input=%d alpine=%d)", modPick, modIn, alu)
	}
	if !(modPick < alu && modIn < alu) {
		t.Error("vendor module scripts must load BEFORE the deferred Alpine script")
	}

	// The vendor tree is committed in-tree, unmodified, pinned, with the
	// MIT licence alongside.
	if ver := shapeRead(t, "static/vendor/vanilla-colorful/VERSION"); !strings.Contains(ver, "0.7.2") {
		t.Error("VERSION note must pin vanilla-colorful v0.7.2")
	}
	if lic := shapeRead(t, "static/vendor/vanilla-colorful/LICENSE"); !strings.Contains(lic, "MIT") {
		t.Error("the MIT licence must sit alongside the vendored sources")
	}
	for _, f := range []string{
		"hex-color-picker.js",
		"hex-input.js",
		"lib/entrypoints/hex.js",
		"lib/entrypoints/hex-input.js",
		"lib/components/color-picker.js",
		"lib/styles/saturation.js",
		"lib/styles/hue.js",
	} {
		shapeRead(t, "static/vendor/vanilla-colorful/"+f) // fatals if missing
	}
}

// TestD42PickerCloseGuards pins the D42 fix for the "picker closes while
// selecting" report (2026-11-30): two separate close paths fired mid-
// selection. (1) The category form's Colour field was a <label> wrapping
// the popover; the label's activation behaviour forwarded the drag-release
// click (which fires on the non-interactive vanilla-colorful host) to the
// trigger button and toggled the popover shut - the field is now a <div>,
// as the account form already was. (2) A bare Enter in the hex field
// triggered the form's implicit submission - the browser clicked the Create
// button, whose click landed outside the field and closed the popover via
// @click.outside (and would have submitted a filled form) - the hex input
// now swallows Enter.
func TestD42PickerCloseGuards(t *testing.T) {
	catForm := shapeRead(t, "templates/reference_category_form.html")
	acctForm := shapeRead(t, "templates/reference_account_form.html")

	// The Colour picker field must not be a <label>: a label wraps the whole
	// popover and forwards the click on the non-interactive picker host to
	// the trigger button. The Icon half stays a <label> (it has no popover).
	if strings.Contains(catForm, `<label class="pick-field" x-cloak`) {
		t.Error("category form: the Colour pick-field must not be a <label> (label activation closed the popover on drag release)")
	}
	if !strings.Contains(catForm, `<div class="pick-field" x-cloak @click.outside=`) {
		t.Error("category form: the Colour pick-field must be the <div> wrapper carrying @click.outside")
	}
	if got := strings.Count(catForm, `<label class="pick-field">`); got != 1 {
		t.Errorf("category form: exactly the Icon half should stay a <label class=\"pick-field\"> (count %d, want 1)", got)
	}

	// Enter in the hex field is swallowed in both forms.
	for name, form := range map[string]string{"category": catForm, "account": acctForm} {
		if !strings.Contains(form, `class="colour-hexfield" spellcheck="false" aria-label="Hex colour" @keydown.enter.prevent>`) {
			t.Errorf("%s form: the hex input must swallow Enter (@keydown.enter.prevent)", name)
		}
	}
}

// TestD42ArchiveConfirm pins fb 05 (item 17): both archive paths ask through
// the app's own modal (the .hh-modal pattern), with the dynamic body, Cancel
// + danger-filled Archive, and no browser confirm() left in the Categories
// flow (comment references to the retired mechanism are allowed).
func TestD42ArchiveConfirm(t *testing.T) {
	page := shapeRead(t, "templates/reference_categories.html")
	layout := shapeRead(t, "templates/layout.html")

	for _, want := range []string{
		`class="hh-modal cat-arch-modal"`,
		// D87 (2026-12-17): the heading + aria-label are bound (archTitle())
		// because the modal now gates unarchive as well - the static
		// 'Archive category?' markup is gone (pinned in d87_test.go).
		`x-bind:aria-label="archTitle()"`,
		`x-text="archTitle()"`,
		`x-text="archBody()"`,
		`cat-arch-confirm`,
		`@click="doArchive()"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("reference_categories.html: missing %q", want)
		}
	}
	// The modal sits in the page (shared by both archive paths) and is
	// dismissed on backdrop click.
	if !strings.Contains(page, `x-show="archConfirm"`) || !strings.Contains(page, `@click.self="cancelArchive()"`) {
		t.Error("archive modal: must be Alpine-state driven (archConfirm) with backdrop dismissal")
	}
	for _, want := range []string{
		"archConfirm: null",
		"archBody()",
		"askArchive(id, name, fromModal)",
		"cancelArchive()",
		"doArchive()",
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("layout.html catsPage: missing %q", want)
		}
	}
	// BOTH call sites route through askArchive (sub-table row + modal
	// footer); the browser confirm() is gone from the flow.
	if n := strings.Count(layout, "this.askArchive(id, name,"); n != 2 {
		t.Errorf("both archive call sites must route through this.askArchive (found %d, want 2)", n)
	}
	if noLiveConfirm(t, "templates/layout.html", "templates/reference_categories.html") {
		t.Error("a live confirm( call remains in the Categories flow (only comment references are allowed)")
	}
	// The danger styling lives on the Archive button.
	if !hasRule(shapeRead(t, "static/app.css"), ".cat-arch-confirm", "var(--danger)") {
		t.Error("app.css: .cat-arch-confirm must use the --danger token")
	}
}

// noLiveConfirm reports whether a line containing "confirm(" survives after
// comment lines are excluded: HTML comment blocks (<!-- -->) and JS
// comment lines (// ... and * ...). The shipped templates document the
// retired browser confirm() in comments; this pins that no live call
// remains.
func noLiveConfirm(t *testing.T, rels ...string) bool {
	t.Helper()
	for _, rel := range rels {
		src := shapeRead(t, rel)
		inHTML := false
		for i, line := range strings.Split(src, "\n") {
			if inHTML {
				if strings.Contains(line, "-->") {
					inHTML = false
				}
				continue
			}
			if strings.Contains(line, "<!--") {
				if !strings.Contains(line, "-->") {
					inHTML = true
				}
				continue
			}
			trimmed := strings.TrimLeft(line, " \t")
			if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "*") {
				continue
			}
			if strings.Contains(line, "confirm(") {
				t.Logf("%s:%d: %s", rel, i+1, trimmed)
				return true
			}
		}
	}
	return false
}

// TestD42ClassLabel pins fb 04 (item 4): the stored lowercase class values
// render with the tab naming (title case, plural) via one mapping.
func TestD42ClassLabel(t *testing.T) {
	for in, want := range map[string]string{
		"expense":  "Expenses",
		"income":   "Income",
		"transfer": "Transfers",
	} {
		if got := classLabel(in); got != want {
			t.Errorf("classLabel(%q) = %q, want %q", in, got, want)
		}
	}
	if got := classLabel("weird"); got != "weird" {
		t.Errorf("classLabel(unknown) = %q, want the value itself", got)
	}
	// The form renders the labels through the mapping (option text + the
	// subcategory read-only indication), never the raw stored values.
	form := shapeRead(t, "templates/reference_category_form.html")
	if !strings.Contains(form, `{{classLabel .}}`) {
		t.Error("category form: class options must render through classLabel")
	}
	if strings.Contains(form, `>income<`) || strings.Contains(form, `>expense<`) {
		t.Error("category form: raw lowercase class text must not render (tab naming only)")
	}
}

// TestD42FormB1 pins the fb 01/02/04 form fixes in the category template:
// the subcategory modal's Parent Category + read-only Category Class,
// the renamed labels, the modal titles, and the B1 CSS geometry.
func TestD42FormB1(t *testing.T) {
	form := shapeRead(t, "templates/reference_category_form.html")

	// Renames (item 10/11) and the dropped hint (item 9).
	if !strings.Contains(form, "Parent Category") {
		t.Error("Parent field must be labelled Parent Category")
	}
	if strings.Contains(form, "(optional, one level)") {
		t.Error("the '(optional, one level)' hint must be gone")
	}
	if !strings.Contains(form, "Category Class") {
		t.Error("Class field must be labelled Category Class")
	}
	// Subcategory modals: read-only class indication, not a <select>.
	// (D46 A1: the muted read-only sub-text is gone - the user reads the
	// locked box as reference by interaction, no caption needed.)
	if strings.Contains(form, "read-only · shown for reference only") {
		t.Error("D46 A1: the muted read-only sub-text must be gone")
	}
	// Modal titles per board.
	for _, want := range []string{"Add Subcategory", "Edit Subcategory", "Add Category"} {
		if !strings.Contains(form, want) {
			t.Errorf("modal title %q missing", want)
		}
	}
	// B1 CSS geometry: the wider subcategory modal, the ~20px terracotta
	// checkboxes, the enlarged pick glyphs.
	css := shapeRead(t, "static/app.css")
	if !hasRule(css, ".cat-form-modal-sub", "max-width") {
		t.Error("app.css: the wider subcategory modal rule (.cat-form-modal-sub) missing")
	}
	if !hasRule(css, ".cat-form .checkline input[type=checkbox]", "1.25rem") {
		t.Error("app.css: the ~20px checkbox rule missing")
	}
	if !hasRule(css, ".cat-form .pick-chip", "font-size: 1.5rem") {
		t.Error("app.css: the ~24px pick glyph rule missing")
	}
}

// TestD42DividerFollow pins D42 B2 r2: the Categories window is a flex column
// and .cat-body takes the remaining height, so the vertical divider runs down
// to the window's bottom padding edge (1rem above the white edge - the same
// inset logic as the horizontal rule under the toolbar), not 0px.
func TestD42DividerFollow(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	if !hasRule(css, ".container-bleed .cats", "display: flex") {
		t.Error("app.css: .container-bleed .cats must be a flex column")
	}
	if !hasRule(css, ".container-bleed .cats", "flex-direction: column") {
		t.Error("app.css: .container-bleed .cats must be a flex column")
	}
	if !hasRule(css, ".container-bleed .cat-body", "flex: 1 1 auto") {
		t.Error("app.css: .container-bleed .cat-body must fill the window height")
	}
}

// --- DB-backed tests ---------------------------------------------------------

// d42Saved posts a saved-colour request straight to the handler (via
// d30Req, so the chi route context is seeded for the delete path) and
// returns the status plus the decoded JSON body (nil when the body is
// not JSON - the plain-text error paths).
func d42Saved(t *testing.T, a *App, sess *auth.Session, handler http.HandlerFunc, path string, id int64, form url.Values) (int, map[string]any) {
	t.Helper()
	r := d30Req(t, context.Background(), sess, path, id, form)
	if id > 0 {
		// Mirror what chi v5.5 does while routing (mux.go): the real
		// router populates net/http path values, which the handler reads
		// via r.PathValue.
		r.SetPathValue("id", fmt.Sprintf("%d", id))
	}
	rec := httptest.NewRecorder()
	handler(rec, r)
	var j map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &j); err != nil {
		return rec.Code, nil
	}
	return rec.Code, j
}

// d42SavedList returns the household's saved colours in list order.
func d42SavedList(t *testing.T, a *App, sess *auth.Session) []map[string]any {
	t.Helper()
	_, j := d42Saved(t, a, sess, a.handleSavedColourList, "/settings/categories/saved_colours", 0, nil)
	raw, _ := j["colours"].([]any)
	out := make([]map[string]any, 0, len(raw))
	for _, e := range raw {
		out = append(out, e.(map[string]any))
	}
	return out
}

func TestD42SavedColours(t *testing.T) {
	a, pool := d30App(t)
	hh1 := d30Household(t, pool, "D42 Saved A")
	hh2 := d30Household(t, pool, "D42 Saved B")
	u1 := d30User(t, pool, hh1, "d42savea", "")
	d30Membership(t, pool, u1, hh1, "owner")
	u2 := d30User(t, pool, hh2, "d42saveb", "")
	d30Membership(t, pool, u2, hh2, "owner")
	s1 := &auth.Session{ID: "d42a", Household: hh1, UserID: u1}
	s2 := &auth.Session{ID: "d42b", Household: hh2, UserID: u2}

	// add: preset hex stores with the preset name as label. The client
	// sends the # value it holds; the server normalises it.
	code, j := d42Saved(t, a, s1, a.handleSavedColourAdd, "/settings/categories/saved_colours", 0,
		url.Values{"colour": {"#b84810"}})
	if code != http.StatusOK {
		t.Fatalf("add preset: status %d body %v", code, j)
	}
	if j["label"] != "Terracotta" {
		t.Fatalf("add preset: label %v, want the preset name Terracotta", j["label"])
	}
	if j["colour"] != "b84810" {
		t.Fatalf("add preset: stored colour %v, want 6-hex without #", j["colour"])
	}

	// add: a custom hex stores with the hex itself as label.
	code, j = d42Saved(t, a, s1, a.handleSavedColourAdd, "/settings/categories/saved_colours", 0,
		url.Values{"colour": {"#112233"}})
	if code != http.StatusOK || j["label"] != "112233" {
		t.Fatalf("add custom: code %d label %v, want the hex as label", code, j["label"])
	}

	// invalid values are refused without a write.
	for _, bad := range []string{"zzzzzz", "#12345", "12345678", "GGHHII", "12 34"} {
		code, _ = d42Saved(t, a, s1, a.handleSavedColourAdd, "/settings/categories/saved_colours", 0,
			url.Values{"colour": {bad}})
		if code != http.StatusBadRequest {
			t.Errorf("add %q: status %d, want 400", bad, code)
		}
	}
	if n := d30Int(t, pool, `SELECT count(*) FROM saved_colour WHERE household_id = $1`, hh1); n != 2 {
		t.Fatalf("after invalid adds: rows = %d, want 2 (no writes)", n)
	}

	// duplicate re-save moves the entry to the front (most-recent first,
	// upsert - no duplicate row).
	d42Saved(t, a, s1, a.handleSavedColourAdd, "/settings/categories/saved_colours", 0, url.Values{"colour": {"112233"}})
	time.Sleep(2 * time.Millisecond) // let the created_at refresh strictly order the rows
	list := d42SavedList(t, a, s1)
	if len(list) != 2 || list[0]["colour"] != "112233" || list[1]["colour"] != "b84810" {
		t.Fatalf("duplicate re-save: order %v, want 112233 then b84810", list)
	}
	if n := d30Int(t, pool, `SELECT count(*) FROM saved_colour WHERE household_id = $1`, hh1); n != 2 {
		t.Fatalf("duplicate re-save: rows = %d, want 2", n)
	}

	// household isolation: hh2 sees nothing of hh1's list...
	if list := d42SavedList(t, a, s2); len(list) != 0 {
		t.Fatalf("household isolation: hh2 list = %v, want empty", list)
	}
	// ...and cannot delete hh1's swatch by id.
	foreignID := d30Int(t, pool,
		`SELECT id FROM saved_colour WHERE household_id = $1 AND colour = '112233'`, hh1)
	code, _ = d42Saved(t, a, s2, a.handleSavedColourDelete, "/settings/categories/saved_colours/"+d42It(foreignID)+"/delete", foreignID, nil)
	if code != http.StatusNotFound {
		t.Fatalf("cross-household delete: status %d, want 404", code)
	}

	// cap: fill to 25, the 26th is refused with the cap error, list
	// unchanged (no silent eviction).
	i := 0
	for d30Int(t, pool, `SELECT count(*) FROM saved_colour WHERE household_id = $1`, hh1) < savedColourCap {
		code, _ = d42Saved(t, a, s1, a.handleSavedColourAdd, "/settings/categories/saved_colours", 0,
			url.Values{"colour": {fmt.Sprintf("%06x", 0x100000+i)}})
		if code != http.StatusOK {
			t.Fatalf("cap fill %d: status %d", i, code)
		}
		i++
	}
	code, j = d42Saved(t, a, s1, a.handleSavedColourAdd, "/settings/categories/saved_colours", 0,
		url.Values{"colour": {"deadbe"}})
	if code != http.StatusConflict || j["error"] != "cap" {
		t.Fatalf("26th add: code %d body %v, want 409 {\"error\":\"cap\"}", code, j)
	}
	if n := len(d42SavedList(t, a, s1)); n != savedColourCap {
		t.Fatalf("at cap: list = %d, want %d", n, savedColourCap)
	}

	// delete one (own household): the row goes, the rest stay.
	code, _ = d42Saved(t, a, s1, a.handleSavedColourDelete, "/settings/categories/saved_colours/"+d42It(foreignID)+"/delete", foreignID, nil)
	if code != http.StatusOK {
		t.Fatalf("delete own: status %d", code)
	}
	if n := d30Int(t, pool, `SELECT count(*) FROM saved_colour WHERE household_id = $1`, hh1); n != savedColourCap-1 {
		t.Fatalf("after delete: rows = %d, want %d", n, savedColourCap-1)
	}
	// deleting the same id again is a 404 (no double delete).
	code, _ = d42Saved(t, a, s1, a.handleSavedColourDelete, "/settings/categories/saved_colours/"+d42It(foreignID)+"/delete", foreignID, nil)
	if code != http.StatusNotFound {
		t.Fatalf("second delete: status %d, want 404", code)
	}
	// a non-numeric id is a 400, not a 500.
	code, _ = d42Saved(t, a, s1, a.handleSavedColourDelete, "/settings/categories/saved_colours/notanid/delete", 0, nil)
	if code != http.StatusBadRequest {
		t.Fatalf("bad id: status %d, want 400", code)
	}

	// clear all: empties only this household.
	code, _ = d42Saved(t, a, s1, a.handleSavedColourClear, "/settings/categories/saved_colours/clear", 0, nil)
	if code != http.StatusOK {
		t.Fatalf("clear: status %d", code)
	}
	if n := len(d42SavedList(t, a, s1)); n != 0 {
		t.Fatalf("after clear: hh1 list = %d, want 0", n)
	}
	if n := d30Int(t, pool, `SELECT count(*) FROM saved_colour WHERE household_id = $1`, hh2); n != 0 {
		t.Fatalf("clear leaked across households: hh2 rows = %d", n)
	}
}

func d42It(n int64) string {
	return fmt.Sprintf("%d", n)
}

// TestD42ParentOptionsClassFilter pins fb 01 (item 14): the subcategory
// form's Parent Category select lists only same-class parents, and
// verifyParent refuses a cross-class parent on submit.
func TestD42ParentOptionsClassFilter(t *testing.T) {
	a, pool := d30App(t)
	ctx := context.Background()
	hh := d30Household(t, pool, "D42 Parents")
	u := d30User(t, pool, hh, "d42parent", "")
	d30Membership(t, pool, u, hh, "owner")

	cat := func(name, class string) int64 {
		t.Helper()
		var id int64
		err := pool.QueryRow(ctx,
			`INSERT INTO category (household_id, name, transaction_class) VALUES ($1,$2,$3) RETURNING id`,
			hh, name, class).Scan(&id)
		if err != nil {
			t.Fatalf("category %q: %v", name, err)
		}
		return id
	}
	expA := cat("Exp A", "expense")
	expB := cat("Exp B", "expense")
	incA := cat("Inc A", "income")
	cat("Trf A", "transfer")

	// no filter (top-level form): every top-level category.
	if all := a.categoryParentOptions(ctx, hh, 0, ""); len(all) != 4 {
		t.Fatalf("unfiltered options = %d, want 4 (all top-level)", len(all))
	}
	// expense filter (subcategory form): same class only.
	exp := a.categoryParentOptions(ctx, hh, 0, "expense")
	if len(exp) != 2 {
		t.Fatalf("expense-filtered options = %d, want 2 (same class only)", len(exp))
	}
	names := map[string]bool{}
	for _, c := range exp {
		names[c.Name] = true
	}
	if !names["Exp A"] || !names["Exp B"] || names["Inc A"] || names["Trf A"] {
		t.Fatalf("expense-filtered names = %v, want exactly the expense tops", names)
	}
	// excludeID drops the row itself (the edit form).
	one := a.categoryParentOptions(ctx, hh, expA, "expense")
	if len(one) != 1 || one[0].ID != expB {
		t.Fatalf("excluded options = %v, want just Exp B", one)
	}

	// verifyParent: a subcategory may only sit under a same-class parent.
	if msg := a.verifyParent(ctx, hh, incA, "expense"); msg == "" {
		t.Error("verifyParent: an income parent under an expense subcategory must be refused")
	}
	if msg := a.verifyParent(ctx, hh, expB, "expense"); msg != "" {
		t.Errorf("verifyParent: same-class parent refused: %q", msg)
	}
	if msg := a.verifyParent(ctx, hh, expA, ""); msg != "" {
		t.Errorf("verifyParent: top-level form (no filter) must accept: %q", msg)
	}
	_ = expA
}
