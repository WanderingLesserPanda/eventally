// D73 sprite shape test (ADR 0014, the Lucide + Simple Icons migration):
// the vendored sprites are well-formed XML, the Lucide sprite carries the app's
// chrome / cluster / identity icons, the Simple Icons sprite carries the 10
// brand slugs, and D76 removed Line Awesome (the vendor dir + the layout's
// CSS link + the la-* renderer path are all gone). File-based, no DB.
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
// simple-icons 16.40.0 ten slugs) and the D76 invariant (Line Awesome is gone:
// the layout no longer links its CSS and the vendor dir is deleted). See
// docs/adr/0014-* for the source decision.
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
	// D77: the served Lucide sprite is curated to the used set (~90 KB) by
	// make genicons. A full re-vendor (the whole 2,506-icon set, ~825 KB) must
	// not slip back in - the size cap catches it.
	if len(lucide) > 200*1024 {
		t.Fatalf("lucide.svg is %d bytes; the curated sprite must stay under 200 KB (a full re-vendor is ~825 KB)", len(lucide))
	}
	// The app's chrome + cluster + identity icons live in the Lucide sprite.
	// braille was removed from Lucide 1.90.0; the D75 reorder grip uses
	// grip-vertical instead (flagged on the D75 re-curation board). chevron-down
	// is dropped (D77): the carets are now a literal U+25BE character and an
	// inline <svg><path> (D69), not sprite icons, so the icon is unused.
	for _, id := range []string{
		"settings", "bell", "house", "book-bookmark", "book-open-text",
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
	// D76: Line Awesome is removed - the layout no longer links its CSS and
	// the vendor dir is gone.
	layout, err := os.ReadFile(filepath.Join("templates", "layout.html"))
	if err != nil {
		t.Fatalf("read layout: %v", err)
	}
	if strings.Contains(string(layout), "/static/lineawesome/css/line-awesome.min.css") {
		t.Fatal("layout must not link the Line Awesome CSS (removed in D76)")
	}
	if _, err := os.Stat(filepath.Join("static", "lineawesome")); err == nil {
		t.Fatal("static/lineawesome must be deleted (removed in D76)")
	}
}

// TestD73RendererDispatch pins the sprite renderer (ADR 0014): namespaced keys
// render the sprite <use> and a colour tints it inline. D76 removed the
// legacy la-* <i> path, so a stray la-* key now renders nothing.
func TestD73RendererDispatch(t *testing.T) {
	if got := string(iconTag("lucide:coffee")); !strings.Contains(got, `<use href="/static/lucide/lucide.svg#coffee"`) {
		t.Fatalf("lucide:coffee = %s, want the lucide sprite use", got)
	}
	if got := string(iconTag("si:visa")); !strings.Contains(got, `<use href="/static/simpleicons/si.svg#visa"`) {
		t.Fatalf("si:visa = %s, want the si sprite use", got)
	}
	// D76: the legacy la-* <i> path is removed; a stray la-* key renders
	// nothing (it is no longer a valid registry key either).
	if got := string(iconTag("la-coffee")); got != "" {
		t.Fatalf("la-coffee = %s, want empty (the la-* path was removed in D76)", got)
	}
	if got := string(iconTag("la-cc-visa")); got != "" {
		t.Fatalf("la-cc-visa = %s, want empty (the la-* path was removed in D76)", got)
	}
	if got := string(iconTag("")); got != "" {
		t.Fatalf("empty key = %q, want empty", got)
	}
	// The colour tints the sprite with the inline style.
	const wantStyle = ` style="color:#e86a4a"`
	if got := string(iconTag("lucide:coffee", "e86a4a")); !strings.Contains(got, wantStyle) {
		t.Fatalf("lucide colour: %s, want %s", got, wantStyle)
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
