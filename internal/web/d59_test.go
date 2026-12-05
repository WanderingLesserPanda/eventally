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
// single-line CSS rules.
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
		`<i class="la la-list-ul cat-count-ic"`,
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
		{".cat-count .cat-count-ic", "font-size: 0.75rem"},
		{".cat-count .cat-count-ic", "margin-right: 0.3rem"},
		{".cat-row .cat-count", "position: relative"},
		{".cat-count-tip", "background: var(--ink)"},
		{".cat-count-tip", "color: var(--bg)"},
		{".cat-count-tip", "pointer-events: none"},
		{".cat-count-tip", "transform: translateY(4px)"},
		{".cat-row:hover .cat-count-tip", "opacity: 1"},
		{".cat-row:hover .cat-count-tip", "visibility: visible"},
		{".cat-count-tip::before", "border-bottom-color: var(--ink)"},
	} {
		if !hasRule(css, chk[0], chk[1]) {
			t.Errorf("css missing rule: %s { %s }", chk[0], chk[1])
		}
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
