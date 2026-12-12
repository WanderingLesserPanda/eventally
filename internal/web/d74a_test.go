// D74a (2026-12-12): household switch-menu row polish (user Feedback round).
// (1) the D74 identity dot read too close to the household name - it keeps a
// fixed 0.5rem gap; (2) "(current)" is capitalised to "(Current)"; (3) a long
// household name ellipsizes like the Parent Category pane while the "(Current)"
// tag stays in full (the name is a shrinking flex item, the tag never shrinks,
// and the menu caps at 24rem so a long name clips instead of stretching the
// dropdown). CSS is file-backed; the current row is DB-backed (skipped unless
// EVENTALLY_TEST_DSN is set).
package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/WanderingLesserPanda/eventally/internal/auth"
)

// TestD74aSwitcherMenuShape pins the switch-menu row CSS: a flex row, the dot's
// fixed gap, the name's ellipsis trio, the never-shrinking tag, and the menu's
// width cap.
func TestD74aSwitcherMenuShape(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	row := cssBlock(t, css, ".hh-item")
	if !strings.Contains(row, "display: flex") || !strings.Contains(row, "align-items: center") {
		t.Errorf(".hh-item: expected a flex row (display: flex; align-items: center), got %q", row)
	}
	gap := cssBlock(t, css, ".hh-item .hh-id")
	if !strings.Contains(gap, "margin-right: 0.5rem") {
		t.Errorf(".hh-item .hh-id: missing the 0.5rem gap to the name, got %q", gap)
	}
	name := cssBlock(t, css, ".hh-item-name")
	for _, want := range []string{"flex: 1 1 auto", "min-width: 0", "overflow: hidden", "text-overflow: ellipsis", "white-space: nowrap"} {
		if !strings.Contains(name, want) {
			t.Errorf(".hh-item-name: missing %q (the ellipsis), got %q", want, name)
		}
	}
	tag := cssBlock(t, css, ".hh-item-tag")
	if !strings.Contains(tag, "flex: none") {
		t.Errorf(".hh-item-tag: the (Current) tag must never shrink, got %q", tag)
	}
	menu := cssBlock(t, css, ".hh-menu")
	if !strings.Contains(menu, "max-width: 24rem") {
		t.Errorf(".hh-menu: missing the 24rem width cap (a long name must clip), got %q", menu)
	}
}

// TestD74aSwitcherCurrentRowRenders pins the served current row: the name is
// wrapped in the ellipsizing .hh-item-name and the tag is a separate,
// capitalised .hh-item-tag (so a long name clips while "(Current)" stays in
// full). Mirrors the D74 switcher render test.
func TestD74aSwitcherCurrentRowRenders(t *testing.T) {
	a, pool := d30App(t)
	ctx := context.Background()
	hh := d30Household(t, pool, "D74a Render Household")
	owner := d30User(t, pool, hh, "d74ar", "")
	d30Membership(t, pool, owner, hh, "owner")

	sess := &auth.Session{ID: "d74ar", Household: hh, UserID: owner}
	rec := httptest.NewRecorder()
	a.handleSettingsHousehold(rec, d30Req(t, ctx, sess, "/settings/household", 0, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("settings render: status %d body %.300q", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()

	if !strings.Contains(body, `<span class="hh-item-name">D74a Render Household</span>`) {
		t.Fatal("current row: the name is not wrapped in the ellipsizing .hh-item-name")
	}
	if !strings.Contains(body, `<span class="hh-item-tag muted small">(Current)</span>`) {
		t.Fatal("current row: missing the separate capitalised .hh-item-tag (Current) element")
	}
	if strings.Contains(body, "(current)") {
		t.Fatal("the lowercase (current) must be gone; (Current) is capitalised")
	}
}
