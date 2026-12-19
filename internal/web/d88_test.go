package web

// D88 (2026-12-19): bring the hand-written click/submit interceptors up to
// the reference-implementation bar (research 2026-12-19, vault Inbox
// link-interception-research.md; user approved all four items). The
// architecture (real href/form + JS interception) is unchanged - only the
// interception contract:
//  1. Modified-click passthrough: a modified click (Cmd/Ctrl/Shift/Alt or a
//     non-primary button) is no longer stolen - the browser opens the real
//     href in a new tab (the Turbo/pjax/htmx interceptor contract). Applies
//     to the Merchants delegated Edit branch, the + New Merchant button, and
//     the four Categories form anchors (guardClick). The Archive/Unarchive
//     BUTTONS stay intercepted unconditionally (a modified click on a button
//     has no browser default worth preserving, and letting it through would
//     archive without the app's modal).
//  2. Focus return on close (W3C APG dialog pattern): every modal close path
//     returns focus to the control that opened it, guarded by isConnected
//     (after a confirmed action the trigger's row has been re-swapped).
//  3. Categories focus-on-open + Escape: the form modal focuses its name
//     field, the archive confirm focuses Cancel (the least destructive
//     control, matching the merchants pattern), and Escape closes the
//     topmost open modal (the confirm wins when it sits over the form).
//  4. Fetch-failure messages: a network-level failure of the modal open
//     fetch (and of the form submit on Categories) toasts instead of dying
//     as a silent unhandled rejection. HTTP errors keep their existing
//     alerts.

import (
	"strings"
	"testing"
)

func TestD88Shape(t *testing.T) {
	merch := shapeRead(t, "templates/reference_merchants.html")
	layout := shapeRead(t, "templates/layout.html")
	catTpl := shapeRead(t, "templates/reference_categories.html")

	// 1. Merchants: the delegated Edit branch + the + New Merchant listener
	//    pass modified clicks through.
	if c := strings.Count(merch, "e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey"); c < 2 {
		t.Errorf("D88: the merchants page needs the modified-click guard at both interception points (found %d)", c)
	}
	if !strings.Contains(merch, "if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;") {
		t.Errorf("D88: the guard must RETURN (not preventDefault) on a modified click")
	}

	// 2. Merchants focus return: trigger captured on open, restored on close.
	for _, want := range []string{
		"var lastTrigger = null;",
		"function returnFocus(el) {",
		"if (el && el.isConnected) el.focus();",
		"lastTrigger = ed;",
		"lastTrigger = b;",
		"lastTrigger = newBtn;",
	} {
		if !strings.Contains(merch, want) {
			t.Errorf("D88: merchants missing %q", want)
		}
	}
	if c := strings.Count(merch, "returnFocus(lastTrigger)"); c < 2 {
		t.Errorf("D88: both close paths (confirm + form) must return focus (found %d)", c)
	}

	// 3. Categories: guardClick method + focus triggers.
	for _, want := range []string{
		"guardClick(evt, fn) {",
		"evt.button !== 0 || evt.metaKey || evt.ctrlKey || evt.shiftKey || evt.altKey",
		"evt.preventDefault();",
		"this.formTrigger = evt.target;",
		"formTrigger: null",
		"archTrigger: null",
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("D88: catsPage missing %q", want)
		}
	}
	if c := strings.Count(layout, "if (t && t.isConnected) t.focus();"); c < 2 {
		t.Errorf("D88: both Categories close paths (form + archive confirm) must return focus (found %d)", c)
	}
	// Focus-on-open: the form's name field and the confirm's Cancel button,
	// both via the focusWhenVisible poller (x-transition defers the un-hide,
	// so a single rAF would focus while the modal is still display:none).
	for _, want := range []string{
		"focusWhenVisible(host.querySelector('input[name=\"name\"]'))",
		"focusArchCancel() {",
		"this.focusWhenVisible(document.getElementById('catArchCancel'))",
		"focusWhenVisible(el) {",
		"el.getClientRects().length > 0",
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("D88: catsPage missing focus-on-open %q", want)
		}
	}
	// The asks focus the Cancel (archive + unarchive).
	if c := strings.Count(layout, "this.focusArchCancel();"); c < 2 {
		t.Errorf("D88: both askArchive and askUnarchive must focus the Cancel button (found %d)", c)
	}
	// The four trigger captures (sub-table + modal, archive + unarchive).
	for _, want := range []string{
		"this.archTrigger = evt.target;",
		"this.archTrigger = evt.currentTarget;",
	} {
		if c := strings.Count(layout, want); c < 2 {
			t.Errorf("D88: expected both archive + unarchive entry points to capture the trigger: %q (found %d)", want, c)
		}
	}

	// 3b. Escape closes the topmost open modal (confirm over form wins).
	if !strings.Contains(layout, "if (e.key !== 'Escape') return;") ||
		!strings.Contains(layout, "if (this.archConfirm) { this.cancelArchive(); return; }") ||
		!strings.Contains(layout, "if (this.formOpen) this.closeForm();") {
		t.Errorf("D88: the Escape handler must close the topmost modal (confirm before form)")
	}
	if !strings.Contains(layout, "document.addEventListener('keydown'") {
		t.Errorf("D88: the Escape handler must be a document-level keydown listener")
	}

	// 4. Fetch-failure messages.
	for _, want := range []string{
		`showToast("Couldn't load the form. Please try again.")`,
	} {
		if !strings.Contains(merch, want) {
			t.Errorf("D88: merchants missing fetch-failure message %q", want)
		}
	}
	for _, want := range []string{
		`this.toast("Couldn't load the form. Please try again.")`,
		`.catch(() => this.toast('Save failed. Please try again.'))`,
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("D88: catsPage missing fetch-failure message %q", want)
		}
	}

	// 5. The Categories anchors: all four openForm triggers go through
	//    guardClick; no @click.prevent="openForm" remains (the class tabs
	//    keep theirs - they carry no href).
	if c := strings.Count(catTpl, `guardClick($event, () => openForm(`); c < 4 {
		t.Errorf("D88: the four Categories form anchors must use guardClick (found %d)", c)
	}
	if strings.Contains(catTpl, `@click.prevent="openForm(`) {
		t.Errorf("D88: no @click.prevent openForm anchor may remain (the guard decides)")
	}
	if !strings.Contains(catTpl, `id="catArchCancel"`) {
		t.Errorf("D88: the archive confirm's Cancel button needs the catArchCancel id (focus target)")
	}
	if strings.Contains(catTpl, `@click.prevent="switchClass(`) == false {
		t.Errorf("D88: the class tabs (no href) must keep their direct @click.prevent")
	}

	// The guard must not have leaked into the button branches: the Archive/
	// Unarchive buttons stay intercepted unconditionally (no browser default
	// to preserve). The button branch is the stretch from its selector to
	// its openConfirm call.
	if i := strings.Index(merch, "button[data-merch-act]"); i != -1 {
		if j := strings.Index(merch[i:], "openConfirm("); j != -1 {
			if strings.Contains(merch[i:i+j], "metaKey") {
				t.Errorf("D88: the archive/unarchive BUTTONS must not be guarded (no browser default to preserve)")
			}
		}
	}
}
