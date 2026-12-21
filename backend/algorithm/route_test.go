package algorithm

import "testing"

func TestRankDestinations(t *testing.T) {
	destinations := []Destination{
		{
			Name:      "Santa Marta",
			Tags:      []string{"Beach", "Nightlife", "Food"},
			CostLevel: 2,
			MinDays:   1,
			MaxDays:   3,
			Activities: []Activity{
				{Name: "Tayrona National Park hike", Tags: []string{"Hiking", "Beach", "Nature"}},
			},
		},
		{
			Name:      "Medellín",
			Tags:      []string{"Culture", "Food", "Nightlife"},
			CostLevel: 2,
			MinDays:   3,
			MaxDays:   6,
			Activities: []Activity{
				{Name: "Comuna 13 graffiti tour", Tags: []string{"Culture"}},
				{Name: "Paragliding", Tags: []string{"Adrenaline"}},
			},
		},
		{
			Name:      "Minca",
			Tags:      []string{"Hiking", "Nature"},
			CostLevel: 1,
			MinDays:   2,
			MaxDays:   4,
			Activities: []Activity{
				{Name: "Coffee farm and waterfall walk", Tags: []string{"Hiking", "Nature"}},
			},
		},
	}

	input := UserInput{
		TotalDays:      20,
		SelectedTags:   []string{"Hiking", "Beach", "Nature"},
		SelectedBudget: 1,
		SelectedPace:   "Fast",
	}

	result := RankDestinations(destinations, input)

	expected := []struct {
		name  string
		score float64
	}{
		{"Minca", 10.0},
		{"Santa Marta", 5.0},
		{"Medellín", 0.0},
	}

	if len(result) != len(expected) {
		t.Fatalf("RankDestinations: got %d destinations, want %d", len(result), len(expected))
	}

	for i, want := range expected {
		if result[i].Name != want.name {
			t.Errorf("rank %d: got %s, want %s", i+1, result[i].Name, want.name)
		}
		if result[i].Score != want.score {
			t.Errorf("rank %d (%s): got score %.1f, want %.1f", i+1, result[i].Name, result[i].Score, want.score)
		}
	}
}

func TestStayDays(t *testing.T) {
	destinationDays := []struct {
		name    string
		minDays int
		maxDays int
		pace    string
		want    int
	}{
		{name: "Medellín", minDays: 3, maxDays: 6, pace: "Fast", want: 3},
		{name: "Santa Marta", minDays: 1, maxDays: 3, pace: "Slow", want: 3},
		{name: "Minca", minDays: 2, maxDays: 4, pace: "Balanced", want: 3},
		{name: "Cartagena", minDays: 2, maxDays: 5, pace: "Fast", want: 2},
	}

	for _, tc := range destinationDays {
		result := StayDays(tc.minDays, tc.maxDays, tc.pace)

		if result != tc.want {
			t.Errorf("StayDays %s (%d-%d, %s): got %d, want %d", tc.name, tc.minDays, tc.maxDays, tc.pace, result, tc.want)
		}
	}
}
