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

func ScoreAll(destinations []Destination, input UserInput) []Destination {
	for i := range destinations {
		destinations[i].Score = ScoreDestination(destinations[i], input)
	}
	return destinations
}

// ranks from highest to lowest
func RankDestinations(destinations []Destination, input UserInput) []Destination {
	destinationList := ScoreAll(destinations, input)
	return sortByScore(destinationList)
}

// func BuildRoute(destinations []Destination, input UserInput) []Destination {

// }

func StayDays(minDays int, maxDays int, pace string) int {
	ideal := IdealDays(pace)
	if ideal < minDays {
		return minDays
	} else if ideal > maxDays {
		return maxDays
	} else {
		return ideal
	}
}
