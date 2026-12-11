-- 000024: D74 (2026-12-11, user decision) - household identity: a household
-- default icon + colour, plus a per-user personal override.
--
-- A household can carry a small identifying glyph (a Lucide key, e.g.
-- 'lucide:house') and a tint colour (a D36/D46 6-hex string, ADR-0013). It is
-- shown in the nav-bar household switcher (a small tinted circle beside the
-- name) and, on the mobile app bar, as a larger circle in the reserved mascot
-- slot. The identity is purely cosmetic and personal (ADR-0009 string-key
-- storage; the icon column holds a 'lucide:<name>' key, validated in Go).
--
-- Two levels (research note, 2026-12-11): the household DEFAULT (these two
-- columns, set by the owner/admin in household settings) plus an optional
-- PER-USER override (household_identity_pref). Display rule: the caller's
-- override if set, else the household default, else nothing (the switcher
-- renders plain, exactly as before D74). The per-user override's own settings
-- surface is PARKED (open item) - until it ships only the default is
-- reachable, but the resolution already honours an override row.
--
-- No backfill (every existing household renders plain until it sets an
-- identity) and no CHECK (the values are validated in Go, matching ADR-0009).
-- Re-curation of the icon shortlist is a Go registry edit - never a migration.

-- +goose Up

ALTER TABLE household ADD COLUMN icon TEXT;
ALTER TABLE household ADD COLUMN colour TEXT;

CREATE TABLE household_identity_pref (
    user_id      BIGINT NOT NULL REFERENCES app_user(id) ON DELETE CASCADE,
    household_id BIGINT NOT NULL REFERENCES household(id) ON DELETE CASCADE,
    icon         TEXT,
    colour       TEXT,
    PRIMARY KEY (user_id, household_id)
);

-- +goose Down

DROP TABLE IF EXISTS household_identity_pref;
ALTER TABLE household DROP COLUMN IF EXISTS icon;
ALTER TABLE household DROP COLUMN IF EXISTS colour;
