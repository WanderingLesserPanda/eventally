// D60e (2026-12-16, categories round 2, user-approved mockup): drag-slot
// consistency. While a subcategory row is dragged, the hollow slot row
// fades its Subcategory Name content (.cn, opacity 0.5) but the Budget
// Allocation value stayed full-strength - inconsistent. Fix: wrap the
// money cell content in <span class="mn"> (the .cn pattern; the drag card
// clones td.money innerHTML, so the span is harmless there) and dim it to
// 0.5 like the name. Content-only dimming on purpose: opacity on the <td>
// itself would fade the cell's 1px border-bottom and re-introduce the
// uneven slot border (the bug-7 constraint). Live check on :18102: with
// the drag-slot class applied, .cn and .mn both compute opacity 0.5.
package web

import (
	"os"
	"strings"
	"testing"
)

func TestD60eShape(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatalf("read app.css: %v", err)
	}
	tpl, err := os.ReadFile("templates/reference_categories.html")
	if err != nil {
		t.Fatalf("read reference_categories.html: %v", err)
	}
	cssS, tplS := string(css), string(tpl)

	// Template: the money cell content is wrapped in .mn (like .cn).
	if !strings.Contains(tplS, `<td class="money"><span class="mn">`) {
		t.Errorf("D60e: the money cell content must be wrapped in <span class=\"mn\">")
	}
	// CSS: the slot dims the money content to 0.5, like the name.
	if !hasRule(cssS, ".cat-subtable tr.drag-slot td.money .mn", "opacity: 0.5") {
		t.Errorf("D60e: missing the opacity 0.5 dim on the slot row's money content")
	}
	// Guard: the dim is on the CONTENT, never the <td> (the border must stay
	// uniform across the slot row - the bug-7 constraint).
	if hasRule(cssS, ".cat-subtable tr.drag-slot td.money", "opacity") {
		t.Errorf("D60e: the dim must target .mn content, not the money <td>")
	}
}
