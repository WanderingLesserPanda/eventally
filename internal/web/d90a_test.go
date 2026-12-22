package web

import (
	"os"
	"strings"
	"testing"
)

// D90a (2026-12-23, user-reported via the Penpot Feedback board, position A:
// "The Category picklist looks abruptly cut-off"): the desktop popup's fit
// was bounded by the WINDOW, but the modal PANEL (.hh-modal: overflow-y auto
// + max-height calc(100dvh - 2rem), the D35b short-window guard) is the
// ancestor that actually CLIPS the absolutely-positioned menu. When the
// window had more room than the panel, the panel's rounded bottom edge
// sliced the menu's last rows mid-text (measured in the sandbox: the menu
// ran 51px past the panel at both 1024x768 and 1440x900). Fix: cpPlace
// bounds its fit to the nearest clipping ancestor and, when NEITHER side
// fits the menu's natural height, shrinks the columns to the roomier side
// (the columns already scroll internally) so the menu always renders
// whole, with its own border and radius visible. The mobile sheet
// (position: fixed) stays viewport-bounded. The panel's own scrollbar is
// tracked while open so a panel scroll re-places the menu.
func TestD90aShape(t *testing.T) {
	tmpl, err := os.ReadFile("templates/layout.html")
	if err != nil {
		t.Fatalf("read layout.html: %v", err)
	}
	l := string(tmpl)
	for _, pin := range []string{
		// the nearest clipping ancestor (the modal panel) bounds the fit
		"cpClipAncestor(field)",
		"ov === 'hidden' || ov === 'scroll' || ov === 'auto'",
		// neither side fits -> shrink the columns to the roomier side
		"cap = Math.max(60, Math.floor(Math.max(roomBelow, roomAbove) - 12 - searchH))",
		"cols.forEach(c => { if (cap) c.style.maxHeight = cap + 'px'; });",
		// a previous shrink never leaks into the next measurement
		"cols.forEach(c => c.style.removeProperty('max-height'))",
		// the mobile sheet stays window-bounded
		"getComputedStyle(menu).position !== 'fixed'",
		// the panel's scroll re-places the menu while open
		"cpTrackScroll(clipEl)",
		"this.cpTrackScroll(null)",
	} {
		if !strings.Contains(l, pin) {
			t.Errorf("layout.html missing D90a pin:\n%s", pin)
		}
	}
}
