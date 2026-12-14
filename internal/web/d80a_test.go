// D80a (2026-12-14, user green-lit: "Go ahead with the '+New Account'
// button, capitalise the 'A' for the Account.") The queued D80 follow-up:
// the Accounts "+ New account" button moves from the .acct-hero stat row
// to the page header row via the same .pane-head-action slot D80 shipped
// for Categories - desktop and mobile. It is a plain link
// (href="/accounts/new"), so no Alpine scope is needed (no
// MainPaneXData). The label capitalises the A: "New Account".
//
// Mechanism notes:
//   - html/template's {{template}} action only takes a CONSTANT name, so
//     the handler executes the page's block into a buffer and passes the
//     rendered HTML to the layout as data["HeadActionHTML"] (the D80
//     mechanism).
//   - The block name is page-specific (headActionAccount): two pages
//     cannot define the same template name in the shared parse set
//     (redefinition error), so each page keeps its own block.
//
// Pins: the header button (sprite plus + capitalised label, in a
// headActionAccount define, executed by the handler), the hero row
// reduced to three stat cards (no button column desktop, no full-width
// button row mobile), and the D64/D80 pins re-pinned below.
package web

import (
	"strings"
	"testing"
)

func TestD80aHeaderButton(t *testing.T) {
	html := shapeRead(t, "templates/reference_accounts.html")

	// The button lives in a page-specific define, executed by the handler.
	if !strings.Contains(html, `{{define "headActionAccount"}}`) {
		t.Errorf("D80a: reference_accounts.html missing the headActionAccount define")
	}
	// Header markup: sprite plus + label in the ink-nudge outer span
	// (the D80/D63c structure), plain link.
	if !strings.Contains(html, `href="/accounts/new"><span><svg`) {
		t.Errorf("D80a: the header New Account button (sprite plus, ink-nudge span) is missing from the define")
	}
	// The old hero-row button (svg directly under the anchor) is gone.
	if strings.Contains(html, `href="/accounts/new"><svg`) {
		t.Errorf("D80a: the old .acct-hero row button (pre-D80a markup) is still present")
	}
	// Label capitalised (user instruction); the lowercase form is gone.
	if !strings.Contains(html, `<span>New Account</span>`) {
		t.Errorf("D80a: the button label must be the capitalised \"New Account\"")
	}
	if strings.Contains(html, `<span>New account</span>`) {
		t.Errorf("D80a: the lowercase \"New account\" label must be gone")
	}
	// The empty state keeps its own CTA (different label, untouched).
	if !strings.Contains(html, `Add your first account`) {
		t.Errorf("D80a: the empty-state \"Add your first account\" CTA must stay")
	}

	// Handler: execute the page's block and hand the HTML to the layout.
	got := shapeRead(t, "reference_accounts.go")
	for _, want := range []string{`ExecuteTemplate(&headAction, "headActionAccount", data)`, `"HeadActionHTML"`} {
		if !strings.Contains(got, want) {
			t.Errorf("D80a: reference_accounts.go missing %s", want)
		}
	}
}

func TestD80aHeroThreeCards(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// Desktop hero: three equal stat cards, no button column. .acct-hero
	// is a multi-line rule, so pin the declaration directly.
	if !strings.Contains(css, "grid-template-columns: 1fr 1fr 1fr; gap: 0.875rem; margin-bottom: 1.4rem;") {
		t.Errorf("D80a: .acct-hero must be three equal 1fr stat cards (the button column is gone)")
	}
	if strings.Contains(css, "1fr 1fr 1fr auto") {
		t.Errorf("D80a: the old four-column hero grid (stat cards + button) is still present")
	}
	// The hero-scoped centreing of the button is gone with the button.
	if strings.Contains(css, ".acct-new { align-self: center; }") {
		t.Errorf("D80a: the hero-row .acct-new align-self rule must be removed (the button left the hero)")
	}
	// Mobile: the full-width button row below the stat container is gone.
	if strings.Contains(css, "grid-column: 1 / -1; width: 100%; justify-self: stretch;") {
		t.Errorf("D80a: the mobile full-width hero button rule must be removed (the button left the hero)")
	}
	// What stays: the icon margin (the header button keeps the acct-new
	// class) and the shared compact mobile metrics on the header button
	// (it is a .btn-primary inside .pane-head-action, the D80 rule).
	if !hasRule(css, ".pane-head-action .btn-primary .ic, .cat-add-sub .ic, .acct-new .ic", "margin-right: 0.35rem") {
		t.Errorf("D80a: the .acct-new icon margin rule must stay (the header button keeps the class)")
	}
	if !hasRule(css, ".pane-head-action .btn-primary", "padding: 0.45rem 0.85rem; font-size: 0.9rem; white-space: nowrap") {
		t.Errorf("D80a: the mobile header button must keep the D80 compact metrics (the Accounts button is a .btn-primary in the slot)")
	}
}

func TestD80aRepinD64(t *testing.T) {
	// D64 pins that described the button-in-hero layout are re-pinned to
	// the D80a three-card hero (the window/bleed/cap pins are untouched).
	css := shapeRead(t, "static/app.css")
	if !strings.Contains(css, "grid-template-columns: 1fr 1fr 1fr; gap: 0.875rem; margin-bottom: 1.4rem;") {
		t.Errorf("D80a (D64 re-pin): .acct-hero must be three equal 1fr cards with the 14px gap")
	}
	if strings.Contains(css, "1.4fr 1fr 1fr auto") {
		t.Errorf("D80a (D64 re-pin): the old dark-hero grid must stay gone")
	}
}
