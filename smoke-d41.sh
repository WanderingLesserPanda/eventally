#!/usr/bin/env bash
# D41 HTTP smoke - the wider category form (signed-off mock-up 2026-11-28 r4).
#
# Scratch throwaway DB (created, seeded, dropped by trap); the app binary is
# built and booted against it (auto-migration included). Neutral seed labels
# only - no names.
#
# Checks (per the goal doc's definition of done):
#   1.  add state: the composite pickers row (two pick-box halves), hidden
#       icon/colour inputs, NO archive button, no retired trigger shape
#   2.  edit state (top-level): Archive button in the footer BEFORE the submit
#       button; field order grid -> pickers -> budget_mode -> budgetable ->
#       submit; value words server-rendered (icon label + colour preset name)
#   3.  edit state (subcategory): the Archive button is present too (O1: the
#       sub-table's inline control stays as a second path)
#   4.  archive round-trip: POST /archive demotes the row; the edit page
#       switches to the Unarchive button
#   5.  served asset: app.css carries the D41 rules (embedded rebuild check)
#
# Run: ./smoke-d41.sh
set -euo pipefail
cd "$(dirname "$0")"
# shellcheck disable=SC1091
export LD_LIBRARY_PATH="${LD_LIBRARY_PATH:-}"
source /opt/data/cache/pgenv.sh

PORT="${SMOKE_PORT:-18095}"
BASE="http://127.0.0.1:${PORT}"
DB="d41smoke_$$"
WORK="$(mktemp -d)"
BIN="$WORK/eventally"
JARS="$WORK/jars"
PWHASH=".d41_pwhash"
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
SELECT u.id, h.id, 'owner' FROM app_user u, household h WHERE u.username = 'o';
INSERT INTO category (household_id, name, parent_id, transaction_class, budget_per_month, is_budgetable, icon, colour)
VALUES
 (1, 'Groceries', NULL, 'expense', 400.00, true, 'la-utensils', '2e8b57'),
 (1, 'Dining out', 1,   'expense', 100.00, true, NULL, NULL),
 (1, 'Old stuff', NULL, 'expense', NULL,   false, NULL, NULL);
UPDATE category SET is_active = false WHERE name = 'Old stuff';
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
  # A landed session can GET a settings page (200); a failed one bounces to /login.
  local got
  got="$(curl -s -b "$JARS/$1" -o /dev/null -w '%{http_code}' "$BASE/settings/categories/new")"
  [[ "$got" == "200" ]] || fail "login $1: session did not land (categories/new returned $got)"
}
page() { # $1=username $2=path
  curl -s -b "$JARS/$1" "$BASE$2"
}
pagecode() { # $1=username $2=path -> http status
  curl -s -b "$JARS/$1" -o /dev/null -w '%{http_code}' "$BASE$2"
}
csrf() { # $1=username $2=path
  page "$1" "$2" | grep -o 'name="csrf" value="[^"]*"' | head -1 | sed 's/.*value="//;s/"//' || true
}
post() { # $1=username $2=path [$3=csrf-source path] [data...] -> status code
  local u="$1" path="$2"; shift 2
  local src="$path"
  if [[ $# -ge 1 && "$1" == "--csrf-src="* ]]; then
    src="${1#--csrf-src=}"
    shift
  fi
  local c; c="$(csrf "$u" "$src")"
  curl -s -b "$JARS/$u" -o /dev/null -w '%{http_code}' \
    --data-urlencode "csrf=$c" "$@" "$BASE$path"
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
# region HAYSTACK START END: the slice of HAYSTACK from just after the first
# START up to (not including) the first END after it. Used to scope order
# checks to the category <form> - the full page has other forms (e.g. the
# Create household card) whose submit buttons would otherwise confuse a
# page-wide anchor search. No early-exit: awk reads all input, so there is no
# SIGPIPE to trip set -o pipefail.
region() { # $1=haystack $2=start-marker $3=end-marker
  printf '%s' "$1" \
    | awk -v RS="$2" 'NR==2{print}' \
    | awk -v RS="$3" 'NR==1{print}'
}

login o

TOP="$(psql -tAq -d "$DB" -c "SELECT id FROM category WHERE name='Groceries'")"
SUB="$(psql -tAq -d "$DB" -c "SELECT id FROM category WHERE name='Dining out'")"
OLD="$(psql -tAq -d "$DB" -c "SELECT id FROM category WHERE name='Old stuff'")"
[[ -n "$TOP$SUB$OLD" ]] || fail "seed rows missing"

echo "==> 1. add state: composite pickers, no archive button"
NEW="$(page o /settings/categories/new)"
[[ "$(pagecode o /settings/categories/new)" == "200" ]] || { echo "FAIL: new page not 200"; exit 1; }
# Note: use a here-string + grep -c (NOT `printf | grep -q`). Under
# `set -o pipefail`, `grep -q` exits on the first match, the upstream printf
# dies with SIGPIPE (141), and pipefail reports the pipeline as failed even
# though the text is present. grep -c reads the whole input and counts.
has() {
  local _n
  _n="$(grep -cF -- "$2" <<< "$1" || true)"
  if [[ "${_n:-0}" -lt 1 ]]; then echo "FAIL: expected: $2"; printf '%s\n' "$1" > /tmp/d41failpage.html; echo "  full body -> /tmp/d41failpage.html"; echo "  --- body markers ---"; printf '%s\n' "$1" | grep -n 'cat-form\|cat-pickers\|pick-box\|class="error"\|No categories\|form-grid\|<h1\|<title' | head -20; exit 1; fi
}
not_has() {
  local _n
  _n="$(grep -cF -- "$2" <<< "$1" || true)"
  if [[ "${_n:-0}" -ge 1 ]]; then echo "FAIL: unexpected: $2"; exit 1; fi
}
has "$NEW" 'class="cat-form"'
has "$NEW" 'class="cat-pickers"'
[[ "$(printf '%s' "$NEW" | grep -o 'class="pick-box"' | wc -l | tr -d ' ')" == "2" ]] || fail "add form: want 2 pick-box halves"
has "$NEW" 'name="icon"'
has "$NEW" 'name="colour"'
has "$NEW" 'x-text="pWord()"'
has "$NEW" 'x-text="cWord()"'
not_has "$NEW" 'cat-archive-btn'
not_has "$NEW" 'cat-form-archive'
not_has "$NEW" 'Choose…'
not_has "$NEW" 'class="icon-field"'
not_has "$NEW" 'class="colour-field"'

echo "==> 2. edit state (top-level): footer Archive + field order + value words"
ED="$(page o "/settings/categories/$TOP")"
FORM="$(region "$ED" 'class="cat-form"' '</form>')"
has "$ED" 'class="cat-archive-btn"'
has "$ED" '>Archive</button>'
not_has "$ED" '>Unarchive</button>'
order_after "$FORM" 'class="form-grid"' 'class="cat-pickers"'
order_after "$FORM" 'class="cat-pickers"' 'name="budget_mode"'
order_after "$FORM" 'name="budget_mode"' 'name="budgetable"'
order_after "$FORM" 'name="budgetable"' 'type="submit" class="btn-primary"'
order_after "$FORM" 'class="cat-archive-btn"' 'type="submit" class="btn-primary"'
# value words rendered server-side (icon label + preset name, O2)
has "$ED" "iconPicker('la-utensils', 'la', 'Utensils')"
has "$ED" "colourPicker('2e8b57', 'Fern')"
not_has "$ED" 'cat-form-archive'
not_has "$ED" 'Archive this category'

echo "==> 3. edit state (subcategory): Archive button present too (O1)"
SUBE="$(page o "/settings/categories/$SUB")"
has "$SUBE" 'class="cat-archive-btn"'
has "$SUBE" '>Archive</button>'
has "$SUBE" 'name="transaction_class" disabled'
has "$SUBE" 'name="parent_id"'
# the sub-table inline control stays (O1: keep both)
DET="$(page o "/settings/categories/detail?id=$TOP")"
has "$DET" 'Dining out'
has "$DET" 'Archive'

echo "==> 4. archive round-trip: row demotes, button flips to Unarchive"
ARC="$(post o "/settings/categories/$TOP/archive" --csrf-src="/settings/categories/$TOP")"
[[ "$ARC" == "200" ]] || fail "archive POST: HTTP $ARC, want 200 (JSON)"
[[ "$(psql -tAq -d "$DB" -c "SELECT is_active FROM category WHERE id=$TOP")" == "f" ]] || fail "archive did not deactivate"
ED2="$(page o "/settings/categories/$TOP")"
has "$ED2" 'class="cat-archive-btn"'
has "$ED2" '>Unarchive</button>'
not_has "$ED2" '>Archive</button>'
# archived top-level shows the Unarchive branch; the sub modal keeps Archive
has "$ED2" 'unarchiveFromModal($event, '"$TOP"')'
UNARC="$(post o "/settings/categories/$TOP/unarchive" --csrf-src="/settings/categories/$TOP")"
[[ "$UNARC" == "200" ]] || fail "unarchive POST: HTTP $UNARC, want 200"
[[ "$(psql -tAq -d "$DB" -c "SELECT is_active FROM category WHERE id=$TOP")" == "t" ]] || fail "unarchive did not reactivate"

echo "==> 5. served asset: D41 rules present (embedded rebuild check)"
CSS="$(page o /static/app.css)"
has "$CSS" '.cat-form-modal { max-width: 33.75rem; }'
has "$CSS" '.cat-form .cat-pickers { display: grid; grid-template-columns: 1fr 1fr; gap: 1rem; }'
has "$CSS" '.cat-archive-btn {'
not_has "$CSS" '.cat-form-archive'

echo
echo "SMOKE D41: all checks passed"
