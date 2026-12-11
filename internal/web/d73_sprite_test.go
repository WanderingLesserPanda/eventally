// D73 sprite shape test (ADR 0014, the Lucide + Simple Icons migration):
// the vendored sprites are well-formed XML, the Lucide sprite carries the app's
// chrome / cluster / identity icons, the Simple Icons sprite carries the 10
// brand slugs, and the layout still links the Line Awesome CSS (LA ships until
// D76 - the dual renderer serves both this batch). File-based, no DB.
package web

import (
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestD73Sprite pins the two pinned sprites (lucide-static 1.90.0 full set,
// simple-icons 16.40.0 ten slugs) and the transition-seam invariant (LA CSS
// still linked). See docs/adr/0014-* for the source decision.
func TestD73Sprite(t *testing.T) {
	lucide, err := os.ReadFile(filepath.Join("static", "lucide", "lucide.svg"))
	if err != nil {
		t.Fatalf("read lucide sprite: %v", err)
	}
	si, err := os.ReadFile(filepath.Join("static", "simpleicons", "si.svg"))
	if err != nil {
		t.Fatalf("read si sprite: %v", err)
	}
	for name, data := range map[string][]byte{"lucide.svg": lucide, "si.svg": si} {
		if err := wellFormedXML(data); err != nil {
			t.Fatalf("%s is not well-formed XML: %v", name, err)
		}
	}
	// The app's chrome + cluster + identity icons live in the Lucide sprite.
	// braille was removed from Lucide 1.90.0; the D75 reorder grip uses
	// grip-vertical instead (flagged on the D75 re-curation board).
	for _, id := range []string{
		"settings", "bell", "house", "book", "book-open", "chevron-down",
		"check", "plus", "leaf", "credit-card", "wallet", "bookmark",
		"tag", "list", "grip-vertical",
	} {
		if !strings.Contains(string(lucide), `id="`+id+`"`) {
			t.Fatalf("lucide.svg missing id=%q", id)
		}
	}
	// The 10 brand slugs (Simple Icons, CC0) live in si.svg.
	for _, id := range []string{
		"visa", "mastercard", "americanexpress", "discover", "paypal",
		"stripe", "applepay", "bitcoin", "ethereum", "bluetooth",
	} {
		if !strings.Contains(string(si), `id="`+id+`"`) {
			t.Fatalf("si.svg missing id=%q", id)
		}
	}
	// Transition seam: the layout still links the Line Awesome CSS this batch
	// (the dual renderer serves la-* keys until D75 rewrites them; D76 deletes
	// the vendor dir + the link).
	layout, err := os.ReadFile(filepath.Join("templates", "layout.html"))
	if err != nil {
		t.Fatalf("read layout: %v", err)
	}
	if !strings.Contains(string(layout), "/static/lineawesome/css/line-awesome.min.css") {
		t.Fatal("layout must still link the Line Awesome CSS (deleted in D76)")
	}
}

// TestD73RendererDispatch pins the dual renderer (ADR 0014): namespaced keys
// render the sprite <use>, the legacy la-* path stays byte-identical, and the
// colour tints both paths with the same inline style.
func TestD73RendererDispatch(t *testing.T) {
	if got := string(iconTag("lucide:coffee")); !strings.Contains(got, `<use href="/static/lucide/lucide.svg#coffee"`) {
		t.Fatalf("lucide:coffee = %s, want the lucide sprite use", got)
	}
	if got := string(iconTag("si:visa")); !strings.Contains(got, `<use href="/static/simpleicons/si.svg#visa"`) {
		t.Fatalf("si:visa = %s, want the si sprite use", got)
	}
	// The legacy path is byte-identical (the transition invariant D75 keeps).
	if got := string(iconTag("la-coffee")); got != `<i class="la la-coffee"></i>` {
		t.Fatalf("la-coffee = %s, want the byte-identical legacy <i>", got)
	}
	if got := string(iconTag("la-cc-visa")); got != `<i class="lab la-cc-visa"></i>` {
		t.Fatalf("la-cc-visa = %s, want the byte-identical lab <i>", got)
	}
	if got := string(iconTag("")); got != "" {
		t.Fatalf("empty key = %q, want empty", got)
	}
	// The colour tints both paths with the same inline style.
	const wantStyle = ` style="color:#e86a4a"`
	if got := string(iconTag("lucide:coffee", "e86a4a")); !strings.Contains(got, wantStyle) {
		t.Fatalf("lucide colour: %s, want %s", got, wantStyle)
	}
	if got := string(iconTag("la-coffee", "e86a4a")); !strings.Contains(got, wantStyle) {
		t.Fatalf("legacy colour: %s, want %s", got, wantStyle)
	}
}

// wellFormedXML decodes the whole document to catch malformed SVG.
func wellFormedXML(data []byte) error {
	dec := xml.NewDecoder(strings.NewReader(string(data)))
	for {
		if _, err := dec.Token(); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}
