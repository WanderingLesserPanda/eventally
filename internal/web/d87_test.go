package web

// D87 (2026-12-17): the Categories unarchive now runs through the app's
// confirm modal, not an immediate POST (user: "Introduce a confirm modal for
// the unarchive as well please"). This supersedes Q11 (2026-11-21, D35 wave
// doc): "Unarchive = plain link, no confirm" - and aligns Categories with
// the Merchants page, where the user already approved the confirm for both
// actions (D82f: "For unarchive, implement the confirm modal"). Mechanism:
// the single D42 B3 modal is parameterised by the archConfirm mode
// ('archive' | 'unarchive'): the title (archTitle), the body (archBody -
// unarchive is the short "return to the active lists" line, no count
// phrase), and the confirm button label all switch on the mode, and
// doArchive() posts to the mode's endpoint. BOTH entry points now ask:
// the Edit-modal footer button (unarchiveFromModal -> askUnarchive) and the
// sub-table row button (unarchiveSub -> askUnarchive, gaining a data-name
// for the body); the Cancel button dismisses without POSTing, and
// confirming toasts the server's D86 message as before.

import (
	"regexp"
	"strings"
	"testing"
)

func TestD87Shape(t *testing.T) {
	catTpl := shapeRead(t, "templates/reference_categories.html")
	layout := shapeRead(t, "templates/layout.html")

	// 1. The modal parameterisation: title + confirm label are bound to the
	//    mode; the static "Archive category?" heading and static label are
	//    gone from the confirm modal (the merchants page keeps its own).
	for _, want := range []string{
		`x-text="archTitle()"`,
		`x-bind:aria-label="archTitle()"`,
		`archConfirm && archConfirm.mode === 'unarchive' ? 'Unarchive' : 'Archive'`,
	} {
		if !strings.Contains(catTpl, want) {
			t.Errorf("D87: confirm modal missing %q", want)
		}
	}
	if strings.Contains(catTpl, `<h3>Archive category?</h3>`) {
		t.Errorf("D87: the static 'Archive category?' heading must be the bound archTitle()")
	}

	// 2. JS: the mode lives on archConfirm; askUnarchive mirrors askArchive
	//    (no count lookup - the restore body carries no count phrase).
	for _, want := range []string{
		`mode: 'archive'`,
		`mode: 'unarchive'`,
		`archTitle() {`,
		`'Unarchive category?'`,
		`'This will return "' + a.name + '" to the active lists.'`,
		`askUnarchive(id, name, fromModal) {`,
		`const done = () => this.post('/settings/categories/' + a.id + '/' + (a.mode === 'unarchive' ? 'unarchive' : 'archive'));`,
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("D87: catsPage missing %q", want)
		}
	}

	// 3. BOTH unarchive entry points ask through the modal; the old direct
	//    POSTs are gone.
	for _, want := range []string{
		`this.askUnarchive(id, name, true)`,
		`this.askUnarchive(id, name, false)`,
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("D87: unarchive entry point must ask through the modal: %q", want)
		}
	}
	if regexp.MustCompile(`/unarchive'\)\.then\(`).MatchString(layout) {
		t.Errorf("D87: a direct /unarchive POST must not remain (both paths confirm first)")
	}
	if !strings.Contains(layout, `unarchiveSub(evt, id) {`) {
		t.Errorf("D87: unarchiveSub must take the event (it reads the row's data-name)")
	}

	// 4. The sub-table Unarchive button carries the name for the modal body
	//    and passes $event.
	if !strings.Contains(catTpl, `data-name="{{.Name}}" @click="unarchiveSub($event, {{.ID}})">Unarchive</button>`) {
		t.Errorf("D87: the sub-table Unarchive button must pass $event + data-name")
	}
}
