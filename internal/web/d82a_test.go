// D82a (2026-12-16, merchants revamp round, item 1 - user instruction):
// the merchant Name in the list was a link to the edit form; clicking it
// was "a bit unexpected behaviour". The name is now plain text - the
// explicit Edit button in the row actions is the only path to the form.
// (The edit route itself is untouched; D72's edit-page load still works.)
package web

import (
	"os"
	"strings"
	"testing"
)

func TestD82aShape(t *testing.T) {
	tpl, err := os.ReadFile("templates/reference_merchants.html")
	if err != nil {
		t.Fatalf("read reference_merchants.html: %v", err)
	}
	s := string(tpl)

	// The name must no longer be the link.
	if strings.Contains(s, `<a href="/merchants/{{.ID}}">{{.Name}}</a>`) {
		t.Errorf("D82a: the merchant name must not be a link to the edit form")
	}
	if !strings.Contains(s, `<span class="mn-text">{{.Name}}</span>`) {
		// D89 re-pinned: the plain name now sits in the .mn/.mn-text wrappers
		// (the Categories .cn pattern - ellipsis + full-name bubble); D82e
		// had re-pinned it to the m-name td (mobile line 1).
		t.Errorf("D82a: the name cell should render the plain name")
	}
	// The explicit Edit button stays (the only path to the form).
	// D83 re-pin: it gained data-merch-edit (opens the form modal in-page;
	// the href stays the no-JS fallback page).
	// D89g follow-up re-pin (2026-12-31, user decision on fb C): the class
	// is now the Categories page's .btn-link family (flat text - a
	// merchant is not something you edit or archive often, so the buttons
	// do not "pop" at rest; a button-shaped highlight appears on hover).
	// The data-merch-edit hook and the no-JS href fallback are unchanged.
	if !strings.Contains(s, `<a class="btn-link small" href="/merchants/{{.ID}}" data-merch-edit="{{.ID}}">Edit</a>`) {
		t.Errorf("D82a: the row's Edit button must remain (D83: with the form-modal hook; D89g follow-up: btn-link flat)")
	}
	// The deactivate form stays.
	if !strings.Contains(s, `action="/merchants/{{.ID}}/deactivate"`) {
		t.Errorf("D82a: the row's Deactivate form must remain")
	}
}
