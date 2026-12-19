package algorithm

import (
	"testing"
)

func TestInterestScore(t *testing.T) {
	destinationTags := []string{"Nightlife", "Beach"}
	selectedTags := []string{"Culture", "Nightlife", "Beach"}

	result := InterestScore(destinationTags, selectedTags)

	if result != 6.0 {
		t.Errorf("InterestScore: got %.1f, want 6.0", result)
	}
}

func TestActivityScore(t *testing.T) {
	selectedTags := []string{"Culture", "Nightlife", "Beach", "Nature"} // 4, 6, 8, 7
	activities := []Activity{
		{Name: "Rosario Islands boat trip", Tags: []string{"Watersports", "Beach"}},
		{Name: "Tayrona National Park hike", Tags: []string{"Hiking", "Beach", "Nature"}},
	}

	result := ActivityScore(activities, selectedTags)

	if result != 1.5 {
		t.Errorf("ActivitiyScore: got %.1f, want 1.5", result)
	}

}

func TestBudgetScore(t *testing.T) {
	costLevel := 3
	selectedBudget := 1

	result := BudgetScore(costLevel, selectedBudget)

	if result != -1 {
		t.Errorf("BudgetScore: got %.1f, want: -1", result)
	}
}

func TestPaceScore(t *testing.T) {
	minDays := 3
	maxDays := 5
	selectedPace := "Fast"

	result := PaceScore(minDays, maxDays, selectedPace)

	if result != 0.0 {
		t.Errorf("PaceScore: got %.1f, want 0.0", result)
	}
}

func TestScoreDestination(t *testing.T) {
	destination := Destination{
		Name:      "Cartagena",
		Tags:      []string{"Culture", "Food", "Nightlife", "Beach"},
		CostLevel: 3,
		MinDays:   2,
		MaxDays:   5,
		Activities: []Activity{
			{Name: "Walled city walking tour", Tags: []string{"Culture"}},
			{Name: "Rosario Islands boat trip", Tags: []string{"Beach", "Watersports"}},
		},
	}

	input := UserInput{
		TotalDays:      20,
		SelectedTags:   []string{"Hiking", "Beach", "Nature"},
		SelectedBudget: 1,
		SelectedPace:   "Fast",
	}

	result := ScoreDestination(destination, input)

	if result != 4.0 {
		t.Errorf("ScoreDestination: got %.1f, want 4.0", result)
	}
}
