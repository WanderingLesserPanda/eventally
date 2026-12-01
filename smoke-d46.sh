#!/usr/bin/env bash
# D46 HTTP smoke - the Categories + colour picker feedback round (screenshots
# A-F, 2026-12-01): form/footer/copy (B1) + the picker's Black default, the
# removed No-colour swatches, the saved-state bookmark, and the unified
# footers (B2). The measured pixel gates (equal widths, right-hug, 4px gaps,
# 2rem chip rhythm, grid fill) live in the Playwright harness - this script
# pins the rendered state the browser lands on.
#
# Scratch throwaway DB (created, seeded, dropped by trap); the app binary is
# built and booted against it (auto-migration included). Neutral seed labels
# only - no names.
#
# Checks:
#   1.  palette: 18 Preset swatches on both form pages, Black first, Cocoa
#       last; no "No colour" swatch or caption anywhere
#   2.  form shapes (served): no read-only sub-text, red .req asterisks,
#       Cancel before the primary button, .form-actions-add on the Add
#       states, the pick-chip always renders (no x-show="pKey")
#   3.  picker shapes: the hex field defaults to #000000 (both elements),
#       the bookmark carries the saved-state class, the Saved grid hides
#       while empty, the Q1 Black-ring special case, cSavedHas/cLoadSaved
#       on open in the layout component
#   4.  capitalised "Default" value words (layout + account form)
#   5.  app.css: the D46 rules are served (and the .colour-swatch-none
#       rules are gone)
#   6.  saved-colour endpoints still round-trip (add/list/delete) - the wave
#       touched the client-side fetch timing, not the endpoints
#
# Run: ./smoke-d46.sh
set -euo pipefail
cd "$(dirname "$0")"
# shellcheck disable=SC1091
export LD_LIBRARY_PATH="${LD_LIBRARY_PATH:-}"
source /opt/data/cache/pgenv.sh

PORT="${SMOKE_PORT:-18097}"
BASE="http://127.0.0.1:${PORT}"
DB="d46smoke_$$"
WORK="$(mktemp -d)"
BIN="$WORK/eventally"
JARS="$WORK/jars"
PWHASH=".d46_pwhash"
mkdir -p "$JARS" "$PWHASH"

SRV=""
cleanup() {
  [[ -n "$SRV" ]] && kill "$SRV" 2>/dev/null || true
  psql -q -d postgres -c "DROP DATABASE IF EXISTS ${DB};" >/dev/null
  rm -rf "$WORK"
  rm -rf "$PWHASH"
}
trap cleanup EXIT

echo "==> scratch db ${DB}"
psql -q -d postgres -c "CREATE DATABASE ${DB};" >/dev/null

echo "==> building"
go build -o "$BIN" ./cmd/eventally

cat > "$PWHASH/main.go" <<'GO'
package main

import (
	"fmt"

	"github.com/WanderingLesserPanda/eventally/internal/auth"
)

func main() {
	h, err := auth.HashPassword("smoke-pass")
	if err != nil {
		panic(err)
	}
	fmt.Println(h)
}
GO
HASH="$(go run "$PWHASH/main.go")"

echo "==> booting app on :${PORT} (auto-migrates the scratch db)"
EVENTALLY_SECRET="$(openssl rand -hex 32)" \
EVENTALLY_ADDR="127.0.0.1:${PORT}" \
EVENTALLY_DATA_DIR="$WORK/data" \
EVENTALLY_DSN="host=127.0.0.1 port=5432 user=hermes dbname=${DB} sslmode=disable" \
"$BIN" >"$WORK/server.log" 2>&1 &
SRV="$!"
for _ in $(seq 60); do
  curl -sf -o /dev/null "$BASE/login" && break
  sleep 0.5
done
curl -sf -o /dev/null "$BASE/login" || { echo "FAIL: server did not come up"; exit 1; }

seed() {
psql -qX -v ON_ERROR_STOP=1 -d "$DB" <<SQL
INSERT INTO household (name) VALUES ('Main household');
INSERT INTO app_user (default_household_id, username, display_name, email, password_hash)
VALUES (1, 'o', 'O', 'o@example.test', '${HASH}');
INSERT INTO household_member (user_id, household_id, role)
SELECT u.id, h.id, 'owner' FROM app_user u, household h
WHERE u.username = 'o' AND h.id = 1;
INSERT INTO category (household_id, name, parent_id, transaction_class, budget_per_month)
VALUES
 (1, 'Groceries', NULL, 'expense', 400.00),
 (1, 'Dining out', 1,   'expense', 100.00);
SQL
}

echo "==> seeding"
seed

fail() { echo "FAIL: $1"; exit 1; }
login() {
  local code
  code="$(curl -s -c "$JARS/$1" -o /dev/null -w '%{http_code}' \
    -d "username=$1&password=smoke-pass" "$BASE/login")"
  [[ "$code" == "303" ]] || fail "login $1: HTTP $code"
  local got
  got="$(curl -s -b "$JARS/$1" -o /dev/null -w '%{http_code}' "$BASE/settings/categories")"
  [[ "$got" == "200" ]] || fail "login $1: session did not land (categories returned $got)"
}
page() {
  curl -s -b "$JARS/$1" "$BASE$2"
}
csrf() {
  page "$1" "$2" | grep -o 'name="csrf" value="[^"]*"' | head -1 | sed 's/.*value="//;s/"//' || true
}
postjson() {
  local u="$1" path="$2"; shift 2
  local c; c="$(csrf "$u" /settings/categories)"
  curl -s -b "$JARS/$u" --data-urlencode "csrf=$c" "$@" "$BASE$path"
}
getjson() {
  curl -s -b "$JARS/$1" "$BASE$2"
}
postcode() {
  local u="$1" path="$2"; shift 2
  local c; c="$(csrf "$u" /settings/categories)"
  curl -s -b "$JARS/$u" -o /dev/null -w '%{http_code}' \
    --data-urlencode "csrf=$c" "$@" "$BASE$path"
}
has() {
  local _n
  _n="$(grep -cF -- "$2" <<< "$1" || true)"
  if [[ "${_n:-0}" -lt 1 ]]; then echo "FAIL: expected: $2"; printf '%s\n' "$1" > /tmp/d46failpage.html; echo "  full body -> /tmp/d46failpage.html"; exit 1; fi
}
not_has() {
  local _n
  _n="$(grep -cF -- "$2" <<< "$1" || true)"
  if [[ "${_n:-0}" -ge 1 ]]; then echo "FAIL: unexpected: $2"; exit 1; fi
}

login o
TOP="$(psql -tAq -d "$DB" -c "SELECT id FROM category WHERE name='Groceries'")"
SUB="$(psql -tAq -d "$DB" -c "SELECT id FROM category WHERE name='Dining out'")"
[[ -n "$TOP$SUB" ]] || fail "seed rows missing"

echo "==> 1. palette: 18 presets, Black first, Cocoa last, no No-colour"
for path in /settings/categories/new /accounts/new; do
  F="$(page o "$path")"
  # 18 preset swatches (real hex values only - the page also carries one
  # JS string containing data-hex="' + hex + '").
  [[ "$(grep -o 'data-hex="[0-9a-f]\{6\}"' <<< "$F" | wc -l)" == "18" ]] \
    || fail "$path: want 18 preset swatches"
  # first swatch is Black, last is Cocoa (document order)
  FIRST="$(grep -o 'data-hex="[0-9a-f]\{6\}"' <<< "$F" | head -1)"
  LAST="$(grep -o 'data-hex="[0-9a-f]\{6\}"' <<< "$F" | tail -1)"
  [[ "$FIRST" == 'data-hex="000000"' ]] || fail "$path: first swatch must be Black (got $FIRST)"
  [[ "$LAST" == 'data-hex="6f4e37"' ]] || fail "$path: last swatch must be Cocoa (got $LAST)"
  has "$F" 'title="Black"'
  has "$F" 'title="Cocoa"'
  not_has "$F" 'colour-swatch-none'
  not_has "$F" 'No colour'
done

echo "==> 2. form shapes: sub-text gone, red asterisks, footer order"
NEW="$(page o /settings/categories/new)"
SUBNEW="$(page o "/settings/categories/new?parent=$TOP")"
SUBED="$(page o "/settings/categories/$SUB")"
for F in "$NEW" "$SUBNEW" "$SUBED"; do
  not_has "$F" 'read-only · shown for reference only'
done
has "$NEW" '<label>Name <span class="req">*</span>'
has "$NEW" '<label>Category Class <span class="req">*</span>'
not_has "$SUBNEW" 'Category Class <span class="req">*</span>'
has "$SUBNEW" 'class="class-ro"'
has "$SUBNEW" 'type="hidden" name="transaction_class"'
has "$SUBED" 'class="class-ro"'
# Cancel precedes the primary button in every state (the shared footer).
# (The /new page also carries the household-setup form with its own
# btn-primary submit - so the submit is located AFTER the footer's Cancel.)
for F in "$NEW" "$SUBNEW" "$SUBED"; do
  C="$(grep -bo -F '<a class="btn" href="/settings/categories">Cancel</a>' <<< "$F" | tail -1 | cut -d: -f1)"
  SREL="$(tail -c +"$((C + 1))" <<< "$F" | grep -bo -F 'type="submit" class="btn-primary"' | head -1 | cut -d: -f1)"
  [[ -n "$C" && -n "$SREL" ]] || fail "footer anchors missing"
  S=$((C + SREL))
  [[ "$C" -lt "$S" ]] || fail "Cancel must precede Save/Create"
done
# The Add states right-hug (no Archive button) via .form-actions-add.
has "$NEW" 'class="form-actions form-actions-add"'
has "$SUBNEW" 'class="form-actions form-actions-add"'
not_has "$SUBED" 'form-actions-add'
# F2: the pick-chip icon always renders (the la-tag fallback).
has "$NEW" ":class=\"pStyle + ' ' + (pKey || 'la-tag')\""
for F in "$NEW" "$SUBNEW" "$SUBED"; do
  not_has "$F" 'x-show="pKey"'
done

echo "==> 3. picker shapes: Black default, saved-state bookmark, empty grid"
for path in /settings/categories/new /accounts/new; do
  F="$(page o "$path")"
  # E1: the hex input defaults to #000000 (the colour picker already did).
  [[ "$(grep -cF ":color=\"cHex || '#000000'\"" <<< "$F")" == "2" ]] \
    || fail "$path: want both picker elements defaulting to #000000"
  has "$F" ':class="{ saved: cSavedHas() }"'
  has "$F" '<div class="colour-saved" x-show="cSaved.length > 0">'
  # Q1: the ring sits on Black while the field is empty (rendered form).
  has "$F" "|| (cHex === '' && '000000' === '000000')"
  has "$F" "cHex || '#000000'"
  # the preview icon displays black by default.
  has "$F" ":style=\"'color:' + (cHex || '#000000')\""
done
L="$(page o /login)"
has "$L" 'cSavedHas() {'
has "$L" 'this.cLoadSaved();'
not_has "$L" 'cSelNone'

echo "==> 4. capitalised Default words"
has "$L" "pWord() { return this.pLabel || 'Default'; }"
has "$L" "cWord() { return this.cKey ? (this.cName || '#' + this.cKey) : 'Default'; }"
ACC="$(page o /accounts/new)"
has "$ACC" 'x-show="!cKey" x-cloak>Default</span>'
has "$ACC" 'x-show="!pKey" x-cloak>Default for type</span>'
has "$ACC" '<i class="la la-tag"></i>No icon (use default)'

echo "==> 5. app.css: the D46 rules are served"
CSS="$(page o /static/app.css)"
for rule in \
  '.cat-form label > input, .cat-form label > select, .cat-form label > .class-ro { margin-top: 0.25rem; }' \
  '.cat-form .req { color: var(--danger); }' \
  '.cat-form form > .form-actions > .btn, .cat-form form > .form-actions > .btn-primary { min-width: 5.5rem; height: 2.5rem; display: inline-flex; align-items: center; justify-content: center; }' \
  '.cat-form form > .form-actions > .btn { border-color: var(--muted); color: inherit; }' \
  '.cat-form form > .form-actions-add { justify-content: flex-end; }' \
  '.colour-actions { display: flex; gap: 0.4rem; justify-content: flex-end; }' \
  '.colour-actions > * { flex: 1 1 0; min-width: 0; padding: 0.5rem 0.8rem; }' \
  '.colour-actions > .btn-primary { border: 1px solid transparent; }' \
  '.colour-actions .btn { border-color: var(--muted); }' \
  '.hex-chip { width: 2rem; height: 2rem; border-radius: 6px; border: 1px solid var(--line); background: #000000; display: inline-block; flex: none; }' \
  '.colour-bookmark i { font-size: 1.3rem; }' \
  '.colour-bookmark.saved, .colour-bookmark.saved:hover { background: var(--accent); border-color: var(--accent); color: #fff; }' \
  '.cat-form .pick-swatch { background: #000000; }'; do
  has "$CSS" "$rule"
done
not_has "$CSS" '.colour-swatch-none'
# D47: saved swatches - no visible text, 5 per row, hex hover, bookmark toggle.
# $F here is the LAST page fetched in section 5 (none) - re-fetch the new
# category form for the template-level D47 pins.
NEWFORM="$(page o /settings/categories/new)"
not_has "$CSS" 'saved-label'
has "$CSS" 'display: grid; grid-template-columns: repeat(5, 1fr); gap: 0.35rem;'
has "$CSS" 'justify-items: center;'
has "$NEWFORM" ":title=\"cSavedHas() ? 'Remove from Saved' : 'Save to Saved'\""
not_has "$NEWFORM" 'saved-label'
# D48: capitalised Preview word (both forms), the swatch-matched preview box,
# the enlarged icon/word, and the Cancel hover rules (cat + account forms).
D48FORM="$(page o /settings/categories/new)"
D48ACCT="$(page o /accounts/new)"
has "$D48FORM" 'muted small">Preview'
not_has "$D48FORM" 'muted small">preview'
has "$D48ACCT" 'muted small">Preview'
has "$D48ACCT" 'class="card acct-form"'
has "$CSS" '.colour-preview { display: flex; align-items: center; gap: 0.5rem; padding: 0.2rem 0.3rem; border: 1px dashed var(--line); border-radius: 6px; height: 2.25rem; }'
has "$CSS" '.colour-preview .la { font-size: 1.75rem; }'
has "$CSS" '.colour-preview span { font-size: 0.9rem; }'
has "$CSS" '.cat-form form > .form-actions > .btn:hover { color: var(--accent); }'
has "$CSS" '.acct-form form > .form-actions > a.btn { color: inherit; }'

echo "==> 6. saved-colour endpoints round-trip"
BASEP="/settings/categories/saved_colours"
# the D46 palette addition derives its label server-side
J="$(postjson o "$BASEP" --data-urlencode "colour=#6f4e37")"
has "$J" '"colour":"6f4e37"'
has "$J" '"label":"Cocoa"'
J="$(getjson o "$BASEP")"
has "$J" '"colours":'
ID="$(psql -tAq -d "$DB" -c "SELECT id FROM saved_colour WHERE colour='6f4e37'")"
[[ "$(postcode o "$BASEP/$ID/delete")" == "200" ]] || fail "delete: want 200"
[[ "$(psql -tAq -d "$DB" -c "SELECT count(*) FROM saved_colour")" == "0" ]] \
  || fail "delete: rows remain"

echo
echo "SMOKE D46: all checks passed"
