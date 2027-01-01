package web

import (
	"strings"
	"testing"
)

// D89k (2026-01-01, user fb A follow-up): the scrollbar's "top and bottom
// borders" were the DESKTOP .merch-table-wrap's own top/bottom frame
// lines - they spanned the wrap's full width, including the 1.2rem
// scrollbar strip, so the scrollbar read as capped. The frame now lives
// entirely on the .merchants table (all four 1px edges), whose lines end
// at the table's edges - the scrollbar's left edge included. Mobile was
// never reported and keeps the old frame exactly: the wrap's
// top/left/bottom lines, the table borderless (see the media block).
// D89l (same wave): the desktop name goes back to the D89 ellipsis
// (pinned in d89_test.go, D89i's wrap rule pinned absent there).
// D89m (same wave): the confirm-modal body (.cat-arch-body) wraps long
// names - overflow-wrap: anywhere - so a spaceless name fits inside the
// 22rem panel instead of forcing a horizontal scrollbar.
func TestD89kShape(t *testing.T) {
	css := shapeRead(t, "static/app.css")

	// D89k desktop: the table owns the whole frame.
	for _, want := range []string{
		".merchants table { width: 100%; table-layout: fixed; border: 1px solid var(--line); }",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("D89k: app.css missing %q", want)
		}
	}
	// The D89h right-only table border and the desktop wrap's frame border
	// are both superseded and must be gone (the identical declaration
	// still lives in the mobile media block - pinned present below).
	if strings.Contains(css, ".merchants table { width: 100%; table-layout: fixed; border-right: 1px solid var(--line); }") {
		t.Error("D89k: the D89h right-only table border must be gone (the table now owns all four edges)")
	}

	// D89k mobile: the stacked rows keep the OLD frame - the wrap's
	// top/left/bottom lines (right side open to the card's border edge),
	// the block table borderless.
	for _, want := range []string{
		".merchants table { display: block; width: 100%; border-spacing: 0; border-collapse: separate; border: 0; }",
		".merch-table-wrap { border: 1px solid var(--line); border-right: 0; border-radius: 0; }",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("D89k: app.css missing mobile frame restore %q", want)
		}
	}

	// D89l: the desktop name is back to the D89 single-line ellipsis, and
	// the D89i wrap rule is gone. (The mobile wrap rule is pinned in
	// d89_test.go and must survive.)
	for _, want := range []string{
		".merchants .mn-text { flex: 0 1 auto; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }",
		".merchants .mn-text { display: block; overflow: visible; text-overflow: clip; white-space: normal; overflow-wrap: anywhere; }",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("D89l: app.css missing %q", want)
		}
	}
	if strings.Contains(css, ".merchants .mn-text { flex: 0 1 auto; min-width: 0; overflow: visible; text-overflow: clip; white-space: normal; overflow-wrap: anywhere; }") {
		t.Error("D89l: the D89i desktop name-wrap rule must be gone (the table is back to the ellipsis)")
	}

	// D89m: the confirm-modal body wraps long names (space or no space).
	for _, want := range []string{
		".cat-arch-body { margin: 0.75rem 0 1.15rem; overflow-wrap: anywhere; }",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("D89m: app.css missing %q", want)
		}
	}
}
