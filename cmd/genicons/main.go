// Command genicons trims the pinned full Lucide sprite to the icons the app
// actually uses and writes the served static/lucide/lucide.svg.
//
// The used set is derived from the source of truth, never a fixed constant:
// the "lucide:" keys in internal/web (the icon registry, the household-identity
// shortlist, the category/account defaults in icons.go) plus the "lucide.svg#"
// chrome refs across the templates and the Go renderers. The full pinned source
// (lucide-static 1.90.0) is read from internal/web/iconsource/lucide.full.svg
// and the trimmed output is written to internal/web/static/lucide/lucide.svg.
//
// Usage:
//
//	go run ./cmd/genicons <repo-root>     # or: make gen-icons
//
// It exits non-zero if a used icon is missing from the source, so a dropped
// icon fails the build rather than rendering a blank glyph on a page. Adding a
// new icon = add the registry entry / template ref, then re-run make gen-icons
// (no migration; the full source is already pinned).
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	// registryRe matches the "lucide:<name>" keys in icons.go.
	registryRe = regexp.MustCompile(`lucide:([a-z0-9-]+)`)
	// chromeRe matches the "lucide.svg#<name>" refs in templates + renderers.
	chromeRe = regexp.MustCompile(`lucide\.svg#([a-z0-9-]+)`)
	// symbolRe captures each <symbol ...>...</symbol> block and its id.
	symbolRe = regexp.MustCompile(`(<symbol\b[^>]*?\bid="([a-z0-9-]+)"[^>]*?>.*?</symbol>)`)
	srcRe    = regexp.MustCompile(`\.(go|html)$`)
)

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}

	// 1. Collect the used set by scanning internal/web (icons.go + templates +
	//    the non-test Go renderers). Test files are excluded: their pinned id
	//    lists are not production references.
	used := map[string]bool{}
	scanRoot := filepath.Join(root, "internal", "web")
	filepath.WalkDir(scanRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !srcRe.MatchString(path) || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		b, rerr := os.ReadFile(path)
		if rerr != nil {
			return nil
		}
		for _, m := range registryRe.FindAllSubmatch(b, -1) {
			used[string(m[1])] = true
		}
		for _, m := range chromeRe.FindAllSubmatch(b, -1) {
			used[string(m[1])] = true
		}
		return nil
	})
	if len(used) == 0 {
		die("no used icons found under %s (wrong repo root?)", scanRoot)
	}

	// 2. Read the full pinned source.
	fullPath := filepath.Join(scanRoot, "iconsource", "lucide.full.svg")
	full, err := os.ReadFile(fullPath)
	if err != nil {
		die("read full source %s: %v", fullPath, err)
	}
	symBytes := []byte(full)

	// 3. Extract the used symbols, preserving source order.
	var out strings.Builder
	out.WriteString(`<svg xmlns="http://www.w3.org/2000/svg">`)
	found := map[string]bool{}
	for _, m := range symbolRe.FindAllSubmatch(symBytes, -1) {
		id := string(m[2])
		if used[id] {
			out.WriteString(string(m[1]))
			found[id] = true
		}
	}
	out.WriteString(`</svg>`)

	// 4. Fail if any used icon is absent from the source.
	var missing []string
	for id := range used {
		if !found[id] {
			missing = append(missing, id)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		die("used icon(s) not found in the full source: %v", missing)
	}

	// 5. Write the trimmed sprite.
	outPath := filepath.Join(scanRoot, "static", "lucide", "lucide.svg")
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		die("mkdir %s: %v", filepath.Dir(outPath), err)
	}
	if err := os.WriteFile(outPath, []byte(out.String()), 0o644); err != nil {
		die("write %s: %v", outPath, err)
	}
	fmt.Printf("genicons: wrote %d icons (%d bytes) to %s\n", len(found), out.Len(), outPath)
}

func die(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "genicons: "+format+"\n", args...)
	os.Exit(1)
}
