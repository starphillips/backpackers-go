package data

import "github.com/starphillips/backpackers-go/models"

// Hardcoded fixture data that mirrors the database tables.
// Small and hand-picked so scores can be worked out by hand and checked in tests.
// Swap these out for real database queries once the algorithm is working.
//
// Deliberate cases baked in:
//   - Destinations cover Low / Medium / High cost levels for budget matching
//   - Santa Marta -> Minca is very short (~10 miles), Santa Marta -> Leticia is very long (~1,100 miles)
//     for testing the 300 mile distance bonus/penalty
//   - San Gil is the Adrenaline hub, Cartagena is Culture + Nightlife + Beach,
//     so an "Adrenaline" user and a "Nightlife" user should get clearly different winners
//   - Leticia (Amazon) is remote and High cost, a good test for distance and budget penalties

var Countries = []models.Countries{
	{CountryID: 1, Name: "Colombia", IsActive: true},
}

var Tags = []models.Tag{
	{TagID: 1, Name: "Hiking"},
	{TagID: 2, Name: "Watersports"},
	{TagID: 3, Name: "Adrenaline"},
	{TagID: 4, Name: "Culture"},
	{TagID: 5, Name: "Food"},
	{TagID: 6, Name: "Nightlife"},
	{TagID: 7, Name: "Nature"},
	{TagID: 8, Name: "Beach"},
}

var Destinations = []models.Destinations{
	// Caribbean Coast
	{DestinationID: 1, CountryID: 1, Name: "Cartagena", Latitude: 10.3910, Longitude: -75.4794, MinDays: 2, MaxDays: 5, CostLevel: "High", Description: "Colourful walled colonial city on the Caribbean."},
	{DestinationID: 2, CountryID: 1, Name: "Santa Marta", Latitude: 11.2408, Longitude: -74.1990, MinDays: 1, MaxDays: 3, CostLevel: "Medium", Description: "Coastal city and gateway to Tayrona National Park."},
	{DestinationID: 3, CountryID: 1, Name: "Minca", Latitude: 11.1429, Longitude: -74.1176, MinDays: 2, MaxDays: 4, CostLevel: "Low", Description: "Mountain village with coffee farms and waterfalls."},
	{DestinationID: 4, CountryID: 1, Name: "Palomino", Latitude: 11.2500, Longitude: -73.5600, MinDays: 2, MaxDays: 4, CostLevel: "Low", Description: "Laid-back beach town where the river meets the sea."},

	// Antioquia
	{DestinationID: 5, CountryID: 1, Name: "Medellín", Latitude: 6.2442, Longitude: -75.5812, MinDays: 3, MaxDays: 6, CostLevel: "Medium", Description: "City of eternal spring with a lively food and nightlife scene."},
	{DestinationID: 6, CountryID: 1, Name: "Guatapé", Latitude: 6.2333, Longitude: -75.1667, MinDays: 1, MaxDays: 3, CostLevel: "Low", Description: "Colourful lakeside town beside El Peñol rock."},

	// Coffee Region
	{DestinationID: 7, CountryID: 1, Name: "Salento", Latitude: 4.6372, Longitude: -75.5703, MinDays: 2, MaxDays: 4, CostLevel: "Low", Description: "Coffee town near the wax palms of Cocora Valley."},

	// Andean Highlands
	{DestinationID: 8, CountryID: 1, Name: "Bogotá", Latitude: 4.7110, Longitude: -74.0721, MinDays: 2, MaxDays: 4, CostLevel: "Medium", Description: "High-altitude capital with museums and street art."},
	{DestinationID: 9, CountryID: 1, Name: "San Gil", Latitude: 6.5550, Longitude: -73.1336, MinDays: 2, MaxDays: 4, CostLevel: "Low", Description: "Adventure sports capital of Colombia."},

	// Amazon
	{DestinationID: 10, CountryID: 1, Name: "Leticia", Latitude: -4.2153, Longitude: -69.9406, MinDays: 3, MaxDays: 5, CostLevel: "High", Description: "Remote Amazon river town on the tri-border."},
}

var DestinationTags = []models.DestinationTag{
	// Cartagena: Culture, Food, Nightlife, Beach
	{DestinationID: 1, TagID: 4}, {DestinationID: 1, TagID: 5}, {DestinationID: 1, TagID: 6}, {DestinationID: 1, TagID: 8},
	// Santa Marta: Beach, Nightlife, Food
	{DestinationID: 2, TagID: 8}, {DestinationID: 2, TagID: 6}, {DestinationID: 2, TagID: 5},
	// Minca: Hiking, Nature
	{DestinationID: 3, TagID: 1}, {DestinationID: 3, TagID: 7},
	// Palomino: Beach, Watersports, Nature
	{DestinationID: 4, TagID: 8}, {DestinationID: 4, TagID: 2}, {DestinationID: 4, TagID: 7},
	// Medellín: Culture, Food, Nightlife
	{DestinationID: 5, TagID: 4}, {DestinationID: 5, TagID: 5}, {DestinationID: 5, TagID: 6},
	// Guatapé: Watersports, Adrenaline, Nature
	{DestinationID: 6, TagID: 2}, {DestinationID: 6, TagID: 3}, {DestinationID: 6, TagID: 7},
	// Salento: Hiking, Nature, Culture
	{DestinationID: 7, TagID: 1}, {DestinationID: 7, TagID: 7}, {DestinationID: 7, TagID: 4},
	// Bogotá: Culture, Food, Nightlife
	{DestinationID: 8, TagID: 4}, {DestinationID: 8, TagID: 5}, {DestinationID: 8, TagID: 6},
	// San Gil: Adrenaline, Watersports, Hiking
	{DestinationID: 9, TagID: 3}, {DestinationID: 9, TagID: 2}, {DestinationID: 9, TagID: 1},
	// Leticia: Nature, Hiking
	{DestinationID: 10, TagID: 7}, {DestinationID: 10, TagID: 1},
}

var Activities = []models.Activity{
	{ActivityID: 1, DestinationID: 1, Name: "Walled city walking tour", PriceAverage: 15, Description: "Guided walk through the old town and city walls."},
	{ActivityID: 2, DestinationID: 1, Name: "Rosario Islands boat trip", PriceAverage: 60, Description: "Day trip to white sand islands with snorkelling."},
	{ActivityID: 3, DestinationID: 2, Name: "Tayrona National Park hike", PriceAverage: 35, Description: "Jungle trail to the beaches of Cabo San Juan."},
	{ActivityID: 4, DestinationID: 3, Name: "Coffee farm and waterfall walk", PriceAverage: 15, Description: "Hike to Pozo Azul with a coffee farm stop."},
	{ActivityID: 5, DestinationID: 4, Name: "River tubing", PriceAverage: 15, Description: "Float down the Palomino river to the sea."},
	{ActivityID: 6, DestinationID: 5, Name: "Comuna 13 graffiti tour", PriceAverage: 10, Description: "Street art and history tour with local guides."},
	{ActivityID: 7, DestinationID: 5, Name: "Paragliding", PriceAverage: 45, Description: "Tandem flight over the Aburrá Valley."},
	{ActivityID: 8, DestinationID: 6, Name: "Climb El Peñol", PriceAverage: 7, Description: "740 steps to the top of the giant rock."},
	{ActivityID: 9, DestinationID: 6, Name: "Reservoir kayaking", PriceAverage: 20, Description: "Paddle around the islands of the reservoir."},
	{ActivityID: 10, DestinationID: 7, Name: "Cocora Valley hike", PriceAverage: 5, Description: "Loop hike through the giant wax palms."},
	{ActivityID: 11, DestinationID: 7, Name: "Coffee farm tour", PriceAverage: 12, Description: "Bean to cup tour with tasting."},
	{ActivityID: 12, DestinationID: 8, Name: "Gold Museum", PriceAverage: 2, Description: "Pre-Columbian gold collection."},
	{ActivityID: 13, DestinationID: 8, Name: "La Candelaria food tour", PriceAverage: 30, Description: "Street food walk through the old quarter."},
	{ActivityID: 14, DestinationID: 9, Name: "White water rafting", PriceAverage: 50, Description: "Class IV-V rapids on the Río Suárez."},
	{ActivityID: 15, DestinationID: 9, Name: "Chicamocha Canyon paragliding", PriceAverage: 60, Description: "Tandem flight over the canyon."},
	{ActivityID: 16, DestinationID: 10, Name: "Amazon jungle trek", PriceAverage: 80, Description: "Multi-day guided trek with jungle lodge."},
	{ActivityID: 17, DestinationID: 10, Name: "Pink dolphin river trip", PriceAverage: 40, Description: "Boat trip on the Amazon to spot river dolphins."},
}

var ActivityTags = []models.ActivityTag{
	{ActivityID: 1, TagID: 4},                            // Walled city walking tour: Culture
	{ActivityID: 2, TagID: 8}, {ActivityID: 2, TagID: 2}, // Rosario Islands: Beach, Watersports
	{ActivityID: 3, TagID: 1}, {ActivityID: 3, TagID: 8}, {ActivityID: 3, TagID: 7}, // Tayrona hike: Hiking, Beach, Nature
	{ActivityID: 4, TagID: 1}, {ActivityID: 4, TagID: 7}, // Coffee farm and waterfall walk: Hiking, Nature
	{ActivityID: 5, TagID: 2}, {ActivityID: 5, TagID: 7}, // River tubing: Watersports, Nature
	{ActivityID: 6, TagID: 4},                              // Comuna 13: Culture
	{ActivityID: 7, TagID: 3},                              // Paragliding: Adrenaline
	{ActivityID: 8, TagID: 1},                              // Climb El Peñol: Hiking
	{ActivityID: 9, TagID: 2},                              // Reservoir kayaking: Watersports
	{ActivityID: 10, TagID: 1}, {ActivityID: 10, TagID: 7}, // Cocora Valley hike: Hiking, Nature
	{ActivityID: 11, TagID: 4}, {ActivityID: 11, TagID: 5}, // Coffee farm tour: Culture, Food
	{ActivityID: 12, TagID: 4},                             // Gold Museum: Culture
	{ActivityID: 13, TagID: 5}, {ActivityID: 13, TagID: 4}, // La Candelaria food tour: Food, Culture
	{ActivityID: 14, TagID: 3}, {ActivityID: 14, TagID: 2}, // White water rafting: Adrenaline, Watersports
	{ActivityID: 15, TagID: 3},                             // Chicamocha paragliding: Adrenaline
	{ActivityID: 16, TagID: 1}, {ActivityID: 16, TagID: 7}, // Amazon jungle trek: Hiking, Nature
	{ActivityID: 17, TagID: 7}, // Pink dolphin river trip: Nature
}
