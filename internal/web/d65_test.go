// D65 tests: Chrome Categories feedback round (2026-12-08; user screenshots
// A/B on the Penpot Feedback page, both Chrome-only).
//   A: the sub-table "spilling" toward the card edge + the white line across
//      the header band is the PRE-D63f geometry (port = wrap box - 4.2px,
//      no reserved gutter). Pixel forensics match the pre-D63f CSS exactly;
//      the current code renders the port flush with the card's content edge
//      (verified live by the d65-gate.mjs sandbox gate). Conclusion: the
//      user's running container was STALE (an image predating D63f) - HTML
//      and static assets are both non-cacheable, so a browser cannot serve
//      an old document. Enabler: the footer now shows the running build's
//      commit, so the user's next screenshot proves which image is running.
//   B: the narrow Categories page (<=760px) page-scrolls by design (D63); on
//      a classic-scrollbar browser (Windows Chrome) the DOCUMENT scrollbar
//      consumes layout width, so the white window - and every right-anchored
//      element in it - comes up shorter than on overlay-scrollbar browsers
//      (Firefox/Camoufox). Fix: publish the ACTUAL drawn document scrollbar
//      width (innerWidth - documentElement.clientWidth; 0 whenever nothing
//      is drawn or the engine overlays) as --sbw-doc (layout.html) and
//      reclaim it from the bleed margin in narrow mode (app.css).
//      D66a (option A, user-approved 2026-12-08) supersedes D65's 1.4rem
//      gaps with 5px edge gaps (both margins), keeping the --sbw-doc
//      reclaim on the right margin: the window width then equals
//      viewport - 5px - 5px - 2px border in every scrollbar model.
// The shape half asserts the shipped CSS/templates/source (no DB); the
// router half verifies the rendered page (never-cacheable headers, footer
// version form). The router half is skipped unless EVENTALLY_TEST_DSN is
// set (harness: recurring_gate2_test.go).
package web

import (
	"regexp"
	"strings"
	"testing"
)

// --- static shape (no DB) ------------------------------------------------------

// TestD65Shape pins the D65 decisions in the shipped CSS, layout template and
// render source: the drawn document scrollbar width is published and
// reclaimed, only in narrow mode, and the footer identifies the running
// build.
func TestD65Shape(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	layout := shapeRead(t, "templates/layout.html")
	render := shapeRead(t, "render.go")

	// B: the variable exists, defaulting to 0 (a moment before the script
	// runs sees no compensation - the D62/D63f geometry, not a shifted one).
	if !strings.Contains(css, "--sbw-doc: 0px;") {
		t.Errorf("B: :root missing the --sbw-doc: 0px declaration")
	}

	// B: the narrow-mode reclaim rule is present and lives INSIDE a narrow
	// media block, with the D60c wide block as the next @media marker after
	// it (the rule is the block's last rule). Wide mode must never reclaim:
	// D60c clips the document there, so a document scrollbar can not exist.
	const reclaim = ".container-bleed { margin-left: 5px; margin-right: calc(5px - var(--sbw-doc, 0px)); }"
	if !strings.Contains(css, reclaim) {
		t.Errorf("B: app.css missing the narrow-mode %s", reclaim)
	}
	ruleAt := strings.Index(css, reclaim)
	if ruleAt >= 0 {
		const narrowMarker = "@media (max-width: 760px)"
		lastNarrow, from := -1, 0
		for {
			i := strings.Index(css[from:], narrowMarker)
			if i < 0 || from+i > ruleAt {
				break
			}
			lastNarrow = from + i
			from = lastNarrow + 1
		}
		nextMedia := strings.Index(css[ruleAt:], "@media")
		nextIsD60c := nextMedia >= 0 &&
			strings.HasPrefix(css[ruleAt+nextMedia:], "@media (min-width: 761px)")
		if lastNarrow < 0 {
			t.Errorf("B: no narrow media block precedes the reclaim rule")
		}
		if !nextIsD60c {
			t.Errorf("B: the next @media after the reclaim rule is not the D60c wide block (rule sits in the wrong block)")
		}
	}

	// B: the publisher gates the D63 probe's classic scrollbar width (--sbw,
	// the document scrollbar being the same system scrollbar) on the
	// document actually overflowing (scrollbar drawn), republishing on
	// resize, load, and root/body box changes. (The innerWidth -
	// clientWidth difference does NOT work for the document scrollbar.)
	if !strings.Contains(layout, "var overflowing = de.scrollHeight > de.clientHeight + 0.5;") {
		t.Errorf("B: layout missing the document-overflow check")
	}
	if !strings.Contains(layout, "getPropertyValue('--sbw')") {
		t.Errorf("B: layout missing the --sbw (classic scrollbar width) read")
	}
	if !strings.Contains(layout, "de.style.setProperty('--sbw-doc', (overflowing ? sbw : 0) + 'px');") {
		t.Errorf("B: layout missing the overflow-gated --sbw-doc publisher")
	}
	if !strings.Contains(layout, "new ResizeObserver(pub).observe(document.body);") {
		t.Errorf("B: layout missing the body ResizeObserver (overflow can flip without a viewport resize)")
	}

	// A-diagnosis enabler: the footer appends the running build's commit
	// (buildinfo vcs.revision), so a screenshot identifies the deployed
	// image; plain version when the binary carries no VCS stamp.
	if !strings.Contains(render, `"vcs.revision"`) {
		t.Errorf("A: render.go missing the vcs.revision buildinfo lookup")
	}
	if !strings.Contains(render, `data["Version"] = version + "_" + buildSHA`) {
		t.Errorf("A: render.go missing the version + build SHA footer suffix")
	}
}

// --- rendered page (DB-backed) --------------------------------------------------

// TestD65RenderedPage verifies the shipped behavior end to end: HTML
// documents are never cacheable (so a stale deployment cannot be masked by
// a cached document - the precondition of the A diagnosis), and the footer
// carries the version, optionally suffixed with the 7-char build commit.
func TestD65RenderedPage(t *testing.T) {
	pool := testPool(t, testDSN(t))
	a, err := New(pool, "templates", t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	s := d37SeedBuild(t, pool)
	owner := d37Session(t, a, s.H, s.O)

	rec := d37GET(t, a, owner, "/settings/categories")
	if rec.Code != 200 {
		t.Fatalf("GET /settings/categories: status %d, want 200", rec.Code)
	}
	cc := rec.Header().Get("Cache-Control")
	if !strings.Contains(cc, "no-store") || !strings.Contains(cc, "no-cache") {
		t.Errorf("Cache-Control = %q, want no-store + no-cache (HTML must never be cached)", cc)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "Eventally - v0.1") {
		t.Errorf("footer missing the Eventally - v0.1 caption")
	}
	// The version is "0.1" or "0.1_<7-hex>" (the latter when the binary
	// carries a VCS stamp - every worktree build and the GHCR image do).
	// D66: the join is "_" (the user's call), not "-".
	foot := regexp.MustCompile(`Eventally - v0\.1(_[0-9a-f]{7})?</footer>`)
	if !foot.MatchString(body) {
		t.Errorf("footer version form wrong (want 0.1 or 0.1_<7-hex>): %q", foot.String())
	}
}
