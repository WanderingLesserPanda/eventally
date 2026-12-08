// D63f (2026-12-08, user-reported on the D63 Categories series - explicitly a
// fix on that work, same scoping as D63b, NOT a new decision). Shape pins +
// behaviour for the Chrome-vs-Firefox rendering defect (Feedback Y:24475,
// screenshots A-D: A/C Chrome, B/D Firefox):
//   A (Chrome, category with few/zero subcategories): the subcategory table's
//      band + horizontal scrollbar ran to the card's right border with only a
//      thin white line where the table should have stopped at the content
//      edge. B (Firefox, same state): correct.
//   C (Chrome, many subcategories): the window looked narrower than D
//      (Firefox, same data). Pixel scan: the card's margin was intact in C;
//      the "narrowness" is the PAGE-level classic scrollbar (~14px) Chrome
//      draws while the tall content scrolls - an engine scrollbar-model
//      difference, not an app geometry defect (no CSS fix; explained).
//
// Root cause of A: the D63 padding compensation (padding: calc(1.2rem -
// --sbw)) assumes scrollbar-gutter: stable ALWAYS reserves the classic
// width. Some Chrome builds reserve it only while a scrollbar is actually
// drawn (auto behaviour): with no vertical overflow the 15px gutter was
// absent, so the scroll port ran 15px past the card's content edge into the
// card's right padding (reproduced in the Playwright sandbox by emulating
// scrollbar-gutter: auto - port edge 5.2px from the card border, matching
// the user's screenshot to the pixel).
//
// Fix: the JS measures each scroll element's ACTUALLY reserved gutter
// (offsetWidth - clientWidth; both boxes borderless, clientWidth excludes
// the reserved gutter) and publishes it per element as --sbw-el. The four
// compensation sites (pane padding-left; wrap padding-right base + narrow;
// frame fade-strip right/width) read var(--sbw-el, var(--sbw)) - the probe's
// --sbw remains the first-paint fallback. Reserved gutter + padding then
// equal the 1.2rem edge strip in every engine and overflow state, so the
// port's right edge sits at the content edge (aligned with "Edit Category")
// and the band/scrollbar never bleed into the card's padding.
package web

import (
	"strings"
	"testing"
)

func TestD63fPerElementGutterCompensation(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// All four compensation sites read the per-element measured gutter with
	// the probe value as fallback (never the static value alone).
	if !hasRule(css, ".cat-pane", "padding-left: calc(var(--scroll-gutter) - var(--sbw-el, var(--sbw)))") {
		t.Errorf("D63f: .cat-pane padding-left must compensate with the measured gutter (var(--sbw-el, var(--sbw))) - a static --sbw over-subtracts when the engine does not reserve the stable gutter")
	}
	// The D62 gutter rule (base) and the narrow (<=760px) override must BOTH
	// carry the per-element compensated padding - count the occurrences.
	gutterRule := "margin-right: calc(-1 * var(--scroll-gutter)); padding-right: calc(var(--scroll-gutter) - var(--sbw-el, var(--sbw))); scrollbar-gutter: stable"
	if n := strings.Count(css, gutterRule); n < 2 {
		t.Errorf("D63f: the D62 gutter rule with the per-element compensated padding must appear in BOTH the base and the narrow (<=760px) .cat-subtable-wrap rules (found %d)", n)
	}
	if !hasRule(css, ".cat-subtable-frame.is-scroll-more::after", "right: calc(var(--sbw-el, var(--sbw)) - var(--scroll-gutter)); width: calc(var(--scroll-gutter) - var(--sbw-el, var(--sbw)))") {
		t.Errorf("D63f: the fade strip must span gutter-minus-MEASURED-gutter (the strip must meet the real port edge, or it uncovers/re-covers the wrong pixels)")
	}
	// No compensation site may reference the bare static value anymore.
	if strings.Contains(css, "calc(var(--scroll-gutter) - var(--sbw))") {
		t.Errorf("D63f: a compensation site still uses the static --sbw (var(--scroll-gutter) - var(--sbw)) - it over-subtracts when the engine does not reserve the stable gutter")
	}
	// The probe survives as the fallback source.
	if !strings.Contains(css, "--sbw: 0px") {
		t.Errorf("D63f: the --sbw probe default (fallback) is gone")
	}
}

func TestD63fJSublishesMeasuredGutter(t *testing.T) {
	html := shapeRead(t, "templates/layout.html")

	// The subtable frame publishes its wrap's measured gutter:
	// offsetWidth - clientWidth (borderless boxes; clientWidth excludes the
	// reserved gutter), re-published on box/content resize so a row swap
	// that flips the overflow state (and thus the reservation) is caught.
	for _, frag := range []string{
		"frame.style.setProperty('--sbw-el'",
		"w.offsetWidth - w.clientWidth",
		"new ResizeObserver(up).observe(t)",
	} {
		if !strings.Contains(html, frag) {
			t.Errorf("D63f: catStripInit missing %q - the frame must publish the wrap's actually-reserved gutter (and re-publish when the table resizes)", frag)
		}
	}
	// The persistent parent pane publishes its own (row fetch-swaps do not
	// change its box, hence the childList observer alongside the RO).
	for _, frag := range []string{
		"pane.style.setProperty('--sbw-el'",
		"pane.offsetWidth - pane.clientWidth",
		"new MutationObserver(pubPane).observe(pane, { childList: true })",
	} {
		if !strings.Contains(html, frag) {
			t.Errorf("D63f: catsPage init missing %q - the pane must publish its actually-reserved gutter (childList observer covers row swaps)", frag)
		}
	}
}
