# Icon source: Lucide + Simple Icons (SVG sprites), string-key storage carried over

Decided 2026-12-11 (grill-with-docs session, D73 wave). Supersedes D32's Line
Awesome source. Extends ADR 0009 (string-key storage, unchanged) and ADR 0013
(icon colour, unchanged).

The glyph *source* for every app and item icon is **Lucide** (ISC-licensed SVG,
2px stroke), with **Simple Icons** (CC0 SVG) for the ten brand marks Lucide
deliberately omits (credit cards, crypto, bluetooth). The D32 mechanism -
curated string keys, one-file registry, the picker, permissions, and per-record
defaults - stands and is what the migration migrates onto.

Stored keys gain explicit namespaces: `lucide:coffee`, `si:visa`. Same `TEXT`
columns, no schema change. Until D75 rewrites every stored value, the renderer
accepts both the legacy `la-*` keys (byte-identical output) and the new
namespaces; Line Awesome is removed in D76 (out of scope here).

Status (2026-12-11, D76): the Line Awesome removal is complete - the vendored
webfont assets, the layout's stylesheet `<link>`, and the `la-*` renderer path
(plus the orphaned `brandGlyphs` / `iconStyle` helpers) are deleted, so the
Lucide + Simple Icons sprite path is the only path now. The four dead `.la` CSS
sizing rules in `app.css` were removed in D76a (2026-12-11): they targeted a
class the renderer stopped emitting after D75, so no rendered element used them.

## Why

- **A webfont is the wrong shape.** D32's Line Awesome ships one monolithic
  woff2 webfont: every page downloads the full glyph set, and a glyph can only
  inherit a single `color`. Lucide is a set of independent SVG `<symbol>`s
  rendered through `<svg class="ic"><use>`: the browser pulls only the symbols
  it references, and each glyph colours via `currentColor` (so the ADR 0013
  tint and the design-system ink both work per-glyph).
- **Consistency with the design system.** Lucide's 2px round-stroke glyphs match
  the warm, restrained design system (ADR 0010) better than Line Awesome's mixed
  line/weight set, and the stroke follows `currentColor` so hover/tint states
  are free.
- **Brand marks are a separate domain.** Lucide omits trademarked logos by
  policy. Simple Icons (CC0) supplies exactly the ten brand slugs we need
  (visa, mastercard, americanexpress, discover, paypal, stripe, applepay,
  bitcoin, ethereum, bluetooth). Mixing them under the `si:` namespace keeps
  the brand domain distinct from the Lucide glyph domain.
- **Zero new JS (HTMX + Alpine constraint).** The sprites are static files
  referenced with `<use>`; there is no icon-loading script, so HTMX re-renders
  and Alpine dropdowns keep working with no change. Pinned to
  `lucide-static@1.90.0` and `simple-icons@16.40.0`.

## Consequences

- Two pinned static sprites: `internal/web/static/lucide/lucide.svg` (full
  `lucide-static` symbol set) and `internal/web/static/simpleicons/si.svg`
  (the ten brand symbols). A base `.ic` rule carries the inline-block sizing.
- `internal/web/icons.go` gains `svgIcon` and a prefix-dispatching `iconTag`:
  `la-*` renders exactly as before (legacy path, byte-identical), `lucide:` /
  `si:` render through `svgIcon`. The D32 registry is re-keyed to the new
  namespaces in D75 (the renderer changes land in D73, the data in D75).
- D73 lands the infrastructure plus the top-right nav cluster (Setup panel,
  inert bell, avatar with Sign out moved from the pane footer). D74 adds
  household identity (migration `000024`). D75 re-keys the registry, rewrites
  stored `category.icon` / `account.icon` (migration `000025`, rehearsed on a
  copy, live apply on green light), and swaps the remaining chrome glyphs.
  D76 deletes Line Awesome (not in scope here, not pre-approved).
- `d73_sprite_test.go` shape-checks both sprites and the renderer dispatch; the
  D32 registry-completeness test stays green (the re-key is D75's).

## Rejected alternatives

- **Keep Line Awesome** - rejected: the webfont's download weight and single
  `color` limit are the exact reasons for the migration.
- **Lucide for the brand marks too** - rejected: Lucide omits trademarks by
  policy; the ten brands have no Lucide equivalent.
- **Inline each glyph as a full `<svg>`** - rejected: an inline copy per use
  site bloats the HTML and defeats the shared-symbol model; `<use>` against a
  sprite is the standard, DRY form.
- **A JavaScript icon library (e.g. lucide-react)** - rejected: the app is
  server-rendered HTMX + Alpine; a JS icon layer adds a dependency and breaks
  the zero-new-JS rule.

## British English

The copy and template text use British spelling ("colour"), per the user's
standing preference. No third-party token is affected.
