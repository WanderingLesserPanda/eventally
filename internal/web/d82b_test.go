// D82b (2026-12-16, merchants revamp round, items 2-3, user greenlit
// 2026-12-16): bring /merchants onto the established "standard" template
// and give every merchant a Total spent column.
//
//  1. The list moves from the old boxed page-head card into the full-bleed
//     white window (.acct-page > .acct-window), the Categories/Accounts
//     treatment; the pane fills the content area (Bleed).
//  2. The "+ New merchant" button leaves the in-card page-head and moves
//     into the shared header row (the .pane-head-action slot, rendered from
//     the headActionMerchant define) - same slot the Categories/Accounts
//     pages use.
//  3. A "Total spent" column: all-time spending at the merchant under the
//     dashboard's counting rule (class 'expense', non-void, and pending
//     txns only when they are not sync-pending - see dashboard.go),
//     zero when the merchant has no matching txns (COALESCE).
package web

import (
	"os"
	"strings"
	"testing"
)

func readD82(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(rel)
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(b)
}

func TestD82bShape(t *testing.T) {
	tpl := readD82(t, "templates/reference_merchants.html")
	goSrc := readD82(t, "reference_merchants.go")

	// The standard window structure (the Categories/Accounts treatment).
	if !strings.Contains(tpl, `<div class="acct-page merchants">`) ||
		!strings.Contains(tpl, `<div class="acct-window">`) {
		t.Errorf("D82b: the list must live in the full-bleed window (.acct-page merchants > .acct-window)")
	}
	// The new-merchant button moves into the shared header row via the
	// headAction define (rendered into .pane-head-action by the layout).
	if !strings.Contains(tpl, `{{define "headActionMerchant"}}`) {
		t.Errorf("D82b: the + New merchant button must move to the shared header row (headActionMerchant define)")
	}
	if !strings.Contains(tpl, `href="/merchants/new"`) {
		t.Errorf("D82b: the New merchant link to /merchants/new must remain (in the header slot)")
	}
	// The Total spent column: the header label ships with the sortable
	// column set (D82c moved the headers to merchSortLabels) and the
	// cell is a right-aligned money.
	if !strings.Contains(goSrc, `{"total", "Total spent"}`) {
		t.Errorf("D82b: the Total spent column must be present")
	}
	if !strings.Contains(tpl, `<td class="money m-total">{{money .TotalSpent}}</td>`) {
		// D82e re-pinned: the cell gained the m-total class (mobile line 1).
		t.Errorf("D82b: each row must render Total spent as a money cell")
	}
	// D82a stays pinned: the name is plain text, the Edit button is the
	// only path to the form.
	if strings.Contains(tpl, `<a href="/merchants/{{.ID}}">{{.Name}}</a>`) {
		t.Errorf("D82a: the merchant name must not be a link")
	}
	// D83 re-pin: the Edit link gained data-merch-edit (it opens the form
	// modal in-page; the href stays the no-JS fallback page).
	// D89g follow-up re-pin (2026-12-31, user decision on fb C): flat
	// .btn-link family (see d82a_test.go for the rationale).
	if !strings.Contains(tpl, `<a class="btn-link small" href="/merchants/{{.ID}}" data-merch-edit="{{.ID}}">Edit</a>`) {
		t.Errorf("D82a: the row's Edit button must remain (D83: with the form-modal hook; D89g follow-up: btn-link flat)")
	}

	// The struct carries the computed total.
	if !strings.Contains(goSrc, "TotalSpent money.Money") {
		t.Errorf("D82b: Merchant must carry TotalSpent money.Money")
	}
	// The standard template: bleed pane + header action.
	if !strings.Contains(goSrc, `"Bleed":         true`) {
		t.Errorf("D82b: the page must fill the content pane (Bleed: true)")
	}
	if !strings.Contains(goSrc, `"HeadActionHTML"`) {
		t.Errorf("D82b: the head action must be rendered into the shared header row")
	}
	// The spend join follows the dashboard's counting rule.
	if !strings.Contains(goSrc, `AND class = 'expense' GROUP BY merchant_id) sp ON sp.merchant_id = m.id`) {
		t.Errorf("D82b: the spend join must count the dashboard's population (class 'expense' grouped per merchant)")
	}
	if !strings.Contains(goSrc, `record_status <> 'void' AND NOT (is_synced AND record_status = 'pending')`) {
		t.Errorf("D82b: the spend join must keep the dashboard's void/sync-pending exclusions")
	}
	if !strings.Contains(goSrc, `COALESCE(sp.tot, 0)`) {
		t.Errorf("D82b: merchants with no matching txns must total zero (COALESCE)")
	}
	// The D71 subtitle stays.
	if !strings.Contains(goSrc, `"The faces behind the receipts."`) {
		t.Errorf("D71: the merchants subtitle must remain")
	}
}
