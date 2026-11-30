// D42 B4 (revised cats fb 06): the colour picker's Saved tab.
//
// Per-household swatches bookmarked from the picker's Custom tab
// (migration 000022_saved_colour). The picker's client fetches these
// in-page (no reloads, the catsPage convention):
//
//	GET    /settings/categories/saved_colours        -> JSON list (most-recent first)
//	POST   /settings/categories/saved_colours        -> add (duplicate moves to front; cap 25)
//	POST   /settings/categories/saved_colours/clear  -> clear all
//	POST   /settings/categories/saved_colours/{id}/delete -> delete one
//
// The household comes from the session, exactly like the categories
// endpoints; a swatch is only ever visible/mutable within its own household.
package web

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
)

// savedColourCap is the confirmed per-household limit (revised fb 06).
const savedColourCap = 25

var savedColourHexRE = regexp.MustCompile(`^[0-9a-f]{6}$`)

type savedColour struct {
	ID     int64  `json:"id"`
	Colour string `json:"colour"`
	Label  string `json:"label"`
}

func writeSavedColourJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// handleSavedColourList returns the household's swatches, most-recent first
// (the upsert refreshes created_at on re-save, so the list IS the order).
func (a *App) handleSavedColourList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	hh := sessionFromContext(ctx).Household
	rows, err := a.Pool.Query(ctx, `
		SELECT id, colour, label FROM saved_colour
		WHERE household_id = $1
		ORDER BY created_at DESC, id DESC`, hh)
	if err != nil {
		http.Error(w, "list saved colours: "+err.Error(), 500)
		return
	}
	defer rows.Close()
	out := []savedColour{}
	for rows.Next() {
		var c savedColour
		if err := rows.Scan(&c.ID, &c.Colour, &c.Label); err != nil {
			http.Error(w, "scan saved colour: "+err.Error(), 500)
			return
		}
		out = append(out, c)
	}
	writeSavedColourJSON(w, http.StatusOK, map[string]interface{}{"colours": out})
}

// handleSavedColourAdd bookmarks the current Custom-tab selection. The
// client sends the #rrggbb value it holds; the server normalises it to the
// stored 6-hex form, derives the label itself (the D36 preset's name when
// the hex matches one of the 16 presets, otherwise the hex), and upserts:
// a duplicate refreshes created_at (moves the entry to the front of the
// the list) instead of duplicating. At the cap the add is refused with a
// 409 {"error":"cap"} so the client can show the inline note (no silent
// eviction - confirmed decision).
func (a *App) handleSavedColourAdd(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	hh := sessionFromContext(ctx).Household
	colour := normaliseColour(r.PostFormValue("colour"))
	if !savedColourHexRE.MatchString(colour) {
		writeSavedColourJSON(w, http.StatusBadRequest, map[string]string{"error": "bad colour"})
		return
	}
	var n int
	if err := a.Pool.QueryRow(ctx, `SELECT count(*) FROM saved_colour WHERE household_id = $1`, hh).Scan(&n); err != nil {
		http.Error(w, "count saved colours: "+err.Error(), 500)
		return
	}
	if n >= savedColourCap {
		writeSavedColourJSON(w, http.StatusConflict, map[string]string{"error": "cap"})
		return
	}
	label := colourName(colour)
	if label == "" {
		label = colour
	}
	var id int64
	err := a.Pool.QueryRow(ctx, `
		INSERT INTO saved_colour (household_id, colour, label)
		VALUES ($1, $2, $3)
		ON CONFLICT (household_id, colour)
		DO UPDATE SET label = EXCLUDED.label, created_at = now()
		RETURNING id`, hh, colour, label).Scan(&id)
	if err != nil {
		http.Error(w, "save colour: "+err.Error(), 500)
		return
	}
	writeSavedColourJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "id": id, "colour": colour, "label": label})
}

// handleSavedColourClear empties the household's list (the picker's
// "Clear all" confirm modal posts here).
func (a *App) handleSavedColourClear(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	hh := sessionFromContext(ctx).Household
	if _, err := a.Pool.Exec(ctx, `DELETE FROM saved_colour WHERE household_id = $1`, hh); err != nil {
		http.Error(w, "clear saved colours: "+err.Error(), 500)
		return
	}
	writeSavedColourJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handleSavedColourDelete removes one swatch of the household. The id must
// belong to the household (the WHERE clause, not a prior SELECT, is what
// keeps other households' rows unreachable).
func (a *App) handleSavedColourDelete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	hh := sessionFromContext(ctx).Household
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "bad id", 400)
		return
	}
	tag, err := a.Pool.Exec(ctx, `DELETE FROM saved_colour WHERE id = $1 AND household_id = $2`, id, hh)
	if err != nil {
		http.Error(w, "delete saved colour: "+err.Error(), 500)
		return
	}
	if tag.RowsAffected() == 0 {
		http.Error(w, "not found", 404)
		return
	}
	writeSavedColourJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
