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

## D77: curated sprite + revalidation (2026-12-12)

The D73-D76 wave shipped the FULL pinned sprite (`lucide.svg`, the entire
`lucide-static` symbol set, ~825 KB). On a cold load the browser must fetch and
parse the whole file before any `<use>` glyph paints: that is the 1-2 s icon
"pop-in" reported on the Categories page (the old Line Awesome webfont was a
~100 KB font, so it never showed it). D77 keeps the Lucide + Simple Icons source
decision intact and fixes the loading, in three parts:

- **Curated sprite.** The served `internal/web/static/lucide/lucide.svg` is now
  trimmed to the icons the app actually uses (~260 symbols, ~90 KB), generated by
  `make gen-icons` (the `cmd/genicons` generator). The full pinned source is
  preserved at `internal/web/iconsource/lucide.full.svg` (not served, not
  embedded), so the trim is re-runnable. This **partially reverses the Consequence
  above** ("full `lucide-static` symbol set"): the served sprite is now curated,
  so adding a *new* icon is a registry/template edit **plus** a `make gen-icons`
  re-run (the sprite is generated, not hand-edited). The used set derives from the
  `lucide:` keys in `icons.go` (registry, identity shortlist, defaults) plus the
  `lucide.svg#` refs in the templates and renderers, never a fixed constant; the
  generator fails the build if a used icon is missing from the source.
- **Revalidation (the root-cause fix).** The `/static/*` handler now sends a
  content-hash `ETag` for every embedded file and answers a matching
  `If-None-Match` with a `304` (no body). `Cache-Control` stays `no-cache` so a
  redeploy is still picked up; before this, `no-cache` with no validator made the
  browser re-download the full sprite on every page load. This fixes the re-
  download for the sprite and for `app.css`/`htmx`/`alpine` alike.
- **Early reference.** A 0x0 invisible `<svg><use>` at the top of the body
  (authenticated pages only) starts the sprite fetch as soon as the body parses,
  so icons are ready on first paint. This is the accepted workaround for `<use>`
  sprites: `<link rel="preload">` double-fetches them, so it is not used.

Also dropped from the pinned id list: `chevron-down` (the carets are now a literal
U+25BE character and an inline `<svg><path>`, D69, not sprite icons).

**Deferred open items (not in D77):** a *context split* of the sprite (a small
always-on base set vs a larger registry set, chosen per page) and a *service
worker* (zero-fetch cache) are both parked. The context split is only worth it if
a specific low-icon page still feels slow once the curated sprite + ETag are in;
the service worker earns its keep only for offline use or an installable PWA.

## British English

The copy and template text use British spelling ("colour"), per the user's
standing preference. No third-party token is affected.
