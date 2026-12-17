// D63g (2026-12-16, categories round, user-approved mockup): mobile item 3 -
// a horizontal divider between the stacked parent list and the detail
// section below it, on the <=760px layout only. Weight 1.5px var(--line),
// matching the desktop .cat-toolbar border-bottom the mobile stack loses.
// Implemented as .cat-detail::before (display block, 1.5px, 8px vertical
// margins) inside the existing @media (max-width: 760px) Categories block.
// Static shape pins; the live divider (1.5px, var(--line) colour) is
// verified on the :18102 sandbox by the Playwright gate.
package web

import (
	"os"
	"strings"
	"testing"
)

func TestD63gShape(t *testing.T) {
	b, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatalf("read app.css: %v", err)
	}
	css := string(b)

	// D84 (2026-12-17): the rule moved from 1.5px solid to the shared
	// 2px-at-75%-alpha band (see the .cat-toolbar comment in app.css).
	const rule = ".cat-detail::before { content: ''; display: block; height: 2px; background: color-mix(in srgb, var(--line) 75%, transparent); margin: 8px 0; }"
	count := strings.Count(css, rule)
	if count != 1 {
		t.Fatalf("D63g: the divider rule must occur exactly once (mobile-only), got %d", count)
	}
	ruleIdx := strings.Index(css, rule)
	if !inMediaBlock(css, ruleIdx, "@media (max-width: 760px)") {
		t.Errorf("D63g: the divider rule must sit inside a @media (max-width: 760px) block")
	}
	// The desktop layout keeps no divider of its own (the single rule is
	// covered by the count check above).
}

// inMediaBlock reports whether pos falls inside some media block opened by
// one of the occurrences of header (brace-counted, CSS here has no braces
// inside comments that would confuse the count at this position).
func inMediaBlock(css string, pos int, header string) bool {
	for start := 0; ; {
		i := strings.Index(css[start:], header)
		if i < 0 {
			return false
		}
		open := start + i + len(header)
		// the opening brace follows the header on the same line
		j := strings.IndexByte(css[open:], '{')
		if j < 0 {
			return false
		}
		brace := 1
		k := open + j + 1
		for k < len(css) && brace > 0 {
			switch css[k] {
			case '{':
				brace++
			case '}':
				brace--
			}
			k++
		}
		if pos > open && pos < k {
			return true
		}
		start = open
	}
}
