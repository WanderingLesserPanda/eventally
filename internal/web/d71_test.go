// DB-backed tests for D71: the Merchants and Parties list pages carry a
// pane-header subtitle (same slot as the Categories line), replacing the
// old in-card description lines. Skipped unless EVENTALLY_TEST_DSN is set.
package web

import (
	"strings"
	"testing"
)

// TestD71PaneSubtitles: both list pages render their one-liner in the pane
// header, the old in-card descriptions are gone, and the form pages stay
// subtitle-free (the line belongs to the list, not the form).
func TestD71PaneSubtitles(t *testing.T) {
	a, pool := d30App(t)
	hh := d30Household(t, pool, "D71 Subtitles")
	owner := d30User(t, pool, hh, "d71owner", "")
	d30Membership(t, pool, owner, hh, "owner")

	sess := d37Session(t, a, hh, owner)

	mbody := d37Body(t, d37GET(t, a, sess, "/merchants"))
	if !strings.Contains(mbody, `<p class="pane-subtitle">The faces behind the receipts.</p>`) {
		t.Fatal("merchants: the pane subtitle is missing")
	}
	if strings.Contains(mbody, "Places where money leaves") {
		t.Fatal("merchants: the old in-card description should be gone")
	}

	pbody := d37Body(t, d37GET(t, a, sess, "/parties"))
	if !strings.Contains(pbody, `<p class="pane-subtitle">The other end of every transfer.</p>`) {
		t.Fatal("parties: the pane subtitle is missing")
	}
	if strings.Contains(pbody, "Household members get a party row automatically") {
		t.Fatal("parties: the old in-card description should be gone")
	}

	// The form pages keep the title only; no subtitle.
	for _, path := range []string{"/merchants/new", "/parties/new"} {
		if b := d37Body(t, d37GET(t, a, sess, path)); strings.Contains(b, `pane-subtitle`) {
			t.Fatalf("%s: the form page must not carry the subtitle", path)
		}
	}
}
