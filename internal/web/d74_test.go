// D74 (2026-12-11): household identity - a household default icon + colour,
// a per-user personal override, the owner/admin settings picker, and the
// switcher renders (the desktop chip dot, the mobile app-bar circle, and the
// switch-menu row dots). DB-backed; skipped unless EVENTALLY_TEST_DSN is set.
package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/WanderingLesserPanda/eventally/internal/auth"
)

// TestD74IdentityResolution covers the two-level display rule: the household
// default (household.icon/colour), the per-user override (household_identity_
// pref) winning over it for that user only, a second member still seeing the
// default, and the unset-plain case (nothing set renders empty).
func TestD74IdentityResolution(t *testing.T) {
	a, pool := d30App(t)
	ctx := context.Background()
	hh := d30Household(t, pool, "D74 Res HH")
	owner := d30User(t, pool, hh, "d74ro", "")
	member := d30User(t, pool, hh, "d74rm", "")
	d30Membership(t, pool, owner, hh, "owner")
	d30Membership(t, pool, member, hh, "member")

	// Unset-plain: nothing set resolves to empty for every caller.
	if ic, cc := a.householdIdentity(ctx, owner, hh); ic != "" || cc != "" {
		t.Fatalf("unset: got (%q,%q), want empty (the plain state)", ic, cc)
	}

	// The household default, set by the owner.
	if _, err := pool.Exec(ctx,
		`UPDATE household SET icon = $2, colour = $3 WHERE id = $1`,
		hh, "lucide:house", "b84810"); err != nil {
		t.Fatalf("set default: %v", err)
	}
	if ic, cc := a.householdIdentity(ctx, owner, hh); ic != "lucide:house" || cc != "b84810" {
		t.Fatalf("owner sees default: got (%q,%q)", ic, cc)
	}
	if ic, cc := a.householdIdentity(ctx, member, hh); ic != "lucide:house" || cc != "b84810" {
		t.Fatalf("member sees default: got (%q,%q)", ic, cc)
	}

	// A per-user override wins for that user, without touching the default
	// the other members see.
	if _, err := pool.Exec(ctx,
		`INSERT INTO household_identity_pref (user_id, household_id, icon, colour)
		 VALUES ($1,$2,'lucide:gem','3f51b5')`, member, hh); err != nil {
		t.Fatalf("override: %v", err)
	}
	if ic, cc := a.householdIdentity(ctx, member, hh); ic != "lucide:gem" || cc != "3f51b5" {
		t.Fatalf("member override: got (%q,%q), want the personal override", ic, cc)
	}
	if ic, cc := a.householdIdentity(ctx, owner, hh); ic != "lucide:house" || cc != "b84810" {
		t.Fatalf("owner after member override: got (%q,%q), want the default (the override is personal)", ic, cc)
	}

	// memberships() carries the caller's resolved identity per household.
	ms, err := a.memberships(ctx, member)
	if err != nil {
		t.Fatalf("memberships(member): %v", err)
	}
	if len(ms) != 1 || ms[0].Icon != "lucide:gem" || ms[0].Colour != "3f51b5" {
		t.Fatalf("memberships(member): got %+v, want the override", ms)
	}
	mo, err := a.memberships(ctx, owner)
	if err != nil {
		t.Fatalf("memberships(owner): %v", err)
	}
	if len(mo) != 1 || mo[0].Icon != "lucide:house" || mo[0].Colour != "b84810" {
		t.Fatalf("memberships(owner): got %+v, want the default", mo)
	}

	// An unknown household resolves to empty (no error).
	if ic, cc := a.householdIdentity(ctx, owner, 99999999); ic != "" || cc != "" {
		t.Fatalf("unknown household: got (%q,%q), want empty", ic, cc)
	}
}

// TestD74SwitcherRendersIdentity: a served page carries the current household's
// identity in the switcher - the desktop chip's tinted dot, the switch-menu row
// dot, and the mobile app-bar mascot circle. An unpersonalised household
// renders exactly as before D74 (no identity markup at all).
func TestD74SwitcherRendersIdentity(t *testing.T) {
	a, pool := d30App(t)
	ctx := context.Background()
	hh := d30Household(t, pool, "D74 Render HH")
	owner := d30User(t, pool, hh, "d74re", "")
	d30Membership(t, pool, owner, hh, "owner")
	if _, err := pool.Exec(ctx,
		`UPDATE household SET icon = 'lucide:heart', colour = 'e0559d' WHERE id = $1`, hh); err != nil {
		t.Fatalf("set identity: %v", err)
	}

	sess := &auth.Session{ID: "d74r", Household: hh, UserID: owner}
	rec := httptest.NewRecorder()
	a.handleSettingsHousehold(rec, d30Req(t, ctx, sess, "/settings/household", 0, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("settings render: status %d body %.300q", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()

	const tint = `--hh-idc:#e0559d`
	// The desktop switcher chip dot (a 22px tinted circle) + its glyph.
	if !strings.Contains(body, `class="hh-id" style="`+tint+`;--hh-sz:22px"`) {
		t.Fatalf("desktop chip dot: body lacks the 22px tinted identity circle")
	}
	if !strings.Contains(body, `<use href="/static/lucide/lucide.svg#heart"/>`) {
		t.Fatalf("the identity glyph (the sprite <use> for 'heart') is missing")
	}
	// The switch-menu current row carries its own dot before the name.
	if !strings.Contains(body, `hh-item current"><span class="hh-id"`) {
		t.Fatalf("the switch-menu row lacks its identity dot")
	}
	// The mobile app bar's mascot slot carries the larger (40px) circle.
	if !strings.Contains(body, `class="m-mascot" aria-hidden="true"><span class="hh-id" style="`+tint+`;--hh-sz:40px"`) {
		t.Fatalf("mobile mascot circle: body lacks the 40px tinted circle in the mascot slot")
	}
}

// TestD74SwitcherUnpersonalisedPlain: a household with no identity set renders
// the switcher with no identity markup (exactly the pre-D74 state).
func TestD74SwitcherUnpersonalisedPlain(t *testing.T) {
	a, pool := d30App(t)
	ctx := context.Background()
	hh := d30Household(t, pool, "D74 Plain HH")
	owner := d30User(t, pool, hh, "d74pl", "")
	d30Membership(t, pool, owner, hh, "owner")

	sess := &auth.Session{ID: "d74p", Household: hh, UserID: owner}
	rec := httptest.NewRecorder()
	a.handleSettingsHousehold(rec, d30Req(t, ctx, sess, "/settings/household", 0, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("settings render: status %d body %.300q", rec.Code, rec.Body.String())
	}
	if body := rec.Body.String(); strings.Contains(body, `class="hh-id"`) {
		t.Fatalf("an unpersonalised household must render no identity circle; body carries one")
	}
}
