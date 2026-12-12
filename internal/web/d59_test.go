package web

import (
	"os"
	"strings"
	"testing"
)

// D59 (2026-12-05): the left-pane count carries a leading list icon and a
// custom hover tooltip (option A1 approved; the native title was declined
// in favour of the styled look). Shape pins: the template markup, the
// countTip copy (all three cases), the FuncMap registration, and the
// D59a (2026-12-05, fb screenshots A/B/C): the cell
// went inline-flex (true centring, no wrap on long names), the icon grew to
// 14px, the bubble went warm --tip brown, and the selected-row count lost
// its opacity (which had faded the tooltip along with the number). D59b
// (2nd fix round): the icon grew to 1.4rem (22.4px, the sub-row icon size)
// and the tooltip now opens on hover of the count cell only, not the row.
func TestD59CountIconTooltipShape(t *testing.T) {
	read := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		return string(b)
	}
	css := read("static/app.css")
	tmpl := read("templates/reference_categories.html")
	web := read("web.go")
	ref := read("reference_categories.go")

	// Template: icon + tooltip markup on the count cell.
	for _, want := range []string{
		"{{$tip := countTip .Count}}",
		`<span class="cat-count" aria-label="{{$tip}}">`,
		`<svg class="ic cat-count-ic" width="24" height="24" aria-hidden="true"><use href="/static/lucide/lucide.svg#list"/>`,
		`<span class="cat-count-n">{{.Count}}</span>`,
		`<span class="cat-count-tip" aria-hidden="true">{{$tip}}</span>`,
	} {
		if !strings.Contains(tmpl, want) {
			t.Errorf("template missing: %s", want)
		}
	}
	// FuncMap registration.
	if !strings.Contains(web, `"countTip":   countTip,`) {
		t.Error("web.go: countTip not registered in the FuncMap")
	}
	// countTip copy (house style: commas, no dashes, no possessives).
	for _, want := range []string{`"No subcategories yet."`, `"1 subcategory"`, `" subcategories"`} {
		if !strings.Contains(ref, want) {
			t.Errorf("reference_categories.go missing copy: %s", want)
		}
	}
	// CSS (single-line house style; hasRule matches one line).
	for _, chk := range [][2]string{
		{".cat-count .cat-count-ic", "width: 1.125rem"},
		{".cat-count .cat-count-ic", "height: 1.125rem"},
		{".cat-count", "position: relative"},
		{".cat-count", "display: inline-flex"},
		{".cat-count", "align-items: center"},
		{".cat-count", "gap: 0.3rem"},
		{".cat-count-n", "min-width: 2ch"},
		{".cat-count-n", "text-align: left"},
		{".cat-count-tip", "background: var(--tip)"},
		{".cat-count-tip", "color: var(--bg)"},
		{".cat-count-tip", "pointer-events: none"},
		{".cat-count-tip", "transform: translateY(4px)"},
		{".cat-count:hover .cat-count-tip", "opacity: 1"},
		{".cat-count:hover .cat-count-tip", "visibility: visible"},
		{".cat-count-tip::before", "border-bottom-color: var(--tip)"},
		{".cat-row.selected .cat-count", "color: color-mix(in srgb, var(--accent) 70%, transparent)"},
	} {
		if !hasRule(css, chk[0], chk[1]) {
			t.Errorf("css missing rule: %s { %s }", chk[0], chk[1])
		}
	}
	// D59a: the warm tip token, and the selected-count rule must NOT carry
	// opacity (it faded the tooltip bubble along with the number).
	if !strings.Contains(css, "--tip: #3D342B;") {
		t.Error("css: --tip token missing")
	}
	if strings.Contains(css, ".cat-row.selected .cat-count { color: var(--accent); opacity: 0.7; }") {
		t.Error("css: selected-count opacity is back (D59a removed it - it faded the tooltip)")
	}
	// D59b: the tooltip opens on hover of the COUNT CELL only - the row-level
	// trigger must be gone (it showed the bubble on any row hover).
	if strings.Contains(css, ".cat-row:hover .cat-count-tip") {
		t.Error("css: row-level tooltip trigger is back (D59b scoped it to .cat-count:hover)")
	}
}

// countTip copy across all three cases (0 / 1 / N) plus the negative guard.
func TestD59CountTipCopy(t *testing.T) {
	for n, want := range map[int]string{
		-1: "No subcategories yet.",
		0:  "No subcategories yet.",
		1:  "1 subcategory",
		2:  "2 subcategories",
		12: "12 subcategories",
	} {
		if got := countTip(n); got != want {
			t.Errorf("countTip(%d) = %q, want %q", n, got, want)
		}
	}
}
