// D58 tests: the accounts-page revamp.
//
// Stage 0 - viewer-scoped balances: the accounts-page balance (strip, card
// balance, utilisation, family roll-up) must equal opening + exactly the
// records the viewer's record list shows (the record list's own visibility
// predicate). Owner and All-view members keep the full ledger; a
// Related-view member sees their slice only; family roll-ups and the "N
// cards in this family" hint scope per member by the viewer's grant on that
// member.
//
// DB-backed parts are skipped unless EVENTALLY_TEST_DSN is set (the
// recurring_gate2_test.go convention).
package web

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/WanderingLesserPanda/eventally/internal/auth"
	"github.com/WanderingLesserPanda/eventally/internal/money"
	"github.com/jackc/pgx/v5/pgxpool"
)

// --- fixtures ----------------------------------------------------------------

// d58App returns an App with templates loaded on a fresh migrated
// throwaway database (the d30App pattern).
func d58App(t *testing.T) (*App, *pgxpool.Pool) {
	t.Helper()
	pool := testPool(t, testDSN(t))
	a, err := New(pool, "templates", t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return a, pool
}

// d58Acct creates an account of the given type / balance class under an
// optional parent (0 = top-level).
func d58Acct(t *testing.T, pool *pgxpool.Pool, hh int64, name, typ, balType string, parent int64) int64 {
	t.Helper()
	var pid any
	if parent > 0 {
		pid = parent
	}
	var id int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO account (household_id, name, account_type, balance_type, parent_id)
		 VALUES ($1,$2,$3,$4,$5) RETURNING id`, hh, name, typ, balType, pid).Scan(&id)
	if err != nil {
		t.Fatalf("account %q: %v", name, err)
	}
	return id
}

// d58Open sets the account's opening balance (cents).
func d58Open(t *testing.T, pool *pgxpool.Pool, acc int64, opening money.Money) {
	t.Helper()
	if _, err := pool.Exec(context.Background(),
		`UPDATE account SET opening_balance = $1 WHERE id = $2`, opening, acc); err != nil {
		t.Fatalf("opening %d: %v", acc, err)
	}
}

// d58Txn creates a pending record: amount (cents) moving origin -> dest
// (dest 0 = single-account), recorded by recordedBy.
func d58Txn(t *testing.T, pool *pgxpool.Pool, hh, recordedBy int64, desc string, amount money.Money, origin, dest int64) int64 {
	t.Helper()
	var did any
	if dest > 0 {
		did = dest
	}
	var id int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO "transaction" (household_id, recorded_by_user_id, transaction_date, class,
		                            total_amount, description, origin_account_id, destination_account_id)
		 VALUES ($1,$2, now()::date, 'expense', $3,$4,$5,$6) RETURNING id`,
		hh, recordedBy, amount, desc, origin, did).Scan(&id)
	if err != nil {
		t.Fatalf("txn %q: %v", desc, err)
	}
	return id
}

// d58Grant seeds a read-only account grant with the given view mode.
func d58Grant(t *testing.T, pool *pgxpool.Pool, hh, user, acc int64, viewMode string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO account_grant (user_id, household_id, account_id,
		 can_read, can_create, can_edit, can_delete, view_mode, edit_mode, delete_mode)
		 VALUES ($1,$2,$3, true, false, false, false, $4, 'Related', 'Related')`,
		user, hh, acc, viewMode); err != nil {
		t.Fatalf("grant %d->%d (%s): %v", user, acc, viewMode, err)
	}
}

// d58Split adds a split party to a record (splits must sum to the record
// total, so the amount is explicit).
func d58Split(t *testing.T, pool *pgxpool.Pool, hh, txn, party int64, amount money.Money) {
	t.Helper()
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO transaction_split (transaction_id, amount, household_id, party_id)
		 VALUES ($1,$2,$3,$4)`, txn, amount, hh, party); err != nil {
		t.Fatalf("split %d: %v", txn, err)
	}
}

// d58CardDue creates a top-level liability account with a payment due day
// and credit limit (the D58 status row + utilisation scale inputs). typ is
// "credit_card" or "loan"; dueDay 0 = no due day.
func d58CardDue(t *testing.T, pool *pgxpool.Pool, hh int64, name, typ string, dueDay int, limit money.Money) int64 {
	t.Helper()
	var dd any
	if dueDay > 0 {
		dd = dueDay
	}
	var id int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO account (household_id, name, account_type, balance_type, payment_due_day, credit_limit)
		 VALUES ($1,$2,$3,'liability',$4,$5) RETURNING id`,
		hh, name, typ, dd, limit).Scan(&id)
	if err != nil {
		t.Fatalf("account %q: %v", name, err)
	}
	return id
}

// d58Scoped seeds the shared Stage-0 household: owner O, Related-view member
// M (Related on sA and the card parent, All on sB and child c1, no grant on
// child c2), All-view member A (All on sA and the card parent, no grants on
// the children). Returns the actor ids and account ids.
func d58Scoped(t *testing.T, pool *pgxpool.Pool) (hh, o, m, ao, sA, sB, ca, c1, c2 int64) {
	t.Helper()
	hh = d30Household(t, pool, "d58-scoped-hh")
	o = d30User(t, pool, hh, "d58o", "")
	m = d30User(t, pool, hh, "d58m", "")
	ao = d30User(t, pool, hh, "d58ao", "")
	d30Membership(t, pool, o, hh, "owner")
	d30Membership(t, pool, m, hh, "member")
	d30Membership(t, pool, ao, hh, "member")
	d30HHGrant(t, pool, hh, o, true, true)
	d30HHGrant(t, pool, hh, m, true, false)
	d30HHGrant(t, pool, hh, ao, true, false)

	sA = d58Acct(t, pool, hh, "Savings A", "savings", "asset", 0)
	sB = d58Acct(t, pool, hh, "Savings B", "savings", "asset", 0)
	ca = d58Acct(t, pool, hh, "Card", "credit_card", "liability", 0)
	c1 = d58Acct(t, pool, hh, "Card Child 1", "credit_card", "liability", ca)
	c2 = d58Acct(t, pool, hh, "Card Child 2", "credit_card", "liability", ca)

	d58Open(t, pool, sA, 100000) // RM 1,000.00
	d58Open(t, pool, sB, 50000)  // RM 500.00
	d58Open(t, pool, c1, 1000)   // RM 10.00
	d58Open(t, pool, c2, 2000)   // RM 20.00

	// Records on sA: T1/T3 recorded by the owner with M not involved; T2 by M.
	d58Txn(t, pool, hh, o, "T1", 10000, sA, 0)
	d58Txn(t, pool, hh, m, "T2", 4000, sA, 0)
	d58Txn(t, pool, hh, o, "T3", 2500, sA, 0)
	// T4: a transfer sA -> sB recorded by the owner. M sees it via the All
	// grant on sB (the OTHER endpoint) and it must still count on sA.
	d58Txn(t, pool, hh, o, "T4", 10000, sA, sB)
	// T5: recorded by the owner; M is a split party (in the related slice).
	t5 := d58Txn(t, pool, hh, o, "T5", 3000, sA, 0)
	d58Split(t, pool, hh, t5, d30Party(t, pool, hh, "d58-party", m), 3000)

	// Card family records: F1/F4 owner-only; F2 by M (on the parent); F3 on c1.
	d58Txn(t, pool, hh, o, "F1", 6000, ca, 0)
	d58Txn(t, pool, hh, m, "F2", 2000, ca, 0)
	d58Txn(t, pool, hh, o, "F3", 1500, c1, 0)
	d58Txn(t, pool, hh, o, "F4", 900, c2, 0)

	d58Grant(t, pool, hh, m, sA, "Related")
	d58Grant(t, pool, hh, m, sB, "All")
	d58Grant(t, pool, hh, m, ca, "Related")
	d58Grant(t, pool, hh, m, c1, "All")
	d58Grant(t, pool, hh, ao, sA, "All")
	d58Grant(t, pool, hh, ao, ca, "All")
	return
}

// d58RecordList re-derives, on the test's own SQL, the record rows the
// viewer's record list shows on the given accounts (the record list's own
// visibility predicate), plus the opening balance, and sums them in Go with
// the shipped balance convention (card.go cardRecordedBalance): opening +
// charges (account as origin) - credits (account as destination). This is
// the ground truth the accounts-page aggregate is held to
// (permissions.md: the displayed total equals the sum of exactly the records
// the viewer's record list shows, with the account's opening balance).
func d58RecordList(t *testing.T, pool *pgxpool.Pool, a *App, ctx context.Context, hh, user int64, ids []int64) money.Money {
	t.Helper()
	p, err := a.permLoad(ctx, hh, user)
	if err != nil {
		t.Fatalf("permLoad: %v", err)
	}
	ph := inPh(ids)
	args := append([]any{hh}, toAny(ids)...)
	args = append(args, p.userID)
	var sum money.Money
	if err := pool.QueryRow(ctx,
		`SELECT COALESCE((SELECT SUM(x.opening_balance) FROM account x
		                  WHERE x.household_id = $1 AND x.id IN (`+ph+`)), 0)`,
		append([]any{hh}, toAny(ids)...)...).Scan(&sum); err != nil {
		t.Fatalf("opening: %v", err)
	}
	rows, err := pool.Query(ctx, `
		SELECT t.total_amount, t.origin_account_id, t.destination_account_id
		FROM "transaction" t
		WHERE t.household_id = $1 AND t.record_status <> 'void'
		  AND (t.origin_account_id IN (`+ph+`) OR t.destination_account_id IN (`+ph+`))
		  AND `+txnVisibleWhere(p, 2+len(ids), 1)+`
		ORDER BY t.id`, args...)
	if err != nil {
		t.Fatalf("record rows: %v", err)
	}
	defer rows.Close()
	in := map[int64]bool{}
	for _, id := range ids {
		in[id] = true
	}
	for rows.Next() {
		var amt money.Money
		var oID, dID *int64
		if err := rows.Scan(&amt, &oID, &dID); err != nil {
			t.Fatalf("row: %v", err)
		}
		if oID != nil && in[*oID] {
			sum += amt // charge: the account gave the money out
		}
		if dID != nil && in[*dID] {
			sum -= amt // credit: money landed on the account
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	return sum
}

// --- Stage 0: viewer-scoped balances -----------------------------------------

// TestD58ViewerScopedBalance pins the record-list predicate on the
// accounts-page balance. Owner and All-view members keep the full ledger;
// a Related-view member sees opening + exactly their slice (records they
// recorded, are a split party in, or that are visible via an All grant on
// the other endpoint of a movement); family roll-ups scope per member (a
// grant on the parent does not leak the children's records or opening).
func TestD58ViewerScopedBalance(t *testing.T) {
	a, pool := d58App(t)
	ctx := context.Background()
	hh, o, m, ao, sA, sB, ca, c1, c2 := d58Scoped(t, pool)

	bal := func(user int64, ids ...int64) money.Money {
		t.Helper()
		p, err := a.permLoad(ctx, hh, user)
		if err != nil {
			t.Fatalf("permLoad(%d): %v", user, err)
		}
		got, err := a.accountLiveBalance(ctx, p, hh, ids)
		if err != nil {
			t.Fatalf("accountLiveBalance: %v", err)
		}
		return got
	}
	check := func(name string, got, want money.Money) {
		if got != want {
			t.Errorf("%s = %s, want %s", name, got.Format("RM"), want.Format("RM"))
		}
	}

	// Owner: the full ledger (byte-identical to the unscoped computation).
	// Shipped convention (cardRecordedBalance): opening + charges (origin)
	// - credits (destination).
	check("owner sA", bal(o, sA), 129500)                 // 100000 + 10000 + 4000 + 2500 + 10000 + 3000
	check("owner sB", bal(o, sB), 40000)                  // 50000 - 10000 (the sA->sB transfer)
	check("owner card family", bal(o, ca, c1, c2), 13400) // 3000 + 10400

	// All-view member: the full ledger on granted accounts; the roll-up
	// covers the members they hold a grant on (ca only).
	check("all-view sA", bal(ao, sA), 129500)
	check("all-view card (ca only)", bal(ao, ca), 8000) // 0 + 6000 + 2000

	// Related member: opening + exactly their slice. sA keeps T2 (recorded),
	// T4 (All on the other endpoint), T5 (split party); T1/T3 are hidden.
	check("related sA", bal(m, sA), 117000) // 100000 + 4000 + 10000 + 3000
	check("related sB (All)", bal(m, sB), 40000)
	// Family roll-up scoped per member: ca keeps F2 only, c1 is full, c2
	// (no grant) contributes nothing - not even its opening.
	check("related card family", bal(m, ca, c1), 4500) // (0+2000) + (1000+1500)

	// List-vs-aggregate invariant: for every viewer class the aggregate
	// equals the sum of exactly the rows that viewer's record list shows.
	for _, tc := range []struct {
		name string
		user int64
		ids  []int64
	}{
		{"owner sA", o, []int64{sA}},
		{"owner sB", o, []int64{sB}},
		{"owner family", o, []int64{ca, c1, c2}},
		{"all-view sA", ao, []int64{sA}},
		{"related sA", m, []int64{sA}},
		{"related sB", m, []int64{sB}},
		{"related family", m, []int64{ca, c1}},
	} {
		got, err := func() (money.Money, error) {
			p, err := a.permLoad(ctx, hh, tc.user)
			if err != nil {
				return 0, err
			}
			return a.accountLiveBalance(ctx, p, hh, tc.ids)
		}()
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		want := d58RecordList(t, pool, a, ctx, hh, tc.user, tc.ids)
		if got != want {
			t.Errorf("%s: aggregate %s != record-list sum %s", tc.name, got.Format("RM"), want.Format("RM"))
		}
	}
}

// TestD58AccountsPageScoping pins the accounts page (hero strip, grid
// balances, family hint) per viewer class: every number is the sum of
// exactly what the viewer can see, and a family member with no grant is
// absent from the page entirely.
func TestD58AccountsPageScoping(t *testing.T) {
	a, pool := d58App(t)
	ctx := context.Background()
	hh, o, m, _, _, _, _, _, _ := d58Scoped(t, pool)

	get := func(u int64) string {
		t.Helper()
		s := &auth.Session{ID: "d58sess", Household: hh, UserID: u}
		r := httptest.NewRequest("GET", "/accounts", nil)
		rec := httptest.NewRecorder()
		a.listAccounts(rec, r.WithContext(contextWithSession(ctx, s)))
		if rec.Code != http.StatusOK {
			t.Fatalf("/accounts (user %d): %d %s", u, rec.Code, rec.Body.String())
		}
		return rec.Body.String()
	}

	ownerBody := get(o)
	for _, want := range []string{
		"Savings A",
		"RM 1,295.00", // sA balance
		"RM 400.00",   // sB balance
		"RM 1,695.00", // assets strip
		"RM 1,561.00", // net worth strip
		"RM 134.00",   // card family roll-up on the card card (rendered with a minus sign)
		"across 3 active accounts",
	} {
		if !strings.Contains(ownerBody, want) {
			t.Errorf("owner page missing %q", want)
		}
	}
	// The "N cards in this family" hint lands on the card card in Stage 2
	// (today it only renders in the asset branch, which has no children);
	// its scoping is asserted there.

	mBody := get(m)
	for _, want := range []string{
		"RM 1,170.00", // sA, their slice only
		"RM 400.00",   // sB (All)
		"RM 1,570.00", // assets strip
		"RM 1,525.00", // net worth strip
		"RM 45.00",    // card family roll-up, scoped per member
		"across 3 active accounts",
	} {
		if !strings.Contains(mBody, want) {
			t.Errorf("related-member page missing %q", want)
		}
	}
	if strings.Contains(mBody, "Card Child 2") {
		t.Errorf("member page must not name the child account they cannot read")
	}
}

// TestD58TypeFilter pins the ?type= filter: the chip row, the nav type tree
// (only while a type is selected), and the narrowed grid. Unknown type
// values behave like no filter.
func TestD58TypeFilter(t *testing.T) {
	a, pool := d58App(t)
	ctx := context.Background()
	hh, o, _, _, _, _, _, _, _ := d58Scoped(t, pool)

	get := func(u int64, suffix string) string {
		t.Helper()
		s := &auth.Session{ID: "d58sess", Household: hh, UserID: u}
		req := httptest.NewRequest("GET", "/accounts"+suffix, nil)
		w := httptest.NewRecorder()
		a.listAccounts(w, req.WithContext(contextWithSession(ctx, s)))
		if w.Code != http.StatusOK {
			t.Fatalf("GET /accounts%s (user %d): %d %s", suffix, u, w.Code, w.Body.String())
		}
		return w.Body.String()
	}

	// D69: unfiltered: the accordion row keeps its board link, the caret is a
	// dedicated toggle button, and the type list renders expanded on every
	// /accounts page (D69 supersedes D58a's collapsed default). The All chip
	// is active.
	allBody := get(o, "")
	for _, want := range []string{
		`<div class="acct-tree" x-data="{ open: true }">`,
		`<div class="acct-nav-row active">`,
		`<a href="/accounts" class="acct-nav-link">Accounts</a>`,
		`<button type="button" class="acct-caret-btn open" :class="{ open: open }"`,
		`<div class="acct-type-list open" :class="{ open: open }">`,
		`<a class="acct-chip active" href="/accounts">All (3)</a>`,
		`<a class="acct-chip" href="/accounts?type=savings">Savings (2)</a>`,
		`<a class="acct-chip" href="/accounts?type=credit_card">Credit card (1)</a>`,
	} {
		if !strings.Contains(allBody, want) {
			t.Errorf("unfiltered page missing %q", want)
		}
	}
	if strings.Contains(allBody, "acct-nav-head") {
		t.Errorf("unfiltered page: the old caret-in-anchor row must be gone (D69)")
	}
	if n := strings.Count(allBody, "acct-type-badge"); n != 8 {
		t.Errorf("unfiltered accordion must list all 8 types (badge each), got %d badges", n)
	}

	// Filtered: the accordion renders expanded (list carries the open
	// class) with the active row highlighted, plus the active chip and a
	// grid narrowed to the selected type.
	body := get(o, "?type=credit_card")
	for _, want := range []string{
		`<div class="acct-tree" x-data="{ open: true }">`,
		`<div class="acct-nav-row active">`,
		`<a href="/accounts" class="acct-nav-link">Accounts</a>`,
		`<button type="button" class="acct-caret-btn open" :class="{ open: open }"`,
		`<div class="acct-type-list open"`,
		`class="acct-type-row active" href="/accounts?type=credit_card"`,
		`<a class="acct-chip active" href="/accounts?type=credit_card">Credit card (1)</a>`,
		`<a class="acct-chip" href="/accounts">All (3)</a>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("filtered page missing %q", want)
		}
	}
	if n := strings.Count(body, "acct-type-badge"); n != 8 {
		t.Errorf("nav type tree must render all 8 types (badge each), got %d badges", n)
	}
	if strings.Contains(body, "Savings A") || strings.Contains(body, "Savings B") {
		t.Errorf("filtered grid must not show savings accounts")
	}

	// Unknown type value: identical to the unfiltered page (expanded tree,
	// All chip active).
	unknown := get(o, "?type=bogus")
	if !strings.Contains(unknown, `<div class="acct-type-list open" :class="{ open: open }">`) {
		t.Errorf("unknown type must render the tree expanded like the unfiltered page (D69)")
	}
	if !strings.Contains(unknown, `<a class="acct-chip active" href="/accounts">All (3)</a>`) {
		t.Errorf("unknown type must behave like no filter (All chip active)")
	}
	if strings.Contains(unknown, "Savings A") != strings.Contains(allBody, "Savings A") {
		t.Errorf("unknown type must render the same grid as no filter")
	}
}

// --- Stage 2: status row + utilisation scale + hover actions ------------------

// TestD58aPayStatus pins the D58 status-row rule (item 2, confirmed): the
// amber "due soon" state is within 7 days including today, credit cards
// only; every other type is always the grey "Payment day N"; no due day (or
// an out-of-range one) means no row.
func TestD58aPayStatus(t *testing.T) {
	now := time.Date(2026, 3, 10, 15, 0, 0, 0, time.UTC)
	cases := []struct {
		name    string
		typ     string
		hasDue  bool
		dueDay  int64
		wantTxt string
		wantDue bool
	}{
		{"credit due today", "credit_card", true, 10, "Payment due 10 Mar", true},
		{"credit due in 7 days (boundary)", "credit_card", true, 17, "Payment due 17 Mar", true},
		{"credit due in 8 days", "credit_card", true, 18, "Payment day 18", false},
		{"loan due in 7 days stays grey", "loan", true, 17, "Payment day 17", false},
		{"no due day", "credit_card", false, 17, "", false},
		{"day 0", "credit_card", true, 0, "", false},
		{"day 32", "credit_card", true, 32, "", false},
	}
	for _, c := range cases {
		if txt, due := payStatus(c.typ, c.hasDue, c.dueDay, now); txt != c.wantTxt || due != c.wantDue {
			t.Errorf("%s: got (%q,%v), want (%q,%v)", c.name, txt, due, c.wantTxt, c.wantDue)
		}
	}
	// Year boundary: 2026-12-30, day 1 -> Jan 1 two days out (amber).
	ny := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	if txt, due := payStatus("credit_card", true, 1, ny); txt != "Payment due 1 Jan" || !due {
		t.Errorf("year boundary: got (%q,%v), want (\"Payment due 1 Jan\",true)", txt, due)
	}
	// Nonexistent day: 2026-02-01 (non-leap), day 31 -> Mar 31, grey.
	feb := time.Date(2026, 2, 1, 9, 0, 0, 0, time.UTC)
	if txt, due := payStatus("credit_card", true, 31, feb); txt != "Payment day 31" || due {
		t.Errorf("nonexistent day: got (%q,%v), want (\"Payment day 31\",false)", txt, due)
	}
}

// TestD58aUtilBand pins the utilisation colour scale boundaries: green
// below 50%, amber 50-80%, red above 80.
func TestD58aUtilBand(t *testing.T) {
	for f, want := range map[float64]string{
		0:    "u-low",
		0.49: "u-low",
		0.5:  "u-mid",
		0.79: "u-mid",
		0.8:  "u-mid",
		0.81: "u-high",
		1.2:  "u-high",
	} {
		if got := utilBand(f); got != want {
			t.Errorf("utilBand(%v) = %q, want %q", f, got, want)
		}
	}
}

// TestD58aStatusRowAndBands pins the page level: the per-card status row
// (credit card amber "due soon", loan always grey, no row without a due
// day), the utilisation colour scale, and the hover-action overlay (Record
// / Edit / the Archive POST with its CSRF input).
func TestD58aStatusRowAndBands(t *testing.T) {
	a, pool := d58App(t)
	ctx := context.Background()
	hh := d30Household(t, pool, "d58a-status-hh")
	o := d30User(t, pool, hh, "d58a-o", "")
	d30Membership(t, pool, o, hh, "owner")
	d30HHGrant(t, pool, hh, o, true, true)

	now := time.Now()
	dueSoonDay := now.AddDate(0, 0, 2).Day() // next occurrence: 2 days out
	farDay := now.AddDate(0, 0, 10).Day()    // next occurrence: 10 days out

	one := d58CardDue(t, pool, hh, "Card One", "credit_card", dueSoonDay, 100000)
	two := d58CardDue(t, pool, hh, "Card Two", "credit_card", farDay, 100000)
	three := d58CardDue(t, pool, hh, "Card Three", "credit_card", 0, 100000)
	loan := d58CardDue(t, pool, hh, "Loan Four", "loan", dueSoonDay, 0)
	d58Open(t, pool, one, 30000)   // 30% -> u-low
	d58Open(t, pool, two, 70000)   // 70% -> u-mid
	d58Open(t, pool, three, 95000) // 95% -> u-high

	s := &auth.Session{ID: "d58asess", Household: hh, UserID: o}
	req := httptest.NewRequest("GET", "/accounts", nil)
	w := httptest.NewRecorder()
	a.listAccounts(w, req.WithContext(contextWithSession(ctx, s)))
	if w.Code != http.StatusOK {
		t.Fatalf("/accounts: %d %s", w.Code, w.Body.String())
	}
	body := w.Body.String()

	// Each card's block is the span from its own anchor (the href carries
	// the account id, so the check is independent of the grid's render
	// order) to the start of the next card (or the page footer for the
	// last one).
	block := func(id int64) string {
		t.Helper()
		anchor := fmt.Sprintf(`<a class="acct-card liab" href="/accounts/%d" @click.prevent="openDrawer(%d)">`, id, id)
		i := strings.Index(body, anchor)
		if i < 0 {
			t.Fatalf("no card anchor for account %d", id)
		}
		rest := body[i+len(anchor):]
		j := strings.Index(rest, `<div class="acct-item">`)
		k := strings.Index(rest, `<footer class="footer">`)
		end := len(rest)
		if j >= 0 && (k < 0 || j < k) {
			end = j
		} else if k >= 0 {
			end = k
		}
		return rest[:end]
	}

	bOne := block(one)
	if !strings.Contains(bOne, `<div class="acct-status due"><span class="dot"></span>Payment due `) {
		t.Errorf("Card One: amber due-soon row missing")
	}
	if !strings.Contains(bOne, `<span class="u-low" style="width: 30%">`) {
		t.Errorf("Card One: 30%% utilisation must band u-low")
	}
	bTwo := block(two)
	if !strings.Contains(bTwo, `<div class="acct-status"><span class="dot"></span>Payment day `+strconv.Itoa(int(farDay))) {
		t.Errorf("Card Two: grey payment-day row missing (far day %d)", farDay)
	}
	if !strings.Contains(bTwo, `<span class="u-mid" style="width: 70%">`) {
		t.Errorf("Card Two: 70%% utilisation must band u-mid")
	}
	bThree := block(three)
	if strings.Contains(bThree, "acct-status") {
		t.Errorf("Card Three: no due day must mean no status row")
	}
	if !strings.Contains(bThree, `<span class="u-high" style="width: 95%">`) {
		t.Errorf("Card Three: 95%% utilisation must band u-high")
	}
	bLoan := block(loan)
	if !strings.Contains(bLoan, `<div class="acct-status"><span class="dot"></span>Payment day `+strconv.Itoa(int(dueSoonDay))) {
		t.Errorf("Loan Four: a loan is always the grey Payment-day row, never amber")
	}

	// Hover actions: one overlay per active card (4 here), each with the
	// Record link, the Edit link, and the Archive POST form (CSRF input
	// rendered by the csrf partial).
	if n := strings.Count(body, `<div class="acct-actions">`); n != 4 {
		t.Errorf("each active card must carry the hover-action overlay, got %d", n)
	}
	for _, want := range []string{
		`<a class="row-act" href="/capture">Add txn</a>`,
		`action="/accounts/` + strconv.FormatInt(one, 10) + `/archive"`,
		`<a class="row-act" href="/accounts/` + strconv.FormatInt(loan, 10) + `">Edit</a>`,
		`name="csrf"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page missing hover action %q", want)
		}
	}
}

// --- Stage 3: in-page detail drawer ------------------------------------------

// TestD58cMobileBar pins the D58c mobile app bar markup: the bar (mascot
// slot, wordmark, the Lucide book-bookmark/book-open-text toggle since
// D73a), the scrim, and the pane's
// close-x are present in the daily layout. D58a: the bar is app-wide, so a
// settings layout page carries the same bar + scrim (the hamburger drawer
// works on settings pages too). D68 (2026-12-09): the bar is now the
// desktop app bar as well, so it shows at >=761px too; the <=760px
// behaviour is checked by Playwright.
func TestD58cMobileBar(t *testing.T) {
	a, pool := d58App(t)
	ctx := context.Background()
	hh, o, _, _, _, _, _, _, _ := d58Scoped(t, pool)

	s := &auth.Session{ID: "d58c", Household: hh, UserID: o}
	w := httptest.NewRecorder()
	a.listAccounts(w, d30Req(t, ctx, s, "/accounts", 0, nil))
	body := w.Body.String()
	for _, want := range []string{
		`class="m-bar"`,
		`class="m-mascot"`,
		`class="m-wordmark">Eventally`,
		`class="m-book"`,
		`'/static/lucide/lucide.svg#book-bookmark'`,
		`'/static/lucide/lucide.svg#book-open-text'`,
		`class="m-scrim"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("daily /accounts missing mobile bar markup %q", want)
		}
	}
	// D63a: the drawer's "X" close button is gone - closing is the book
	// toggle + scrim tap, so the X markup must not render at all.
	if strings.Contains(body, `class="m-close"`) || strings.Contains(body, "la-times") {
		t.Errorf("D63a: the drawer m-close X button is back in the daily layout")
	}
	if strings.Contains(body, "shell-daily") {
		t.Errorf("D58a dropped the shell-daily class: the bar is app-wide")
	}

	// D58a: the settings layout carries the same bar + scrim. Go through
	// the full router with a real cookie session (the settings routes
	// enforce their gates in middleware, not the handler).
	body = d37Page(t, a, d37Session(t, a, hh, o), "/settings/household")
	for _, want := range []string{
		`class="m-bar"`,
		`class="m-book"`,
		`class="m-scrim"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("settings page missing mobile bar markup %q", want)
		}
	}
	if strings.Contains(body, `class="m-close"`) {
		t.Errorf("D63a: the drawer m-close X button is back in the settings layout")
	}
}

// TestD58bDrawer pins the drawer fragment: the family table (partial
// visibility: unreadable members are absent from both the table and the
// total), the limit/available section, the action links (Record settlement
// is credit-only), and the 404/403 gates.
func TestD58bDrawer(t *testing.T) {
	a, pool := d58App(t)
	ctx := context.Background()
	hh, o, m, ao, sA, _, ca, _, c2 := d58Scoped(t, pool)

	// A standalone card with a limit (the limit/available section).
	lim := d58CardDue(t, pool, hh, "Limit Card", "credit_card", 0, 50000)
	d58Open(t, pool, lim, 35000) // 70% -> u-mid, RM 150.00 available

	get := func(u int64, id int64) (int, string) {
		t.Helper()
		s := &auth.Session{ID: "d58b", Household: hh, UserID: u}
		req := d30Req(t, ctx, s, "/accounts/"+strconv.FormatInt(id, 10)+"/drawer", id, nil)
		w := httptest.NewRecorder()
		a.handleAccountDrawer(w, req)
		return w.Code, w.Body.String()
	}

	// Owner, the card parent: full family table (3 members), roll-up total,
	// the credit-only actions.
	code, body := get(o, ca)
	if code != http.StatusOK {
		t.Fatalf("drawer (owner, card) = %d, want 200", code)
	}
	for _, want := range []string{
		`<td>Card</td>`,
		`<span class="role-tag">Parent</span>`,
		`<td>Card Child 1</td>`,
		`<td>Card Child 2</td>`,
		`Family total`,
		`RM 134.00`, // visible family roll-up (8000 + 2500 + 2900 cents/100)
		`<a class="btn-primary" href="/accounts/` + strconv.FormatInt(ca, 10) + `">Edit</a>`,
		`<a class="btn" href="/cards/` + strconv.FormatInt(ca, 10) + `/pay">Record settlement</a>`,
		`action="/accounts/` + strconv.FormatInt(ca, 10) + `/archive"`,
		`name="csrf"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("owner card drawer missing %q", want)
		}
	}
	if n := strings.Count(body, `role-tag`); n != 3 {
		t.Errorf("owner card drawer: family table must list 3 members, got %d role tags", n)
	}

	// Related-view member M on the same parent: c2 (no grant) is absent from
	// the table AND the total (2000 + 2500 = 4500).
	code, body = get(m, ca)
	if code != http.StatusOK {
		t.Fatalf("drawer (member M, card) = %d, want 200", code)
	}
	if strings.Contains(body, "Card Child 2") {
		t.Errorf("member M drawer must not list the child they hold no grant on")
	}
	if !strings.Contains(body, "Card Child 1") {
		t.Errorf("member M drawer must list the child they hold an All grant on")
	}
	if !strings.Contains(body, "RM 45.00") {
		t.Errorf("member M drawer family total must be the visible slice (RM 45.00)")
	}

	// Standalone card with a limit: the limit/available section, no family
	// table, no settlement link would be wrong here (it IS credit).
	code, body = get(o, lim)
	if code != http.StatusOK {
		t.Fatalf("drawer (owner, limit card) = %d, want 200", code)
	}
	for _, want := range []string{
		`RM 350.00`,
		`<span class="u-mid" style="width: 70%">`,
		`70% of RM 500.00 used`,
		// D58a: the labelled two-column stats row (the available value left
		// the bar caption and got its own labelled row).
		`<span class="drawer-stat-label">Credit limit</span>`,
		`<span class="drawer-stat-val">RM 500.00</span>`,
		`<span class="drawer-stat-label">Available</span>`,
		`<span class="drawer-stat-val">RM 150.00</span>`,
		`Record settlement`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("limit card drawer missing %q", want)
		}
	}
	if strings.Contains(body, "available</span>") {
		t.Errorf("limit card drawer: the available value must live in the stats row, not the bar caption")
	}
	if strings.Contains(body, "Card family") {
		t.Errorf("standalone card must not show a family table")
	}

	// Savings account: no settlement link (credit-only), no family table.
	code, body = get(o, sA)
	if code != http.StatusOK {
		t.Fatalf("drawer (owner, savings) = %d, want 200", code)
	}
	if strings.Contains(body, "Record settlement") {
		t.Errorf("savings drawer must not offer Record settlement (credit-only)")
	}
	if strings.Contains(body, "Card family") {
		t.Errorf("savings drawer must not show a family table")
	}

	// Unknown id: 404.
	code, _ = get(o, 999999999)
	if code != http.StatusNotFound {
		t.Errorf("unknown id = %d, want 404", code)
	}
	// No grant on c2 for All-view member A: 403.
	code, _ = get(ao, c2)
	if code != http.StatusForbidden {
		t.Errorf("no-grant drawer = %d, want 403", code)
	}
}
