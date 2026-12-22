package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/WanderingLesserPanda/eventally/internal/money"
	"github.com/jackc/pgx/v5"
)

// Merchant is a place where money leaves (or enters) the household.
// Carries a default category so quick capture can prefill.

type Merchant struct {
	ID         int64
	Name       string
	CategoryID int64
	Category   string
	// D82e (2026-12-16): the default category's own icon + colour. The
	// mobile row renders them as the category pill (the catIcon rendering
	// the Categories page and transaction lists already use, so a
	// category's identity looks identical everywhere). Empty icon = the
	// class default tag glyph; empty colour = no tint.
	CatIcon   string
	CatColour string
	Country   string
	Notes     string
	Active    bool
	// D82b (2026-12-16 mock): all-time spending at this merchant -
	// class 'expense', non-void, non-(synced-and-pending), the same
	// counting rule as the dashboard (dashboard.go).
	TotalSpent money.Money
}

const merchantSelect = `m.id, m.name, COALESCE(m.default_category_id, 0), COALESCE(c.name, ''),
COALESCE(c.icon, ''), COALESCE(c.colour, ''), m.country, m.notes, m.is_active`

// merchPerOptions is the rows-per-page choice for the merchants list
// (D82c, the standard 25/50/75/100 range; 25 is the default).
var merchPerOptions = []int{25, 50, 75, 100}

// merchSortCols whitelists the sortable columns: key -> ORDER BY
// expression (the %s slot is the validated direction). "No value"
// (no category / no country) sorts last in both directions.
var merchSortCols = map[string]string{
	"name":     `m.name %s`,
	"category": `(c.name IS NULL) ASC, c.name %s`,
	"country":  `(m.country = '') ASC, m.country %s`,
	"total":    `COALESCE(sp.tot, 0) %s`,
}

// merchSortLabels is the header order of the sortable columns.
var merchSortLabels = [][2]string{
	{"name", "Name"},
	{"category", "Default category"},
	{"country", "Country"},
	{"total", "Total spent"},
}

// merchSortLink is one sortable header cell.
type merchSortLink struct {
	Key    string
	Label  string
	Href   string // where clicking goes (toggles the active column)
	Dir    string // the CURRENT direction when active; the default otherwise
	Active bool
}

// merchPageRef is one cell of the numbered page strip.
type merchPageRef struct {
	Num      int // page number, or -1 = ellipsis
	URL      string
	Current  bool
	Ellipsis bool
}

// merchPageURL builds the canonical list URL - all list state lives in
// the query (?sort=&dir=&per= always; q/arch/page only when non-default)
// so a filtered view is deep-linkable and back-button safe, and the
// in-page HTMX swaps (live search, sort, page, toggle, rows) carry the
// very same URLs.
func merchPageURL(sort, dir, q string, per int, archHidden bool, page int) string {
	var b strings.Builder
	b.WriteString("/merchants?sort=")
	b.WriteString(sort)
	b.WriteString("&dir=")
	b.WriteString(dir)
	b.WriteString("&per=")
	b.WriteString(strconv.Itoa(per))
	if q != "" {
		b.WriteString("&q=" + url.QueryEscape(q))
	}
	if archHidden {
		b.WriteString("&arch=0")
	}
	if page > 1 {
		b.WriteString("&page=" + strconv.Itoa(page))
	}
	return b.String()
}

// merchPageBaseURL is merchPageURL without the per/page params - the rows
// select's hx-get base (the select element itself supplies ?per=; carrying
// it in the base URL too would duplicate the param).
func merchPageBaseURL(sort, dir, q string, archHidden bool) string {
	var b strings.Builder
	b.WriteString("/merchants?sort=")
	b.WriteString(sort)
	b.WriteString("&dir=")
	b.WriteString(dir)
	if q != "" {
		b.WriteString("&q=" + url.QueryEscape(q))
	}
	if archHidden {
		b.WriteString("&arch=0")
	}
	return b.String()
}

// merchStateURL is the search input's hx-get base: the current state
// (sort/dir/per/arch) WITHOUT q (HTMX appends the input's own q value -
// an htmx GET serializes only the element itself, never its form's
// siblings) and without page (a search resets to page 1).
func merchStateURL(sort, dir string, per int, archHidden bool) string {
	var b strings.Builder
	b.WriteString("/merchants?sort=")
	b.WriteString(sort)
	b.WriteString("&dir=")
	b.WriteString(dir)
	b.WriteString("&per=")
	b.WriteString(strconv.Itoa(per))
	if archHidden {
		b.WriteString("&arch=0")
	}
	return b.String()
}

func toggleDir(d string) string {
	if d == "asc" {
		return "desc"
	}
	return "asc"
}

func merchPerOption(n int) bool {
	for _, p := range merchPerOptions {
		if n == p {
			return true
		}
	}
	return false
}

// merchPageWindow returns the visible page numbers for the numbered
// strip (D82c): seven or fewer pages show every number; beyond that,
// the first two, the last two, and a +-1 window around the current page,
// with -1 sentinels marking the ellipses. The strip width stays constant
// no matter how large the list grows (40 pages on page 20:
// 1 2 ... 19 20 21 ... 39 40).
func merchPageWindow(pages, cur int) []int {
	if pages <= 1 {
		return []int{1}
	}
	if pages <= 7 {
		out := make([]int, pages)
		for i := range out {
			out[i] = i + 1
		}
		return out
	}
	set := map[int]bool{1: true, 2: true, pages - 1: true, pages: true}
	for p := cur - 1; p <= cur+1; p++ {
		if p >= 1 && p <= pages {
			set[p] = true
		}
	}
	nums := make([]int, 0, len(set))
	for p := range set {
		nums = append(nums, p)
	}
	sort.Ints(nums)
	out := make([]int, 0, len(nums)+2)
	for i, p := range nums {
		if i > 0 && p-nums[i-1] > 1 {
			out = append(out, -1)
		}
		out = append(out, p)
	}
	return out
}

func (a *App) listMerchants(w http.ResponseWriter, r *http.Request) {
	sess := sessionFromContext(r.Context())
	hh := sess.Household
	ctx := r.Context()
	qp := r.URL.Query()

	// D82c: the table machinery. All list state lives in the URL -
	// search (?q=, the txns filter bar's own convention), sort
	// (?sort=&dir=), pagination (?page=&per=), and the archived toggle
	// (?arch=0 hides archived rows; the default shows them).

	q := strings.TrimSpace(qp.Get("q"))
	if len(q) > 100 {
		q = q[:100]
	}
	sortKey := "name"
	if _, ok := merchSortCols[qp.Get("sort")]; ok {
		sortKey = qp.Get("sort")
	}
	dir := "asc"
	if qp.Get("dir") == "desc" {
		dir = "desc"
	}
	if sortKey == "total" && qp.Get("dir") == "" {
		dir = "desc" // spend-first is the useful reading of total
	}
	per := 25
	perExplicit := false
	switch qp.Get("per") {
	case "25", "50", "75", "100":
		per, _ = strconv.Atoi(qp.Get("per"))
		perExplicit = true
	}
	archHidden := qp.Get("arch") == "0"
	page, _ := strconv.Atoi(qp.Get("page"))
	if page < 1 {
		page = 1
	}

	// D83 (2026-12-17): view state is client-side. A plain navigation (a typed
	// or shared /merchants link, back/forward, a no-JS control) renders the
	// DEFAULT view: the address bar never shows the state and a link cannot
	// steer it. In-page requests (the HTMX controls, the form modal's fetch
	// re-swap) carry the state as query params and are honoured.
	if !inPage(r) {
		q, sortKey, dir = "", "name", "asc"
		per, perExplicit = 25, false
		archHidden, page = false, 1
	}

	// The rows-per-page preference (user decision 2026-12-16: PER USER):
	// an explicit ?per= wins and is persisted (only when it differs from
	// the stored value, so steady-state requests never write); otherwise
	// the stored preference, else 25.
	var savedPer *int
	if err := a.Pool.QueryRow(ctx,
		`SELECT merchant_page_size FROM household_identity_pref
		 WHERE user_id = $1 AND household_id = $2`, sess.UserID, hh).Scan(&savedPer); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "load page-size preference: "+err.Error(), 500)
		return
	}
	if !perExplicit && savedPer != nil && merchPerOption(*savedPer) {
		per = *savedPer
	}
	if perExplicit && (savedPer == nil || *savedPer != per) {
		// First or changed explicit choice: persist it (idempotent
		// upsert). A failure is not fatal - the list renders in the
		// requested size either way.
		a.Pool.Exec(ctx,
			`INSERT INTO household_identity_pref (user_id, household_id, merchant_page_size)
			 VALUES ($1, $2, $3)
			 ON CONFLICT (user_id, household_id)
			 DO UPDATE SET merchant_page_size = EXCLUDED.merchant_page_size`,
			sess.UserID, hh, per)
	}

	where := ` WHERE m.household_id = $1`
	args := []any{hh}
	if archHidden {
		where += ` AND m.is_active`
	}
	if q != "" {
		where += ` AND m.name ILIKE $2`
		args = append(args, "%"+q+"%")
	}

	var total int
	if err := a.Pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM merchant m`+where, args...).Scan(&total); err != nil {
		http.Error(w, "count merchants: "+err.Error(), 500)
		return
	}
	pages := (total + per - 1) / per
	if pages < 1 {
		pages = 1
	}
	if page > pages {
		page = pages
	}

	// The per-merchant Total spent (D82b): the dashboard's exact counting
	// rule - class 'expense', non-void, pending txns only when they are
	// not sync-pending.
	const spendJoin = ` LEFT JOIN (SELECT merchant_id, SUM(total_amount) AS tot
		FROM "transaction" WHERE household_id = $1
		  AND record_status <> 'void' AND NOT (is_synced AND record_status = 'pending')
		  AND class = 'expense' GROUP BY merchant_id) sp ON sp.merchant_id = m.id`
	orderExpr := fmt.Sprintf(merchSortCols[sortKey], dir)
	rows, err := a.Pool.Query(ctx,
		fmt.Sprintf(`SELECT %s, COALESCE(sp.tot, 0) FROM merchant m
			LEFT JOIN category c ON c.id = m.default_category_id
			%s%s ORDER BY %s LIMIT %d OFFSET %d`,
			merchantSelect, spendJoin, where, orderExpr, per, (page-1)*per), args...)
	if err != nil {
		http.Error(w, "list merchants: "+err.Error(), 500)
		return
	}
	defer rows.Close()
	var list []Merchant
	for rows.Next() {
		var m Merchant
		if err := rows.Scan(&m.ID, &m.Name, &m.CategoryID, &m.Category,
			&m.CatIcon, &m.CatColour,
			&m.Country, &m.Notes, &m.Active, &m.TotalSpent); err != nil {
			http.Error(w, "scan merchant: "+err.Error(), 500)
			return
		}
		list = append(list, m)
	}

	showFrom, showTo := 0, 0
	if total > 0 {
		showFrom = (page-1)*per + 1
		showTo = page * per
		if showTo > total {
			showTo = total
		}
	}

	// Header links: the active column toggles direction on click; the
	// others jump to their default direction (total = spend-first desc).
	var sortLinks []merchSortLink
	for _, sc := range merchSortLabels {
		key, label := sc[0], sc[1]
		d := "asc"
		if key == "total" {
			d = "desc"
		}
		active := key == sortKey
		linkDir := d
		href := merchPageURL(key, d, q, per, archHidden, 1)
		if active {
			linkDir = dir
			href = merchPageURL(key, toggleDir(dir), q, per, archHidden, 1)
		}
		sortLinks = append(sortLinks, merchSortLink{
			Key: key, Label: label, Href: href, Dir: linkDir, Active: active,
		})
	}

	// The numbered strip (windowed with ellipses - see merchPageWindow).
	var pageRefs []merchPageRef
	for _, n := range merchPageWindow(pages, page) {
		ref := merchPageRef{Num: n, Ellipsis: n == -1}
		if n == page {
			ref.Current = true
		}
		if !ref.Ellipsis && !ref.Current {
			ref.URL = merchPageURL(sortKey, dir, q, per, archHidden, n)
		}
		pageRefs = append(pageRefs, ref)
	}
	prevURL, nextURL := "", ""
	if page > 1 {
		prevURL = merchPageURL(sortKey, dir, q, per, archHidden, page-1)
	}
	if page < pages {
		nextURL = merchPageURL(sortKey, dir, q, per, archHidden, page+1)
	}

	data := map[string]any{
		"Title":         "Merchants",
		"Flash":         flashFrom(r),
		"Section":       "merchants",
		"Bleed":         true,
		"PaneSubtitle":  "The faces behind the receipts.",
		"List":          list,
		"Q":             q,
		"Sort":          sortKey,
		"Dir":           dir,
		"Per":           per,
		"Page":          page,
		"Pages":         pages,
		"Total":         total,
		"ShowFrom":      showFrom,
		"ShowTo":        showTo,
		"ArchShown":     !archHidden,
		"ArchToggleURL": merchPageURL(sortKey, dir, q, per, !archHidden, 1),
		"PerSelectURL":  merchPageBaseURL(sortKey, dir, q, archHidden),
		"QStateURL":     merchStateURL(sortKey, dir, per, archHidden),
		"Sorts":         sortLinks,
		"PerOptions":    merchPerOptions,
		"PageWindow":    pageRefs,
		"PrevURL":       prevURL,
		"NextURL":       nextURL,
	}
	// D82b: the standard template - bleed pane + the + New merchant
	// button in the shared header row (.pane-head-action).
	var headAction bytes.Buffer
	if err := a.Tmpl.ExecuteTemplate(&headAction, "headActionMerchant", data); err != nil {
		http.Error(w, "render head action: "+err.Error(), 500)
		return
	}
	data["HeadActionHTML"] = template.HTML(headAction.String())

	// D82c: in-page swap (HTMX live search / sort / page / toggle / rows)
	// returns just the window body; a normal load renders the same data
	// in the layout.
	if inPage(r) {
		data["Session"] = sess
		a.renderFragment(w, r, http.StatusOK, "merch_body", data)
		return
	}
	a.render(w, r, 200, "reference_merchants.html", data)
}

// MerchantCatGroup is one parent (top-level) category of the merchant
// form's category picklist (D90), with its active subcategories nested.
type MerchantCatGroup struct {
	Category
	Subs []Category
}

// MerchantForm - D90 (2026-12-22) supersedes the D89c CategoryOptions flat
// sub-only list: CatGroups is the picklist's left column (every active
// top-level category, in display order) with its active subs nested for the
// right column; Legacy is the saved value when it is no longer in CatGroups
// (archived, or any other unoffered value) - kept offerable so an edit form
// never silently drops the merchant's saved default (the D89c fallback rule,
// re-pinned for D90). ActiveParent is the parent whose subs the right column
// opens on; CatText/CatIcon are the field's server-rendered display (the
// page must paint its first frame without JS).
type MerchantForm struct {
	Merchant
	CatGroups    []MerchantCatGroup
	Legacy       Category
	ActiveParent int64
	CatText      string
	CatIcon      template.HTML
	Err          string
}

// merchantCatGroups builds the D90 picklist data. Parents: every ACTIVE
// top-level category in display order (transaction_class, then the
// top-level reordering's sort_order, then name). Each parent carries its
// ACTIVE subs in the Subcategory table's order (the user's reordering
// sort_order, then name) - the D89c ordering contract, re-pinned: D90 shows
// the parents for navigation and the subs for selection (parents remain
// non-selectable - D89c policy: "the parent category is a budget envelope,
// not a posting target"). Offerability of a pre-D89c default pointing at a
// parent moves from a prepended flat entry to the left column itself (the
// parent's own row, so activeParent opens on it); an ARCHIVED saved value -
// or any other value not in the groups - is the lone Legacy row, offered
// exactly as D89c did. Subs of an archived parent are no longer offered (a
// sub is only reachable through its parent in the two-column layout; the
// Categories page governs re-parenting).
func (a *App) merchantCatGroups(ctx context.Context, hh, current int64) ([]MerchantCatGroup, Category, int64) {
	var parents []Category
	rows, err := a.Pool.Query(ctx,
		`SELECT id, name, COALESCE(icon, ''), COALESCE(colour, '')
		 FROM category
		 WHERE household_id = $1 AND is_active AND parent_id IS NULL
		 ORDER BY transaction_class, sort_order, name`, hh)
	if err != nil {
		return nil, Category{}, 0
	}
	for rows.Next() {
		var p Category
		if err := rows.Scan(&p.ID, &p.Name, &p.Icon, &p.Colour); err == nil {
			parents = append(parents, p)
		}
	}
	rows.Close()

	byParent := map[int64][]Category{}
	rows, err = a.Pool.Query(ctx,
		`SELECT id, parent_id, name, COALESCE(icon, ''), COALESCE(colour, '')
		 FROM category
		 WHERE household_id = $1 AND is_active AND parent_id IS NOT NULL
		 ORDER BY sort_order, name`, hh)
	if err == nil {
		for rows.Next() {
			var c Category
			var pid int64
			if err := rows.Scan(&c.ID, &pid, &c.Name, &c.Icon, &c.Colour); err == nil {
				byParent[pid] = append(byParent[pid], c)
			}
		}
		rows.Close()
	}

	var groups []MerchantCatGroup
	var activeParent int64
	for _, p := range parents {
		g := MerchantCatGroup{Category: p, Subs: byParent[p.ID]}
		if current == p.ID {
			activeParent = p.ID
		}
		groups = append(groups, g)
	}
	if current > 0 && activeParent == 0 {
		for _, g := range groups {
			for _, s := range g.Subs {
				if s.ID == current {
					activeParent = g.ID
					break
				}
			}
			if activeParent != 0 {
				break
			}
		}
	}
	var legacy Category
	if current > 0 && activeParent == 0 {
		if err := a.Pool.QueryRow(ctx,
			`SELECT id, name, COALESCE(icon, ''), COALESCE(colour, '')
			 FROM category WHERE id = $1 AND household_id = $2`,
			current, hh).Scan(&legacy.ID, &legacy.Name, &legacy.Icon, &legacy.Colour); err == nil {
			legacy.ID = current
		}
	}
	return groups, legacy, activeParent
}

// merchantCatDisplay is the picklist field's server-rendered display: the
// ezbk-style breadcrumb "Parent > Sub" for a sub selection, the bare parent
// name for a pre-D89c default pointing at a parent, or "-- None --" - plus
// the selection's icon chip.
func merchantCatDisplay(groups []MerchantCatGroup, legacy Category, current int64) (string, template.HTML) {
	if current == 0 {
		return "-- None --", ""
	}
	for _, g := range groups {
		for _, s := range g.Subs {
			if s.ID == current {
				return g.Name + " > " + s.Name, catIcon(s.Icon, s.Colour)
			}
		}
		if g.ID == current {
			return g.Name, catIcon(g.Icon, g.Colour)
		}
	}
	if legacy.ID == current {
		return legacy.Name, catIcon(legacy.Icon, legacy.Colour)
	}
	return "-- None --", ""
}

// populateMerchantCat fills the D90 picklist state for the merchant form -
// the create and the edit form, including every error re-render path.
func (a *App) populateMerchantCat(ctx context.Context, hh int64, f *MerchantForm) {
	f.CatGroups, f.Legacy, f.ActiveParent = a.merchantCatGroups(ctx, hh, f.CategoryID)
	f.CatText, f.CatIcon = merchantCatDisplay(f.CatGroups, f.Legacy, f.CategoryID)
}

// renderMerchantForm renders the new/edit form. D83: in-page clients (the
// form modal's fetch) get the bare merch_form fragment - the Categories
// cat_form pattern; a plain browser (no JS) gets the full page, whose form
// still submits by full-page POST.
func (a *App) renderMerchantForm(w http.ResponseWriter, r *http.Request, f MerchantForm) {
	data := map[string]any{
		"Title":   "Merchant form",
		"Section": "merchants",
		"F":       f,
		"Editing": f.ID > 0,
	}
	if inPage(r) {
		data["Session"] = sessionFromContext(r.Context())
		a.renderFragment(w, r, http.StatusOK, "merch_form", data)
		return
	}
	a.render(w, r, http.StatusOK, "reference_merchant_form.html", data)
}

// D89 (2026-12-20): merchant names are capped at 200 characters. App-level
// only - the column stays TEXT (no migration): the cap covers every real
// merchant name (longest registered company names run ~141-160 chars) while
// stopping paste accidents. Counted in runes so non-Latin names get the full
// 200. The merchant form and the quick-capture field both enforce it.
const MerchantNameMax = 200

func (a *App) parseMerchantForm(r *http.Request, f MerchantForm) MerchantForm {
	f.Name = strings.TrimSpace(r.FormValue("name"))
	f.Country = strings.TrimSpace(r.FormValue("country"))
	f.Notes = strings.TrimSpace(r.FormValue("notes"))
	if f.Name == "" {
		f.Err = "Name is required."
		return f
	}
	if utf8.RuneCountInString(f.Name) > MerchantNameMax {
		f.Err = "Name must be at most 200 characters."
		return f
	}
	if cid, err := formInt(r, "category_id", 0, 1<<31); err != nil {
		f.Err = err.Error()
		return f
	} else {
		f.CategoryID = int64(cid)
	}
	return f
}

func (a *App) handleMerchantCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		hh := sessionFromContext(r.Context()).Household
		f := MerchantForm{}
		a.populateMerchantCat(r.Context(), hh, &f)
		a.renderMerchantForm(w, r, f)
		return
	}
	hh := sessionFromContext(r.Context()).Household
	f := a.parseMerchantForm(r, MerchantForm{})
	if f.Err == "" && f.CategoryID > 0 {
		var ok bool
		err := a.Pool.QueryRow(r.Context(),
			`SELECT true FROM category WHERE id = $1 AND household_id = $2`,
			f.CategoryID, hh).Scan(&ok)
		if errors.Is(err, pgx.ErrNoRows) {
			f.Err = "Default category not found."
		} else if err != nil {
			http.Error(w, "category check: "+err.Error(), 500)
			return
		}
	}
	if f.Err != "" {
		a.populateMerchantCat(r.Context(), hh, &f)
		a.renderMerchantForm(w, r, f)
		return
	}
	var catID any
	if f.CategoryID > 0 {
		catID = f.CategoryID
	}
	_, err := a.Pool.Exec(r.Context(),
		`INSERT INTO merchant (household_id, name, default_category_id, country, notes)
		 VALUES ($1,$2,$3,$4,$5)`,
		hh, f.Name, catID, f.Country, f.Notes)
	if err != nil {
		if isUniqueViolation(err) {
			f.Err = "A merchant with this name already exists."
		} else {
			http.Error(w, "create merchant: "+err.Error(), 500)
			return
		}
		a.populateMerchantCat(r.Context(), hh, &f)
		a.renderMerchantForm(w, r, f)
		return
	}
	// D83: in-page (the form modal) clients get JSON {ok,msg} and toast it -
	// the old redirect + ?msg= flash (banner displaced the table, the message
	// rode the link) is the no-JS fallback only.
	msg := "Merchant created."
	if inPage(r) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "msg": msg})
		return
	}
	a.redirectRef(w, r, "/merchants", msg)
}

func (a *App) handleMerchantEdit(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		http.Error(w, "bad id", 400)
		return
	}
	ctx := r.Context()
	hh := sessionFromContext(ctx).Household
	var cur Merchant
	err := a.Pool.QueryRow(ctx,
		fmt.Sprintf(`SELECT %s FROM merchant m LEFT JOIN category c ON c.id = m.default_category_id
		 WHERE m.id = $2 AND m.household_id = $1`, merchantSelect), hh, id).
		Scan(&cur.ID, &cur.Name, &cur.CategoryID, &cur.Category,
			&cur.CatIcon, &cur.CatColour,
			&cur.Country, &cur.Notes, &cur.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "not found", 404)
		return
	}
	if err != nil {
		http.Error(w, "load merchant: "+err.Error(), 500)
		return
	}
	if r.Method == http.MethodGet {
		f := MerchantForm{Merchant: cur}
		a.populateMerchantCat(ctx, hh, &f)
		a.renderMerchantForm(w, r, f)
		return
	}
	f := a.parseMerchantForm(r, MerchantForm{Merchant: cur})
	f.ID = cur.ID
	if f.Err == "" && f.CategoryID > 0 {
		var ok bool
		err := a.Pool.QueryRow(ctx,
			`SELECT true FROM category WHERE id = $1 AND household_id = $2`,
			f.CategoryID, hh).Scan(&ok)
		if errors.Is(err, pgx.ErrNoRows) {
			f.Err = "Default category not found."
		} else if err != nil {
			http.Error(w, "category check: "+err.Error(), 500)
			return
		}
	}
	if f.Err != "" {
		a.populateMerchantCat(ctx, hh, &f)
		a.renderMerchantForm(w, r, f)
		return
	}
	var catID any
	if f.CategoryID > 0 {
		catID = f.CategoryID
	}
	_, err = a.Pool.Exec(ctx,
		`UPDATE merchant SET name=$1, default_category_id=$2, country=$3, notes=$4
		 WHERE id=$5 AND household_id=$6`,
		f.Name, catID, f.Country, f.Notes, id, hh)
	if err != nil {
		if isUniqueViolation(err) {
			f.Err = "A merchant with this name already exists."
		} else {
			http.Error(w, "update merchant: "+err.Error(), 500)
			return
		}
		a.populateMerchantCat(ctx, hh, &f)
		a.renderMerchantForm(w, r, f)
		return
	}
	// D83: in-page (the form modal) clients get JSON {ok,msg} and toast it;
	// the redirect + ?msg= flash is the no-JS fallback only.
	msg := "Merchant saved."
	if inPage(r) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "msg": msg})
		return
	}
	a.redirectRef(w, r, "/merchants", msg)
}

// setMerchantActive toggles merchant.is_active (Archive = false, Unarchive =
// true; the D82d reversible pair). It keeps all history either way. In-page
// clients (the row's confirm-modal fetch, D82f) get JSON {ok,msg} and re-swap
// #merch-body + toast the message; a plain form POST (no JS) falls back to the
// redirect + flash path, so the control stays usable without a browser.
func (a *App) setMerchantActive(w http.ResponseWriter, r *http.Request, active bool) {
	id, ok := pathID(r)
	if !ok {
		http.Error(w, "bad id", 400)
		return
	}
	ctx := r.Context()
	hh := sessionFromContext(ctx).Household
	if _, err := a.Pool.Exec(ctx,
		`UPDATE merchant SET is_active = $1 WHERE id = $2 AND household_id = $3`,
		active, id, hh); err != nil {
		http.Error(w, "update merchant: "+err.Error(), 500)
		return
	}
	msg := "Merchant successfully archived. Existing records keep their reference to this merchant."
	if active {
		msg = "Merchant unarchived."
	}
	if inPage(r) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "msg": msg})
		return
	}
	a.redirectRef(w, r, "/merchants", msg)
}

// handleMerchantDelete soft-inactivates a merchant (the row's Archive button).
func (a *App) handleMerchantDelete(w http.ResponseWriter, r *http.Request) {
	a.setMerchantActive(w, r, false)
}

// handleMerchantActivate restores an archived merchant (the D82d inverse of
// handleMerchantDelete - the row's Unarchive button).
func (a *App) handleMerchantActivate(w http.ResponseWriter, r *http.Request) {
	a.setMerchantActive(w, r, true)
}
