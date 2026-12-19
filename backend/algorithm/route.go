package algorithm

import (
	"cmp"
	"slices"
)

// orders destinations from highest to lowest score
func sortByScore(destinations []Destination) []Destination {
	slices.SortFunc(destinations, func(a, b Destination) int {
		return cmp.Compare(b.Score, a.Score)
	})
	return destinations
}

// ranks from highest to lowest
func RankDestinations(destinations []Destination, input UserInput) []Destination {
	for i := range destinations {
		destinations[i].Score = ScoreDestination(destinations[i], input)
	}
	return sortByScore(destinations)
}
