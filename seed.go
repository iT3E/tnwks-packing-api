package main

// Seed data for the two resources this service backs: a short example packing
// list and a short example to-do list for a generic trip. It is neutral example
// data: it names no real person, place or date, and people are keys like
// adult1 and kid1.
//
// Each list is inserted ONCE, the first time the service finds its table empty
// (see resource.ensureSeed). After that the list is owned and edited entirely
// through the API, so changing a slice here does not retroactively alter a list
// that has already been seeded.

// seedItem is a single seeded entry. Done marks it pre-checked on insert (used
// for the to-do list's "Done" section); it defaults to false for everything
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

// packingSeed is the initial example packing list.
var packingSeed = []seedCategory{
	{"😴 Sleep", []seedItem{
		item("Sleeping bags"),
		item("Pillows"),
	}},
	{"🍳 Kitchen", []seedItem{
		item("Camp stove + fuel"),
		item("Cooler + ice"),
		item("Water jug"),
		item("Plates, cups and utensils"),
	}},
	{"👕 Clothing", []seedItem{
		item("Rain jacket (adult1)"),
		item("Rain jacket (kid1)"),
		item("Warm hats"),
	}},
	{"🛡 Safety", []seedItem{
		item("First aid kit"),
		item("Headlamps"),
	}},
	{"📋 Documents", []seedItem{
		item("Booking confirmations"),
		item("Paper map"),
	}},
}

// todoSeed is the initial example to-do list. The "Done" items are seeded
// pre-checked, so the list shows how a finished item looks.
var todoSeed = []seedCategory{
	{"🔴 Do Now", []seedItem{
		item("Book a campsite at stop A"),
		item("Check the road to stop B"),
	}},
	{"🟡 Before Departure", []seedItem{
		item("Pack the car from the packing list"),
		item("Charge all batteries"),
		item("Download offline maps"),
	}},
	{"✅ Done", []seedItem{
		done("Route planned"),
		done("Packing list created"),
	}},
}
