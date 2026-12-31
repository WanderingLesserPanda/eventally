package web

// D82e (2026-12-16): the mobile hybrid row, from the user's review of the
// shipped D82b mobile stack (name / total / buttons, category and country
// dropped):
//  1. The category comes back on mobile as a PILL: the picked icon tinted
//     with the category's own colour plus the name (the catIcon rendering
//     reused, so a category's identity looks identical everywhere). 8px
//     border radius (the category input box radius - the user corrected
//     the stadium shape as too circular); the chrome is a light wash of
//     the colour. A category with no icon/colour renders the default tag
//     glyph untinted; no category at all leaves the line empty (shape
//     holds).
//  2. The country comes back on its OWN line, above the bottom row, only
//     when set.
//  3. Bottom line: the "Archived" tag left (capital A, replacing the
//     lowercase "archived") + the action buttons right, bigger on mobile.
//  4. The country field placeholder reads "Malaysia" (the user wanted the
//     "MY" abbreviation gone).
// Desktop is untouched: the pill renders as a plain name (icon hidden, no
// chrome) and the tag stays beside the name.
//
// Data: the merchant query gains the default category's icon + colour
// (two COALESCE columns) so the pill can render them server-side.

import (
	"strings"
	"testing"
)

func TestD82eShape(t *testing.T) {
	tpl := readD82(t, "templates/reference_merchants.html")
	form := readD82(t, "templates/reference_merchant_form.html")
	css := readD82(t, "static/app.css")
	goSrc := readD82(t, "reference_merchants.go")

	// 1. The pill: markup + catIcon rendering + the colour carrier.
	for _, want := range []string{
		`class="merch-pill`,
		`{{catIcon .CatIcon .CatColour}}`,
		`class="mp-name">{{.Category}}</span>`,
		`style="--merch-catc:#{{.CatColour}}"`,
	} {
		if !strings.Contains(tpl, want) {
			t.Errorf("D82e: template missing %q", want)
		}
	}
	// The tint is class-gated: only categories WITH a colour carry the
	// tinted class + the --merch-catc carrier.
	if !strings.Contains(tpl, `{{if .CatColour}} tinted{{end}}`) {
		t.Errorf("D82e: the tinted class must be conditional on the colour")
	}

	// 2. The country: own line, dash hidden on mobile via :has.
	if !strings.Contains(tpl, `<td class="m-country">`) {
		t.Errorf("D82e: the country cell must keep its class")
	}
	if !strings.Contains(css, ".merchants td.m-country:has(> .m-dash) { display: none; }") {
		t.Errorf("D82e: an unset country must hide its line on mobile")
	}
	if !strings.Contains(css, ".merchants .m-dash { display: none; }") {
		t.Errorf("D82e: the dash marks must be hidden on mobile")
	}

	// 3. The bottom line: split tag + bigger buttons.
	if !strings.Contains(tpl, `<span class="tag m-arch-desktop">Archived</span>`) {
		t.Errorf("D82e: the desktop tag must render beside the name")
	}
	if !strings.Contains(tpl, `<span class="tag m-arch-mobile">Archived</span>`) {
		t.Errorf("D82e: the mobile tag must live in the action cell")
	}
	if strings.Contains(tpl, ">archived<") {
		t.Errorf("D82e: the lowercase 'archived' label must be gone (capital A)")
	}
	if !strings.Contains(tpl, `<span class="m-btns">`) {
		t.Errorf("D82e: the action buttons must share a cluster span (tag left, buttons right)")
	}
	if !strings.Contains(css, ".merchants .m-arch-mobile { display: none; }") {
		t.Errorf("D82e: the mobile tag must be hidden on desktop")
	}
	if !strings.Contains(css, ".merchants .m-arch-desktop { display: none; }") {
		t.Errorf("D82e: the desktop tag must be hidden on mobile")
	}
	if !strings.Contains(css, ".merchants .m-btns { display: flex; align-items: center; gap: 0.5rem; }") {
		t.Errorf("D82e: the button cluster must be a mobile flex row")
	}
	// The D82f-era mobile .btn sizing rule is gone: since the actions
	// became flat .btn-link text (ba15d11) the action cell renders no
	// .btn elements (the page's .btn buttons live in the confirm modal,
	// outside td.m-actions), so the rule matched nothing and was removed.
	// The flat action keeps the .btn-link family's own sizing (the 0.85rem
	// small class) on mobile.
	if strings.Contains(css, ".merchants td.m-actions .btn {") {
		t.Errorf("D82e: the dead mobile .btn sizing rule must stay gone (actions are .btn-link now)")
	}

	// The pill geometry: D89c user-review passes - the text matches the
	// columns' 15px; the 0.4rem vertical padding makes the pill's box
	// (~30px) fill the row's content area, which the action buttons
	// already force to ~32px, so the row height is unchanged.
	if !strings.Contains(css, ".merchants .merch-pill { display: inline-flex; align-items: center; gap: 0.375rem; max-width: 100%; min-width: 0; background: var(--card); border: 1px solid var(--line); border-radius: 6px; padding: 0.4rem 0.55rem 0.4rem 0.45rem; font-size: 15px; line-height: 1; }") {
		t.Errorf("D82e: the pill must be a 15px-text box with 0.4rem vertical padding and the hairline border (min-width 0 so it can shrink)")
	}
	if !strings.Contains(css, ".merchants .merch-pill.tinted { background: color-mix(in srgb, var(--merch-catc) 8%, var(--card)); border-color: color-mix(in srgb, var(--merch-catc) 35%, var(--card)); }") {
		t.Errorf("D82e: the tint must wash the pill's background and border with the category colour")
	}
	// D89c: the desktop pill shows the icon too - the chrome the mobile
	// block pinned below moved to the base rule, one styling source.
	if !strings.Contains(css, ".merchants .merch-pill svg { display: inline; flex: 0 0 auto; width: 14px; height: 14px; }") {
		t.Errorf("D82e: the pill's glyph must render on desktop (D89c superseded the desktop suppression)")
	}
	// The no-category line keeps its shape (the dash hides, the line holds).
	if !strings.Contains(css, ".merchants td.m-cat { flex: 1 1 100%; order: 2; display: flex; align-items: center; min-height: 2.1rem; min-width: 0; padding: 0.4rem 0.75rem 0; }") {
		t.Errorf("D82e: the category line must hold its height when empty (min-width 0 stops the nowrap pill from forcing the cell past the row)")
	}
	if !strings.Contains(css, ".merchants .m-nocat { display: none; }") {
		t.Errorf("D82e: the no-category dash must be hidden on mobile")
	}

	// 4. The placeholder.
	if !strings.Contains(form, `placeholder="Malaysia"`) {
		t.Errorf("D82e: the country placeholder must read Malaysia")
	}
	if strings.Contains(form, `placeholder="MY"`) {
		t.Errorf("D82e: the old MY placeholder must be gone")
	}

	// Data: the query carries the category's icon + colour.
	if !strings.Contains(goSrc, "COALESCE(c.icon, ''), COALESCE(c.colour, '')") {
		t.Errorf("D82e: the merchant query must select the category icon + colour")
	}
	if !strings.Contains(goSrc, "CatIcon   string") || !strings.Contains(goSrc, "CatColour string") {
		t.Errorf("D82e: the Merchant struct must carry CatIcon/CatColour")
	}
	if !strings.Contains(goSrc, "&m.CatIcon, &m.CatColour,") || !strings.Contains(goSrc, "&cur.CatIcon, &cur.CatColour,") {
		t.Errorf("D82e: both scans (list + edit) must read the new columns")
	}
}
