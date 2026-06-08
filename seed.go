package main

// seedCategories is the initial packing list, lifted verbatim from the Obsidian
// vault note "Van Trip - June 2026 - Packing List". The "To Purchase Before
// Trip" section is deliberately omitted — it tracks gear acquisition, not what
// goes in the van.
//
// This data is inserted ONCE, the first time the service finds an empty
// packing_items table (see ensureSeed). After that the list is owned and
// edited entirely through the API, so changing this slice does not retroactively
// alter a list that has already been seeded.
var seedCategories = []struct {
	Category string
	Items    []string
}{
	{"😴 Sleep", []string{
		"Pillows",
		"Quilts",
		"Blankets",
	}},
	{"💧 Hydration", []string{
		"Water jug (5 gal) — no hookups at dispersed sites",
		"Water bottles / hydration bladders",
		"Electrolyte packets (altitude — Liquid IV / Nuun)",
	}},
	{"🍳 Food / Kitchen", []string{
		"Dutch oven",
		"Leftover containers",
		"Utensils",
		"Charcoal",
		"Charcoal tongs",
		"Charcoal chimney",
		"High-heat gloves",
		"Fire starter",
		"Roasting sticks (hotdogs + marshmallows)",
		"Trash bags",
		"Spatula",
		"Can opener",
		"Cutting board",
		"Knife",
		"Parchment paper",
		"Paper towels",
		"Coffee (beans/grounds + setup)",
		"Meat thermometer",
		"Paper plates",
		"Cooler (main) + ice plan",
		"Spice kit",
		"Dish soap + sponge",
		"Blackstone griddle (to purchase)",
		"Propane canisters (for griddle)",
		"Grocery bags (reusable)",
	}},
	{"🛡 Survival", []string{
		"First aid kit",
		"Lighter",
		"Knife (fixed blade)",
		"Chainsaw + battery",
		"De-choker",
		"Bear spray (San Juans have bears)",
		"Emergency contact list (printed)",
		"Map / atlas (paper backup for no-cell zones)",
	}},
	{"🚿 Hygiene", []string{
		"Toilet paper",
		"Toothbrush / toothpaste",
		"Hand sanitizer",
		"Baby wipes",
		"Bleach wipes",
		"Soap",
		"Towels (quick-dry)",
		"Portable toilet / WAG bags (dispersed camping — no facilities)",
		"Outdoor shower (to purchase)",
	}},
	{"🔌 Electronics", []string{
		"External batteries + cables",
		"Speaker (Bluetooth)",
		"Headlamps",
		"Satellite communicator (Garmin inReach?)",
		"Phone chargers",
		"Camera + memory cards",
	}},
	{"👕 Clothing", []string{
		"Gloves",
		"Down jackets",
		"Buffs",
		"10 days underwear/socks",
		"5-6 shirts (layers — tank to flannel)",
		"3-4 shorts/pants",
		"Swimsuits",
		"Beanie / warm hat",
		"Sun hat",
		"Sandals / camp shoes",
		"Hiking boots (adults)",
		"Kid-sized hiking shoes (broken in!)",
	}},
	{"🌧 Rain Gear", []string{
		"Rain jackets (all 4) — afternoon thunderstorms are daily in CO mountains June",
	}},
	{"🎸 Luxury / Fun", []string{
		"Guitar",
		"Table",
		"Cornhole",
		"Camp chairs",
		"Sit pad",
		"Toys for kids",
		"Bug net / pop-up tent (to purchase)",
	}},
	{"👨‍👩‍👧‍👦 Kids", []string{
		"Car seats (2)",
		"Noise-cancelling headphones (2) — for festival late sets",
		"Tablets + chargers (road entertainment)",
		"Coloring books / activity pads",
		"Favorite stuffed animals / blankets",
		"Kids sunglasses + sun hats",
		"Kid backpacks (snacks + water)",
		"PFDs / life jackets (check if rafting outfitter provides)",
		"Hiking carrier for 4yo",
	}},
	{"🎵 Festival", []string{
		"GA tickets (Sat + Sun) — on phone",
		"Hand-pulled trailer/wagon (for gear into venue)",
		"Picnic blankets (2-3)",
		"Cooler bag + ice packs",
		"Snacks + drinks for full day",
		"Cash (for vendors)",
		"Sunshade / pop-up canopy (check if allowed at GA)",
	}},
	{"🚐 Van / Vehicle", []string{
		"Van keys + spare",
		"Registration & insurance docs",
		"Roadside assistance info",
		"Tire pressure gauge",
		"Portable air compressor",
		"Jumper cables / jump starter",
		"Basic tool kit",
		"Duct tape + zip ties",
		"Leveling blocks",
		"Wheel chocks",
		"Broom / dustpan (van floor)",
	}},
	{"📋 Documents / Bookings", []string{
		"National Parks pass (covers Arches + Mesa Verde)",
		"Recreation.gov booking confirmations",
		"UTV rental confirmation",
		"Rafting confirmation",
		"iOverlander spots saved offline",
	}},
}
