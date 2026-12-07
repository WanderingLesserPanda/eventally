// D58a tests: the 2026-12-07 mockup-conformance pass on the accounts
// revamp (vault Inbox/2026-12-07_d58a-mockup-conformance-decisions.md):
// the nav type accordion (collapsed caret right, expands down on click or
// on an active filter), the mockup card anatomy (group totals, type tag +
// institution placement, hover "Add txn" copy, no minus on owed balances),
// the liability card's labelled stats row, the card's due/status line, the
// drawer's "Due N Mon" pill + payment line + access pills, and the app-wide
// mobile bar (the hamburger drawer now works on settings pages too).
package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/WanderingLesserPanda/eventally/internal/auth"
)

// TestD58aSectionTotalsAndAnatomy pins the mockup card anatomy: each
// section head carries the summed live total (scoped like the strip),
// asset cards put the type tag + balance on the bottom row (icon + name +
// institution on top), liability cards carry the type/institution sub line
// with the balance on the top row (no minus sign), and the hover overlay
// copy is "Add txn".
func TestD58aSectionTotalsAndAnatomy(t *testing.T) {
	a, pool := d58App(t)
	ctx := context.Background()
	hh, o, _, _, _, _, _, _, _ := d58Scoped(t, pool)

	s := &auth.Session{ID: "d58aa", Household: hh, UserID: o}
	w := httptest.NewRecorder()
	a.listAccounts(w, d30Req(t, ctx, s, "/accounts", 0, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET /accounts: status %d, want 200", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{
		// Section heads: the summed live totals, equal to the hero strip
		// values in the d58Scoped fixture (assets RM 1,695.00, the card
		// family roll-up RM 134.00).
		`<span class="acct-group-total">RM 1,695.00</span>`,
		`<span class="acct-group-total">RM 134.00</span>`,
		// Asset card anatomy: name + (empty) institution on top, type tag +
		// balance on the bottom row.
		`<span class="acct-sub"></span>`,
		`<span class="acct-type-tag">Savings</span>`,
		`<span class="acct-bal">RM 1,295.00</span>`,
		`<span class="acct-bal">RM 400.00</span>`,
		// Liability card anatomy: the type sub line and the top-row balance.
		// (The "N cards in this family" hint is the deferred Stage-2 item,
		// see the d58_test.go Stage-0 note.)
		`<span class="acct-sub">Credit card</span>`,
		`<span class="acct-bal owed">RM 134.00</span>`,
		// Hover overlay copy per the mockup.
		`<a class="row-act" href="/capture">Add txn</a>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("accounts page missing mockup anatomy %q", want)
		}
	}
	if strings.Contains(body, `acct-bal owed">−`) {
		t.Errorf("liability card must not render a minus sign on its balance")
	}
}

// TestD58aDrawerDueAccess pins the card's due presentation: a credit card
// with a payment due day carries the "Due N <Mon>" pill on the drawer head
// and the payment section's due line (with the statement day when set), the
// labelled Credit limit | Available stats row, and the access section's
// owner pill + All-view member caption. The card face carries the grey
// "Payment day N" status line when the next due is outside the amber
// window.
func TestD58aDrawerDueAccess(t *testing.T) {
	a, pool := d58App(t)
	ctx := context.Background()

	hh := d30Household(t, pool, "d58a-due-hh")
	o := d30User(t, pool, hh, "d58ao", "")
	m := d30User(t, pool, hh, "d58am", "")
	d30Membership(t, pool, o, hh, "owner")
	d30Membership(t, pool, m, hh, "member")
	d30HHGrant(t, pool, hh, o, true, true)
	d30HHGrant(t, pool, hh, m, true, false)

	card := d58CardDue(t, pool, hh, "Due Card", "credit_card", 5, 50000) // RM 500.00 limit
	if _, err := pool.Exec(ctx,
		`UPDATE account SET statement_day = 25 WHERE id = $1`, card); err != nil {
		t.Fatalf("statement day: %v", err)
	}
	d58Grant(t, pool, hh, m, card, "All")

	// Drawer fragment (served by GET /accounts/{id}/drawer, injected in
	// page).
	s := &auth.Session{ID: "d58ad", Household: hh, UserID: o}
	w := httptest.NewRecorder()
	a.handleAccountDrawer(w, d30Req(t, ctx, s, "/accounts/"+strconv.FormatInt(card, 10)+"/drawer", card, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET /accounts/%d/drawer: status %d, want 200", card, w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{
		// Header pill + payment section due line (the day text itself is
		// date-dependent, so the pins stop at the label).
		`<span class="due-pill">Due `,
		`class="drawer-due"><b>Due `,
		` · statement day 25`,
		// Labelled stats row.
		`<span class="drawer-stat-label">Credit limit</span>`,
		`<span class="drawer-stat-label">Available</span>`,
		`<span class="drawer-stat-val">RM 500.00</span>`,
		// Access section: owner pill + All-view member caption.
		`<span class="access-pill">All</span>`,
		`can see all records for this account`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("drawer fragment missing due/access markup %q", want)
		}
	}

	// Card face on the accounts page: the grey payment-day status line
	// (the next due is outside the 7-day amber window on every run date).
	w2 := httptest.NewRecorder()
	a.listAccounts(w2, d30Req(t, ctx, s, "/accounts", 0, nil))
	if w2.Code != http.StatusOK {
		t.Fatalf("GET /accounts: status %d, want 200", w2.Code)
	}
	page := w2.Body.String()
	for _, want := range []string{
		// The text itself is date-dependent ("Payment due N Mon" inside the
		// amber window, "Payment day N" outside) - the stable pin is the
		// row + dot + the "Payment" label both states share.
		`<div class="acct-status"><span class="dot"></span>Payment`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("accounts page missing card-face status line %q", want)
		}
	}
}
