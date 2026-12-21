package main

import (
	"fmt"

	"github.com/starphillips/backpackers-go/algorithm"
	"github.com/starphillips/backpackers-go/data"
	"github.com/starphillips/backpackers-go/loader"
)

func main() {

	// create fake user input
	input := testUserInput()

	// load destinations
	destinations := loader.LoadDestinations(data.Tags, data.DestinationTags, data.ActivityTags, data.Activities, data.Destinations)

	// score destinations
	// d.Score = algorithm.ScoreDestination(d, input) // store the score
	ranked := algorithm.RankDestinations(destinations, input)
	for i, d := range ranked {
		fmt.Printf("%v. %s | Score: %.1f\n", i+1, d.Name, d.Score)
	}
	// print itinerary
}

func testUserInput() algorithm.UserInput {
	return algorithm.UserInput{
		TotalDays:      20,
		SelectedTags:   []string{"Hiking", "Beach", "Nature"},
		SelectedBudget: 1,
		SelectedPace:   "Fast",
	}
}
