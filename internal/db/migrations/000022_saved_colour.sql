-- 000022: D42 - per-household saved colour swatches (the colour picker's
-- "Saved" tab, revised cats fb 06).
--
-- A household can bookmark up to 25 swatches from the picker's Custom tab.
-- Each entry stores the colour in the same normalised D36 form as
-- category.colour / account.colour: a 6-hex string WITHOUT the "#". The
-- label is auto-derived server-side (the D36 preset's name when the hex
-- matches one of the 16 presets, otherwise the hex itself) and carried here
-- so the Saved tab can show a small muted word under each swatch.
--
-- "Most-recent first" is expressed by created_at: saving a hex that is
-- already stored moves it to the front (created_at refreshed to now), so
-- the list ordered by created_at DESC, id DESC is the Saved tab's order.
--
-- No CHECK constraint on the hex (house convention, 000021): the value is
-- validated app-side before it reaches the table. Additive: every existing
-- household starts with an empty Saved tab.

-- +goose Up

CREATE TABLE saved_colour (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    household_id BIGINT NOT NULL REFERENCES household(id) ON DELETE CASCADE,
    colour TEXT NOT NULL,
    label TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (household_id, colour)
);

CREATE INDEX saved_colour_household_idx ON saved_colour (household_id, created_at DESC);

-- +goose Down

-- Down restores the pre-000022 shape; restoring data is the backup's job
-- (house convention).
DROP TABLE saved_colour;
