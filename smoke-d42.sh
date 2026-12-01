#!/usr/bin/env bash
# D42 HTTP smoke - the Categories-page feedback round (cats fb 01-05) + the
# colour picker P1 with the per-household Saved tab (revised fb 06).
#
# Scratch throwaway DB (created, seeded, dropped by trap); the app binary is
# built and booted against it (auto-migration included, goose to 22). Neutral
# seed labels only - no names.
#
# Checks (per the goal doc's B5 definition; the interactive widget
# behaviours - drag, two-way sync, bookmark/Cancel/Confirm, right-click
# delete - are exercised by the Playwright harness, this script pins the
# rendered state the browser lands on):
#   1.  vendored vanilla-colorful assets are served (module scripts,
#       entrypoint, styles, LICENSE + VERSION; missing assets 404)
#   2.  form pages render the P1 wiring: hex-color-picker/hex-input, the
#       three tabs, the bookmark + Cancel + Confirm, the Saved tab, NO
#       native <input type="color">
#   3.  layout: the vendor module scripts load BEFORE the deferred Alpine
#       script (custom elements must register first)
#   4.  form feedback fixes: the subcategory modal states (Add / Edit
#       Subcategory with Parent Category + read-only Category Class),
#       tab-named class options, the wider subcategory modal + ~20px
#       checkboxes + ~24px glyphs + window-fill CSS
#   5.  archive confirm is the app's own modal (markup + component state),
#       no browser confirm() left in the served Categories flow
#   6.  saved-colour endpoints over HTTP (auth + CSRF): add with derived
#       labels, duplicate re-save moves to front, bad colour 400, delete
#       round trip, 25-cap 409, clear all, household isolation, unauth
#       bounce
#
# Run: ./smoke-d42.sh
set -euo pipefail
cd "$(dirname "$0")"
# shellcheck disable=SC1091
export LD_LIBRARY_PATH="${LD_LIBRARY_PATH:-}"
source /opt/data/cache/pgenv.sh

PORT="${SMOKE_PORT:-18096}"
BASE="http://127.0.0.1:${PORT}"
DB="d42smoke_$$"
WORK="$(mktemp -d)"
BIN="$WORK/eventally"
JARS="$WORK/jars"
# The password-hash jar must live inside the repo tree: Go forbids importing
# internal/ packages from outside the module root (the same convention as
# smoke-d41.sh). Removed by cleanup.
PWHASH=".d42_pwhash"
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
INSERT INTO household (name) VALUES ('Main household'), ('Second household');
INSERT INTO app_user (default_household_id, username, display_name, email, password_hash)
VALUES (1, 'o', 'O', 'o@example.test', '${HASH}'),
       (2, 's', 'S', 's@example.test', '${HASH}');
INSERT INTO household_member (user_id, household_id, role)
SELECT u.id, h.id, 'owner' FROM app_user u, household h
WHERE (u.username = 'o' AND h.id = 1) OR (u.username = 's' AND h.id = 2);
INSERT INTO category (household_id, name, parent_id, transaction_class, budget_per_month)
VALUES
 (1, 'Groceries', NULL, 'expense', 400.00),
 (1, 'Dining out', 1,   'expense', 100.00);
SQL
}

echo "==> seeding"
seed

fail() { echo "FAIL: $1"; exit 1; }
login() { # $1=username - verify the session actually landed (303 alone is
  # ambiguous: a failed login also 303-redirects, to /login?err=1).
  local code
  code="$(curl -s -c "$JARS/$1" -o /dev/null -w '%{http_code}' \
    -d "username=$1&password=smoke-pass" "$BASE/login")"
  [[ "$code" == "303" ]] || fail "login $1: HTTP $code"
  local got
  got="$(curl -s -b "$JARS/$1" -o /dev/null -w '%{http_code}' "$BASE/settings/categories")"
  [[ "$got" == "200" ]] || fail "login $1: session did not land (categories returned $got)"
}
page() { # $1=username $2=path
  curl -s -b "$JARS/$1" "$BASE$2"
}
pagecode() { # $1=username $2=path -> http status
  curl -s -b "$JARS/$1" -o /dev/null -w '%{http_code}' "$BASE$2"
}
assetcode() { # $1=path -> http status (no auth needed for /static)
  curl -s -o /dev/null -w '%{http_code}' "$BASE$1"
}
csrf() { # $1=username $2=path
  page "$1" "$2" | grep -o 'name="csrf" value="[^"]*"' | head -1 | sed 's/.*value="//;s/"//' || true
}
postjson() { # $1=username $2=path $3=data-field... -> response body (JSON)
  local u="$1" path="$2"; shift 2
  local c; c="$(csrf "$u" /settings/categories)"
  curl -s -b "$JARS/$u" --data-urlencode "csrf=$c" "$@" "$BASE$path"
}
getjson() { # $1=username $2=path -> response body (JSON; the list is a GET)
  curl -s -b "$JARS/$1" "$BASE$2"
}
postcode() { # like postjson -> status code
  local u="$1" path="$2"; shift 2
  local c; c="$(csrf "$u" /settings/categories)"
  curl -s -b "$JARS/$u" -o /dev/null -w '%{http_code}' \
    --data-urlencode "csrf=$c" "$@" "$BASE$path"
}
has() {
  local _n
  _n="$(grep -cF -- "$2" <<< "$1" || true)"
  if [[ "${_n:-0}" -lt 1 ]]; then echo "FAIL: expected: $2"; printf '%s\n' "$1" > /tmp/d42failpage.html; echo "  full body -> /tmp/d42failpage.html"; echo "  --- body markers ---"; printf '%s\n' "$1" | grep -n 'cat-form\|cat-pickers\|pick-box\|colour-tab\|cat-arch\|class="error"\|<h1\|<title' | head -20; exit 1; fi
}
not_has() {
  local _n
  _n="$(grep -cF -- "$2" <<< "$1" || true)"
  if [[ "${_n:-0}" -ge 1 ]]; then echo "FAIL: unexpected: $2"; exit 1; fi
}
pos() { # $1=haystack $2=needle -> byte offset of first occurrence (empty if absent)
  printf '%s' "$1" | grep -bo -F -- "$2" | head -1 | cut -d: -f1
}
order_after() { # $1=haystack $2=earlier $3=later
  local a b
  a="$(pos "$1" "$2")"; b="$(pos "$1" "$3")"
  [[ -n "$a" && -n "$b" ]] || fail "order check: missing anchor ('$2' or '$3')"
  [[ "$b" -gt "$a" ]] || fail "order check: '$3' (pos $b) must come after '$2' (pos $a)"
}

login o
login s
TOP="$(psql -tAq -d "$DB" -c "SELECT id FROM category WHERE name='Groceries'")"
SUB="$(psql -tAq -d "$DB" -c "SELECT id FROM category WHERE name='Dining out'")"
[[ -n "$TOP$SUB" ]] || fail "seed rows missing"

echo "==> 1. vendored vanilla-colorful assets are served"
for a in \
  /static/vendor/vanilla-colorful/hex-color-picker.js \
  /static/vendor/vanilla-colorful/hex-input.js \
  /static/vendor/vanilla-colorful/lib/entrypoints/hex.js \
  /static/vendor/vanilla-colorful/lib/entrypoints/hex-input.js \
  /static/vendor/vanilla-colorful/lib/components/color-picker.js \
  /static/vendor/vanilla-colorful/lib/styles/saturation.js \
  /static/vendor/vanilla-colorful/lib/styles/hue.js \
  /static/vendor/vanilla-colorful/LICENSE \
  /static/vendor/vanilla-colorful/VERSION; do
  [[ "$(assetcode "$a")" == "200" ]] || fail "asset $a: not served"
done
[[ "$(assetcode /static/vendor/vanilla-colorful/lib/components/nope.js)" != "200" ]] \
  || fail "missing vendor asset must not be served"

echo "==> 2. form pages render the P1 wiring"
for path in /settings/categories/new /accounts/new; do
  F="$(page o "$path")"
  [[ "$(pagecode o "$path")" == "200" ]] || fail "$path: not 200"
  has "$F" '<hex-color-picker'
  has "$F" '<hex-input prefixed'
  has "$F" 'class="colour-tab"'
  has "$F" '>Predefined</button>'
  has "$F" '>Custom</button>'
  has "$F" '>Saved</button>'
  has "$F" 'class="colour-bookmark"'
  has "$F" 'cBookmark()'
  has "$F" '@color-changed="cOnPick($event)"'
  has "$F" 'class="colour-saved"'
  has "$F" 'No saved colours yet. Bookmark one from the Custom tab.'
  has "$F" '@contextmenu.prevent="cDelSaved(s)"'
  not_has "$F" 'type="color"'
done

echo "==> 3. layout: vendor module scripts before the deferred Alpine script"
L="$(page o /login)"
order_after "$L" 'src="/static/vendor/vanilla-colorful/hex-color-picker.js"' \
  'src="/static/alpine.min.js"'
order_after "$L" 'src="/static/vendor/vanilla-colorful/hex-input.js"' \
  'src="/static/alpine.min.js"'

echo "==> 4. form feedback fixes: subcategory states, labels, CSS"
NEW="$(page o /settings/categories/new)"
has "$NEW" '>Add Category</h3>'
has "$NEW" 'Category Class'
# tab naming (item 4): the class options render title case, plural.
for lab in '>Income<' '>Expenses<' '>Transfers<'; do
  has "$NEW" "$lab"
done
not_has "$NEW" '>income<'
# the top-level form has no Parent Category row.
not_has "$NEW" 'Parent Category'
# subcategory modal (add): the wider modal, the new row, read-only class.
SUBNEW="$(page o "/settings/categories/new?parent=$TOP")"
has "$SUBNEW" '>Add Subcategory</h3>'
has "$SUBNEW" 'Parent Category'
has "$SUBNEW" 'Category Class'
not_has "$SUBNEW" 'read-only · shown for reference only'
has "$SUBNEW" 'type="hidden" name="transaction_class"'
not_has "$SUBNEW" '<select name="transaction_class"'
# subcategory modal (edit): same states with the Edit title.
SUBED="$(page o "/settings/categories/$SUB")"
has "$SUBED" '>Edit Subcategory</h3>'
has "$SUBED" 'Parent Category'
not_has "$SUBED" 'read-only · shown for reference only'
has "$SUBED" 'class="class-ro"'
# B1 CSS geometry + B2 window fill (served asset = embedded rebuild check).
CSS="$(page o /static/app.css)"
has "$CSS" '.cat-form-modal-sub { max-width: 37.5rem; }'
has "$CSS" '.cat-form .checkline input[type=checkbox] { flex: none; width: 1.25rem; height: 1.25rem; margin: 0; accent-color: var(--accent); }'
has "$CSS" '.cat-form .pick-chip { width: 2rem; height: 2rem; font-size: 1.5rem; }'
has "$CSS" 'main.container-bleed { flex: 1 1 auto; display: flex; flex-direction: column; }'
has "$CSS" '.container-bleed .cats { flex: 1 1 auto; display: flex; flex-direction: column; }'
has "$CSS" '.container-bleed .cat-body { flex: 1 1 auto; }'
# the page itself carries the bleed class (B2: window fills the page).
CATS="$(page o /settings/categories)"
has "$CATS" 'class="container container-bleed"'

echo "==> 5. archive confirm is the app's own modal"
has "$CATS" 'class="hh-modal cat-arch-modal"'
has "$CATS" '>Archive category?</h3>'
has "$CATS" 'x-text="archBody()"'
has "$CATS" 'cat-arch-confirm'
has "$CATS" 'doArchive()'
has "$CATS" 'cancelArchive()'
# the browser confirm() is gone from the served Categories flow: every
# 'confirm(' hit in the page HTML must sit inside an HTML comment or a JS
# comment line (the templates document the retired mechanism in comments).
LIVECONF="$(printf '%s\n' "$CATS" \
  | awk '
      {
        line = $0
        if (inc) {
          if (index(line, "-->")) { sub(/.*-->/, "", line); inc = 0 } else next
        }
        if (index(line, "<!--")) {
          pre = substr(line, 1, index(line, "<!--") - 1)
          rest = substr(line, index(line, "<!--") + 4)
          if (index(rest, "-->")) { line = pre } else { line = pre; inc = 1 }
        }
        print line
      }' \
  | grep -F 'confirm(' \
  | grep -vE '^[[:space:]]*(//|\*)' || true)"
[[ -z "$LIVECONF" ]] || fail "a live confirm( call remains in the served Categories flow"

echo "==> 6. saved-colour endpoints over HTTP"
BASEP="/settings/categories/saved_colours"
# add (preset name label + custom hex label)
J="$(postjson o "$BASEP" --data-urlencode "colour=#b84810")"
has "$J" '"colour":"b84810"'
has "$J" '"label":"Terracotta"'
J="$(postjson o "$BASEP" --data-urlencode "colour=#112233")"
has "$J" '"label":"112233"'
# invalid values are refused
[[ "$(postcode o "$BASEP" --data-urlencode "colour=zzzz")" == "400" ]] \
  || fail "bad colour: want 400"
# list (most-recent first: the just-added custom entry leads)
J="$(getjson o "$BASEP")"
has "$J" '"colours":'
order_after "$J" '"112233"' '"b84810"'
# duplicate re-save moves the entry to the front (upsert, no duplicate row)
postjson o "$BASEP" --data-urlencode "colour=b84810" >/dev/null
J="$(getjson o "$BASEP")"
order_after "$J" '"b84810"' '"112233"'
[[ "$(psql -tAq -d "$DB" -c "SELECT count(*) FROM saved_colour")" == "2" ]] \
  || fail "duplicate re-save: want 2 rows (upsert)"
# single delete round trip
ID="$(psql -tAq -d "$DB" -c "SELECT id FROM saved_colour WHERE colour='b84810'")"
[[ "$(postcode o "$BASEP/$ID/delete")" == "200" ]] || fail "delete: want 200"
[[ "$(psql -tAq -d "$DB" -c "SELECT count(*) FROM saved_colour WHERE id=$ID")" == "0" ]] \
  || fail "delete: row still present"
[[ "$(postcode o "$BASEP/$ID/delete")" == "404" ]] || fail "second delete: want 404"
# cap: fill to 25, the 26th is a 409 with the cap note (no silent eviction)
i=0
while [[ "$(psql -tAq -d "$DB" -c "SELECT count(*) FROM saved_colour")" -lt 25 ]]; do
  [[ "$(postcode o "$BASEP" --data-urlencode "colour=$(printf 'f%05x' $i)")" == "200" ]] \
    || fail "cap fill $i: want 200"
  i=$((i+1))
done
J="$(postjson o "$BASEP" --data-urlencode "colour=00ffff")"
has "$J" '"error":"cap"'
[[ "$(postcode o "$BASEP" --data-urlencode "colour=00ffff")" == "409" ]] \
  || fail "26th add: want 409"
[[ "$(psql -tAq -d "$DB" -c "SELECT count(*) FROM saved_colour")" == "25" ]] \
  || fail "at cap: want 25 rows (no eviction)"
# clear all (own household only)
[[ "$(postcode o "$BASEP/clear")" == "200" ]] || fail "clear: want 200"
[[ "$(psql -tAq -d "$DB" -c "SELECT count(*) FROM saved_colour")" == "0" ]] \
  || fail "clear: rows remain"
# household isolation: user s sees nothing and cannot delete user o's row
J="$(getjson s "$BASEP")"
has "$J" '"colours":[]'
postjson o "$BASEP" --data-urlencode "colour=#abcdef" >/dev/null
OID="$(psql -tAq -d "$DB" -c "SELECT id FROM saved_colour WHERE colour='abcdef'")"
[[ -n "$OID" ]] || fail "isolation seed row missing"
[[ "$(postcode s "$BASEP/$OID/delete")" == "404" ]] || fail "cross-household delete: want 404"
# unauth access bounces to the login (303, per requireAuth)
[[ "$(curl -s -o /dev/null -w '%{http_code}' "$BASE$BASEP")" == "303" ]] \
  || fail "unauth saved_colours: want a redirect bounce"

echo
echo "SMOKE D42: all checks passed"
