// D54 tests: modal open/close motion + show-after-content (user feedback
// 2026-12-03: "when the Category modals load in, for a split second it
// appears as a tiny window, then unfolds into the full form"). Two parts:
// (1) openForm() must fetch the form before showing the modal - the tiny
// empty window is gone by construction; (2) every modal backdrop fades in
// with a gentle panel scale (entry ~150-180ms, exit ~100ms - exits are
// shorter than entries per Material 3 motion guidance; reduced motion
// keeps the fade and drops the scale).
package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestD54Shape(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	layout := shapeRead(t, "templates/layout.html")

	// --- the shared animation rules (fade on the backdrop, scale on the
	// panel; the exit is shorter than the entry) ---
	if !hasRule(css, ".modal-anim-enter-start", "opacity: 0") {
		t.Errorf("D54: enter-start fade missing")
	}
	if !hasRule(css, ".modal-anim-enter-end", "transition: opacity 150ms ease-out") {
		t.Errorf("D54: enter fade missing (150ms ease-out)")
	}
	if !hasRule(css, ".modal-anim-leave-end", "transition: opacity 100ms ease-in") {
		t.Errorf("D54: exit fade missing (100ms - must stay shorter than the entry)")
	}
	if !hasRule(css, ".modal-anim-enter-end .hh-modal", "transition: transform 180ms cubic-bezier(0.2, 0, 0, 1)") {
		t.Errorf("D54: enter scale missing (180ms, emphasized-decelerate curve)")
	}
	if !hasRule(css, ".modal-anim-leave-end .hh-modal", "transition: transform 100ms ease-in") {
		t.Errorf("D54: exit scale missing")
	}
	// the scale is OPT-IN motion: it must sit under the no-preference block
	// (reduced motion keeps the fade, drops the scale - no global
	// animation-duration hacks, per Chrome modern-web guidance).
	media := "@media (prefers-reduced-motion: no-preference) {"
	idx := strings.Index(css, media)
	if idx < 0 {
		t.Fatalf("D54: the scale rules must sit under prefers-reduced-motion: no-preference")
	}
	after := css[idx+len(media):]
	for _, want := range []string{
		".modal-anim-enter-start .hh-modal { transform: scale(0.96); }",
		".modal-anim-enter-end .hh-modal { transform: scale(1); transition: transform 180ms cubic-bezier(0.2, 0, 0, 1); }",
		".modal-anim-leave-start .hh-modal { transform: scale(1); }",
		".modal-anim-leave-end .hh-modal { transform: scale(0.97); transition: transform 100ms ease-in; }",
	} {
		if !strings.Contains(after, want) {
			t.Errorf("D54: scale rule missing from the no-preference block: %s", want)
		}
	}
	for _, banned := range []string{".modal-anim-enter-start .hh-modal {", ".modal-anim-leave-end .hh-modal {"} {
		if strings.Contains(css[:idx], banned) {
			t.Errorf("D54: scale rule %q leaks outside the no-preference block", banned)
		}
	}

	// --- every modal backdrop in the templates carries the transition
	// hooks (one shared pattern, app-wide consistency) ---
	entries, err := os.ReadDir("templates")
	if err != nil {
		t.Fatalf("D54: read templates: %v", err)
	}
	backdrops := 0
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".html") {
			continue
		}
		b, err := os.ReadFile(filepath.Join("templates", e.Name()))
		if err != nil {
			t.Fatalf("D54: read %s: %v", e.Name(), err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			if !strings.Contains(line, `class="hh-modal-backdrop"`) {
				continue
			}
			backdrops++
			for _, want := range []string{
				`x-transition:enter-start="modal-anim-enter-start"`,
				`x-transition:enter-end="modal-anim-enter-end"`,
				`x-transition:leave-start="modal-anim-leave-start"`,
				`x-transition:leave-end="modal-anim-leave-end"`,
			} {
				if !strings.Contains(line, want) {
					t.Errorf("D54: %s line %d: modal backdrop missing %s", e.Name(), i+1, want)
				}
			}
		}
	}
	if backdrops < 14 {
		t.Errorf("D54: expected at least 14 modal backdrops, saw %d", backdrops)
	}

	// --- openForm: show the modal ONLY after the form is injected ---
	start := strings.Index(layout, "async openForm(mode, id, parent)")
	if start < 0 {
		t.Fatalf("D54: openForm not found in layout.html")
	}
	end := strings.Index(layout, "wireForm(form) {")
	if end < 0 || end < start {
		t.Fatalf("D54: wireForm not found after openForm")
	}
	body := layout[start:end]
	iFetch := strings.Index(body, "await this.fetchText(url)")
	iInject := strings.Index(body, "host.innerHTML = html;")
	iShow := strings.Index(body, "this.formOpen = true;")
	if iFetch < 0 || iInject < 0 || iShow < 0 {
		t.Fatalf("D54: openForm markers not all found (fetch=%d inject=%d show=%d)", iFetch, iInject, iShow)
	}
	if !(iFetch < iInject && iInject < iShow) {
		t.Errorf("D54: openForm must fetch -> inject -> show (the tiny empty window comes back): fetch=%d inject=%d show=%d", iFetch, iInject, iShow)
	}
	if strings.Contains(body, "Loading…") {
		t.Errorf("D54: the Loading placeholder must be gone (never shown)")
	}
}
