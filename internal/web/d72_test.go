// DB-backed tests for D72: the merchant edit page (GET /merchants/{id})
// must render. It used to 500 with SQLSTATE 42702 - the load query selected
// unqualified id/name while JOINing merchant to category (both tables have
// those columns); the query now reuses the qualified merchantSelect.
// Skipped unless EVENTALLY_TEST_DSN is set.
package web

import (
	"context"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// d72Merchant inserts a merchant; catID 0 means no default category.
func d72Merchant(t *testing.T, pool *pgxpool.Pool, hh int64, name string, catID int64) int64 {
	t.Helper()
	var cat any
	if catID > 0 {
		cat = catID
	}
	var id int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO merchant (household_id, name, default_category_id, country, notes)
		 VALUES ($1,$2,$3,'MY','') RETURNING id`, hh, name, cat).Scan(&id)
	if err != nil {
		t.Fatalf("insert merchant %q: %v", name, err)
	}
	return id
}

// TestD72MerchantEditPage: the edit page renders 200 with the name
// pre-filled, with and without a default category (the NULL scan path).
func TestD72MerchantEditPage(t *testing.T) {
	a, pool := d30App(t)
	hh := d30Household(t, pool, "D72 Merchant")
	owner := d30User(t, pool, hh, "d72owner", "")
	d30Membership(t, pool, owner, hh, "owner")

	var catID int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO category (household_id, name, transaction_class)
		 VALUES ($1,'D72 Coffee','expense') RETURNING id`, hh).Scan(&catID)
	if err != nil {
		t.Fatalf("category: %v", err)
	}

	withCat := d72Merchant(t, pool, hh, "D72 Shop Coffee", catID)
	noCat := d72Merchant(t, pool, hh, "D72 Shop Plain", 0)

	sess := d37Session(t, a, hh, owner)

	for _, tc := range []struct {
		label   string
		id      int64
		merch   string
	}{
		{"with default category", withCat, "D72 Shop Coffee"},
		{"without default category", noCat, "D72 Shop Plain"},
	} {
		rec := d37GET(t, a, sess, "/merchants/"+strconv.FormatInt(tc.id, 10))
		body := d37Body(t, rec)
		if !strings.Contains(body, "Edit Merchant") {
			// D89 re-pinned: D83+D84 replaced the page <h1>Edit merchant</h1>
			// with the modal title <h3>Edit Merchant</h3> and this pin was
			// never updated (latent since b4da44d - CI runs container tests,
			// not the Go suite, so it stayed red unnoticed).
			t.Fatalf("%s: edit page status %d: %s", tc.label, rec.Code, body[:min(300, len(body))])
		}
		if !strings.Contains(body, "name=\"name\" value=\""+tc.merch+"\"") {
			t.Fatalf("%s: the name input is not pre-filled with %q", tc.label, tc.merch)
		}
	}
}

// TestD72MerchantDeactivate: the row deactivates and the list keeps it.
func TestD72MerchantDeactivate(t *testing.T) {
	a, pool := d30App(t)
	ctx := context.Background()
	hh := d30Household(t, pool, "D72 Deactivate")
	owner := d30User(t, pool, hh, "d72deactowner", "")
	d30Membership(t, pool, owner, hh, "owner")

	id := d72Merchant(t, pool, hh, "D72 Deact Shop", 0)
	sess := d37Session(t, a, hh, owner)

	rec := httptest.NewRecorder()
	a.handleMerchantDelete(rec, d30Req(t, ctx, sess, "/merchants/"+strconv.FormatInt(id, 10), id, nil))
	if rec.Code != 303 {
		t.Fatalf("deactivate: status %d, want 303: %s", rec.Code, rec.Body.String()[:min(300, rec.Body.Len())])
	}
	var active bool
	if err := pool.QueryRow(ctx,
		`SELECT is_active FROM merchant WHERE id = $1`, id).Scan(&active); err != nil {
		t.Fatalf("load merchant: %v", err)
	}
	if active {
		t.Fatal("merchant should be inactive after deactivation")
	}
}
