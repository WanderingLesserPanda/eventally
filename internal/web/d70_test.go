// DB-backed tests for D70 (000023): the 'current' (Current Account) account
// type, and the card-pay form's pre-filled funding source (derived from
// settlement_funding; never stored, so nothing to keep correct).
// Skipped unless EVENTALLY_TEST_DSN is set (see recurring_gate2_test.go).
package web

import (
	"context"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/WanderingLesserPanda/eventally/internal/auth"
	"github.com/jackc/pgx/v5/pgxpool"
)

// d70Current creates a 'current' account (asset). Its success proves the
// widened CHECK from 000023.
func d70Current(t *testing.T, pool *pgxpool.Pool, hh int64, name string) int64 {
	t.Helper()
	var id int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO account (household_id, name, account_type, balance_type)
		 VALUES ($1,$2,'current','asset') RETURNING id`, hh, name).Scan(&id)
	if err != nil {
		t.Fatalf("current account %q: %v", name, err)
	}
	return id
}

// d70Settle records a settlement on card funded from src (0 = out-of-band,
// e.g. cash).
func d70Settle(t *testing.T, pool *pgxpool.Pool, hh, card, payer, src int64, amount string) {
	t.Helper()
	var id int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO settlement (household_id, account_id, amount, payment_date)
		 VALUES ($1,$2,$3,'2026-11-05') RETURNING id`, hh, card, amount).Scan(&id)
	if err != nil {
		t.Fatalf("settlement: %v", err)
	}
	var srcAny any
	if src > 0 {
		srcAny = src
	}
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO settlement_funding (household_id, settlement_id, user_id,
		                              source_account_id, method, amount)
		 VALUES ($1,$2,$3,$4,'transfer',$5)`, hh, id, payer, srcAny, amount); err != nil {
		t.Fatalf("settlement funding: %v", err)
	}
}

// TestD70CurrentTypeShape: the new type's label, default glyph, and registry
// membership (no DB needed).
func TestD70CurrentTypeShape(t *testing.T) {
	if got := acctTypeLabel("current"); got != "Current Account" {
		t.Fatalf("label: %q, want Current Account", got)
	}
	if got := accountIconDefault("current"); got != "lucide:landmark" {
		t.Fatalf("default glyph: %s, want lucide:landmark", got)
	}
	if !iconValid("lucide:landmark") {
		t.Fatal("lucide:landmark is not in the icon registry")
	}
}

// TestD70CurrentTypeSurface: the widened CHECK, the nav type row, and the
// account form's type select all carry the new type end to end.
func TestD70CurrentTypeSurface(t *testing.T) {
	a, pool := d30App(t)
	hh := d30Household(t, pool, "D70 Current")
	owner := d30User(t, pool, hh, "d70owner", "")
	d30Membership(t, pool, owner, hh, "owner")
	d70Current(t, pool, hh, "D70 Current Acc") // the widened CHECK

	sess := d37Session(t, a, hh, owner)

	body := d37Body(t, d37GET(t, a, sess, "/accounts"))
	if !strings.Contains(body, `href="/accounts?type=current"`) {
		t.Fatal("nav: the type tree has no /accounts?type=current row")
	}
	if !strings.Contains(body, `<span class="acct-type-name">Current Account</span>`) {
		t.Fatal("nav: the Current Account label is missing")
	}
	if !strings.Contains(body, `<span class="acct-type-badge">1</span></a>`) {
		t.Fatal("nav: the Current Account row should carry the live account count")
	}

	form := d37Body(t, d37GET(t, a, sess, "/accounts/new"))
	if !strings.Contains(form, `<option value="current"`) {
		t.Fatal("account form: the Type select has no current option")
	}
}

// TestD70PayPrefill: the pay form pre-selects the source account that
// funded the card's most recent funded settlement (the derived last-used
// source), skips an all-cash settlement, and never pre-selects a source
// that is no longer a valid option.
func TestD70PayPrefill(t *testing.T) {
	a, pool := d30App(t)
	ctx := context.Background()
	hh := d30Household(t, pool, "D70 Prefill")
	owner := d30User(t, pool, hh, "d70prefillowner", "")
	d30Membership(t, pool, owner, hh, "owner")

	card := d31Card(t, pool, hh, "D70 Prefill Card")
	sav := d30Account(t, pool, hh, "D70 Prefill Savings", 0)
	party := d30Party(t, pool, hh, "D70 Prefill Party", owner)
	d31Charge(t, pool, hh, card, party, "D70 charge", "300.00")

	sess := &auth.Session{ID: "d70pf", Household: hh, UserID: owner}
	getPay := func() string {
		t.Helper()
		rec := httptest.NewRecorder()
		a.handleCardPayGet(rec, d30Req(t, ctx, sess, "/cards/1/pay", card, nil))
		return rec.Body.String()
	}
	selected := func(acc int64) string {
		return `<option value="` + strconv.FormatInt(acc, 10) + `" selected>`
	}

	// No funded history yet: nothing pre-selected (today's behaviour).
	if b := getPay(); strings.Contains(b, selected(sav)) {
		t.Fatal("fresh card: the source select must not be pre-filled")
	}

	// One funded settlement: its source is pre-selected.
	d70Settle(t, pool, hh, card, owner, sav, "100.00")
	if b := getPay(); !strings.Contains(b, selected(sav)) {
		t.Fatal("funded settlement: the last-used source must be pre-selected")
	}

	// A newer all-cash settlement: the pre-fill skips it and keeps the
	// older funded source.
	d70Settle(t, pool, hh, card, owner, 0, "50.00")
	if b := getPay(); !strings.Contains(b, selected(sav)) {
		t.Fatal("cash settlement: the pre-fill must skip the unfunded leg")
	}

	// The source is archived: it drops out of the options, and a stale
	// remembered source is never pre-selected.
	if _, err := pool.Exec(context.Background(),
		`UPDATE account SET is_active = FALSE WHERE id = $1`, sav); err != nil {
		t.Fatalf("archive savings: %v", err)
	}
	b := getPay()
	if strings.Contains(b, selected(sav)) {
		t.Fatal("archived source: must not be pre-selected")
	}
	if strings.Contains(b, `value="`+strconv.FormatInt(sav, 10)+`"`) {
		t.Fatal("archived source: must not appear in the options at all")
	}
}
