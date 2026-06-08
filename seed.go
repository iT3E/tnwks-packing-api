package main

// Seed data for the two resources this service backs, both lifted verbatim from
// the Obsidian vault: the packing list ("Van Trip - June 2026 - Packing List")
// and the action-items / to-do list ("Van Trip - June 2026 - Action Items").
//
// Each list is inserted ONCE, the first time the service finds its table empty
// (see resource.ensureSeed). After that the list is owned and edited entirely
// through the API, so changing a slice here does not retroactively alter a list
// that has already been seeded.

// seedItem is a single seeded entry. Done marks it pre-checked on insert (used
// for the to-do list's "✅ Done" section); it defaults to false for everything
// that still needs doing.
type seedItem struct {
	Label string
	Done  bool
}

// seedCategory is one bucket of seed items under a category header.
type seedCategory struct {
	Category string
	Items    []seedItem
}

// item is a small constructor for an unchecked seed entry, keeping the slices
// below readable (the common case is a plain to-do/packing line).
func item(label string) seedItem { return seedItem{Label: label} }

// done is the constructor for a pre-checked seed entry.
func done(label string) seedItem { return seedItem{Label: label, Done: true} }

// packingSeed is the initial packing list. The "To Purchase Before Trip" section
// is deliberately omitted — it tracks gear acquisition, not what goes in the van.
var packingSeed = []seedCategory{
	{"😴 Sleep", []seedItem{
		item("Pillows"),
		item("Quilts"),
		item("Blankets"),
	}},
	{"💧 Hydration", []seedItem{
		item("Water jug (5 gal) — no hookups at dispersed sites"),
		item("Water bottles / hydration bladders"),
		item("Electrolyte packets (altitude — Liquid IV / Nuun)"),
	}},
	{"🍳 Food / Kitchen", []seedItem{
		item("Dutch oven"),
		item("Leftover containers"),
		item("Utensils"),
		item("Charcoal"),
		item("Charcoal tongs"),
		item("Charcoal chimney"),
		item("High-heat gloves"),
		item("Fire starter"),
		item("Roasting sticks (hotdogs + marshmallows)"),
		item("Trash bags"),
		item("Spatula"),
		item("Can opener"),
		item("Cutting board"),
		item("Knife"),
		item("Parchment paper"),
		item("Paper towels"),
		item("Coffee (beans/grounds + setup)"),
		item("Meat thermometer"),
		item("Paper plates"),
		item("Cooler (main) + ice plan"),
		item("Spice kit"),
		item("Dish soap + sponge"),
		item("Blackstone griddle (to purchase)"),
		item("Propane canisters (for griddle)"),
		item("Grocery bags (reusable)"),
	}},
	{"🛡 Survival", []seedItem{
		item("First aid kit"),
		item("Lighter"),
		item("Knife (fixed blade)"),
		item("Chainsaw + battery"),
		item("De-choker"),
		item("Bear spray (San Juans have bears)"),
		item("Emergency contact list (printed)"),
		item("Map / atlas (paper backup for no-cell zones)"),
	}},
	{"🚿 Hygiene", []seedItem{
		item("Toilet paper"),
		item("Toothbrush / toothpaste"),
		item("Hand sanitizer"),
		item("Baby wipes"),
		item("Bleach wipes"),
		item("Soap"),
		item("Towels (quick-dry)"),
		item("Portable toilet / WAG bags (dispersed camping — no facilities)"),
		item("Outdoor shower (to purchase)"),
	}},
	{"🔌 Electronics", []seedItem{
		item("External batteries + cables"),
		item("Speaker (Bluetooth)"),
		item("Headlamps"),
		item("Satellite communicator (Garmin inReach?)"),
		item("Phone chargers"),
		item("Camera + memory cards"),
	}},
	{"👕 Clothing", []seedItem{
		item("Gloves"),
		item("Down jackets"),
		item("Buffs"),
		item("10 days underwear/socks"),
		item("5-6 shirts (layers — tank to flannel)"),
		item("3-4 shorts/pants"),
		item("Swimsuits"),
		item("Beanie / warm hat"),
		item("Sun hat"),
		item("Sandals / camp shoes"),
		item("Hiking boots (adults)"),
		item("Kid-sized hiking shoes (broken in!)"),
	}},
	{"🌧 Rain Gear", []seedItem{
		item("Rain jackets (all 4) — afternoon thunderstorms are daily in CO mountains June"),
	}},
	{"🎸 Luxury / Fun", []seedItem{
		item("Guitar"),
		item("Table"),
		item("Cornhole"),
		item("Camp chairs"),
		item("Sit pad"),
		item("Toys for kids"),
		item("Bug net / pop-up tent (to purchase)"),
	}},
	{"👨‍👩‍👧‍👦 Kids", []seedItem{
		item("Car seats (2)"),
		item("Noise-cancelling headphones (2) — for festival late sets"),
		item("Tablets + chargers (road entertainment)"),
		item("Coloring books / activity pads"),
		item("Favorite stuffed animals / blankets"),
		item("Kids sunglasses + sun hats"),
		item("Kid backpacks (snacks + water)"),
		item("PFDs / life jackets (check if rafting outfitter provides)"),
		item("Hiking carrier for 4yo"),
	}},
	{"🎵 Festival", []seedItem{
		item("GA tickets (Sat + Sun) — on phone"),
		item("Hand-pulled trailer/wagon (for gear into venue)"),
		item("Picnic blankets (2-3)"),
		item("Cooler bag + ice packs"),
		item("Snacks + drinks for full day"),
		item("Cash (for vendors)"),
		item("Sunshade / pop-up canopy (check if allowed at GA)"),
	}},
	{"🚐 Van / Vehicle", []seedItem{
		item("Van keys + spare"),
		item("Registration & insurance docs"),
		item("Roadside assistance info"),
		item("Tire pressure gauge"),
		item("Portable air compressor"),
		item("Jumper cables / jump starter"),
		item("Basic tool kit"),
		item("Duct tape + zip ties"),
		item("Leveling blocks"),
		item("Wheel chocks"),
		item("Broom / dustpan (van floor)"),
	}},
	{"📋 Documents / Bookings", []seedItem{
		item("National Parks pass (covers Arches + Mesa Verde)"),
		item("Recreation.gov booking confirmations"),
		item("UTV rental confirmation"),
		item("Rafting confirmation"),
		item("iOverlander spots saved offline"),
	}},
}

// todoSeed is the initial action-items / to-do list, lifted from the Obsidian
// note "Van Trip - June 2026 - Action Items". Obsidian [[wikilinks]] are flattened
// to plain text. The "✅ Done" items are seeded pre-checked so the list opens
// reflecting real progress.
var todoSeed = []seedCategory{
	{"🔴 Do Now (by Jun 8–10)", []seedItem{
		item("Book Mesa Verde Cliff Palace tour (recreation.gov) — sells out"),
		item("Book UTV rental in Silverton (San Juan Backcountry) — Tue Jun 24"),
		item("Book rafting — Lower Animas, Mild to Wild — Wed Jun 25"),
		item("Check Arches 2026 timed entry policy"),
		item("Order outdoor shower"),
		item("Order Blackstone griddle (17\" or 22\" tabletop)"),
		item("Order bug net / pop-up screen"),
		item("Decide on roof rack/ladder — buy now or post-trip upgrade?"),
	}},
	{"🟡 Before Departure (by Jun 17)", []seedItem{
		item("Grocery shopping (night before or morning of Jun 18)"),
		item("Pack van — run through the packing list"),
		item("Test new gear (shower, griddle) at least once before trip"),
		item("Download iOverlander spots offline"),
		item("Download offline maps (Google Maps / Gaia GPS) for SW Colorado + Utah"),
		item("Charge all batteries (headlamps, speaker, satellite comm, chainsaw, external packs)"),
		item("Confirm satellite communicator is activated + contacts set"),
		item("Ice plan — buy block ice night before departure"),
		item("Pre-freeze meats"),
		item("Print emergency contacts + paper map backup"),
		item("Confirm McDonald's for Thu Jun 19 Ogden stay"),
	}},
	{"🟢 Research / Decide", []seedItem{
		item("Outdoor shower — pick model"),
		item("Blackstone — 17\" vs 22\""),
		item("Bug net — magnetic door screen vs freestanding pop-up"),
		item("Roof rack/ladder — timeline realistic before Jun 18? Probably post-trip."),
		item("Alta Lakes road condition for late June (snow?)"),
		item("Spruce Tree House (Mesa Verde) — open or closed?"),
		item("Trailer/wagon allowed into Bluegrass GA area?"),
	}},
	{"✅ Done", []seedItem{
		done("Telluride Bluegrass GA tickets purchased (Sat + Sun)"),
		done("Itinerary planned"),
		done("Packing list created"),
		done("Meal plan + grocery list created"),
		done("Reservations tracker created"),
		done("Van upgrade research started"),
	}},
}
