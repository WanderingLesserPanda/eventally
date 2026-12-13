// D73 DB-backed tests: the top-right nav cluster (Setup gear + bell + avatar)
// in the app bar (goal 2026-12-11_d73-d75; ADR 0014). Verifies at the router
// level (real middleware + routes, session cookie):
//   - daily pages carry the Setup gear (Lucide settings glyph) + the bell +
//     the avatar (the session user's initial); the settings entry is the
//     Setup gear, not the old cog-btn; Sign out is in the avatar dropdown and
//     the pane footer is gone; the dropdown carries the display name + email;
//   - settings pages carry Back-to-Home instead of the Setup gear.
//
// Skipped unless EVENTALLY_TEST_DSN is set (harness: recurring_gate2_test.go).
package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/WanderingLesserPanda/eventally/internal/auth"
	"github.com/jackc/pgx/v5/pgxpool"
)

// d73Seed builds a household + one owner with a known display name + email so
// the avatar initial + dropdown content are deterministic.
func d73Seed(t *testing.T, pool *pgxpool.Pool) (hh, owner int64) {
	t.Helper()
	ctx := context.Background()
	if err := pool.QueryRow(ctx,
		`INSERT INTO household (name, base_currency, language, first_day_of_week)
		 VALUES ('D73 household','MYR','en',1) RETURNING id`).Scan(&hh); err != nil {
		t.Fatalf("household: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO app_user (default_household_id, username, display_name, email, password_hash)
		 VALUES ($1,'d73_owner','Aisha Rahman','aisha@eventally.test','x') RETURNING id`, hh).Scan(&owner); err != nil {
		t.Fatalf("user: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO household_member (user_id, household_id, role) VALUES ($1,$2,'owner')`, owner, hh); err != nil {
		t.Fatalf("membership: %v", err)
	}
	return hh, owner
}

func d73Get(t *testing.T, a *App, sess *auth.Session, path string) string {
	t.Helper()
	r := httptest.NewRequest("GET", path, nil)
	r.AddCookie(&http.Cookie{Name: auth.CookieName, Value: sess.ID})
	rec := httptest.NewRecorder()
	a.Router().ServeHTTP(rec, r)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: status %d, want 200", path, rec.Code)
	}
	return rec.Body.String()
}

func d73In(t *testing.T, page, body, frag string) {
	t.Helper()
	if !strings.Contains(body, frag) {
		t.Errorf("GET %s: body missing %q", page, frag)
	}
}
func d73NotIn(t *testing.T, page, body, frag string) {
	t.Helper()
	if strings.Contains(body, frag) {
		t.Errorf("GET %s: body unexpectedly contains %q", page, frag)
	}
}

// TestD73DailyCluster: every daily page carries the Setup gear + the bell +
// the avatar (the user's initial); the settings entry is the Setup gear; Sign
// out is in the avatar dropdown (the pane footer is gone); the dropdown shows
// the display name + email.
func TestD73DailyCluster(t *testing.T) {
	pool := testPool(t, testDSN(t))
	a, err := New(pool, "templates", t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	hh, owner := d73Seed(t, pool)
	sess, err := a.Sessions.Create(context.Background(), hh, owner, "d73-test", "127.0.0.1")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	for _, path := range []string{"/", "/capture", "/txns", "/accounts"} {
		body := d73Get(t, a, sess, path)
		// The cluster is present in the app bar.
		d73In(t, path, body, `class="m-cluster"`)
		// The Setup gear (Lucide settings glyph) is the settings entry.
		d73In(t, path, body, `lucide.svg#settings`)
		d73In(t, path, body, `lucide.svg#bell`)
		// The avatar carries the user's initial (Aisha Rahman -> A).
		d73In(t, path, body, `class="avatar-initial">A`)
		// The dropdown carries the display name + email.
		d73In(t, path, body, `>Aisha Rahman</div>`)
		d73In(t, path, body, `>aisha@eventally.test</div>`)
		// Sign out is in the avatar dropdown; the pane footer is gone.
		d73In(t, path, body, `class="dd-row">Sign out</button>`)
		d73NotIn(t, path, body, `<div class="side-foot">`)
		d73NotIn(t, path, body, `cog-btn`)
		// No Back-to-Home pill on daily.
		d73NotIn(t, path, body, `back-home`)
	}
}

// TestD73SettingsCluster: settings pages carry Back-to-Home (no Setup gear);
// the bell + avatar (with Sign out) are still present; the pane footer is gone.
func TestD73SettingsCluster(t *testing.T) {
	pool := testPool(t, testDSN(t))
	a, err := New(pool, "templates", t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	hh, owner := d73Seed(t, pool)
	sess, err := a.Sessions.Create(context.Background(), hh, owner, "d73-test", "127.0.0.1")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	for _, path := range []string{"/settings/household", "/settings/categories", "/settings/sync"} {
		body := d73Get(t, a, sess, path)
		// Back-to-Home (the settings entry), no Setup gear.
		d73In(t, path, body, `class="back-home" href="/">`)
		d73In(t, path, body, `>Back to Home</span></a>`)
		d73NotIn(t, path, body, `lucide.svg#settings`)
		// The bell + avatar (with the initial + Sign out) are still present.
		d73In(t, path, body, `lucide.svg#bell`)
		d73In(t, path, body, `class="avatar-initial">A`)
		d73In(t, path, body, `class="dd-row">Sign out</button>`)
		d73NotIn(t, path, body, `<div class="side-foot">`)
	}
}
