// D38 tests: the Categories page full-bleed + UI feedback round (goal doc
// 2026-11-27_D38-categories-full-bleed-goal.md; decisions-quickref D38).
// The mock-up (Penpot board "Categories - full page fill (to-be)", v4)
// settled: (1) the Categories window fills the Settings content pane
// (Categories only); (2) the subtitle moves out of the card into the pane
// header; (3) active tab radius 5px; (4) the selected row highlight is flat
// and runs all the way to the vertical divider (zero gap, never covering
// the line - the round-2 "consistent width" reversal was itself a reaction
// to the collapsed-divider bug and was retracted in round 3, which pinned
// the divider first); (5) the footer reads
// "Eventally - v<version>" with a version constant (v0.1); (6) empty-value
// placeholders are hyphens, not em dashes (Categories page only).
// Feedback round 2 (user screenshot, 2026-11-27): the divider must never
// collapse (pinned flex item), the left pane width is capped for large
// monitors, and the subtitle sits close to the window.
// Feedback round 3 (user screenshot, 2026-11-27): the selected-row
// highlight extension to the divider is restored (ground-truth reference
// shows 0px gap), the vertical line meets the horizontal rule under the
// tabs seamlessly, and the subcategory table gains its outer border.
// Feedback round 4 (user screenshot, 2026-11-27): the extension becomes a
// ::after bleed band (the r3 negative margin shifted the count number 1.2rem
// right, so every row's count must keep the same divider spacing); the hover
// highlight goes flat (no border radius) and bleeds to the divider too; the
// drag card's Edit/Archive cluster mirrors the table (0.5rem gaps + normal
// weight) so the floating row aligns with the rows beneath.
// The shape half asserts the shipped CSS/templates; the router half verifies
// the rendered page. Skipped unless EVENTALLY_TEST_DSN is set.
package web

import (
	"context"
	"strconv"
	"strings"
	"testing"
)

// --- static shape (no DB) -----------------------------------------------------

// TestD38Shape pins the D38 settled decisions in the shipped CSS + templates:
// the fixed patterns are present and the broken ones are gone.
func TestD38Shape(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	page := shapeRead(t, "templates/reference_categories.html")
	layout := shapeRead(t, "templates/layout.html")
	rend := shapeRead(t, "render.go")

	// Item 3: the active tab is a 5px rounded rectangle, not a pill.
	// (Other pills in the app - tags, buttons, bars - keep their radius;
	// only the class tabs were settled to 5px.)
	if !hasRule(css, ".cat-tab", "border-radius: 5px") {
		t.Errorf("item3: .cat-tab missing border-radius: 5px")
	}
	if hasRule(css, ".cat-tab", "border-radius: 99px") {
		t.Errorf("item3: .cat-tab still has the 99px pill radius")
	}

	// Item 4 (revised in feedback r4): the selected-row highlight is flat and
	// runs all the way to the vertical divider via a ::after bleed band - the
	// row's box itself is NOT stretched (the r3 negative margin shifted the
	// count number 1.2rem right; every row's count must keep the same
	// spacing from the divider), so only the background reaches the line.
	if !hasRule(css, ".cat-row.selected", "border-radius: 0") {
		t.Errorf("item4: .cat-row.selected missing border-radius: 0")
	}
	if hasRule(css, ".cat-row.selected", "margin-right") {
		t.Errorf("item4: .cat-row.selected must not stretch the box (r3 margin extension retracted)")
	}
	if !hasRule(css, ".cat-row.selected::after", "width: 1.2rem") {
		t.Errorf("item4: .cat-row.selected::after missing the 1.2rem bleed band")
	}
	if !hasRule(css, ".cat-row.selected::after", "background: var(--sel)") {
		t.Errorf("item4: .cat-row.selected::after must use the selected tint")
	}

	// Feedback r4: the hover highlight is flat (no border radius) and also
	// bleeds all the way to the divider.
	if !hasRule(css, ".cat-row:hover", "border-radius: 0") {
		t.Errorf("fb4: .cat-row:hover must be flat (no border radius)")
	}
	if !hasRule(css, ".cat-row:hover::after", "width: 1.2rem") {
		t.Errorf("fb4: .cat-row:hover::after missing the 1.2rem bleed band")
	}
	if !hasRule(css, ".cat-row:hover::after", "background: var(--bg)") {
		t.Errorf("fb4: .cat-row:hover::after must use the hover tint")
	}
	// D53a: the hollow slot's ghost outline spans the FULL row (row width +
	// the 1.2rem gutter to the divider) and is drawn by the ::after inset
	// box-shadow (the D35 row-level box-shadow no longer carries it, and it
	// must not come back).
	if !hasRule(css, ".cat-row.drag-slot::after", "width: calc(100% + 1.2rem)") {
		t.Errorf("D53a: .cat-row.drag-slot::after missing the full-row outline width")
	}
	if !hasRule(css, ".cat-row.drag-slot::after", "box-shadow: inset 0 0 0 1.5px var(--line)") {
		t.Errorf("D53a: .cat-row.drag-slot::after missing the ghost outline")
	}
	if hasRule(css, ".cat-row.drag-slot", "box-shadow") {
		t.Errorf("D53a: the slot row itself must not carry the outline (it moved to the ::after)")
	}
	// D53a: the top card's divider band (D53) is retracted - it read as a
	// bolted-on tab on the rounded shadowed card; it must stay removed.
	if hasRule(css, ".drag-card-top::after", "content") {
		t.Errorf("D53a: the top card's divider band must stay removed")
	}
	// D53b: the top card itself reaches the divider - liftDrag widens the box
	// by the 1.2rem gutter (layout.html) and this matching right padding +
	// squared right corners keep the content row-anchored.
	if !hasRule(css, ".drag-card-top", "padding-right: calc(0.6rem + 1.2rem)") {
		t.Errorf("D53b: .drag-card-top missing the gutter right padding")
	}
	if !hasRule(css, ".drag-card-top", "border-radius: 8px 0 0 8px") {
		t.Errorf("D53b: .drag-card-top must square its right corners")
	}
	if !strings.Contains(layout, "matchMedia('(max-width: 760px)')") {
		t.Errorf("D53b: layout.html missing the stacked-layout check for the card extension")
	}
	// D35a: the sub-table slot must read as the WHOLE row lifted - not just a
	// line at the name/budget boundary (the D35 first-cell-only outline must
	// not come back). D63e: the per-cell inset shadows are REMOVED - each
	// stacked on the border line already at that edge (1.5px + 1px read
	// "much thicker" than the normal separators). The slot keeps only its
	// identification: transparent background + dimmed name cell; the
	// rectangle is already enclosed by the existing 1px lines.
	if hasRule(css, ".cat-subtable tr.drag-slot td", "box-shadow") {
		t.Errorf("D63e: the slot td must carry no box-shadow (the inset lines stacked on the existing 1px borders and read thicker than the rows)")
	}
	if !hasRule(css, ".cat-subtable tr.drag-slot td", "background: transparent") {
		t.Errorf("D35a: the slot td lost its transparent background")
	}
	// 2026-12-13 (user fb): the name dimming moved off the <td> to the .cn
	// content wrapper - a td-level opacity faded the cell's own 1px
	// border-bottom, leaving the slot's bottom line faint under the name
	// column but full-strength under budget/operation.
	if !hasRule(css, ".cat-subtable tr.drag-slot td:first-child .cn", "opacity: 0.5") {
		t.Errorf("D35a: the slot first td lost the name dimming")
	}
	if hasRule(css, ".cat-subtable tr.drag-slot td:first-child", "opacity:") {
		t.Errorf("D35a: the slot first td must not carry its own opacity - it fades the cell's 1px border-bottom and the slot's bottom line reads uneven")
	}
	if hasRule(css, ".cat-subtable tr.drag-slot td:first-child", "inset 0 0 0 1.5px var(--line)") {
		t.Errorf("D35a: the first-cell-only outline must stay removed")
	}
	// The drag card's op cluster mirrors the table (same gaps + weight),
	// otherwise the floating row's Edit/Archive drift from the rows beneath.
	if !hasRule(css, ".drag-card-sub .dc-op", "font-weight: 400") {
		t.Errorf("fb4: .drag-card-sub .dc-op must render at table weight (400)")
	}
	if !hasRule(css, ".drag-card-sub .dc-op > * + *", "margin-left: 0.5rem") {
		t.Errorf("fb4: .drag-card-sub .dc-op missing the table's 0.5rem sibling gap")
	}
	// The mobile layout has no divider: the bleeds must be reset there.
	if !hasRule(css, ".cat-row.selected::after", "display: none") {
		t.Errorf("item4: mobile reset .cat-row.selected::after display: none missing")
	}
	if !hasRule(css, ".cat-row:hover::after", "display: none") {
		t.Errorf("fb4: mobile reset .cat-row:hover::after display: none missing")
	}

	// Feedback r2: the vertical divider is a pinned (non-shrinkable) flex
	// item so it can never be squeezed to 0 by detail-pane content overflow.
	// 2026-11-30: 1.5px wide (was 1px; a first 2px revision read a bit
	// thick to the user) so the line keeps a full-strength device pixel
	// at the user's zoom levels, where a 1px line anti-aliases into
	// invisibility; the toolbar rule matches at 1.5px.
	// D84 (2026-12-17, user feedback A/B/C): the 1.5px width itself caused
	// the inconsistency the user reported - at non-integer DPRs the
	// rasterizer's sub-pixel grid-fitting reshapes 1.5px fills
	// position-dependently, so the horizontal and vertical dividers read as
	// different weights (and a CSS border vs a background strip added a
	// second, mechanism-level difference). Superseded: every divider line
	// on the page is now the same 2px band at 75% alpha - the approved
	// 1.5px visual weight (2 x 0.75 = 1.5), but position-stable at any DPR
	// (2 device px or more at every common DPR, above the grid-fit range).
	if !hasRule(css, ".cat-div-v", "flex: 0 0 2px") {
		t.Errorf("fb2: .cat-div-v must be flex: 0 0 2px (a shrinkable item collapses to 0; D84 band)")
	}
	// D84: the horizontal rule under the toolbar is the same 2px-at-75%-alpha
	// band (drawn as a background strip, not a border).
	if !hasRule(css, ".cat-toolbar", "position: relative") ||
		!strings.Contains(css, `.cat-toolbar::after { content: ""; position: absolute; left: 0; right: 0; bottom: 0; height: 2px; background: color-mix(in srgb, var(--line) 75%, transparent); }`) {
		t.Errorf("fb2: .cat-toolbar must keep the horizontal rule (D84: the 2px band as a background strip)")
	}
	// The left pane is capped so it does not get too wide on large monitors.
	// D62 grew the cap by 2 x the gutter (the pane extends into the card's
	// edge padding; the ROW width, pane - 2 gutters, is still capped at 360px).
	if !hasRule(css, ".cat-pane", "max-width: calc(360px + 2 * var(--scroll-gutter))") {
		t.Errorf("fb2: .cat-pane missing the max-width cap")
	}
	// The subtitle sits close above the window (tightened top margin).
	if !hasRule(css, ".container-bleed", "margin: 0.2rem 1.4rem 0") {
		t.Errorf("fb2: .container-bleed top margin not tightened")
	}

	// Feedback r3: the divider's top edge meets the horizontal rule under
	// the tabs (negative top margin bridges the toolbar's margin-bottom).
	if !hasRule(css, ".cat-div-v", "margin: -0.9rem 1.2rem 0") {
		t.Errorf("fb3: .cat-div-v missing the seamless top junction margin")
	}
	// The subcategory table carries its outer border (D62: border-collapse
	// separate, so the top edge moved onto the th; D62a: the frame keeps only
	// the left/right edges - a frame border-bottom stacked with the last
	// row's border-bottom into a 2px edge, so the bottom edge sits on the
	// rows).
	if !hasRule(css, ".cat-subtable", "border-left: 1px solid var(--line)") {
		t.Errorf("fb3: .cat-subtable missing its left outer border")
	}
	if !hasRule(css, ".cat-subtable", "border-right: 1px solid var(--line)") {
		t.Errorf("fb3: .cat-subtable missing its right outer border")
	}

	// Item 1: the bleed container drops the centered max-width.
	if !strings.Contains(css, ".container-bleed {") {
		t.Errorf("item1: .container-bleed rule missing")
	}

	// Item 2: the subtitle lives in the pane header (template), not the card.
	if !strings.Contains(layout, "pane-subtitle") {
		t.Errorf("item2: layout missing the pane-subtitle hook")
	}
	if strings.Contains(page, "A little order") {
		t.Errorf("item2: the subtitle is still inside the card template")
	}
	if strings.Contains(page, "cat-head") {
		t.Errorf("item2: the in-card cat-head block is still present")
	}

	// Item 5: the footer caption comes from the version constant.
	if !strings.Contains(rend, `const version = "0.1"`) {
		t.Errorf("item5: version constant missing from render.go")
	}
	if !strings.Contains(layout, `Eventally - v{{.Version}}`) {
		t.Errorf("item5: layout footer missing the Eventally - v{{.Version}} caption")
	}
	if strings.Contains(layout, "self-hosted household ledger") {
		t.Errorf("item5: the old footer caption is still present")
	}

	// Item 6: no em dashes anywhere in the Categories page templates (the
	// house rule is no em dashes in UI copy; the templates are the page).
	for _, name := range []string{"reference_categories", "reference_category_form"} {
		if f := shapeRead(t, "templates/"+name+".html"); strings.Contains(f, "—") {
			t.Errorf("item6: %s.html still contains an em dash", name)
		}
	}
}

// --- rendered page (DB-backed) --------------------------------------------------

// TestD38CategoriesPage verifies the settled layout in the rendered HTML:
// the bleed container, the subtitle in the pane header, the footer caption,
// and hyphen (not em dash) empty-value placeholders.
func TestD38CategoriesPage(t *testing.T) {
	pool := testPool(t, testDSN(t))
	a, err := New(pool, "templates", t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	s := d37SeedBuild(t, pool)
	owner := d37Session(t, a, s.H, s.O)

	// One budgetable category with no budget: the Total Budget line renders
	// its empty placeholder (the hyphen check needs a rendered detail pane).
	var catID int64
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO category (household_id, name, parent_id, transaction_class, is_budgetable)
		 VALUES ($1,'D38 food',NULL,'expense',true) RETURNING id`, s.H).Scan(&catID); err != nil {
		t.Fatalf("seed category: %v", err)
	}

	body := d37Page(t, a, owner, "/settings/categories?sel="+strconv.FormatInt(catID, 10))

	// Item 1: the content pane is filled edge-to-edge, not centered.
	d37AssertIn(t, "/settings/categories", body, `class="container container-bleed"`)
	// Item 2: the subtitle sits in the pane header, ABOVE the card (not in it).
	sub := `<p class="pane-subtitle">A little order for where it all goes.</p>`
	if !strings.Contains(body, sub) {
		t.Errorf("GET /settings/categories: body missing the pane-header subtitle %q", sub)
	}
	if si, ci := strings.Index(body, sub), strings.Index(body, `<div class="cats"`); si < 0 || ci < 0 || si > ci {
		t.Errorf("GET /settings/categories: the subtitle must precede the .cats card")
	}
	// The card no longer carries the old head block.
	d37AssertNotIn(t, "/settings/categories", body, "cat-head")
	// Item 5: the versioned footer caption.
	d37AssertIn(t, "/settings/categories", body, "Eventally - v0.1")
	// Item 6: empty-value placeholders are hyphens; no em dash on the page.
	d37AssertIn(t, "/settings/categories", body, "Total Budget:</span>")
	d37AssertIn(t, "/settings/categories", body, "<b>-</b>")
	d37AssertNotIn(t, "/settings/categories", body, "—")
}

// TestD38ScopeAndDailyFooter: the bleed treatment is Categories-only (the
// other Settings pages keep the centered container), and the daily layout
// carries the same footer caption.
func TestD38ScopeAndDailyFooter(t *testing.T) {
	pool := testPool(t, testDSN(t))
	a, err := New(pool, "templates", t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	s := d37SeedBuild(t, pool)
	owner := d37Session(t, a, s.H, s.O)

	// The other Settings pages stay centered (item 8: Categories only).
	for _, p := range []string{"/settings/household", "/settings/sync"} {
		body := d37Page(t, a, owner, p)
		d37AssertIn(t, p, body, `class="container"`)
		d37AssertNotIn(t, p, body, "container-bleed")
		d37AssertIn(t, p, body, "Eventally - v0.1")
	}
	// The daily layout carries the same footer caption.
	body := d37Page(t, a, owner, "/")
	d37AssertIn(t, "/", body, "Eventally - v0.1")
	d37AssertNotIn(t, "/", body, "container-bleed")
}
