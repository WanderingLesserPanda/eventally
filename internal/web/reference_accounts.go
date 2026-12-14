package web

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/WanderingLesserPanda/eventally/internal/money"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Reference data CRUD (phase P2): accounts, categories, merchants,
// counterparties. All lists are household-scoped; delete is a soft
// deactivation (is_active=false) so historical transactions keep their
// references.

// --- generic helpers ------------------------------------------------------

// pathID extracts the :id route parameter (chi).
func pathID(r *http.Request) (int64, bool) {
	rctx := chi.RouteContext(r.Context())
	if rctx == nil {
		return 0, false
	}
	id, err := strconv.ParseInt(rctx.URLParam("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// redirectRef 303s back to the list with a flash message in the query.
func (a *App) redirectRef(w http.ResponseWriter, r *http.Request, list, msg string) {
	http.Redirect(w, r, list+"?msg="+url.QueryEscape(msg), http.StatusSeeOther)
}

func flashFrom(r *http.Request) string {
	return r.URL.Query().Get("msg")
}

// isUniqueViolation detects Postgres 23505.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

// isDateStr is a cheap YYYY-MM-DD validator for form input.
func isDateStr(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// --- accounts --------------------------------------------------------------

// Account is one ledger account (the "where the money sits" side of a
// dual-entry transaction).
type Account struct {
	ID           int64
	Name         string
	Institution  string
	Type         string
	BalanceType  string
	CardType     string
	CreditLimit  money.Money
	HasCreditLim bool
	StatementDay int
	HasStmtDay   bool
	PaymentDue   int
	HasPayDue    bool
	Opening      money.Money
	OpeningDate  string
	Active       bool
	Notes        string
	// Icon is the D32 picked glyph key (la-*) from the registry; "" = unpicked.
	Icon string
	// Colour is the D36 tint: a normalised 6-hex string (e.g. "b84810"); "" =
	// no tint (the glyph inherits the surrounding text colour).
	Colour     string
	ParentID   int64
	ParentName string
	CreatedBy  int64 // created_by_user_id (household-level created-mode checks, R5)
}

// accountListRow is one card in the accounts grid: the stored account
// plus its live ledger balance (opening + activity since).
type accountListRow struct {
	Account
	Live     money.Money
	HasLive  bool
	IsCredit bool    // liability account: balance reads as owed, not owned
	IsChild  bool    // supplementary card hidden from the top-level grid
	Utilized float64 // credit cards only: balance/limit, 0..1+
	Children int     // card family: supplementary cards under this parent
	// D58 status row: the payment-due state text ("" = no row) and whether
	// it is the amber "due soon" state.
	StatusText string
	StatusDue  bool
}

// accountSummary is the top-of-page strip: what the household owns,
// owes, and has in total, across active accounts.
type accountSummary struct {
	Assets      money.Money
	Liabilities money.Money
	NetWorth    money.Money
	ActiveCount int
}

// acctTypeCount is one row of the D58 type filter chips and nav type tree:
// the active top-level accounts of one account type, viewer-scoped (only
// accounts the viewer holds a read grant on are ever in the list).
type acctTypeCount struct {
	Type  string
	Label string
	Count int
}

// payStatus renders the D58 status row for an account that has a payment
// due day. The amber "due soon" state - next due within 7 days, including
// today - applies to credit cards only; every other account type (loans
// and the rest) is always the grey "Payment day N" (D58 item 2, confirmed).
// No due day (or an out-of-range one) means no row at all.
func payStatus(typ string, hasPayDue bool, dueDay int64, now time.Time) (string, bool) {
	if !hasPayDue || dueDay < 1 || dueDay > 31 {
		return "", false
	}
	days := nextDueOffset(int(dueDay), now)
	if typ == "credit_card" && days <= 7 {
		return "Payment due " + now.AddDate(0, 0, days).Format("2 Jan"), true
	}
	return "Payment day " + strconv.FormatInt(dueDay, 10), false
}

// nextDueOffset is the day offset from now (0 = today) to the next
// occurrence of the given day-of-month. The scan spans 366 days so a
// 29th/30th/31st due day lands on the first month that has that day.
func nextDueOffset(dueDay int, now time.Time) int {
	for i := 0; i <= 366; i++ {
		if now.AddDate(0, 0, i).Day() == dueDay {
			return i
		}
	}
	return 0
}

// nextDueDate renders the drawer's "Due N Mon" fact (D58a): the next
// occurrence of the account's payment day, formatted like "28 Dec".
// Returns "" when the account has no usable due day.
func nextDueDate(hasPayDue bool, dueDay int, now time.Time) string {
	if !hasPayDue || dueDay < 1 || dueDay > 31 {
		return ""
	}
	return now.AddDate(0, 0, nextDueOffset(dueDay, now)).Format("2 Jan")
}

const accountSelect = `a.id, a.name, a.institution, a.account_type, a.balance_type,
	COALESCE(a.card_type, ''), COALESCE(a.credit_limit, 0), a.credit_limit IS NOT NULL,
	COALESCE(a.statement_day, 0), a.statement_day IS NOT NULL,
	COALESCE(a.payment_due_day, 0), a.payment_due_day IS NOT NULL,
	a.opening_balance, COALESCE(to_char(a.opening_balance_date, 'YYYY-MM-DD'), ''), a.is_active, a.notes,
	COALESCE(a.parent_id, 0), COALESCE(pn.name, ''), COALESCE(a.created_by_user_id, 0), COALESCE(a.icon, ''), COALESCE(a.colour, '')`

const accountFrom = `FROM account a
	LEFT JOIN account pn ON pn.id = a.parent_id`

var accountTypes = []string{"savings", "current", "ewallet", "credit_card", "loan", "investment", "cash", "credits"}

// accountLiveBalance is the ledger position of the account(s) visible to
// the viewer (D58): opening + non-void movement, where movement counts only
// the records the viewer's record list actually shows (txnVisibleWhere - an
// All-view grant on either endpoint, or a read grant plus the related
// slice). For the owner and All-view members this collapses to the full
// ledger, so their numbers are unchanged. The opening balance is an account
// object attribute (the viewer holds a read grant on the account), so it is
// counted in full.
func (a *App) accountLiveBalance(ctx context.Context, p *perms, hh int64, ids []int64) (money.Money, error) {
	ph := inPh(ids) // $2..$1+len(ids)
	vis := txnVisibleWhere(p, 2+len(ids), 1)
	var bal money.Money
	args := append([]any{hh}, toAny(ids)...)
	args = append(args, p.userID)
	err := a.Pool.QueryRow(ctx, `
		SELECT COALESCE((SELECT SUM(x.opening_balance) FROM account x
		                  WHERE x.household_id = $1 AND x.id IN (`+ph+`)), 0)
		 + COALESCE((SELECT SUM(t.total_amount) FROM "transaction" t
		           WHERE t.household_id = $1 AND t.record_status <> 'void'
		             AND t.origin_account_id IN (`+ph+`) AND `+vis+`), 0)
		  - COALESCE((SELECT SUM(t.total_amount) FROM "transaction" t
		           WHERE t.household_id = $1 AND t.record_status <> 'void'
		             AND t.destination_account_id IN (`+ph+`) AND `+vis+`), 0)`,
		args...).Scan(&bal)
	return bal, err
}

func (a *App) listAccounts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sess := sessionFromContext(ctx)
	hh := sess.Household
	p, err := a.permFor(r)
	if err != nil {
		http.Error(w, "permission load: "+err.Error(), 500)
		return
	}
	if !permCanHRead(p) {
		http.Error(w, "You do not have permission to view accounts.", http.StatusForbidden)
		return
	}
	// Read-filter (Q8: the account grant is the only key): members see the
	// account objects they have a read grant on; the owner sees everything.
	rows, err := a.Pool.Query(ctx,
		fmt.Sprintf(`SELECT %s %s WHERE a.household_id = $1
		 AND ($3 OR EXISTS (SELECT 1 FROM account_grant ag
		                   WHERE ag.user_id = $2 AND ag.household_id = $1
		                     AND ag.can_read AND ag.account_id = a.id))
		 ORDER BY a.is_active DESC, a.sort_order, a.name`, accountSelect, accountFrom),
		hh, sess.UserID, p.isOwner())
	if err != nil {
		http.Error(w, "list accounts: "+err.Error(), 500)
		return
	}
	defer rows.Close()
	var list []accountListRow
	for rows.Next() {
		var r accountListRow
		if err := rows.Scan(&r.ID, &r.Name, &r.Institution, &r.Type, &r.BalanceType,
			&r.CardType, &r.CreditLimit, &r.HasCreditLim,
			&r.StatementDay, &r.HasStmtDay,
			&r.PaymentDue, &r.HasPayDue,
			&r.Opening, &r.OpeningDate, &r.Active, &r.Notes,
			&r.ParentID, &r.ParentName, &r.CreatedBy, &r.Icon, &r.Colour); err != nil {
			http.Error(w, "scan account: "+err.Error(), 500)
			return
		}
		r.IsCredit = r.BalanceType == "liability"
		list = append(list, r)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "list accounts: "+err.Error(), 500)
		return
	}

	// Card families: a parent rolls up its active supplementary cards
	// (D19); children are hidden from the grid to avoid double-counting
	// the balance, but stay listed under their family.
	childOf := map[int64]bool{}
	childCount := map[int64]int{}
	// The hint counts only the members the viewer holds a read grant on -
	// a grant on the parent does not make the children visible (the card
	// page's partial-visibility rule).
	crows, cerr := a.Pool.Query(ctx, `
		SELECT c.parent_id, count(*) FROM account c
		WHERE c.household_id = $1 AND c.parent_id IS NOT NULL AND c.is_active
		  AND ($3 OR EXISTS (SELECT 1 FROM account_grant ag
		                   WHERE ag.user_id = $2 AND ag.household_id = $1
		                     AND ag.can_read AND ag.account_id = c.id))
		GROUP BY c.parent_id`, hh, sess.UserID, p.isOwner())
	if cerr == nil {
		for crows.Next() {
			var pid int64
			var n int
			if crows.Scan(&pid, &n) == nil {
				childCount[pid] = n
			}
		}
		crows.Close()
	}
	for _, r := range list {
		if r.Active && r.ParentID > 0 {
			childOf[r.ID] = true
		}
	}
	for i := range list {
		if list[i].ParentID > 0 {
			list[i].Children = childCount[list[i].ParentID]
		}
		list[i].IsChild = childOf[list[i].ID]
	}

	// Live balances: per top-level account, card families summed first.
	for i, r := range list {
		if childOf[r.ID] {
			continue
		}
		fam := []int64{r.ID}
		for _, c := range list {
			if c.ParentID == r.ID && c.Active {
				fam = append(fam, c.ID)
			}
		}
		bal, err := a.accountLiveBalance(ctx, p, hh, fam)
		if err != nil {
			http.Error(w, "live balance: "+err.Error(), 500)
			return
		}
		list[i].Live = bal
		list[i].HasLive = true
		if list[i].IsCredit && list[i].HasCreditLim && list[i].CreditLimit > 0 {
			list[i].Utilized = float64(bal) / float64(list[i].CreditLimit)
		}
	}

	// D58 status row: the payment-due state per card (credit cards may turn
	// amber "due soon"; every other type is always the grey "Payment day N").
	now := time.Now()
	for i := range list {
		list[i].StatusText, list[i].StatusDue = payStatus(list[i].Type, list[i].HasPayDue, int64(list[i].PaymentDue), now)
	}

	// Summary strip over active top-level accounts only.
	var sum accountSummary
	// D58a: the per-group totals beside the section headers (scoped like
	// the strip) and the inactive section's count + first name for the
	// collapsed row's peek ("Inactive accounts (N) ... Old card").
	var assetTotal, liabTotal money.Money
	inactiveCount := 0
	inactivePeek := ""
	for _, r := range list {
		if !r.Active {
			inactiveCount++
			if inactivePeek == "" {
				inactivePeek = r.Name
			}
			continue
		}
		if childOf[r.ID] {
			continue
		}
		sum.ActiveCount++
		if r.IsCredit {
			sum.Liabilities = sum.Liabilities.Add(r.Live)
			liabTotal = liabTotal.Add(r.Live)
		} else {
			sum.Assets = sum.Assets.Add(r.Live)
			assetTotal = assetTotal.Add(r.Live)
		}
	}
	sum.NetWorth = sum.Assets.Sub(sum.Liabilities)

	// D58: the type filter (?type=) and per-type counts. An unknown type
	// value behaves like no filter (never an error). The strip above stays
	// whole-household; the filter only narrows the grid the page renders.
	selType := r.URL.Query().Get("type")
	typeOK := false
	for _, t := range accountTypes {
		if t == selType {
			typeOK = true
			break
		}
	}
	typeCounts := make([]acctTypeCount, 0, len(accountTypes))
	for _, t := range accountTypes {
		tc := acctTypeCount{Type: t, Label: acctTypeLabel(t)}
		for _, r := range list {
			if r.Active && !childOf[r.ID] && r.Type == t {
				tc.Count++
			}
		}
		typeCounts = append(typeCounts, tc)
	}
	view := list
	selShown := ""
	if typeOK {
		selShown = selType
		view = nil
		for _, r := range list {
			if r.Type == selType {
				view = append(view, r)
			}
		}
	}

	// D80a: the "New Account" button renders in the shared header row (the
	// .pane-head-action slot in layout.html). html/template's {{template}}
	// action only takes a CONSTANT name, so the page's headActionAccount
	// block is executed here and handed to the layout as a safe string
	// (the D80 mechanism; the block name is page-specific because two
	// pages cannot define the same template name in the shared parse set).
	data := map[string]any{
		"Title":   "Accounts",
		"Flash":   flashFrom(r),
		"Section": "accounts",
		// D64: the list page takes the Categories bleed (full-bleed white
		// window, internal scroll) - see .acct-window in app.css.
		"Bleed":         true,
		"List":          view,
		"ChildOf":       childOf,
		"Summary":       sum,
		"SelType":       selShown,
		"TypeCounts":    typeCounts,
		"AssetsTotal":   assetTotal,
		"LiabTotal":     liabTotal,
		"InactiveCount": inactiveCount,
		"InactivePeek":  inactivePeek,
	}
	var headAction bytes.Buffer
	if err := a.Tmpl.ExecuteTemplate(&headAction, "headActionAccount", data); err != nil {
		http.Error(w, "render head action: "+err.Error(), 500)
		return
	}
	data["HeadActionHTML"] = template.HTML(headAction.String())
	a.render(w, r, 200, "reference_accounts.html", data)
}

// --- D58 in-page detail drawer (ADR-0011 fragment) --------------------------
//
// GET /accounts/{id}/drawer returns an unwrapped HTML fragment the accounts
// page injects into a right-hand drawer without a full reload. The fragment
// is viewer-scoped like the rest of the page: the family table and its total
// cover only the members the caller holds a read grant on (the card page's
// partial-visibility rule), and every balance is the viewer-scoped
// accountLiveBalance (D58 Stage 0).

// acctFamilyRow is one member of a card family in the drawer's family table.
type acctFamilyRow struct {
	Name   string
	Role   string // "Parent" or "Card"
	Live   money.Money
	IsSelf bool
}

// acctAccessRow is one household member in the drawer's Access list.
type acctAccessRow struct {
	UserName string
	ViewMode string // "All" / "Related" (or "" when the member has no grant)
	IsOwner  bool
	HasGrant bool
}

// acctDrawer is the data the acct_drawer fragment renders.
type acctDrawer struct {
	Account    Account
	CSRF       string
	IsCredit   bool
	Live       money.Money // outstanding: family roll-up for card families, else own balance
	HasLimit   bool
	CreditLim  money.Money
	Available  money.Money
	Utilized   float64
	StatusText string
	StatusDue  bool
	// D58a: the next due date ("28 Dec", "") when the account has a payment
	// day - the "Due N Mon" line in the Payment section and the header pill.
	DueShort    string
	HasFamily   bool
	Family      []acctFamilyRow
	FamilyTotal money.Money
	Access      []acctAccessRow
}

// handleAccountDrawer serves the drawer fragment. 404 for unknown/bad id,
// 403 when the caller holds no read grant on the account (like
// handleAccountEdit).
func (a *App) handleAccountDrawer(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	sess := sessionFromContext(ctx)
	hh := sess.Household
	p, err := a.permFor(r)
	if err != nil {
		http.Error(w, "permission load: "+err.Error(), http.StatusInternalServerError)
		return
	}
	var cur Account
	err = a.Pool.QueryRow(ctx,
		fmt.Sprintf(`SELECT %s %s WHERE a.id = $2 AND a.household_id = $1`, accountSelect, accountFrom), hh, id).
		Scan(&cur.ID, &cur.Name, &cur.Institution, &cur.Type, &cur.BalanceType,
			&cur.CardType, &cur.CreditLimit, &cur.HasCreditLim,
			&cur.StatementDay, &cur.HasStmtDay,
			&cur.PaymentDue, &cur.HasPayDue,
			&cur.Opening, &cur.OpeningDate, &cur.Active, &cur.Notes,
			&cur.ParentID, &cur.ParentName, &cur.CreatedBy, &cur.Icon, &cur.Colour)
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "load account: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if !p.canReadRecords(cur.ID) {
		http.Error(w, "You do not have permission to view this account.", http.StatusForbidden)
		return
	}
	d := a.buildAcctDrawer(ctx, p, hh, &cur)
	d.CSRF = sess.CSRFToken
	a.renderFragment(w, r, http.StatusOK, "acct_drawer", d)
}

// buildAcctDrawer assembles the drawer data (the handler owns the 404/403
// gates; this is pure read + compute).
func (a *App) buildAcctDrawer(ctx context.Context, p *perms, hh int64, cur *Account) acctDrawer {
	d := acctDrawer{Account: *cur, IsCredit: cur.BalanceType == "liability"}

	own, err := a.accountLiveBalance(ctx, p, hh, []int64{cur.ID})
	if err != nil {
		own = 0
	}
	d.Live = own

	// Card family: the account's family (its parent, or itself as the root)
	// restricted to the members the viewer holds a read grant on.
	root := cur.ID
	if cur.ParentID > 0 {
		root = cur.ParentID
	}
	if cur.Type == "credit_card" {
		type famMember struct {
			ID    int64
			Name  string
			IsPar bool
		}
		var fam []famMember
		rows, err := a.Pool.Query(ctx,
			`SELECT id, name, (id = $2) FROM account
			 WHERE household_id = $1 AND is_active AND (id = $2 OR parent_id = $2)
			 ORDER BY (id = $2) DESC, name`, hh, root)
		if err == nil {
			for rows.Next() {
				var m famMember
				if rows.Scan(&m.ID, &m.Name, &m.IsPar) == nil {
					fam = append(fam, m)
				}
			}
			rows.Close()
		}
		famExists := len(fam) > 1 // a real family: parent + card(s)
		for _, m := range fam {
			if !p.canReadRecords(m.ID) {
				continue // partial visibility: unreadable members are hidden
			}
			live, err := a.accountLiveBalance(ctx, p, hh, []int64{m.ID})
			if err != nil {
				live = 0
			}
			role := "Card"
			if m.IsPar {
				role = "Parent"
			}
			d.Family = append(d.Family, acctFamilyRow{
				Name:   m.Name,
				Role:   role,
				Live:   live,
				IsSelf: m.ID == cur.ID,
			})
			d.FamilyTotal = d.FamilyTotal.Add(live)
		}
		if famExists && len(d.Family) > 0 {
			d.HasFamily = true
			d.Live = d.FamilyTotal // outstanding = the visible family roll-up
		}
	}

	if d.IsCredit && cur.HasCreditLim && cur.CreditLimit > 0 {
		d.HasLimit = true
		d.CreditLim = cur.CreditLimit
		d.Available = cur.CreditLimit.Sub(d.Live)
		d.Utilized = float64(d.Live) / float64(cur.CreditLimit)
	}

	d.StatusText, d.StatusDue = payStatus(cur.Type, cur.HasPayDue, int64(cur.PaymentDue), time.Now())
	d.DueShort = nextDueDate(cur.HasPayDue, cur.PaymentDue, time.Now())

	// Access: every household member with their grant on this account (the
	// owner always reads; a member with no grant row reads nothing).
	arows, err := a.Pool.Query(ctx, `
		SELECT COALESCE(u.display_name, u.username), m.role = 'owner',
		       COALESCE(g.can_read, FALSE), COALESCE(g.view_mode, '')
		FROM household_member m
		JOIN app_user u ON u.id = m.user_id
		LEFT JOIN account_grant g
			ON g.user_id = m.user_id AND g.household_id = m.household_id AND g.account_id = $2
		WHERE m.household_id = $1
		ORDER BY (m.role = 'owner') DESC, COALESCE(u.display_name, u.username)`, hh, cur.ID)
	if err == nil {
		for arows.Next() {
			var ar acctAccessRow
			if arows.Scan(&ar.UserName, &ar.IsOwner, &ar.HasGrant, &ar.ViewMode) == nil {
				d.Access = append(d.Access, ar)
			}
		}
		arows.Close()
	}
	return d
}

// AccountForm carries parsed form state for create/edit.
type AccountForm struct {
	Account
	Err        string
	Parents    []Account // credit-card accounts eligible to be a parent (D19)
	ParentOpts bool      // true when the parent select is relevant (credit card)
}

func (a *App) renderAccountForm(w http.ResponseWriter, r *http.Request, f AccountForm) {
	a.renderAccountFormL(w, r, f, nil)
}

// renderAccountFormL is renderAccountForm with the lifecycle facts (archive /
// restore / delete buttons + modal copy) for the account details page.
func (a *App) renderAccountFormL(w http.ResponseWriter, r *http.Request, f AccountForm, lc *accountLifecycle) {
	a.render(w, r, http.StatusOK, "reference_account_form.html", map[string]any{
		"Title":      "Account form",
		"Section":    "accounts",
		"F":          f,
		"Types":      accountTypes,
		"Editing":    f.ID > 0,
		"Lifecycle":  lc,
		"Flash":      flashFrom(r),
		"IconGroups": iconGroups(),
		"Colours":    iconColours,
	})
}

func (a *App) parseAccountForm(r *http.Request) AccountForm {
	f := AccountForm{}
	f.Name = strings.TrimSpace(r.FormValue("name"))
	f.Institution = strings.TrimSpace(r.FormValue("institution"))
	f.Type = r.FormValue("account_type")
	f.BalanceType = r.FormValue("balance_type")
	f.CardType = r.FormValue("card_type")
	if v, perr := strconv.ParseInt(strings.TrimSpace(r.FormValue("parent_id")), 10, 64); perr == nil && v > 0 {
		f.ParentID = v
	}
	f.OpeningDate = strings.TrimSpace(r.FormValue("opening_date"))
	f.Notes = strings.TrimSpace(r.FormValue("notes"))
	// D32: icon glyph key — validated against the registry; "" = unpicked.
	f.Icon = strings.TrimSpace(r.FormValue("icon"))
	if f.Icon != "" && !iconValid(f.Icon) {
		f.Err = "Unknown icon."
		return f
	}
	// D36: normalise + validate the colour; an invalid hex is silently cleared
	// (no tint) — a preset and a custom hex are stored identically (ADR-0013).
	f.Colour = normaliseColour(r.FormValue("colour"))
	if !colourValid(f.Colour) {
		f.Colour = ""
	}
	if f.Name == "" {
		f.Err = "Name is required."
		return f
	}
	switch f.Type {
	case "savings", "current", "ewallet", "credit_card", "loan", "investment", "cash", "credits":
	default:
		f.Err = "Choose a valid account type."
		return f
	}
	switch f.BalanceType {
	case "asset", "liability":
	default:
		f.Err = "Choose asset or liability."
		return f
	}
	if f.CardType != "" && f.CardType != "principal" && f.CardType != "supplementary" {
		f.Err = "Card type must be principal or supplementary."
		return f
	}
	// D19: the parent link only applies to credit cards, and is exactly
	// one level deep — a parent may never itself have a parent.
	if f.Type != "credit_card" {
		f.ParentID = 0
	} else if f.ParentID > 0 {
		if f.ParentID == f.ID {
			f.Err = "An account cannot be its own parent."
			return f
		}
		var pType string
		var pParent int64
		err := a.Pool.QueryRow(r.Context(),
			`SELECT account_type, COALESCE(parent_id, 0) FROM account
			 WHERE id = $1 AND household_id = $2`, f.ParentID,
			sessionFromContext(r.Context()).Household).Scan(&pType, &pParent)
		if errors.Is(err, pgx.ErrNoRows) || err != nil {
			f.Err = "Unknown parent account."
			return f
		}
		if pType != "credit_card" {
			f.Err = "The parent must be a credit card account."
			return f
		}
		if pParent > 0 {
			f.Err = "The parent account already has its own parent — only one level of nesting is supported."
			return f
		}
	}
	if v := strings.TrimSpace(r.FormValue("credit_limit")); v != "" {
		m, err := money.Parse(v)
		if err != nil {
			f.Err = "Credit limit: " + err.Error()
			return f
		}
		f.CreditLimit, f.HasCreditLim = m, true
	}
	if v, err := formInt(r, "statement_day", 1, 31); err != nil {
		f.Err = err.Error()
		return f
	} else if v > 0 {
		f.StatementDay, f.HasStmtDay = v, true
	}
	if v, err := formInt(r, "payment_due_day", 1, 31); err != nil {
		f.Err = err.Error()
		return f
	} else if v > 0 {
		f.PaymentDue, f.HasPayDue = v, true
	}
	if v := strings.TrimSpace(r.FormValue("opening_balance")); v != "" {
		m, err := money.Parse(v)
		if err != nil {
			f.Err = "Opening balance: " + err.Error()
			return f
		}
		f.Opening = m
	}
	if f.OpeningDate != "" && !isDateStr(f.OpeningDate) {
		f.Err = "Opening balance date must be YYYY-MM-DD."
	}
	return f
}

func (a *App) handleAccountCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		f := AccountForm{}
		a.fillParentOptions(r.Context(), &f)
		a.renderAccountForm(w, r, f)
		return
	}
	f := a.parseAccountForm(r)
	a.fillParentOptions(r.Context(), &f)
	if f.Err != "" {
		a.renderAccountForm(w, r, f)
		return
	}
	hh := sessionFromContext(r.Context()).Household
	sess := sessionFromContext(r.Context())
	p, err := a.permFor(r)
	if err != nil {
		http.Error(w, "permission load: "+err.Error(), 500)
		return
	}
	if !p.canCreateAccount() {
		http.Error(w, "You do not have permission to create accounts.", http.StatusForbidden)
		return
	}
	var id int64
	err = a.Pool.QueryRow(r.Context(),
		`INSERT INTO account (household_id, name, institution, account_type, balance_type,
		 card_type, credit_limit, statement_day, payment_due_day,
		 opening_balance, opening_balance_date, is_active, notes, icon, parent_id,
		 created_by_user_id, colour)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17) RETURNING id`,
		hh, f.Name, f.Institution, f.Type, f.BalanceType,
		f.cardOrNil(), f.creditLimitOrNil(), f.stmtDayOrNil(), f.payDueOrNil(),
		f.Opening, f.openingDateOrNil(), true, f.Notes, iconOrNil(f.Icon), f.parentOrNil(), sess.UserID, colourOrNil(f.Colour)).Scan(&id)
	if err != nil {
		if isUniqueViolation(err) {
			f.Err = "An account with this name already exists."
		} else {
			http.Error(w, "create account: "+err.Error(), 500)
			return
		}
		a.renderAccountForm(w, r, f)
		return
	}
	a.redirectRef(w, r, "/accounts", "Account created.")
}

func (a *App) handleAccountEdit(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		http.Error(w, "bad id", 400)
		return
	}
	ctx := r.Context()
	sess := sessionFromContext(ctx)
	hh := sess.Household
	p, err := a.permFor(r)
	if err != nil {
		http.Error(w, "permission load: "+err.Error(), 500)
		return
	}
	var cur Account
	err = a.Pool.QueryRow(ctx,
		fmt.Sprintf(`SELECT %s %s WHERE a.id = $2 AND a.household_id = $1`, accountSelect, accountFrom), hh, id).
		Scan(&cur.ID, &cur.Name, &cur.Institution, &cur.Type, &cur.BalanceType,
			&cur.CardType, &cur.CreditLimit, &cur.HasCreditLim,
			&cur.StatementDay, &cur.HasStmtDay,
			&cur.PaymentDue, &cur.HasPayDue,
			&cur.Opening, &cur.OpeningDate, &cur.Active, &cur.Notes,
			&cur.ParentID, &cur.ParentName, &cur.CreatedBy, &cur.Icon, &cur.Colour)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "not found", 404)
		return
	}
	if err != nil {
		http.Error(w, "load account: "+err.Error(), 500)
		return
	}
	if !p.canReadRecords(cur.ID) {
		http.Error(w, "You do not have permission to view this account.", http.StatusForbidden)
		return
	}
	lc, err := a.accountLifecycleFor(ctx, hh, id, p)
	if err != nil {
		http.Error(w, "load account: "+err.Error(), 500)
		return
	}
	if r.Method == http.MethodPost && !p.canEditAccountObject(cur.ID, cur.CreatedBy) {
		http.Error(w, "You do not have permission to edit this account.", http.StatusForbidden)
		return
	}
	if r.Method == http.MethodGet {
		f := AccountForm{Account: cur}
		a.fillParentOptions(ctx, &f)
		a.renderAccountFormL(w, r, f, lc)
		return
	}
	f := a.parseAccountForm(r)
	f.ID = cur.ID
	a.fillParentOptions(ctx, &f)
	if f.Err != "" {
		a.renderAccountFormL(w, r, f, lc)
		return
	}
	_, err = a.Pool.Exec(ctx,
		`UPDATE account SET name=$1, institution=$2, account_type=$3, balance_type=$4,
		 card_type=$5, credit_limit=$6, statement_day=$7, payment_due_day=$8,
		 opening_balance=$9, opening_balance_date=$10, notes=$11, icon=$12, parent_id=$13, colour=$14
		 WHERE id=$15 AND household_id=$16`,
		f.Name, f.Institution, f.Type, f.BalanceType,
		f.cardOrNil(), f.creditLimitOrNil(), f.stmtDayOrNil(), f.payDueOrNil(),
		f.Opening, f.openingDateOrNil(), f.Notes, iconOrNil(f.Icon), f.parentOrNil(), colourOrNil(f.Colour), id, hh)
	if err != nil {
		if isUniqueViolation(err) {
			f.Err = "An account with this name already exists."
		} else {
			http.Error(w, "update account: "+err.Error(), 500)
			return
		}
		a.renderAccountForm(w, r, f)
		return
	}
	a.redirectRef(w, r, "/accounts", "Account saved.")
}

// handleAccountDelete is the STRICT delete (Q4): an account is only removable
// when it has zero tied records (no transactions — voided ones included,
// since the schema cannot keep a voided row without its account endpoints —
// no settlements, no child cards). Recurring templates are NOT tied records
// — they cascade with the account (migration 000015). It requires the
// household-level delete grant scoped by the created|all mode. (Archiving is
// the separate, reversible soft-inactivate — see handleAccountArchive.)
func (a *App) handleAccountDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		http.Error(w, "bad id", 400)
		return
	}
	ctx := r.Context()
	sess := sessionFromContext(ctx)
	hh := sess.Household
	p, err := a.permFor(r)
	if err != nil {
		http.Error(w, "permission load: "+err.Error(), 500)
		return
	}
	var createdBy int64
	err = a.Pool.QueryRow(ctx,
		`SELECT COALESCE(created_by_user_id, 0) FROM account
		 WHERE id = $1 AND household_id = $2`, id, hh).Scan(&createdBy)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "not found", 404)
		return
	}
	if err != nil {
		http.Error(w, "load account: "+err.Error(), 500)
		return
	}
	if !p.canDeleteAccountObject(id, createdBy) {
		http.Error(w, "You do not have permission to delete this account.", http.StatusForbidden)
		return
	}
	// Strict rule: refuse if any ledger record still ties to the account.
	tied, err := a.strictAccountHasTiedRecords(ctx, hh, id)
	if err != nil {
		http.Error(w, "check tied records: "+err.Error(), 500)
		return
	}
	if tied {
		http.Error(w, "This account still has records tied to it (transactions, "+
			"settlements, or linked card). Remove or move them first — an "+
			"account with history cannot be deleted.", http.StatusBadRequest)
		return
	}
	if _, err := a.Pool.Exec(ctx, `DELETE FROM account WHERE id = $1 AND household_id = $2`, id, hh); err != nil {
		http.Error(w, "delete account: "+err.Error(), 500)
		return
	}
	a.redirectRef(w, r, "/accounts", "Account deleted.")
}

// AccountForm nullable-field helpers.

func (f *AccountForm) cardOrNil() any {
	if f.CardType == "" {
		return nil
	}
	return f.CardType
}
func (f *AccountForm) creditLimitOrNil() any {
	if !f.HasCreditLim {
		return nil
	}
	return f.CreditLimit
}
func (f *AccountForm) stmtDayOrNil() any {
	if !f.HasStmtDay {
		return nil
	}
	return f.StatementDay
}
func (f *AccountForm) payDueOrNil() any {
	if !f.HasPayDue {
		return nil
	}
	return f.PaymentDue
}
func (f *AccountForm) openingDateOrNil() any {
	if f.OpeningDate == "" {
		return nil
	}
	return f.OpeningDate
}
func (f *AccountForm) parentOrNil() any {
	if f.ParentID == 0 {
		return nil
	}
	return f.ParentID
}

// fillParentOptions loads the credit-card accounts eligible to be a parent
// for the form's select (D19): all credit cards except the account being
// edited, and no grand-children (parents with their own parent are excluded).
// On a blank create form (type not chosen yet) the select is shown too —
// the handler silently ignores parent_id for non-credit-card types.
func (a *App) fillParentOptions(ctx context.Context, f *AccountForm) {
	if f.Type != "" && f.Type != "credit_card" {
		return
	}
	f.ParentOpts = true
	hh := sessionFromContext(ctx).Household
	excl := `a.id <> $2`
	exclID := f.ID
	if exclID == 0 {
		// Creating: no exclusion; $2 = 0 matches nothing.
		exclID = 0
	}
	rows, err := a.Pool.Query(ctx, `
		SELECT id, name FROM account a
		WHERE household_id = $1 AND account_type = 'credit_card' AND is_active
		  AND COALESCE(parent_id, 0) = 0 AND `+excl+`
		ORDER BY name`, hh, exclID)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var p Account
		if err := rows.Scan(&p.ID, &p.Name); err != nil {
			return
		}
		f.Parents = append(f.Parents, p)
	}
}
