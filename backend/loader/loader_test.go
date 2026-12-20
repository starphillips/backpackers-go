package loader

import (
	"reflect"
	"slices"
	"testing"

	"github.com/starphillips/backpackers-go/algorithm"
	"github.com/starphillips/backpackers-go/models"
)

// Test data mirrors db-tables.txt (Colombia pilot).
// IDs are the serial IDs Postgres assigns in insert order:
//   Country:  Colombia = 5
//   Tags:     1 Hiking, 2 Watersports, 3 Adrenaline, 4 Culture, 5 Food, 6 Nightlife, 7 Nature, 8 Beach
//   Dests:    3 Guatapé, 4 Salento, 7 Minca, 9 Palomino, 10 San Gil
//   Activities: 9 Cocora Valley Hike, 10 Coffee Farm Tour, 20 River Tubing, 21 Surf Lesson, 22 Río Suárez Rafting

const colombiaID = 5

func TestBuildTagNameMap(t *testing.T) {
	dbTags := []models.Tag{
		{TagID: 1, Name: "Hiking"},
		{TagID: 2, Name: "Watersports"},
	}

	result := BuildTagNameMap(dbTags)

	if result[1] != "Hiking" {
		t.Errorf("Tag Name does not match ID")
	}
}

func TestBuildTagsByDestination(t *testing.T) {
	// define the tags first
	tagNameByID := map[int]string{
		1: "Hiking",
		2: "Watersports",
		7: "Nature",
	}

	dbDestinationTags := []models.DestinationTag{
		{DestinationID: 3, TagID: 7}, // Guatapé: Nature
		{DestinationID: 3, TagID: 2}, // Guatapé: Watersports
		{DestinationID: 3, TagID: 1}, // Guatapé: Hiking
		{DestinationID: 7, TagID: 1}, // Minca: Hiking
		{DestinationID: 7, TagID: 7}, // Minca: Nature
	}

	result := BuildTagsByDestination(dbDestinationTags, tagNameByID)

	if !slices.Equal(result[3], []string{"Nature", "Watersports", "Hiking"}) {
		t.Errorf("Guatapé tags wrong, got %v", result[3])
	}

	if !slices.Equal(result[7], []string{"Hiking", "Nature"}) {
		t.Errorf("Minca tags wrong, got %v", result[7])
	}

}

func TestBuildTagsByActivity(t *testing.T) {
	tagNameByID := map[int]string{
		1: "Hiking",
		2: "Watersports",
		3: "Adrenaline",
		7: "Nature",
	}

	dbActivityTags := []models.ActivityTag{
		{ActivityID: 9, TagID: 1},  // Cocora Valley Hike: Hiking
		{ActivityID: 9, TagID: 7},  // Cocora Valley Hike: Nature
		{ActivityID: 22, TagID: 3}, // Río Suárez Rafting: Adrenaline
		{ActivityID: 22, TagID: 2}, // Río Suárez Rafting: Watersports
	}

	results := BuildTagsByActivity(dbActivityTags, tagNameByID)

	if !slices.Equal(results[9], []string{"Hiking", "Nature"}) {
		t.Errorf("Cocora Valley Hike tags are wrong, got %v", results[9])
	}

	if !slices.Equal(results[22], []string{"Adrenaline", "Watersports"}) {
		t.Errorf("Río Suárez Rafting tags are incorrect, got %v", results[22])
	}
}

func TestBuildActivitiesByDestination(t *testing.T) {
	tagsByActivityID := map[int][]string{
		9:  {"Hiking", "Nature"},
		10: {"Culture", "Food"},
		20: {"Watersports", "Nature"},
	}

	dbActivities := []models.Activity{
		{
			Name:          "Cocora Valley Hike",
			ActivityID:    9,
			DestinationID: 4, // Salento
			Description:   "Loop hike through cloud forest and the world's tallest palm trees.",
			PriceAverage:  5.00,
		},
		{
			Name:          "Coffee Farm Tour",
			ActivityID:    10,
			DestinationID: 4, // Salento
			Description:   "Tour of a working finca, from bean to cup, with tasting.",
			PriceAverage:  10.00,
		},
		{
			Name:          "River Tubing",
			ActivityID:    20,
			DestinationID: 9, // Palomino
			Description:   "Float down the Palomino river to where it meets the sea.",
			PriceAverage:  10.00,
		},
	}

	results := BuildActivitiesByDestination(dbActivities, tagsByActivityID)

	expectedSalento := []algorithm.Activity{
		{
			ID:           9,
			Name:         "Cocora Valley Hike",
			Tags:         []string{"Hiking", "Nature"},
			Description:  "Loop hike through cloud forest and the world's tallest palm trees.",
			PriceAverage: 5.00,
		},
		{
			ID:           10,
			Name:         "Coffee Farm Tour",
			Tags:         []string{"Culture", "Food"},
			Description:  "Tour of a working finca, from bean to cup, with tasting.",
			PriceAverage: 10.00,
		},
	}

	expectedPalomino := []algorithm.Activity{
		{
			ID:           20,
			Name:         "River Tubing",
			Tags:         []string{"Watersports", "Nature"},
			Description:  "Float down the Palomino river to where it meets the sea.",
			PriceAverage: 10.00,
		},
	}

	if !reflect.DeepEqual(results[4], expectedSalento) {
		t.Errorf("Salento activities wrong, got %v", results[4])
	}

	if !reflect.DeepEqual(results[9], expectedPalomino) {
		t.Errorf("Palomino activities wrong, got %v", results[9])
	}

}

func TestBuildDestinations(t *testing.T) {
	dbDestinations := []models.Destinations{
		{
			Name:          "Salento",
			DestinationID: 4,
			CountryID:     colombiaID,
			Latitude:      4.637500,
			Longitude:     -75.570800,
			MinDays:       2,
			MaxDays:       4,
			Description:   "Coffee-region village and gateway to the Cocora Valley wax palms.",
			CostLevel:     1,
		},
		{
			Name:          "Palomino",
			DestinationID: 9,
			CountryID:     colombiaID,
			Latitude:      11.246700,
			Longitude:     -73.560300,
			MinDays:       2,
			MaxDays:       4,
			Description:   "Laid-back beach town known for river tubing and surfing.",
			CostLevel:     1,
		},
	}

	// Only Salento has tags/activities, so Palomino checks the "nothing mapped" case
	tagsByDestinationID := map[int][]string{
		4: {"Hiking", "Nature", "Culture"},
	}

	activitiesByDestinationID := map[int][]algorithm.Activity{
		4: {
			{
				ID:           9,
				Name:         "Cocora Valley Hike",
				Tags:         []string{"Hiking", "Nature"},
				Description:  "Loop hike through cloud forest and the world's tallest palm trees.",
				PriceAverage: 5.00,
			},
			{
				ID:           10,
				Name:         "Coffee Farm Tour",
				Tags:         []string{"Culture", "Food"},
				Description:  "Tour of a working finca, from bean to cup, with tasting.",
				PriceAverage: 10.00,
			},
		},
	}

	expSalento := algorithm.Destination{
		ID:          4,
		CountryID:   colombiaID,
		Name:        "Salento",
		Latitude:    4.637500,
		Longitude:   -75.570800,
		MinDays:     2,
		MaxDays:     4,
		Description: "Coffee-region village and gateway to the Cocora Valley wax palms.",
		CostLevel:   1,
		Tags:        tagsByDestinationID[4],
		Activities:  activitiesByDestinationID[4],
	}

	expPalomino := algorithm.Destination{
		ID:          9,
		CountryID:   colombiaID,
		Name:        "Palomino",
		Latitude:    11.246700,
		Longitude:   -73.560300,
		MinDays:     2,
		MaxDays:     4,
		Description: "Laid-back beach town known for river tubing and surfing.",
		CostLevel:   1,
		Tags:        nil,
		Activities:  nil,
	}

	results := BuildDestinations(dbDestinations, tagsByDestinationID, activitiesByDestinationID)
	if !reflect.DeepEqual(results[0], expSalento) {
		t.Errorf("Salento built incorrectly, got %v", results[0])
	}

	if !reflect.DeepEqual(results[1], expPalomino) {
		t.Errorf("Palomino built incorrectly, got %v", results[1])
	}

}

func TestLoadDestinations(t *testing.T) {
	dbTags := []models.Tag{
		{TagID: 1, Name: "Hiking"},
		{TagID: 2, Name: "Watersports"},
		{TagID: 4, Name: "Culture"},
		{TagID: 5, Name: "Food"},
		{TagID: 7, Name: "Nature"},
		{TagID: 8, Name: "Beach"},
	}

	dbDestinationTags := []models.DestinationTag{
		{DestinationID: 4, TagID: 1}, // Salento: Hiking
		{DestinationID: 4, TagID: 7}, // Salento: Nature
		{DestinationID: 4, TagID: 4}, // Salento: Culture
		{DestinationID: 9, TagID: 8}, // Palomino: Beach
		{DestinationID: 9, TagID: 2}, // Palomino: Watersports
		{DestinationID: 9, TagID: 7}, // Palomino: Nature
	}

	dbActivityTags := []models.ActivityTag{
		{ActivityID: 9, TagID: 1},  // Cocora Valley Hike: Hiking
		{ActivityID: 9, TagID: 7},  // Cocora Valley Hike: Nature
		{ActivityID: 10, TagID: 4}, // Coffee Farm Tour: Culture
		{ActivityID: 10, TagID: 5}, // Coffee Farm Tour: Food
		{ActivityID: 20, TagID: 2}, // River Tubing: Watersports
		{ActivityID: 20, TagID: 7}, // River Tubing: Nature
		{ActivityID: 21, TagID: 2}, // Surf Lesson: Watersports
		{ActivityID: 21, TagID: 8}, // Surf Lesson: Beach
	}

	dbActivities := []models.Activity{
		{
			Name:          "Cocora Valley Hike",
			ActivityID:    9,
			DestinationID: 4,
			Description:   "Loop hike through cloud forest and the world's tallest palm trees.",
			PriceAverage:  5.00,
		},
		{
			Name:          "Coffee Farm Tour",
			ActivityID:    10,
			DestinationID: 4,
			Description:   "Tour of a working finca, from bean to cup, with tasting.",
			PriceAverage:  10.00,
		},
		{
			Name:          "River Tubing",
			ActivityID:    20,
			DestinationID: 9,
			Description:   "Float down the Palomino river to where it meets the sea.",
			PriceAverage:  10.00,
		},
		{
			Name:          "Surf Lesson",
			ActivityID:    21,
			DestinationID: 9,
			Description:   "Beginner surf lesson on the Caribbean coast.",
			PriceAverage:  25.00,
		},
	}

	dbDestinations := []models.Destinations{
		{
			Name:          "Salento",
			DestinationID: 4,
			CountryID:     colombiaID,
			Latitude:      4.637500,
			Longitude:     -75.570800,
			MinDays:       2,
			MaxDays:       4,
			Description:   "Coffee-region village and gateway to the Cocora Valley wax palms.",
			CostLevel:     1,
		},
		{
			Name:          "Palomino",
			DestinationID: 9,
			CountryID:     colombiaID,
			Latitude:      11.246700,
			Longitude:     -73.560300,
			MinDays:       2,
			MaxDays:       4,
			Description:   "Laid-back beach town known for river tubing and surfing.",
			CostLevel:     1,
		},
	}

	expSalento := algorithm.Destination{
		ID:          4,
		CountryID:   colombiaID,
		Name:        "Salento",
		Latitude:    4.637500,
		Longitude:   -75.570800,
		MinDays:     2,
		MaxDays:     4,
		Description: "Coffee-region village and gateway to the Cocora Valley wax palms.",
		CostLevel:   1,
		Tags:        []string{"Hiking", "Nature", "Culture"},
		Activities: []algorithm.Activity{
			{ID: 9, Name: "Cocora Valley Hike", Tags: []string{"Hiking", "Nature"}, Description: "Loop hike through cloud forest and the world's tallest palm trees.", PriceAverage: 5.00},
			{ID: 10, Name: "Coffee Farm Tour", Tags: []string{"Culture", "Food"}, Description: "Tour of a working finca, from bean to cup, with tasting.", PriceAverage: 10.00},
		},
	}

	expPalomino := algorithm.Destination{
		ID:          9,
		CountryID:   colombiaID,
		Name:        "Palomino",
		Latitude:    11.246700,
		Longitude:   -73.560300,
		MinDays:     2,
		MaxDays:     4,
		Description: "Laid-back beach town known for river tubing and surfing.",
		CostLevel:   1,
		Tags:        []string{"Beach", "Watersports", "Nature"},
		Activities: []algorithm.Activity{
			{ID: 20, Name: "River Tubing", Tags: []string{"Watersports", "Nature"}, Description: "Float down the Palomino river to where it meets the sea.", PriceAverage: 10.00},
			{ID: 21, Name: "Surf Lesson", Tags: []string{"Watersports", "Beach"}, Description: "Beginner surf lesson on the Caribbean coast.", PriceAverage: 25.00},
		},
	}

	results := LoadDestinations(dbTags, dbDestinationTags, dbActivityTags, dbActivities, dbDestinations)
	if !reflect.DeepEqual(results[0], expSalento) {
		t.Errorf("Salento built incorrectly, got %v", results[0])
	}

	if !reflect.DeepEqual(results[1], expPalomino) {
		t.Errorf("Palomino built incorrectly, got %v", results[1])
	}
}

func TestBuildTransportLegs(t *testing.T) {
	// One pair (Bogotá 8 <-> Medellín 5) with two modes (1 = bus, 2 = plane), stored once in one direction only
	dbTransportLegs := []models.TransportLeg{
		{ID: 1, FromDestination: 8, ToDestination: 5, Mode: "Bus", TypicalTime: 9, CostLevel: 1},
		{ID: 2, FromDestination: 8, ToDestination: 5, Mode: "Plane", TypicalTime: 1, CostLevel: 2},
	}

	expected := []algorithm.TransportLeg{
		{Mode: "Bus", Time: 9, CostLevel: 1},
		{Mode: "Plane", Time: 1, CostLevel: 2},
	}

	result := BuildTransportLegs(dbTransportLegs)

	// Direction stored in the database
	forward := result[algorithm.TransportLegKey{From: 8, To: 5}]
	if !slices.Equal(forward, expected) {
		t.Errorf("Bogotá -> Medellín legs wrong, got %v, want %v", forward, expected)
	}

	// Reverse direction: never stored, must be filled in by BuildTransportLegs
	reverse := result[algorithm.TransportLegKey{From: 5, To: 8}]
	if !slices.Equal(reverse, expected) {
		t.Errorf("Medellín -> Bogotá legs wrong, got %v, want %v", reverse, expected)
	}

	// A pair with no stored legs should not appear in the map at all
	if _, ok := result[algorithm.TransportLegKey{From: 8, To: 3}]; ok {
		t.Errorf("Bogotá -> Guatapé should have no legs, but found some")
	}
}
