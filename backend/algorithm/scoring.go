package algorithm

// 3 points destination tag
func InterestScore(destinationTags []string, selectedTags []string) float64 {
	allTags := make(map[string]bool)
	score := 0.0

	for _, tag := range destinationTags {
		allTags[tag] = true
	}

	for _, selected := range selectedTags {
		if allTags[selected] {
			score += 3
		}
	}
	return score
}

// 1 point activity tag, 0.5 extra activity beyond the first
// an activity counts as a match if any of its tags is one the user picked, each activity counts at most once
func ActivityScore(activities []Activity, selectedTags []string) float64 {
	score := 0.0
	matches := 0.0
	userTags := make(map[string]bool)

	for _, tag := range selectedTags {
		userTags[tag] = true
	}

	for _, activity := range activities {
		for _, tag := range activity.Tags {
			if userTags[tag] {
				matches += 1
				break
			}
		}
	}

	if matches > 0 {
		score = 1 + (matches-1)*0.5
	}
	return score
}

// 2 points budget - only destination cost level
// ext - activity price avs will provide a greater / smaller addition to the score ??
func BudgetScore(costLevel int, selectedBudget int) float64 {
	score := 0.0
	levelsOver := costLevel - selectedBudget

	if levelsOver > 1 { // high cost dests will score less on low budgets, no impact for high budget low cost
		score -= 1
	} else if levelsOver <= 0 { // one level over doesn't affect score
		score += 2
	}
	return score
}

// 1 point pace
func PaceScore(minDays int, maxDays int, selectedPace string) float64 {
	score := 0.0
	ideal := IdealDays(selectedPace)

	if minDays <= ideal && ideal <= maxDays {
		score += 1
	}
	return score
}

func IdealDays(pace string) int {
	switch pace {
	case "Slow":
		return 5
	case "Balanced":
		return 3
	case "Fast":
		return 2
	default:
		return 3
	}
}

func ScoreDestinations(d Destination, input UserInput) float64 {
	return (InterestScore(d.Tags, input.SelectedTags)) +
		(ActivityScore(d.Activities, input.SelectedTags)) +
		(BudgetScore(d.CostLevel, input.SelectedBudget)) +
		(PaceScore(d.MinDays, d.MaxDays, input.SelectedPace))
}

// Penalties: travel distance -1

// UserInput
// length, budget, pace, interests, flying into, flying out of, anything you can't miss
