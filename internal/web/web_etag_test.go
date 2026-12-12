// D77: the static handler must send a content-hash ETag and answer a matching
// If-None-Match with a 304 (no body). Before this, the /static/* route set
// only "Cache-Control: no-cache" and sent no validator, so the browser
// re-downloaded the full sprite on every page load (the 1-2 s icon pop-in).
// Unit-level, no DB: it exercises buildStaticETags + staticCacheControl over
// the embedded staticSub directly.
package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
)

// etagRe matches a strong ETag: a quoted 64-char lowercase SHA-256 hash.
var etagRe = regexp.MustCompile(`^"[0-9a-f]{64}"$`)

func TestStaticETag(t *testing.T) {
	etags, err := buildStaticETags(staticSub)
	if err != nil {
		t.Fatalf("buildStaticETags: %v", err)
	}
	// The trimmed sprite and the stylesheet each carry a strong content-hash
	// ETag (the two heaviest, most-revalidated /static assets).
	for _, p := range []string{"lucide/lucide.svg", "app.css"} {
		etag, ok := etags[p]
		if !ok {
			t.Fatalf("no ETag for %s (map has %d entries)", p, len(etags))
		}
		if !etagRe.MatchString(etag) {
			t.Fatalf("ETag for %s is not a quoted sha256 hash: %q", p, etag)
		}
	}

	// Serve the embedded static FS through the exact composition the Router
	// uses: StripPrefix outside the revalidation wrapper, so the wrapper sees
	// the stripped path (the map key) just like production does.
	handler := http.StripPrefix("/static/", staticCacheControl(etags)(http.FileServerFS(staticSub).ServeHTTP))
	srv := httptest.NewServer(handler)
	defer srv.Close()

	get := func(path, ifNoneMatch string) (int, string, []byte) {
		req, err := http.NewRequest(http.MethodGet, srv.URL+path, nil)
		if err != nil {
			t.Fatalf("new request %s: %v", path, err)
		}
		if ifNoneMatch != "" {
			req.Header.Set("If-None-Match", ifNoneMatch)
		}
		res, err := srv.Client().Do(req)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		defer res.Body.Close()
		body, rerr := io.ReadAll(res.Body)
		if rerr != nil {
			t.Fatalf("read body %s: %v", path, rerr)
		}
		return res.StatusCode, res.Header.Get("ETag"), body
	}

	// 1. A fresh GET carries an ETag + the body.
	code, etag, body := get("/static/lucide/lucide.svg", "")
	if code != http.StatusOK {
		t.Fatalf("GET sprite: got %d, want 200", code)
	}
	if etag == "" {
		t.Fatal("GET sprite: no ETag header")
	}
	if len(body) == 0 {
		t.Fatal("GET sprite: empty body")
	}

	// 2. A revalidation carrying the matching ETag is a 304 with no body.
	code, _, body = get("/static/lucide/lucide.svg", etag)
	if code != http.StatusNotModified {
		t.Fatalf("revalidate sprite: got %d, want 304", code)
	}
	if len(body) != 0 {
		t.Fatalf("revalidate sprite: 304 must have no body (got %d bytes)", len(body))
	}

	// 3. A non-matching validator still serves the full body.
	bogus := `"0000000000000000000000000000000000000000000000000000000000000000"`
	code, _, body = get("/static/lucide/lucide.svg", bogus)
	if code != http.StatusOK {
		t.Fatalf("GET sprite (bogus If-None-Match): got %d, want 200", code)
	}
	if len(body) == 0 {
		t.Fatal("GET sprite (bogus If-None-Match): expected a body")
	}

	// 4. The stylesheet gets the same treatment (it is not sprite-specific).
	code, etag, _ = get("/static/app.css", "")
	if code != http.StatusOK || etag == "" {
		t.Fatalf("GET app.css: got %d etag=%q, want 200 + ETag", code, etag)
	}
	if code, _, _ = get("/static/app.css", etag); code != http.StatusNotModified {
		t.Fatalf("revalidate app.css: got %d, want 304", code)
	}
}
