// D75 registry + renderer shape tests (ADR 0014, the Lucide + Simple Icons
// content/picker migration): the registry is re-keyed to 265 namespaced Lucide
// (lucide:<name>) + Simple Icons (si:<slug>) entries across the same 11 D32
// groups, with no icon re-used (the D75 de-dup rule); every key's glyph exists
// in the pinned sprite (the machine-check against the vendored manifests); and
// the renderer serves the sprite for namespaced keys while legacy la-* keys are
// no longer in the registry (rejected app-side). File-based, no DB.
package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestD75RegistryComplete pins the D75 re-keyed registry: 265 entries (255
// lucide + 10 si) across the 11 D32 domain groups, unique non-empty
// keys/groups/labels, and every key's glyph present in its pinned sprite
// (lucide-static 1.90.0 for lucide:, simple-icons 16.40.0 for si:) - the
// machine-check that every registry name resolves in the vendored manifest.
// The D75 de-dup rule (no icon re-used) is enforced by key uniqueness: a
// duplicate glyph would be a duplicate namespaced key, caught below.
func TestD75RegistryComplete(t *testing.T) {
	if IconCount != 265 {
		t.Fatalf("IconCount = %d, want 265 (D75 re-key)", IconCount)
	}
	if len(iconEntries) != IconCount {
		t.Fatalf("registry has %d entries, want %d", len(iconEntries), IconCount)
	}
	lucide, err := os.ReadFile(filepath.Join("static", "lucide", "lucide.svg"))
	if err != nil {
		t.Fatalf("read lucide sprite: %v", err)
	}
	si, err := os.ReadFile(filepath.Join("static", "simpleicons", "si.svg"))
	if err != nil {
		t.Fatalf("read si sprite: %v", err)
	}
	lucideS, siS := string(lucide), string(si)

	seen := map[string]bool{}
	seenGroups := map[string]bool{}
	var nLucide, nSI int
	for _, g := range iconEntries {
		if seen[g.Key] {
			t.Fatalf("duplicate registry key %s", g.Key)
		}
		seen[g.Key] = true
		if g.Key == "" || g.Group == "" || g.Label == "" {
			t.Fatalf("entry %q missing key, group or label", g.Key)
		}
		seenGroups[g.Group] = true
		switch {
		case strings.HasPrefix(g.Key, "lucide:"):
			nLucide++
			id := strings.TrimPrefix(g.Key, "lucide:")
			if !strings.Contains(lucideS, `id="`+id+`"`) {
				t.Fatalf("registry key %s: no glyph id=%q in the pinned lucide sprite", g.Key, id)
			}
		case strings.HasPrefix(g.Key, "si:"):
			nSI++
			id := strings.TrimPrefix(g.Key, "si:")
			if !strings.Contains(siS, `id="`+id+`"`) {
				t.Fatalf("registry key %s: no glyph id=%q in the pinned si sprite", g.Key, id)
			}
		default:
			t.Fatalf("registry key %q is not a lucide:/si: namespaced key", g.Key)
		}
	}
	if len(seenGroups) != 11 {
		t.Fatalf("registry spans %d distinct groups, want 11 (the D32 domain groups)", len(seenGroups))
	}
	if nLucide != 255 || nSI != 10 {
		t.Fatalf("registry split = %d lucide + %d si, want 255 + 10", nLucide, nSI)
	}
}

// TestD75BrandRender pins the content renderer (successor to
// TestD32BrandStyle, which pinned the legacy lab style class): namespaced
// keys render the pinned sprite <use> - the brand slugs from the Simple Icons
// sprite, the rest from the Lucide sprite.
func TestD75BrandRender(t *testing.T) {
	if got := string(iconTag("si:visa")); !strings.Contains(got, `<use href="/static/simpleicons/si.svg#visa"`) {
		t.Fatalf("si:visa = %s, want the si sprite use", got)
	}
	if got := string(iconTag("si:visa")); !strings.Contains(got, `<svg class="ic"`) {
		t.Fatalf("si:visa = %s, want the .ic sprite svg", got)
	}
	if got := string(iconTag("lucide:coffee")); !strings.Contains(got, `<use href="/static/lucide/lucide.svg#coffee"`) {
		t.Fatalf("lucide:coffee = %s, want the lucide sprite use", got)
	}
}

// TestD75LegacyRejected pins the migration's form-level effect: legacy la-*
// keys are no longer in the registry, so iconValid rejects them (the forms
// answer "Unknown icon."), while namespaced keys are accepted.
func TestD75LegacyRejected(t *testing.T) {
	if iconValid("la-coffee") {
		t.Fatal("legacy la-coffee must no longer be a valid registry key (D75)")
	}
	if iconValid("la-cc-visa") {
		t.Fatal("legacy la-cc-visa must no longer be a valid registry key (D75)")
	}
	if !iconValid("lucide:coffee") {
		t.Fatal("lucide:coffee must be a valid registry key")
	}
	if !iconValid("si:visa") {
		t.Fatal("si:visa must be a valid registry key")
	}
}
