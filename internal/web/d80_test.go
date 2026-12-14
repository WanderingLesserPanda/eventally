package web

import (
	"strings"
	"testing"
)

// D80 (2026-12-14, user-approved wave) shape pins. The wave ships five
// user-approved changes:
//
// 1. Categories: the "+ Add Category" button moves from the card toolbar
//    to the page header row (mockup A, desktop + mobile). The card toolbar
//    becomes a pure filter row (class tabs + contextual Save Sort). The
//    header slot (.pane-head-action) is data-driven so the queued Accounts
//    "New account" follow-up reuses the same pattern.
// 2. The fullwidth plus U+FF0B becomes the pinned lucide:plus sprite glyph
//    in all three add buttons (font-independent; stroke=currentColor
//    inherits the button/link colour). The user-approved "＋ New
//    household" fullwidth convention (2026-12-12) is untouched.
// 3. App-bar cluster gap 0.5rem -> 0.4rem at every width; the desktop
//    .m-bar right padding grows 1rem -> 1.25rem (the tightened A/B the
//    user saw).
// 4. Mobile bar (<=760px): the wordmark is HIDDEN (supersedes D78a's
//    1.5rem mobile wordmark; desktop keeps 1.5rem) and the book toggle
//    moves to the left edge (order: -1). No brand line is added to the
//    drawer (user decision) - the mascot slot stays the mobile brand
//    anchor. Hiding the wordmark removes the bar overflow that clipped
//    the avatar's right padding.
// 5. The catsPage Alpine scope root moves from .cats to .mainpane (via the
//    MainPaneXData field) so the header button shares the catsPage scope;
//    the component already resolves everything by document id.

func TestD80HeaderActionSlot(t *testing.T) {
	layout := shapeRead(t, "templates/layout.html")
	tpl := shapeRead(t, "templates/reference_categories.html")
	got := shapeRead(t, "reference_categories.go")

	// The slot: rendered in the header row only when the page supplies
	// rendered action HTML, right-pinned.
	if !strings.Contains(layout, `{{if .HeadActionHTML}}<div class="pane-head-action">{{.HeadActionHTML}}</div>{{end}}`) {
		t.Errorf("D80: layout.html missing the .pane-head-action slot")
	}
	// The page executes its headActionCategory block (constant-name limit
	// of the {{template}} action) and supplies the Alpine scope expression.
	for _, want := range []string{`ExecuteTemplate(&headAction, "headActionCategory", data)`, `"HeadActionHTML"`, `"MainPaneXData": "catsPage()"`} {
		if !strings.Contains(got, want) {
			t.Errorf("D80: reference_categories.go missing %s", want)
		}
	}
	// The Alpine scope root moves to .mainpane (layout) via the field...
	if !strings.Contains(layout, `x-data="{{.MainPaneXData}}"`) {
		t.Errorf("D80: layout.html .mainpane missing the page-supplied x-data attribute")
	}
	// ...so it is no longer on the .cats root (the header button would be
	// outside the catsPage scope - openForm() would be undefined).
	if strings.Contains(tpl, `x-data="catsPage()"`) {
		t.Errorf("D80: x-data=\"catsPage()\" is still on .cats - the header button must share the catsPage scope via .mainpane")
	}
	// The button markup moves into the page's headActionCategory block
	// (the name is page-specific - the Accounts page owns
	// headActionAccount; two pages cannot define the same template name).
	if !strings.Contains(tpl, `{{define "headActionCategory"}}`) {
		t.Errorf("D80: reference_categories.html missing the headActionCategory block")
	}
	// ...and is gone from the card toolbar (the actions group keeps only
	// the contextual Save Sort button, class "btn").
	if i := strings.Index(tpl, "cat-toolbar-actions"); i < 0 {
		t.Errorf("D80: the cat-toolbar-actions group is missing (Save Sort stays in the toolbar)")
	} else {
		seg := tpl[i:min(i+400, len(tpl))]
		if strings.Contains(seg, "btn-primary") || strings.Contains(seg, "Add Category") {
			t.Errorf("D80: the Add Category button is still in the card toolbar (it belongs in the header row)")
		}
	}
}

func TestD80PlusGlyph(t *testing.T) {
	cats := shapeRead(t, "templates/reference_categories.html")
	acct := shapeRead(t, "templates/reference_accounts.html")
	layout := shapeRead(t, "templates/layout.html")
	css := shapeRead(t, "static/app.css")

	// All three add buttons take the sprite plus; no fullwidth plus remains
	// in either page template.
	for _, want := range []string{`lucide.svg#plus`, `<span>Add Category</span>`, `<span>Add Subcategory</span>`} {
		if !strings.Contains(cats, want) {
			t.Errorf("D80: reference_categories.html missing %q", want)
		}
	}
	if strings.Contains(cats, "＋") {
		t.Errorf("D80: a fullwidth plus (U+FF0B) is still in the Categories templates")
	}
	if !strings.Contains(acct, `lucide.svg#plus`) || !strings.Contains(acct, `<span>New Account</span>`) {
		t.Errorf("D80: the New Account button must take the sprite plus (D80a: capitalised label, header row)")
	}
	if strings.Contains(acct, "＋") {
		t.Errorf("D80: a fullwidth plus (U+FF0B) is still in the Accounts template")
	}
	// The user-approved "＋ New household" convention (2026-12-12) stays.
	if !strings.Contains(layout, "＋ New household") {
		t.Errorf("D80: the fullwidth '＋ New household' button must keep its glyph (user-approved convention)")
	}
	// 16px sprite plus with a right margin for the icon/label gap, scoped to
	// the three add surfaces only.
	if !hasRule(css, ".pane-head-action .btn-primary .ic, .cat-add-sub .ic, .acct-new .ic", "margin-right: 0.35rem") {
		t.Errorf("D80: missing the add-button plus-icon gap rule")
	}
}

func TestD80BarGeometry(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// Cluster gap tightened at every width (8px -> 6.4px).
	if !hasRule(css, ".m-cluster", "gap: 0.4rem") {
		t.Errorf("D80: .m-cluster must tighten to a 0.4rem gap")
	}
	// Desktop bar: right padding grows 1rem -> 1.25rem (left stays 1rem).
	// .m-bar is a multi-line rule, so pin the declaration directly.
	if !strings.Contains(css, "padding-right: 1.25rem") {
		t.Errorf("D80: the desktop .m-bar right padding must grow to 1.25rem")
	}
	// Mobile (<=760px): the wordmark is hidden (the bar overflow it caused
	// clipped the avatar's right padding) and the book toggle moves to the
	// left edge (same side as the drawer it opens).
	if !hasRule(css, ".m-wordmark", "display: none") {
		t.Errorf("D80: the mobile bar wordmark must be hidden (<=760px)")
	}
	if !hasRule(css, ".m-book", "order: -1") {
		t.Errorf("D80: the mobile book toggle must move to the left edge (order: -1)")
	}
	// The header action slot: right-pinned, top-aligned (the subtitle may
	// wrap under the title on mobile; the button stays on the title line).
	if !strings.Contains(css, ".pane-head-action { margin-left: auto; align-self: flex-start; display: flex; align-items: center; }") {
		t.Errorf("D80: missing the .pane-head-action slot rule")
	}
	// Mobile button keeps the compact D63b metrics + nowrap (the label must
	// stay one line; the title block takes the slack). The desktop header
	// button uses the standard .btn-primary sizing.
	if !hasRule(css, ".pane-head-action .btn-primary", "padding: 0.45rem 0.85rem; font-size: 0.9rem; white-space: nowrap") {
		t.Errorf("D80: the mobile header button must keep the compact D63b metrics (nowrap)")
	}
	// The toolbar-scoped sizing is gone with the button (the toolbar keeps
	// no .btn-primary).
	if strings.Contains(css, ".cat-toolbar-actions .btn-primary") {
		t.Errorf("D80: the .cat-toolbar-actions .btn-primary rule must be gone (the button moved to the header row)")
	}
}

func TestD80InkNudgeRepinned(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	tpl := shapeRead(t, "templates/reference_categories.html")

	// D63c's -1px ink nudge follows the button to the header slot (same
	// selector shape: the label span only).
	if !hasRule(css, ".cat-tab > span, .pane-head-action .btn-primary > span", "position: relative; top: -1px") {
		t.Errorf("D80: the D63c ink nudge must re-pin to the header button's label span")
	}
	// The label span (nudge target) now wraps icon + text; the fullwidth
	// plus is gone from it.
	if !strings.Contains(tpl, `<span>Add Category</span>`) {
		t.Errorf("D80: the Add Category label must stay a span (ink nudge target)")
	}
	if strings.Contains(tpl, "＋ Add Category") {
		t.Errorf("D80: the fullwidth plus must be gone from the Add Category label")
	}
}
