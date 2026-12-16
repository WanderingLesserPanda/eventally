-- D82c (2026-12-16, merchants revamp round): the merchants list's
-- rows-per-page preference (25/50/75/100, default 25) persists PER USER in
-- the existing household_identity_pref table - the user's own choice,
-- shared household, independent of their partner's.
--
-- No backfill (NULL = no preference = the 25 default, exactly as a new
-- user) and no CHECK (the value is validated in Go against the
-- 25/50/75/100 whitelist, matching ADR-0009's validate-in-Go rule).

-- +goose Up

ALTER TABLE household_identity_pref ADD COLUMN merchant_page_size INT;

-- +goose Down

ALTER TABLE household_identity_pref DROP COLUMN IF EXISTS merchant_page_size;
