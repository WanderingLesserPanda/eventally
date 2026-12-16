// Package web provides the HTTP app: chi router, templates, session and
// CSRF middleware, and shared render helpers.
package web

import (
	"context"
	"crypto/sha256"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/WanderingLesserPanda/eventally/internal/auth"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

// App bundles everything handlers need.
type App struct {
	Pool        *pgxpool.Pool
	Sessions    *auth.Store
	Tmpl        *template.Template
	DataDir     string            // where uploaded receipts and other user files are stored
	staticETags map[string]string // D77: content-hash ETags for /static/* revalidation
}

// New loads templates and returns a ready App.
func New(pool *pgxpool.Pool, tmplDir, dataDir string) (*App, error) {
	funcs := template.FuncMap{
		"money":      moneyFmt,
		"date":       dateFmt,
		"now":        time.Now,
		"csrf":       func(r *http.Request) string { return csrfToken(r) },
		"add":        func(a, b int) int { return a + b },
		"orDash":     orDash,
		"hasPrefix":  hasPrefix,
		"contains":   containsStr,
		"catIcon":    catIcon,
		"icon":       icon,
		"classLabel": classLabel,
		"countTip":   countTip,
		"iconLabel":  iconLabel,
		"colourName": colourName,
		// D74: the household identity dot for a switcher row (icon + colour).
		"hhDot":      func(icon, colour string) template.HTML { return householdIdentityCircle(icon, colour, 22) },
		"acctIcon":   acctIcon,
		"humanType":  acctTypeLabel,
		"utilPct":    utilPct,
		"utilBand":   utilBand,
		"moneyPlain": moneyPlain,
	}
	tmpl, err := template.New("").Funcs(funcs).ParseGlob(filepath.Join(tmplDir, "*.html"))
	if err != nil {
		return nil, err
	}
	etags, err := buildStaticETags(staticSub)
	if err != nil {
		return nil, err
	}
	return &App{Pool: pool, Sessions: auth.NewStore(pool), Tmpl: tmpl, DataDir: dataDir, staticETags: etags}, nil
}

// staticCacheControl wraps a handler so static assets are revalidated, never
// served stale. Each embedded file carries a content-hash ETag; a request
// whose If-None-Match matches gets a 304 with no body. Cache-Control stays
// "no-cache" so a redeploy (new binary, new hash) is still picked up on the
// next load. Before this the route set only "no-cache" and sent no validator,
// so the browser re-downloaded the full sprite on every page load.
func staticCacheControl(etags map[string]string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-cache")
			etag := etags[strings.TrimPrefix(r.URL.Path, "/")]
			if etag != "" {
				w.Header().Set("ETag", etag)
				if inm := r.Header.Get("If-None-Match"); inm != "" && etagMatches(inm, etag) {
					w.WriteHeader(http.StatusNotModified)
					return
				}
			}
			next(w, r)
		}
	}
}

// buildStaticETags walks the embedded static FS and returns a strong ETag (the
// file's SHA-256, quoted) for every file, keyed by its path relative to the
// static root. The embed files are immutable for the life of the binary, so
// the ETags are stable across requests and a revalidation is a cheap 304.
func buildStaticETags(fsys fs.FS) (map[string]string, error) {
	m := make(map[string]string)
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		data, rerr := fs.ReadFile(fsys, path)
		if rerr != nil {
			return rerr
		}
		sum := sha256.Sum256(data)
		m[path] = fmt.Sprintf(`"%x"`, sum)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return m, nil
}

// etagMatches reports whether a comma-separated If-None-Match list matches
// etag, handling the "*" any-match and the weak "W/" prefix.
func etagMatches(inm, etag string) bool {
	for _, part := range strings.Split(inm, ",") {
		p := strings.TrimPrefix(strings.TrimSpace(part), "W/")
		if p == "*" || p == etag {
			return true
		}
	}
	return false
}

// Router builds the chi mux with middleware and all routes.
func (a *App) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(a.sessionLoader)

	// StripPrefix runs before the revalidation wrapper so the wrapper sees the
	// stripped path (the ETag map key), exactly as TestStaticETag composes it.
	staticH := http.StripPrefix("/static/", staticCacheControl(a.staticETags)(http.FileServerFS(staticSub).ServeHTTP))
	r.Get("/static/*", staticH.ServeHTTP)

	// Phase P3: receipts are served by direct link (D14) — unauthenticated,
	// home-LAN only, unguessable filename (timestamp-suffixed).
	r.Get("/receipts/*", a.serveReceipts)

	r.Get("/login", a.handleLogin)
	r.Post("/login", a.handleLoginPost)
	r.Post("/logout", a.handleLogout)
	r.Get("/setup", a.handleFirstRun)
	r.Post("/setup", a.handleFirstRunPost)

	// D28 permission-UI wave: public join (new users) + household creation.
	r.Get("/join", a.handleJoinGET)
	r.Post("/join", a.handleJoinPOST)
	r.Get("/households/new", a.handleNewHouseholdGET)
	r.Post("/households/new", a.handleNewHouseholdPOST)

	// Authenticated area: reference data, transactions, cards,
	// reconciliation, recurring, settings mount under this group.
	r.Group(func(authed chi.Router) {
		authed.Use(a.requireAuth)
		authed.Use(a.requireCSRF)
		authed.Get("/", a.handleDashboard)

		// Phase P2: reference data CRUD.
		authed.Get("/accounts", a.listAccounts)
		authed.Get("/accounts/new", a.handleAccountCreate)
		authed.Post("/accounts", a.handleAccountCreate)
		authed.Get("/accounts/{id}", a.handleAccountEdit)
		authed.Get("/accounts/{id}/drawer", a.handleAccountDrawer)
		authed.Post("/accounts/{id}", a.handleAccountEdit)
		authed.Post("/accounts/{id}/delete", a.handleAccountDelete)
		authed.Post("/accounts/{id}/archive", a.handleAccountArchive)
		authed.Post("/accounts/{id}/restore", a.handleAccountRestore)

		// D37: the D35 two-pane Categories page moved into the settings area
		// ("set once" data); the old /categories* URLs 302-redirect below.
		authed.Get("/settings/categories", a.listCategories)
		// D35: in-page fragment swaps (ADR-0011) — static paths before the
		// /settings/categories/{id} param route.
		authed.Get("/settings/categories/pane", a.catPaneFragment)
		authed.Get("/settings/categories/detail", a.catDetailFragment)
		authed.Get("/settings/categories/new", a.handleCategoryCreate)
		authed.Post("/settings/categories", a.handleCategoryCreate)
		authed.Post("/settings/categories/sort", a.handleCategorySort)
		// D42 B4: the colour picker's Saved tab (per-household swatches,
		// migration 000022) - in-page JSON fetches, no reloads.
		authed.Get("/settings/categories/saved_colours", a.handleSavedColourList)
		authed.Post("/settings/categories/saved_colours", a.handleSavedColourAdd)
		authed.Post("/settings/categories/saved_colours/clear", a.handleSavedColourClear)
		authed.Post("/settings/categories/saved_colours/{id}/delete", a.handleSavedColourDelete)
		authed.Post("/settings/categories/{id}/archive", a.handleCategoryArchive)
		authed.Post("/settings/categories/{id}/unarchive", a.handleCategoryUnarchive)
		authed.Get("/settings/categories/{id}", a.handleCategoryEdit)
		authed.Post("/settings/categories/{id}", a.handleCategoryEdit)
		authed.Post("/settings/categories/{id}/deactivate", a.handleCategoryDelete)

		authed.Get("/merchants", a.listMerchants)
		authed.Get("/merchants/new", a.handleMerchantCreate)
		authed.Post("/merchants", a.handleMerchantCreate)
		authed.Get("/merchants/{id}", a.handleMerchantEdit)
		authed.Post("/merchants/{id}", a.handleMerchantEdit)
		authed.Post("/merchants/{id}/deactivate", a.handleMerchantDelete)
		authed.Post("/merchants/{id}/activate", a.handleMerchantActivate)

		authed.Get("/parties", a.listParties)
		authed.Get("/parties/new", a.handlePartyCreate)
		authed.Post("/parties", a.handlePartyCreate)
		authed.Get("/parties/{id}", a.handlePartyEdit)
		authed.Post("/parties/{id}", a.handlePartyEdit)
		authed.Post("/parties/{id}/deactivate", a.handlePartyDelete)

		// Phase P3: transactions (list, form w/ transaction_split editor, detail, status, receipts).
		authed.Get("/txns", a.listTxns)
		authed.Get("/txns/new", a.handleTxnCreate)
		authed.Post("/txns", a.handleTxnCreate)
		authed.Get("/txns/{id}", a.handleTxnDetail)
		authed.Get("/txns/{id}/edit", a.handleTxnEdit)
		authed.Post("/txns/{id}", a.handleTxnEditPost)
		authed.Post("/txns/{id}/status", a.handleTxnStatus)
		authed.Post("/txns/{id}/receipt", a.handleTxnReceiptUpload)
		authed.Post("/txns/{id}/receipt/delete", a.handleTxnReceiptDelete)
		// D30: bulk void/delete (partial success, per-record grants) + the
		// persistent deletion log (deletes only; clear = owner/admins).
		authed.Post("/txns/bulk-void", a.handleBulkVoid)
		authed.Post("/txns/bulk-delete", a.handleBulkDelete)
		authed.Get("/deletion-log", a.handleDeletionLog)
		authed.Post("/deletion-log/clear", a.handleDeletionLogClear)
		authed.Get("/history", a.handleHistory)
		authed.Post("/history/clear", a.handleHistoryClear)

		// D33: cross-household synced records (Live view + the sync
		// action). The three named cross-household surfaces of the wave.
		authed.Get("/sync", a.handleSyncGET)
		authed.Post("/sync", a.handleSyncPOST)

		// D34: auto-sync + detach (ADR-0007/0008). The per-member
		// auto-sync toggle (one setting, two UI homes), the B-side
		// detach action, and the category-mapping CRUD (the caller's own
		// rules — household-local).
		authed.Post("/sync/auto", a.handleSyncAutoPOST)
		authed.Post("/txns/{id}/detach", a.handleTxnDetach)
		authed.Post("/settings/mapping", a.handleMappingCreate)
		authed.Post("/settings/mapping/{id}", a.handleMappingUpdate)
		authed.Post("/settings/mapping/{id}/delete", a.handleMappingDelete)
		// Phase P4: quick capture (mobile-first, D12) — a few taps to a
		// pending transaction.
		authed.Get("/capture", a.captureGET)
		authed.Post("/capture", a.capturePOST)

		// Phase P5: card view + payments with allocations (D5, D6).
		authed.Get("/cards", a.handleCards)
		authed.Get("/cards/{id}", a.handleCardDetail)
		authed.Get("/cards/{id}/pay", a.handleCardPayGet)
		authed.Post("/cards/{id}/pay", a.handleCardPayPost)
		authed.Post("/settlements/{id}/delete", a.handleSettlementDelete)

		// Phase P6: reconciliation (D8) — monthly anchors + drill-in.
		authed.Get("/reconcile", a.handleReconcile)
		authed.Get("/reconcile/{id}/{month}", a.handleReconcileMonth)
		authed.Post("/reconcile/{id}/{month}", a.handleReconcileMonthPost)

		// Phase P7: recurring templates (D11) + pending-review queue (D9).
		authed.Get("/recurring", a.handleRecurring)
		authed.Get("/recurring/new", a.handleRecurringCreate)
		authed.Post("/recurring", a.handleRecurringCreate)
		authed.Get("/recurring/{id}", a.handleRecurringEdit)
		authed.Post("/recurring/{id}", a.handleRecurringEdit)
		authed.Post("/recurring/{id}/deactivate", a.handleRecurringDeactivate)
		authed.Get("/review", a.handleReview)
		authed.Post("/review/bulk", a.handleReviewBulk)

		// D28 permission-UI wave: settings (nested under /settings/*, D37),
		// household switcher, invitations, in-app join. The pre-nesting
		// /settings URL 302-redirects into the nested routes (tab-aware).
		authed.Get("/settings", a.handleSettingsRedirect)
		authed.Get("/settings/household", a.handleSettingsHousehold)
		authed.Post("/settings/household", a.handleDefaultHouseholdPOST)
		authed.Get("/settings/invites", a.handleInvites)
		authed.Post("/settings/invite", a.handleInviteCreate)
		authed.Post("/settings/invite/revoke/{id}", a.handleInviteRevoke)
		authed.Post("/settings/invite/expiry", a.handleSetDefaultExpiry)
		authed.Get("/settings/grants", a.handleGrants)
		authed.Post("/settings/grants/household/{id}", a.handleHouseholdGrantSave)
		authed.Post("/settings/grants/account", a.handleAccountGrantSave)
		authed.Get("/settings/sync", a.handleSettingsSync)
		authed.Post("/households/switch", a.handleHouseholdSwitch)
		// D30: ownership transfer (owner only, password re-entry, ADR-0003).
		authed.Post("/household/transfer-ownership", a.handleTransferOwnership)
		// D74: household identity (owner/admin; the default icon + colour).
		authed.Post("/household/identity", a.handleHouseholdIdentityPost)
		authed.Post("/join/dismiss", a.handleJoinDismiss)
		authed.Post("/join/complete", a.handleJoinComplete)
		authed.Get("/join-with-code", a.handleJoinWithCodeGET)
		authed.Post("/join-with-code", a.handleJoinWithCodePOST)

		// D37: pre-nesting URLs — 302 into the nested routes (query kept).
		authed.Get("/categories", a.handleCategoriesRedirect)
		authed.Get("/categories/new", a.handleCategoriesRedirect)
		authed.Get("/categories/pane", a.handleCategoriesRedirect)
		authed.Get("/categories/detail", a.handleCategoriesRedirect)
		authed.Get("/categories/{id}", a.handleCategoriesRedirect)
	})

	return r
}

// sessionLoader attaches the verified session (if any) to the request
// context.
func (a *App) sessionLoader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := auth.SessionIDFromRequest(r)
		if id != "" {
			if sess, err := a.Sessions.Get(r.Context(), id); err == nil {
				r = r.WithContext(contextWithSession(r.Context(), sess))
			}
		}
		next.ServeHTTP(w, r)
	})
}

// requireAuth sends unauthenticated requests to /login. A session with no
// current household (D28 recovery state) may only reach the recovery
// surface: the dashboard, household creation, join flows, and the settings
// household tab — everything else bounces back to the dashboard.
func (a *App) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess := sessionFromContext(r.Context())
		if sess == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if sess.Household == 0 && !householdlessAllowed(r.URL.Path) {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// householdlessAllowed lists the paths a no-household session may use.
// "/settings" stays allowed (D37): it 302-redirects into /settings/household,
// which is the no-household entry point; the other nested sections need a
// household and are unreachable for these sessions.
func householdlessAllowed(path string) bool {
	switch path {
	case "/", "/households/new", "/join/complete", "/join/dismiss", "/settings", "/settings/household", "/join-with-code":
		return true
	}
	return false
}

// requireCSRF rejects authenticated POSTs without a valid csrf field.
func (a *App) requireCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			next.ServeHTTP(w, r)
			return
		}
		if err := a.checkCSRF(r); err != nil {
			http.Error(w, "CSRF check failed", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// handleLogin renders the login form. With no household yet, the first-run
// setup page owns first contact: /setup renders the full form (options,
// preselected defaults, full-bleed layout), so redirect there instead of
// rendering a degraded copy inline at /login (which lacks the template
// data and the /setup path, and used to show blank selects + a boxed
// gradient + the footer).
func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	n, _ := a.countHouseholds(r.Context())
	if n == 0 {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}
	a.render(w, r, http.StatusOK, "login.html", map[string]any{
		"Title": "Sign in",
		"Error": r.URL.Query().Get("err") != "",
	})
}

// handleLoginPost verifies credentials and starts a session. Landing
// (D28): default_household_id if still a membership, else the first
// remaining membership, else a household-less session (the dashboard
// recovery screen offers creating a household).
func (a *App) handleLoginPost(w http.ResponseWriter, r *http.Request) {
	if err := a.checkCSRF(r); err != nil {
		http.Error(w, "CSRF check failed", http.StatusForbidden)
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")

	var userID int64
	var hash string
	err := a.Pool.QueryRow(r.Context(),
		`SELECT id, password_hash FROM app_user WHERE username = $1`, username).
		Scan(&userID, &hash)
	if err != nil || auth.CheckPassword(hash, password) != nil {
		http.Redirect(w, r, "/login?err=1", http.StatusSeeOther)
		return
	}
	household, err := a.landHousehold(r.Context(), userID)
	if err != nil {
		log.Printf("login land: %v", err)
		http.Error(w, "could not determine your household", http.StatusInternalServerError)
		return
	}
	sess, err := a.Sessions.Create(r.Context(), household, userID,
		r.UserAgent(), r.RemoteAddr)
	if err != nil {
		log.Printf("session create: %v", err)
		http.Error(w, "could not start session", http.StatusInternalServerError)
		return
	}
	auth.SetSessionCookie(w, sess.ID)
	http.Redirect(w, r, auth.PostLoginDest(r), http.StatusSeeOther)
}

// handleLogout ends the session.
func (a *App) handleLogout(w http.ResponseWriter, r *http.Request) {
	if err := a.checkCSRF(r); err != nil {
		http.Error(w, "CSRF check failed", http.StatusForbidden)
		return
	}
	a.Sessions.Delete(r.Context(), auth.SessionIDFromRequest(r))
	auth.ClearSessionCookie(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// countHouseholds returns the number of households (0 means first run).
func (a *App) countHouseholds(ctx context.Context) (int, error) {
	var n int
	err := a.Pool.QueryRow(ctx, `SELECT count(*) FROM household`).Scan(&n)
	return n, err
}
