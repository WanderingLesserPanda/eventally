package web

// D85 (2026-12-17): the merchant header row pins while the rows scroll
// (the Categories sub-table pattern, D61) and takes the app's table-header
// peach var(--band) - which also makes the pinned header opaque. New
// decision: D82c's machinery covered search/sort/paging/archiving, not
// header behaviour (ownership lookup 2026-12-17: D61 is the pattern to
// copy, not a decision to revise - it is the Categories sub-table's own
// rule); D84 was consumed by the D45a renumber, so this is D85.

import (
	"strings"
	"testing"
)

func TestD85Shape(t *testing.T) {
	css := shapeRead(t, "static/app.css")
	m := strings.Index(css, ".merchants th {")
	if m == -1 {
		t.Fatalf("D85: the .merchants th rule is missing")
	}
	end := strings.Index(css[m:], "\n}")
	if end == -1 {
		t.Fatalf("D85: the .merchants th rule is unterminated")
	}
	block := css[m : m+end]
	for _, want := range []string{
		"position: sticky",
		"top: 28px",
		"z-index: 1",
		"background: var(--band)",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("D85: the .merchants th rule must keep %q (pinned header, peach tone)", want)
		}
	}
}
