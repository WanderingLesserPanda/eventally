package web

import (
	"bytes"
	"context"
	"debug/buildinfo"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/WanderingLesserPanda/eventally/internal/auth"
	"github.com/WanderingLesserPanda/eventally/internal/money"
)

// staticFS serves the vendored HTMX/Alpine assets and app.css offline.
// The embed directory is "static", so paths in the embedded FS carry that
// prefix — staticSub is the FS rooted at it, which the /static/* route
// (StripPrefix) serves against. Without the Sub, every request 404s:
// the stripped path "app.css" is looked up at the FS root, where nothing
// lives (the files sit under "static/").
//
//go:embed static
var staticFS embed.FS

// staticSub is staticFS rooted at the "static" directory.
var staticSub = func() fs.FS {
	s, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err) // cannot happen: the embed matched at build time
	}
	return s
}()

// context key for the verified session.
type sessionCtxKey struct{}

// contextWithSession stores the session on the request context.
func contextWithSession(ctx context.Context, s *auth.Session) context.Context {
	return context.WithValue(ctx, sessionCtxKey{}, s)
}

// sessionFromContext retrieves the session, or nil.
func sessionFromContext(ctx context.Context) *auth.Session {
	s, _ := ctx.Value(sessionCtxKey{}).(*auth.Session)
	return s
}

// csrfField is the <input> helper used in templates.
func csrfField(r *http.Request) string {
	return fmt.Sprintf(`<input type="hidden" name="csrf" value="%s">`,
		template.HTMLEscapeString(csrfToken(r)))
}

// csrfToken returns the session's CSRF token, or "" when unauthenticated.
func csrfToken(r *http.Request) string {
	if s := sessionFromContext(r.Context()); s != nil {
		return s.CSRFToken
	}
	return ""
}

// checkCSRF validates the "csrf" form field against the session token.
// Public forms (login, first-run setup) are exempt: they are GET-rendered
// with no session, and the SameSite=Strict cookie is the same-origin
// guarantee there.
func (a *App) checkCSRF(r *http.Request) error {
	if r.URL.Path == "/login" || r.URL.Path == "/setup" || r.URL.Path == "/join" {
		return nil
	}
	sess := sessionFromContext(r.Context())
	if sess == nil {
		return fmt.Errorf("no session")
	}
	got := r.FormValue("csrf")
	if got == "" || got != sess.CSRFToken {
		return fmt.Errorf("csrf mismatch")
	}
	return nil
}

// version is the app version shown in the layout footer (D38: "Eventally -
// v0.1") — bump it in one place.
const version = "0.1"

// buildSHA is the git commit this binary was built from, read from the Go
// toolchain's buildinfo (vcs.revision is stamped whenever a build runs
// inside a git checkout — including the GHCR image build, whose Dockerfile
// copies the checkout's .git into the build stage). D65 (2026-12-08): the
// footer appends it so a screenshot identifies the RUNNING build; the
// user's Chrome feedback screenshots kept coming from a stale container
// image, and "which commit is actually running?" was otherwise
// undiagnosable from the UI. Empty for builds outside a VCS checkout
// (the footer then shows the plain version, and tests pinning
// "Eventally - v0.1" keep passing).
var buildSHA = func() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	f, err := os.Open(exe)
	if err != nil {
		return ""
	}
	defer f.Close()
	bi, err := buildinfo.Read(f)
	if err != nil {
		return ""
	}
	for _, s := range bi.Settings {
		if s.Key == "vcs.revision" && len(s.Value) >= 7 {
			return s.Value[:7]
		}
	}
	return ""
}()

// renderUserData fetches the session user's display name (falling back to the
// username) + email for the D73 avatar. Empty strings on any failure - the
// avatar falls back to its "?" initial, the name/email rows stay blank.
func (a *App) renderUserData(ctx context.Context, userID int64) (name, email string) {
	row := a.Pool.QueryRow(ctx,
		`SELECT COALESCE(NULLIF(display_name, ''), username), COALESCE(email, '')
		   FROM app_user WHERE id = $1`, userID)
	if err := row.Scan(&name, &email); err != nil {
		return "", ""
	}
	return strings.TrimSpace(name), strings.TrimSpace(email)
}

// userInitial is the avatar's initial: the first rune of the display name,
// upper-cased. An empty name yields "?" so the avatar never renders a blank
// circle (a CJK or multi-rune name still takes its first rune).
func userInitial(name string) string {
	if name == "" {
		return "?"
	}
	return strings.ToUpper(string([]rune(name)[0]))
}

// render executes a template in the base layout and writes the response.
func (a *App) render(w http.ResponseWriter, r *http.Request, status int, name string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	data["Session"] = sessionFromContext(r.Context())
	data["Path"] = r.URL.Path
	data["Year"] = time.Now().Year()
	// D38: the layout footer shows "Eventally - v<version>" on every page.
	// D65: when the binary carries a VCS stamp, the running build's commit
	// rides along (e.g. "0.1_3232879") so a screenshot identifies the
	// deployed image. D66 (2026-12-08): the version/commit join is "_" -
	// the user's call; the caption keeps its " - " separator, the version
	// token joins with an underscore.
	if buildSHA != "" {
		data["Version"] = version + "_" + buildSHA
	} else {
		data["Version"] = version
	}
	// D37: two layouts — /settings/* gets the settings left pane, everything
	// else the daily pane. .PageTitle drives the content-pane header row
	// (the <title> string minus the "Settings · " prefix: "Settings ·
	// Invites" → "Invites", matching the sidebar section names).
	layout := "daily"
	if strings.HasPrefix(r.URL.Path, "/settings/") {
		layout = "settings"
	}
	data["Layout"] = layout
	if ts, ok := data["Title"].(string); ok && ts != "" {
		data["PageTitle"] = strings.TrimPrefix(ts, "Settings · ")
	}
	if layout == "settings" && sessionFromContext(r.Context()) != nil {
		// The settings pane hides the admin-only entries (Invites/Grants)
		// entirely for non-admins — whole link, not a disabled state.
		data["CanManage"] = a.canManageGrants(r)
	}
	// D28: the nav-bar household switcher (2+ memberships) + current name.
	if s := sessionFromContext(r.Context()); s != nil && s.HasHousehold() {
		if ms := a.switchHouseholds(r.Context()); len(ms) > 0 {
			data["Switcher"] = ms
			// D33: the "From other households" nav item — hidden for
			// members with no other household (reaching /sync directly
			// still renders the empty state).
			if len(ms) > 1 {
				data["SyncNav"] = true
			}
		}
		if name, err := householdName(r.Context(), a.Pool, s.Household); err == nil {
			data["HouseholdName"] = name
		}
		// D74 (2026-12-11): the current household's identity - a small tinted
		// dot beside the name in the switcher chip, and a larger circle in the
		// mobile app bar's reserved mascot slot. Empty (unpersonalised) leaves
		// the fields unset, so the chrome renders exactly as before D74.
		if ic, cc := a.householdIdentity(r.Context(), s.UserID, s.Household); ic != "" {
			data["HouseholdIcon"] = ic
			data["HouseholdColour"] = cc
			data["HouseholdChipDot"] = householdIdentityCircle(ic, cc, 22)
			data["HouseholdMobileCircle"] = householdIdentityCircle(ic, cc, 40)
		}
	}
	// D73 (2026-12-11): the top-right avatar - the session user's display name
	// (drives the initials), the email (shown in the profile dropdown), and the
	// single-letter initial. Not gated on a household: every signed-in user has
	// an avatar. A failed lookup leaves the fields empty (the template's
	// fallbacks render).
	if s := sessionFromContext(r.Context()); s != nil && s.UserID != 0 {
		uname, uemail := a.renderUserData(r.Context(), s.UserID)
		data["UserName"] = uname
		data["UserEmail"] = uemail
		data["UserInitial"] = userInitial(uname)
	}
	// D69d (2026-12-09, user-approved): the Accounts nav tree (caret + type
	// rows) now renders on EVERY daily page, so the per-type counts are part
	// of the shared chrome. The accounts handler still supplies its own
	// identically-scoped counts for /accounts (data["TypeCounts"] already
	// set); this covers every other page. Same population as the accounts
	// page's chips: the household's ACTIVE TOP-LEVEL accounts the viewer
	// holds a read grant on (the owner sees all). One small group-by.
	if layout == "daily" && data["TypeCounts"] == nil {
		if s := sessionFromContext(r.Context()); s != nil && s.HasHousehold() {
			if p, perr := a.permFor(r); perr == nil && permCanHRead(p) {
				if tc, terr := a.navTypeCounts(r.Context(), s.Household, s.UserID, p.isOwner()); terr == nil {
					data["TypeCounts"] = tc
				}
			}
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// HTML is never cached: the app ships unversioned assets and upgrades by
	// swapping the container image (docker compose pull). Without this, a
	// browser can keep serving a stale page after an upgrade. Force a
	// revalidation on every load.
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	w.WriteHeader(status)
	// Two-stage render: execute the page template into a buffer, then the
	// layout with the page HTML as .Content (safeHTML skips escaping).
	var buf bytes.Buffer
	pageName := "page/" + strings.TrimSuffix(name, ".html")
	if err := a.Tmpl.ExecuteTemplate(&buf, pageName, data); err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	data["Content"] = template.HTML(buf.String())
	if err := a.Tmpl.ExecuteTemplate(w, "layout.html", data); err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
	}
}

// navTypeCounts is the D69d nav-chrome count query: the household's active
// TOP-LEVEL accounts (a child is an account with a parent - children roll
// up into their family on the accounts page, so they are never counted)
// that the viewer holds a read grant on; the owner sees all. Returns one
// row per account type in the canonical order, zero counts included -
// exactly the population the accounts handler counts into its chips.
func (a *App) navTypeCounts(ctx context.Context, hh, user int64, owner bool) ([]acctTypeCount, error) {
	rows, err := a.Pool.Query(ctx, `
		SELECT a.account_type, count(*) FROM account a
		WHERE a.household_id = $1 AND a.is_active AND a.parent_id IS NULL
		  AND ($3 OR EXISTS (SELECT 1 FROM account_grant ag
		                   WHERE ag.user_id = $2 AND ag.household_id = $1
		                     AND ag.can_read AND ag.account_id = a.id))
		GROUP BY a.account_type`, hh, user, owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byType := map[string]int{}
	for rows.Next() {
		var ty string
		var n int
		if err := rows.Scan(&ty, &n); err != nil {
			return nil, err
		}
		byType[ty] = n
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]acctTypeCount, 0, len(accountTypes))
	for _, t := range accountTypes {
		out = append(out, acctTypeCount{Type: t, Label: acctTypeLabel(t), Count: byType[t]})
	}
	return out, nil
}

// renderFragment executes a named template (a define, not a full page) and
// writes the raw HTML fragment — the in-page swap endpoints (ADR-0011) return
// these so the browser can replace one section without a full reload. The
// fragment is unwrapped (no layout, no topbar, no footer).
func (a *App) renderFragment(w http.ResponseWriter, r *http.Request, status int, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	w.WriteHeader(status)
	if err := a.Tmpl.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
	}
}

// moneyFmt renders a money value for templates. The household's base
// currency symbol is passed via template data later; RM is the MVP
// default (D13 makes it a setting).
func moneyFmt(m money.Money) string {
	return m.Format("RM")
}

// moneyPlain renders a money value as a plain decimal with no thousand
// separators (e.g. "2500.00") for form inputs that must round-trip through
// money.Parse, which rejects commas. The display side keeps moneyFmt (with
// separators + currency); only the budget input uses this.
func moneyPlain(m money.Money) string {
	neg := m < 0
	abs := int64(m)
	if neg {
		abs = -abs
	}
	units := abs / money.CentsPerUnit
	frac := abs % money.CentsPerUnit
	s := fmt.Sprintf("%d.%02d", units, frac)
	if neg {
		s = "-" + s
	}
	return s
}

// moneyNote renders a money value for the envelope warning notes: no currency
// symbol, thousand separators, and no trailing ".00" when the amount is
// whole, matching the settled wording (e.g. "Over-allocated by 500, ...
// becomes 3,000."). Fractional amounts keep their cents ("1,500.50").
func moneyNote(m money.Money) string {
	s := m.Format("")
	if strings.HasSuffix(s, ".00") {
		s = strings.TrimSuffix(s, ".00")
	}
	return s
}

// dateFmt renders a date for templates.
func dateFmt(t time.Time) string {
	return t.Format("2 Jan 2006")
}

// hasPrefix is a strings.HasPrefix alias for template funcs.
func hasPrefix(s, prefix string) bool {
	return strings.HasPrefix(s, prefix)
}

// containsStr reports whether a string slice contains a value (templates
// can't test membership natively — quick-capture checkbox preselect).
func containsStr(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// acctIcon (the per-account-type emoji lookup) is retired by D32: account
// glyphs come from the icon registry (icons.go) — acctIcon(stored, type)
// renders the picked glyph or the per-type default.

// acctTypeLabel is the human-facing account type name.
func acctTypeLabel(t string) string {
	switch t {
	case "savings":
		return "Savings"
	case "current":
		return "Current Account"
	case "ewallet":
		return "E-wallet"
	case "credit_card":
		return "Credit card"
	case "loan":
		return "Loan"
	case "investment":
		return "Investment"
	case "cash":
		return "Cash"
	case "credits":
		return "Credits"
	default:
		return t
	}
}

// utilPct renders a 0..1 fraction as a clamped integer percent (credit
// utilisation bars; over-limit reads as 100, not a broken width).
func utilPct(f float64) int {
	p := int(f*100 + 0.5)
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	return p
}

// utilBand is the D58 utilisation colour scale: green below 50%, amber
// 50-80%, red above 80 (the bar fill's class).
func utilBand(f float64) string {
	switch {
	case f < 0.5:
		return "u-low"
	case f <= 0.8:
		return "u-mid"
	default:
		return "u-high"
	}
}
