// D32 icon registry (ADR-0009/0010, docs/notes/d32-icon-picker.md §H).
//
// The curated, code-managed set of selectable glyphs: 265 Lucide (ISC) and
// Simple Icons (CC0) entries in 11 domain groups. D75 (2026-12-11) re-keyed
// the registry from Line Awesome to the namespaced keys; the mapping is the
// user-approved re-curation board, de-duplicated so no icon is re-used
// (265 unique - 31 former keys with no non-reused equivalent render the
// default instead). This file is the single source of truth for the picker
// UI, the renderer, and app-side validation. Adding glyphs is a file edit
// here - no migration, no DB table (the icon columns hold the key as TEXT,
// validated here).
package web

import (
	"fmt"
	"html"
	"html/template"
	"strings"
)

// iconGlyph is one registry entry. Key is the stored namespaced key (e.g.
// "lucide:coffee" or "si:visa"); Group the domain group; Label the
// picker's display text.
type iconGlyph struct {
	Key   string
	Group string
	Label string
}

// iconGroup is a domain group with its glyphs in §H order.
type iconGroup struct {
	Name   string
	Glyphs []iconGlyph
}

// iconEntries is the registry in §H order (group order, row order).
var iconEntries = []iconGlyph{
	// Food & Drink
	{"lucide:utensils", "Food & Drink", "Utensils"},
	{"lucide:coffee", "Food & Drink", "Coffee"},
	{"lucide:martini", "Food & Drink", "Cocktail"},
	{"lucide:wine", "Food & Drink", "Wine"},
	{"lucide:beer", "Food & Drink", "Beer"},
	{"lucide:pizza", "Food & Drink", "Pizza"},
	{"lucide:hamburger", "Food & Drink", "Burger"},
	{"lucide:croissant", "Food & Drink", "Bread"},
	{"lucide:ice-cream-cone", "Food & Drink", "Ice cream"},
	{"lucide:candy-cane", "Food & Drink", "Candy"},
	{"lucide:apple", "Food & Drink", "Apple"},
	{"lucide:citrus", "Food & Drink", "Lemon"},
	{"lucide:carrot", "Food & Drink", "Carrot"},
	{"lucide:egg", "Food & Drink", "Egg"},
	{"lucide:cheese", "Food & Drink", "Cheese"},
	{"lucide:fish", "Food & Drink", "Fish"},
	{"lucide:sprout", "Food & Drink", "Produce"},
	{"lucide:concierge-bell", "Food & Drink", "Service bell"},
	{"lucide:table", "Food & Drink", "Table"},
	// Shopping & Groceries
	{"lucide:shopping-basket", "Shopping & Groceries", "Basket"},
	{"lucide:shopping-cart", "Shopping & Groceries", "Cart"},
	{"lucide:shopping-cart-plus", "Shopping & Groceries", "Add to cart"},
	{"lucide:shopping-bag", "Shopping & Groceries", "Bag"},
	{"lucide:store", "Shopping & Groceries", "Store"},
	{"lucide:box", "Shopping & Groceries", "Box"},
	{"lucide:boxes", "Shopping & Groceries", "Boxes"},
	{"lucide:package-open", "Shopping & Groceries", "Open box"},
	{"lucide:archive", "Shopping & Groceries", "Archive"},
	{"lucide:recycle", "Shopping & Groceries", "Recycling"},
	{"lucide:trash", "Shopping & Groceries", "Trash"},
	{"lucide:clipboard-list", "Shopping & Groceries", "List"},
	{"lucide:clipboard-check", "Shopping & Groceries", "Checklist"},
	{"lucide:receipt", "Shopping & Groceries", "Receipt"},
	{"lucide:file-check", "Shopping & Groceries", "Invoice"},
	{"lucide:barcode", "Shopping & Groceries", "Barcode"},
	{"lucide:ticket", "Shopping & Groceries", "Ticket"},
	{"lucide:qr-code", "Shopping & Groceries", "QR code"},
	{"lucide:tag", "Shopping & Groceries", "Tag"},
	{"lucide:tags", "Shopping & Groceries", "Tags"},
	{"lucide:percent", "Shopping & Groceries", "Discount"},
	{"lucide:gem", "Shopping & Groceries", "Gem"},
	{"lucide:hand-coins", "Shopping & Groceries", "Payment"},
	// Transport
	{"lucide:car", "Transport", "Car"},
	{"lucide:car-front", "Transport", "Car (side)"},
	{"lucide:car-battery", "Transport", "Battery car"},
	{"lucide:car-taxi-front", "Transport", "Taxi"},
	{"lucide:bus", "Transport", "Bus"},
	{"lucide:bus-front", "Transport", "Bus (alt)"},
	{"lucide:motorbike", "Transport", "Motorcycle"},
	{"lucide:bike", "Transport", "Bicycle"},
	{"lucide:truck", "Transport", "Truck"},
	{"lucide:plane", "Transport", "Plane"},
	{"lucide:plane-takeoff", "Transport", "Departure"},
	{"lucide:plane-landing", "Transport", "Arrival"},
	{"lucide:ship", "Transport", "Ship"},
	{"lucide:train-front", "Transport", "Train"},
	{"lucide:tram-front", "Transport", "Subway"},
	{"lucide:fuel", "Transport", "Fuel"},
	{"lucide:road", "Transport", "Road"},
	{"lucide:map", "Transport", "Map"},
	{"lucide:map-pinned", "Transport", "Marked map"},
	{"lucide:map-pin", "Transport", "Location pin"},
	{"lucide:navigation", "Transport", "Directions"},
	{"lucide:navigation-2", "Transport", "Arrow"},
	{"lucide:compass", "Transport", "Compass"},
	{"lucide:traffic-cone", "Transport", "Traffic light"},
	{"lucide:parking-meter", "Transport", "Parking"},
	{"lucide:footprints", "Transport", "Walking"},
	// Travel & Stays
	{"lucide:hotel", "Travel & Stays", "Hotel"},
	{"lucide:bed", "Travel & Stays", "Bed"},
	{"lucide:luggage", "Travel & Stays", "Suitcase"},
	{"lucide:globe", "Travel & Stays", "World"},
	{"lucide:earth", "Travel & Stays", "Americas"},
	{"lucide:tent", "Travel & Stays", "Campground"},
	{"lucide:mountain", "Travel & Stays", "Mountain"},
	{"lucide:droplet", "Travel & Stays", "Water"},
	{"lucide:umbrella", "Travel & Stays", "Beach"},
	{"lucide:flower-2", "Travel & Stays", "Spa"},
	{"lucide:anchor", "Travel & Stays", "Anchor"},
	// Home & Bills
	{"lucide:house", "Home & Bills", "Home"},
	{"lucide:warehouse", "Home & Bills", "Warehouse"},
	{"lucide:building", "Home & Bills", "Building"},
	{"lucide:building-complex", "Home & Bills", "City"},
	{"lucide:church", "Home & Bills", "Church"},
	{"lucide:mosque", "Home & Bills", "Mosque"},
	{"lucide:sofa", "Home & Bills", "Sofa"},
	{"lucide:armchair", "Home & Bills", "Chair"},
	{"lucide:door-open", "Home & Bills", "Door"},
	{"lucide:app-window", "Home & Bills", "Window"},
	{"lucide:lightbulb", "Home & Bills", "Bulb"},
	{"lucide:plug", "Home & Bills", "Plug"},
	{"lucide:bolt", "Home & Bills", "Electricity"},
	{"lucide:battery-full", "Home & Bills", "Battery"},
	{"lucide:wifi", "Home & Bills", "Wi-Fi"},
	{"lucide:blender", "Home & Bills", "Blender"},
	{"lucide:fan", "Home & Bills", "Fan"},
	{"lucide:flame", "Home & Bills", "Fire"},
	{"lucide:fire-extinguisher", "Home & Bills", "Extinguisher"},
	{"lucide:wrench", "Home & Bills", "Wrench"},
	{"lucide:hammer", "Home & Bills", "Hammer"},
	{"lucide:paint-roller", "Home & Bills", "Paint roller"},
	{"lucide:paintbrush", "Home & Bills", "Paint brush"},
	{"lucide:broom", "Home & Bills", "Broom"},
	{"lucide:spray-can", "Home & Bills", "Spray can"},
	{"lucide:toilet", "Home & Bills", "Toilet"},
	{"lucide:shower-head", "Home & Bills", "Shower"},
	{"lucide:key", "Home & Bills", "Key"},
	// Work & Career
	{"lucide:briefcase", "Work & Career", "Briefcase"},
	{"lucide:briefcase-medical", "Work & Career", "Medical case"},
	{"lucide:graduation-cap", "Work & Career", "Graduation"},
	{"lucide:school", "Work & Career", "School"},
	{"lucide:presentation", "Work & Career", "Teacher"},
	{"lucide:book", "Work & Career", "Book"},
	{"lucide:book-open", "Work & Career", "Open book"},
	{"lucide:book-open-text", "Work & Career", "Reading"},
	{"lucide:laptop", "Work & Career", "Laptop"},
	{"lucide:monitor", "Work & Career", "Desktop"},
	{"lucide:tablet", "Work & Career", "Tablet"},
	{"lucide:smartphone", "Work & Career", "Phone"},
	{"lucide:server", "Work & Career", "Server"},
	{"lucide:database", "Work & Career", "Database"},
	{"lucide:network", "Work & Career", "Network"},
	{"lucide:cloud", "Work & Career", "Cloud"},
	{"lucide:cloud-upload", "Work & Career", "Upload"},
	{"lucide:cloud-download", "Work & Career", "Download"},
	{"lucide:file", "Work & Career", "File"},
	{"lucide:file-text", "Work & Career", "Document"},
	{"lucide:file-pen", "Work & Career", "Contract"},
	{"lucide:signature", "Work & Career", "Signature"},
	{"lucide:folder", "Work & Career", "Folder"},
	{"lucide:folder-open", "Work & Career", "Open folder"},
	{"lucide:inbox", "Work & Career", "Inbox"},
	{"lucide:mail", "Work & Career", "Envelope"},
	{"lucide:mail-open", "Work & Career", "Open mail"},
	{"lucide:message-square", "Work & Career", "Message"},
	{"lucide:messages-square", "Work & Career", "Messages"},
	{"lucide:phone", "Work & Career", "Phone"},
	{"lucide:printer", "Work & Career", "Print"},
	{"lucide:calculator", "Work & Career", "Calculator"},
	{"lucide:chart-line", "Work & Career", "Chart"},
	{"lucide:list-checks", "Work & Career", "Tasks"},
	{"lucide:waypoints", "Work & Career", "Diagram"},
	{"lucide:list", "Work & Career", "List"},
	// Health & Fitness
	{"lucide:heart", "Health & Fitness", "Heart"},
	{"lucide:heart-crack", "Health & Fitness", "Broken heart"},
	{"lucide:heart-pulse", "Health & Fitness", "Pulse"},
	{"lucide:cross", "Health & Fitness", "First aid"},
	{"lucide:ambulance", "Health & Fitness", "Ambulance"},
	{"lucide:hospital", "Health & Fitness", "Hospital"},
	{"lucide:pill-bottle", "Health & Fitness", "Pharmacy"},
	{"lucide:file-heart", "Health & Fitness", "Medical notes"},
	{"lucide:shield-exclamation-point", "Health & Fitness", "Allergies"},
	{"lucide:pill", "Health & Fitness", "Capsules"},
	{"lucide:syringe", "Health & Fitness", "Syringe"},
	{"lucide:stethoscope", "Health & Fitness", "Stethoscope"},
	{"lucide:dna", "Health & Fitness", "DNA"},
	{"lucide:brain", "Health & Fitness", "Brain"},
	{"lucide:bone", "Health & Fitness", "Bone"},
	{"lucide:accessibility", "Health & Fitness", "Wheelchair"},
	{"lucide:goal", "Health & Fitness", "Football"},
	{"lucide:basketball", "Health & Fitness", "Basketball"},
	{"lucide:circle-dot", "Health & Fitness", "Golf"},
	{"lucide:dumbbell", "Health & Fitness", "Dumbbell"},
	{"lucide:bath", "Health & Fitness", "Bath"},
	{"lucide:hand", "Health & Fitness", "Hand"},
	{"lucide:hand-heart", "Health & Fitness", "Charity hand"},
	// Lifestyle & Leisure
	{"lucide:gamepad", "Lifestyle & Leisure", "Gamepad"},
	{"lucide:chess-king", "Lifestyle & Leisure", "Chess"},
	{"lucide:chess-knight", "Lifestyle & Leisure", "Chess knight"},
	{"lucide:dices", "Lifestyle & Leisure", "Dice"},
	{"lucide:dice-5", "Lifestyle & Leisure", "D20"},
	{"lucide:venetian-mask", "Lifestyle & Leisure", "Theater"},
	{"lucide:keyboard-music", "Lifestyle & Leisure", "Music"},
	{"lucide:guitar", "Lifestyle & Leisure", "Guitar"},
	{"lucide:drum", "Lifestyle & Leisure", "Drum"},
	{"lucide:film", "Lifestyle & Leisure", "Film"},
	{"lucide:video", "Lifestyle & Leisure", "Video"},
	{"lucide:camera", "Lifestyle & Leisure", "Camera"},
	{"lucide:image", "Lifestyle & Leisure", "Photo"},
	{"lucide:palette", "Lifestyle & Leisure", "Palette"},
	{"lucide:brush", "Lifestyle & Leisure", "Brush"},
	{"lucide:pencil", "Lifestyle & Leisure", "Pencil"},
	{"lucide:scissors", "Lifestyle & Leisure", "Scissors"},
	{"lucide:ruler", "Lifestyle & Leisure", "Ruler"},
	{"lucide:newspaper", "Lifestyle & Leisure", "Newspaper"},
	{"lucide:rss", "Lifestyle & Leisure", "Blog"},
	{"lucide:mic", "Lifestyle & Leisure", "Mic"},
	{"lucide:mic-vocal", "Lifestyle & Leisure", "Mic (alt)"},
	{"lucide:headphones", "Lifestyle & Leisure", "Headphones"},
	{"lucide:tv", "Lifestyle & Leisure", "TV"},
	{"lucide:satellite", "Lifestyle & Leisure", "Satellite"},
	{"lucide:satellite-dish", "Lifestyle & Leisure", "Dish"},
	{"lucide:rocket", "Lifestyle & Leisure", "Rocket"},
	{"lucide:star", "Lifestyle & Leisure", "Star"},
	{"lucide:star-half", "Lifestyle & Leisure", "Star (half)"},
	{"lucide:crown", "Lifestyle & Leisure", "Crown"},
	{"lucide:medal", "Lifestyle & Leisure", "Medal"},
	{"lucide:trophy", "Lifestyle & Leisure", "Trophy"},
	{"lucide:award", "Lifestyle & Leisure", "Award"},
	// Family & Gifts
	{"lucide:users", "Family & Gifts", "Family"},
	{"lucide:users-round", "Family & Gifts", "Friends"},
	{"lucide:user", "Family & Gifts", "Person"},
	{"lucide:baby", "Family & Gifts", "Baby"},
	{"lucide:person-standing", "Family & Gifts", "Child"},
	{"lucide:gift", "Family & Gifts", "Gift"},
	{"lucide:handshake", "Family & Gifts", "Handshake"},
	{"lucide:user-shield", "Family & Gifts", "Protected person"},
	{"lucide:id-card", "Family & Gifts", "ID"},
	{"lucide:fingerprint-pattern", "Family & Gifts", "Fingerprint"},
	{"lucide:dog", "Family & Gifts", "Dog"},
	{"lucide:cat", "Family & Gifts", "Cat"},
	{"lucide:paw-print", "Family & Gifts", "Paw"},
	{"lucide:feather", "Family & Gifts", "Feather"},
	{"lucide:leaf", "Family & Gifts", "Leaf"},
	{"lucide:trees", "Family & Gifts", "Tree"},
	// Finance & Money
	{"lucide:piggy-bank", "Finance & Money", "Piggy bank"},
	{"lucide:wallet", "Finance & Money", "Wallet"},
	{"lucide:credit-card", "Finance & Money", "Card"},
	{"lucide:coins", "Finance & Money", "Coins"},
	{"lucide:banknote", "Finance & Money", "Cash"},
	{"lucide:banknote-check", "Finance & Money", "Check"},
	{"lucide:dollar-sign", "Finance & Money", "Dollar"},
	{"lucide:arrow-left-right", "Finance & Money", "Exchange"},
	{"lucide:landmark", "Finance & Money", "Bank"},
	{"lucide:university", "Finance & Money", "Bank (university)"},
	{"lucide:scale", "Finance & Money", "Balance"},
	{"lucide:gavel", "Finance & Money", "Court"},
	{"si:bitcoin", "Finance & Money", "Bitcoin"},
	{"si:ethereum", "Finance & Money", "Ethereum"},
	{"si:visa", "Finance & Money", "Visa"},
	{"si:mastercard", "Finance & Money", "Mastercard"},
	{"si:americanexpress", "Finance & Money", "Amex"},
	{"si:discover", "Finance & Money", "Discover"},
	{"si:paypal", "Finance & Money", "PayPal"},
	{"si:applepay", "Finance & Money", "Apple Pay"},
	{"si:stripe", "Finance & Money", "Stripe"},
	// Other
	{"lucide:question-mark", "Other", "Question"},
	{"lucide:circle-question-mark", "Other", "Question (circle)"},
	{"lucide:info", "Other", "Info"},
	{"lucide:triangle-exclamation-point", "Other", "Alert"},
	{"lucide:ban", "Other", "Prohibited"},
	{"lucide:check", "Other", "Check"},
	{"lucide:circle-check", "Other", "Confirmed"},
	{"lucide:x", "Other", "Close"},
	{"lucide:circle-x", "Other", "Close (circle)"},
	{"lucide:plus", "Other", "Add"},
	{"lucide:minus", "Other", "Remove"},
	{"lucide:search", "Other", "Search"},
	{"lucide:funnel", "Other", "Filter"},
	{"lucide:sliders-horizontal", "Other", "Filters"},
	{"lucide:cog", "Other", "Settings"},
	{"lucide:settings-2", "Other", "Gears"},
	{"lucide:clock", "Other", "Clock"},
	{"lucide:hourglass", "Other", "Timer"},
	{"lucide:calendar", "Other", "Calendar"},
	{"lucide:download", "Other", "Download"},
	{"lucide:upload", "Other", "Upload"},
	{"lucide:share-2", "Other", "Share"},
	{"lucide:link", "Other", "Link"},
	{"lucide:bookmark", "Other", "Bookmark"},
	{"lucide:flag", "Other", "Flag"},
	{"lucide:moon", "Other", "Moon"},
	{"lucide:sun", "Other", "Sun"},
	{"lucide:snowflake", "Other", "Snow"},
	{"si:bluetooth", "Other", "Bluetooth"},
}

// iconByKey indexes the registry (built once).
var iconByKey = func() map[string]iconGlyph {
	m := make(map[string]iconGlyph, len(iconEntries))
	for _, g := range iconEntries {
		m[g.Key] = g
	}
	return m
}()

// IconCount is the number of registry entries (265 after D75's de-dup -
// asserted by the tests against the re-curation board and the sprites).
const IconCount = 265

// iconGroups returns the registry grouped for the picker, in §H order.
func iconGroups() []iconGroup {
	var out []iconGroup
	for _, g := range iconEntries {
		if n := len(out); n > 0 && out[n-1].Name == g.Group {
			out[n-1].Glyphs = append(out[n-1].Glyphs, g)
		} else {
			out = append(out, iconGroup{Name: g.Group, Glyphs: []iconGlyph{g}})
		}
	}
	return out
}

// iconValid reports whether key is a registry key — the app-side validation
// for the icon form fields (spec §A: no DB CHECK constraint).
func iconValid(key string) bool {
	_, ok := iconByKey[key]
	return ok
}

// categoryIconDefault is the default glyph key for an unpicked category.
const categoryIconDefault = "lucide:tag"

// accountIconDefault is the per-type default glyph key (spec §C) — the
// replacement for the retired emoji lookup.
func accountIconDefault(typ string) string {
	switch typ {
	case "savings":
		return "lucide:piggy-bank"
	case "current":
		return "lucide:landmark"
	case "ewallet":
		return "lucide:smartphone"
	case "credit_card":
		return "lucide:credit-card"
	case "loan":
		return "lucide:file-check"
	case "investment":
		return "lucide:chart-line"
	case "cash":
		return "lucide:banknote"
	case "credits":
		return "lucide:ticket"
	default:
		return "lucide:tag"
	}
}

// resolveCategoryIcon returns the effective category glyph key: the stored
// key when it is in the registry, otherwise the default. An unknown key can
// only exist via a hand-edited DB row — a stale key renders the default,
// never a broken surface.
func resolveCategoryIcon(stored string) string {
	if iconValid(stored) {
		return stored
	}
	return categoryIconDefault
}

// resolveAccountIcon returns the effective account glyph key: the stored
// key when it is in the registry, otherwise the per-type default.
func resolveAccountIcon(stored, typ string) string {
	if iconValid(stored) {
		return stored
	}
	return accountIconDefault(typ)
}

// brandGlyphs lists the registry keys whose glyph lives in the Line Awesome
// Brands font rather than the Free solid font. Derived 2026-11-20 by reading
// the vendored woff2 cmaps (10 of the 296 keys). The style class selects the
// font family (vendor CSS: .la = Free 900, .lar = Free 400, .lab = Brands
// 400); rendering a brand key with the plain "la" class loads the solid
// font, which lacks the glyph, so the icon renders as a blank box.
var brandGlyphs = map[string]bool{
	"la-bitcoin":       true,
	"la-bluetooth":     true,
	"la-cc-amex":       true,
	"la-cc-apple-pay":  true,
	"la-cc-discover":   true,
	"la-cc-mastercard": true,
	"la-cc-paypal":     true,
	"la-cc-stripe":     true,
	"la-cc-visa":       true,
	"la-ethereum":      true,
}

// iconStyle returns the LA style class for a key: the font family that
// actually contains the key's glyph.
func iconStyle(key string) string {
	if brandGlyphs[key] {
		return "lab"
	}
	return "la"
}

// iconLabel returns the picker's display label for a stored icon key ("" for
// the default/none or an unknown key). D41: the composite Icon field shows
// the chosen icon's label as its value word, so the label must be available
// server-side for the initial render (not just in Alpine state).
func iconLabel(key string) string {
	for _, g := range iconEntries {
		if g.Key == key {
			return g.Label
		}
	}
	return ""
}

// icon renders a stored namespaced key directly (no default resolution) -
// the D75 picker's cell glyphs and the "use default" row render a registry
// key as-is. A lucide:/si: key renders the pinned sprite; an empty key
// renders nothing.
func icon(key string, colour ...string) template.HTML {
	return iconTag(key, colour...)
}

// iconColours is the curated D36 palette (design doc §B, user-locked
// 2026-11-24). It backs the picker's "Predefined colours" tab — a UX
// convenience, not a constraint: any valid #rrggbb the user types is accepted
// identically (ADR-0013). The stored form is the normalised 6-hex string
// without "#".
// D46 (2026-12-01): Black (#000000) leads as the app-default colour and
// Cocoa (#6f4e37) closes the set; the 16 locked presets keep their
// relative order in between.
var iconColours = []struct{ Name, Hex string }{
	{"Black", "000000"},
	{"Terracotta", "b84810"},
	{"Coral", "e86a4a"},
	{"Amber", "ff9500"},
	{"Honey", "f2b32e"},
	{"Leaf", "7ba32e"},
	{"Fern", "2e8b57"},
	{"Teal", "009688"},
	{"Lagoon", "4fb3d9"},
	{"Ocean", "2196f3"},
	{"Indigo", "3f51b5"},
	{"Violet", "673ab7"},
	{"Orchid", "9c27b0"},
	{"Rose", "e0559d"},
	{"Brick", "d64545"},
	{"Slate", "8e8e93"},
	{"Ink", "3a3a3a"},
	{"Cocoa", "6f4e37"},
}

// colourHex returns a palette entry's normalised hex by name ("" if none).
func colourHex(name string) string {
	for _, c := range iconColours {
		if c.Name == name {
			return c.Hex
		}
	}
	return ""
}

// colourName returns a palette entry's display name by stored hex ("" for a
// custom/unknown colour). D41: the composite Colour field shows the preset's
// name as its value word, with the hex itself for custom colours.
func colourName(hex string) string {
	for _, c := range iconColours {
		if c.Hex == hex {
			return c.Name
		}
	}
	return ""
}

// normaliseColour trims, strips one leading "#", and lowercases a colour into
// D36's stored form: a 6-hex string without "#". Empty stays empty.
func normaliseColour(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "#")
	return strings.ToLower(s)
}

// colourValid reports whether c is a storable colour: empty (no tint) or a
// normalised 6-hex string. App-side validation — no DB CHECK (ADR-0009/0013).
func colourValid(c string) bool {
	if c == "" {
		return true
	}
	if len(c) != 6 {
		return false
	}
	for i := 0; i < 6; i++ {
		d := c[i]
		if !((d >= '0' && d <= '9') || (d >= 'a' && d <= 'f')) {
			return false
		}
	}
	return true
}

// colourOrNil maps a stored colour to a SQL value: empty clears the tint
// (NULL), a non-empty value is stored as-is.
func colourOrNil(c string) any {
	if c == "" {
		return nil
	}
	return c
}

// iconColourStyle is the shared inline tint for iconTag (the legacy <i> path)
// and svgIcon (the sprite path): an empty or invalid colour leaves the style
// off (the glyph inherits the surrounding text colour); a valid 6-hex becomes
// style="color:#<hex>".
func iconColourStyle(colour ...string) string {
	if len(colour) > 0 {
		if c := normaliseColour(colour[0]); c != "" && colourValid(c) {
			return ` style="color:#` + c + `"`
		}
	}
	return ""
}

// iconTag renders a resolved glyph key, dispatching on the key's namespace:
// the legacy Line Awesome keys (la-*) take the <i class> path (byte-identical
// to the pre-D73 output until D76 deletes it); the D73 namespaced keys
// (lucide:<name>, si:<slug>) take the sprite path. Keys reach here only
// through resolve* (registry membership checked) or from chrome markup, so
// the key is a registry/chrome token, never free user input. colour (optional)
// tints the glyph inline as style="color:#<hex>"; an empty or invalid value
// leaves the style off so the glyph inherits the surrounding text colour.
func iconTag(key string, colour ...string) template.HTML {
	if key == "" {
		return ""
	}
	if strings.HasPrefix(key, "lucide:") || strings.HasPrefix(key, "si:") {
		return svgIcon(key, colour...)
	}
	return template.HTML(`<i class="` + iconStyle(key) + ` ` + html.EscapeString(key) + `"` + iconColourStyle(colour...) + `></i>`)
}

// svgIcon renders a namespaced key (lucide:<name> or si:<slug>) as an inline
// <svg><use> that pulls the glyph from the pinned sprite. The glyph tints via
// the element's color: Lucide paths carry stroke="currentColor", Simple Icons
// paths fill="currentColor", so the same inline style iconColourStyle writes
// tints both. The sprite is a static file - no JS - so HTMX re-renders and
// Alpine dropdowns re-render the icon correctly. An unknown prefix renders
// nothing (the dispatcher never sends la-* here).
func svgIcon(key string, colour ...string) template.HTML {
	var lib, name string
	switch {
	case strings.HasPrefix(key, "lucide:"):
		lib, name = "/static/lucide/lucide.svg", strings.TrimPrefix(key, "lucide:")
	case strings.HasPrefix(key, "si:"):
		lib, name = "/static/simpleicons/si.svg", strings.TrimPrefix(key, "si:")
	default:
		return ""
	}
	return template.HTML(`<svg class="ic" width="24" height="24" aria-hidden="true"` + iconColourStyle(colour...) + `><use href="` + lib + `#` + name + `"/></svg>`)
}

// iconOrNil maps the form value to its DB value: "" (unpicked) → NULL.
func iconOrNil(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// D74 household identity ----------------------------------------------------

// householdIdentityIcons is the curated D74 shortlist for a household's
// identity glyph (the owner/admin picks one in household settings). Lucide
// keys, from the identity mockup (2026-12-11). Re-curation is a slice edit -
// a registry change, never a migration (open item, user 2026-12-11).
var householdIdentityIcons = []struct{ Key, Label string }{
	{"lucide:house", "House"},
	{"lucide:building", "Building"},
	{"lucide:users", "Users"},
	{"lucide:users-round", "Users (round)"},
	{"lucide:heart", "Heart"},
	{"lucide:paw-print", "Paw"},
	{"lucide:coffee", "Coffee"},
	{"lucide:utensils", "Utensils"},
	{"lucide:music", "Music"},
	{"lucide:film", "Film"},
	{"lucide:book", "Book"},
	{"lucide:book-open", "Book (open)"},
	{"lucide:leaf", "Leaf"},
	{"lucide:gem", "Gem"},
	{"lucide:crown", "Crown"},
	{"lucide:star", "Star"},
	{"lucide:gamepad", "Gamepad"},
	{"lucide:camera", "Camera"},
}

// householdIdentityIconValid reports whether a stored identity icon is
// acceptable: empty (no glyph) or one of the curated shortlist. App-side
// validation - no DB CHECK (ADR-0009).
func householdIdentityIconValid(key string) bool {
	if key == "" {
		return true
	}
	for _, ic := range householdIdentityIcons {
		if ic.Key == key {
			return true
		}
	}
	return false
}

// lucideGlyph renders a bare Lucide glyph (no tint circle) at a fixed size -
// the household identity picker's cells, where the shape is the pick and the
// colour is chosen separately in the swatch row.
func lucideGlyph(name string, size int) template.HTML {
	return template.HTML(fmt.Sprintf(
		`<svg class="ic" width="%d" height="%d" aria-hidden="true"><use href="/static/lucide/lucide.svg#%s"/></svg>`,
		size, size, name))
}

// householdIdentityCircle renders the household's identity as a small tinted
// circle (treatment A: a light wash of the tint colour with the glyph in full
// colour; a solid fill with a white glyph is the one-line treatment B swap,
// app.css .hh-id). An empty icon renders nothing (the unpersonalised household
// looks exactly as before D74). size is the circle's diameter in px; the glyph
// fills its half. The tint is carried as a --hh-idc custom property so the CSS
// derives both the wash (background) and the glyph colour from one value.
func householdIdentityCircle(icon, colour string, size int) template.HTML {
	if !strings.HasPrefix(icon, "lucide:") {
		return ""
	}
	name := strings.TrimPrefix(icon, "lucide:")
	var styleParts []string
	if c := normaliseColour(colour); c != "" && colourValid(c) {
		styleParts = append(styleParts, fmt.Sprintf("--hh-idc:#%s", c))
	}
	styleParts = append(styleParts, fmt.Sprintf("--hh-sz:%dpx", size))
	style := " style=\"" + strings.Join(styleParts, ";") + "\""
	return template.HTML(fmt.Sprintf(
		`<span class="hh-id"%s aria-hidden="true"><svg width="%d" height="%d"><use href="/static/lucide/lucide.svg#%s"/></svg></span>`,
		style, size/2, size/2, name))
}

// catIcon is the category template function (dashboard, /txns, review,
// forms): the picked glyph, or the tag default. The optional second arg tints
// the glyph (D36).
func catIcon(stored string, colour ...string) template.HTML {
	return iconTag(resolveCategoryIcon(stored), colour...)
}

// acctIcon is the account template function (accounts grid, cards page,
// forms): the picked glyph, or the per-type default. The optional third arg
// tints the glyph (D36).
func acctIcon(stored, typ string, colour ...string) template.HTML {
	return iconTag(resolveAccountIcon(stored, typ), colour...)
}
