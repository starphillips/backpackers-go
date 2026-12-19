package main

import (
	"fmt"
	"strings"

	"github.com/starphillips/backpackers-go/algorithm"
	"github.com/starphillips/backpackers-go/data"
	"github.com/starphillips/backpackers-go/loader"
)

func main() {

	// create fake user input
	input := testUserInput()

	// load destinations
	destinations := loader.LoadDestinations(data.Tags, data.DestinationTags, data.ActivityTags, data.Activities, data.Destinations)
	for _, d := range destinations {
		var activityNames []string

		for _, a := range d.Activities {
			activityNames = append(activityNames, a.Name)
		}

		// score destinations
		finalScore := algorithm.ScoreDestinations(d, input)

		fmt.Printf("Name: %s | Tags: %s | Activities: %s | Score: %.1f\n", d.Name, strings.Join(d.Tags, ", "), strings.Join(activityNames, ", "), finalScore)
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
