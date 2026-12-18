package web

// D86 (2026-12-17): the Categories page result toasts + the Archived pill
// capitalisation, from the user's review of the shipped categories page:
//  1. Create / save / archive / unarchive now report back with a toast - the
//     D82f Salesforce-style mechanism (top-centred, position:fixed, 5s
//     auto-dismiss, x closes early), re-skinned for this page with cat-
//     prefixed classes grouped into the same app.css rules as the merchants
//     toast (one styling source). The catsPage toast() method renders into
//     #catToasts; the message is the server's JSON {ok,msg} body - never
//     composed client-side (the D82f standing rule). post() now resolves to
//     the parsed JSON so the callers (doArchive, unarchiveSub,
//     unarchiveFromModal, the form's submitForm) can toast; the Save Sort
//     POST answers without a msg and stays silent.
//  2. The archived pill rendered lowercase "archived" (both the left-pane
//     row and the sub-table row) - it is now "Archived", matching the
//     merchants pill (the D82e capitalisation).

import (
	"regexp"
	"strings"
	"testing"
)

func TestD86Shape(t *testing.T) {
	catTpl := shapeRead(t, "templates/reference_categories.html")
	layout := shapeRead(t, "templates/layout.html")
	css := shapeRead(t, "static/app.css")
	goSrc := shapeRead(t, "reference_categories.go")

	// 1a. The pill: "Archived" in both places, the lowercase rendering gone.
	if strings.Contains(catTpl, `<span class="tag">archived</span>`) {
		t.Errorf("D86: the lowercase 'archived' pill must be gone")
	}
	if got := strings.Count(catTpl, `<span class="tag">Archived</span>`); got != 2 {
		t.Errorf("D86: want 2 capitalised 'Archived' pills (top row + sub row), got %d", got)
	}

	// 1b. The toast node (inside the page root; position:fixed, so DOM order
	//     only matters for the template's own structure).
	if !strings.Contains(catTpl, `class="cat-toasts" id="catToasts"`) ||
		!strings.Contains(catTpl, `aria-live="polite"`) {
		t.Errorf("D86: the #catToasts toast container (aria-live) is missing")
	}

	// 1c. The catsPage toast machinery (the D82f mechanism, cat- prefixed).
	for _, want := range []string{
		`toastTimer: null`,
		`getElementById('catToasts')`,
		`'cat-toast'`,
		`querySelector('.cat-toast-msg')`,
		`querySelector('.cat-toast-x')`,
		`circle-check`,
		`setTimeout(() => this.dismissToast(t), 5000)`,
		`dismissToast(t) {`,
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("D86: catsPage toast machinery missing %q", want)
		}
	}
	// Every reported operation toasts the SERVER's message; the form save
	// parses the JSON body for it. D87: the unarchive paths no longer POST
	// directly - they ask through the confirm modal, so the only direct
	// post->toast call sites are doArchive's two refresh branches (which
	// serve BOTH archive and unarchive).
	if got := strings.Count(layout, `this.toast(d && d.msg)`); got != 2 {
		t.Errorf("D86/D87: want 2 post-based call sites toasting (doArchive fromModal + sub), got %d", got)
	}
	if !strings.Contains(layout, `this.toast(data && data.msg)`) {
		t.Errorf("D86: the form save must toast the server's msg from the JSON body")
	}
	// post() resolves to the parsed JSON (the msg travels in the body); the
	// sort POST still flows through it but never toasts (no msg in the ack).
	if !strings.Contains(layout, `return r.json().catch(() => ({}));`) {
		t.Errorf("D86: catsPage post() must resolve to the parsed JSON body")
	}

	// 1d. CSS: the cat- selectors are grouped into the D82f merch toast rules.
	for _, want := range []string{
		`.merch-toasts, .cat-toasts {`,
		`.merch-toast, .cat-toast {`,
		`.merch-toast.in, .cat-toast.in {`,
		`.merch-toast.out, .cat-toast.out {`,
		`.merch-toast .ic, .cat-toast .ic {`,
		`.merch-toast-msg, .cat-toast-msg {`,
		`.merch-toast-x, .cat-toast-x {`,
		`.merch-toast-x:hover, .cat-toast-x:hover {`,
		`.merch-toasts, .cat-toasts { top: 58px; }`,
	} {
		if !strings.Contains(css, want) {
			t.Errorf("D86: app.css toast grouping missing %q", want)
		}
	}

	// 2. Go: the server-side messages. The form OK now carries the message
	//    (create / save), the toggle carries it (archive / unarchive); the
	//    no-JS fallbacks keep their existing redirect messages.
	if !strings.Contains(goSrc, `func categoryFormOK(w http.ResponseWriter, msg string)`) {
		t.Errorf("D86: categoryFormOK must take the message")
	}
	for _, want := range []string{
		`"Category created."`,
		`"Category saved."`,
		`"Category archived."`,
		`"Category unarchived."`,
		`"msg": msg`,
	} {
		if !strings.Contains(goSrc, want) {
			t.Errorf("D86: reference_categories.go missing %q", want)
		}
	}
	// The messages are plain literals, never assembled from request input.
	if regexp.MustCompile(`"msg":\s*[^,\}]*[fr]`).MatchString(goSrc) {
		t.Errorf("D86: a msg value must not be assembled from request data")
	}
}
