### 10/05/2026
- Created the structure of my database
- Added in the selected SA countries
- Added in the selected tags

### 03/06
- created the algorithm structs. These are the structs that can be used to generate scores and create logic
- model structs. Directly reflect the database and the columns it holds
- loader: will connect the two together so that once the model structs are fed the raw database, they will be able to feed this information into the algorithm structs.
- loader: create maps that will allow us to filter through what each country, destination and activity holds. whether this is the destinations held by country, tags and activities held by a destination or tags held by an activity


### 08/09
- Refreshed myself on the project and current progress, adapting to university project and scope
- Continued research on maps to build functions in my loader to turn into computable data within the algorithm package (scoring mechanism)


### 12/09
- Built two functions in the loader
	- Tag map (`BuildTagNameMap`) to map the tag ID to their real name, ready to compare by string in the scoring mechanisms
	- Destination Tag maps (`BuildTagsByDestination`) to pair every destination to its tags. As there can be multiple tags to one destination, we append the Tags by Destination map instead of using assignment

- And corresponding tests using the test package with hardcoded examples. 
	- Here we place hardcoded tag values, calls the functions and checks it matches the test values.


### 13/09
- Completed `BuildTagsByActivity`: As activities have the same capabilities as destinations, where one activity can have multiple tags, we replicate the structure of `BuildTagNameMap`.
- Completed `BuildActivitiesByDestination`, we map this final structure directly to an algorithm ready structure, using destinations ID to correctly put those activities to the destination.
	- We look through the `model.Activity` struct and correctly map the require values of `algorithm.Activity` to those of the databases and the map of strings (the real activities) to that of the database's ID.
- Completed `BuildDestinations`, we map this destinations structure directly to the algo ready destinations.
	- Similar to `BuildActivitiesByDestination` is done here where we map to algorithm structs, but here we do not require a map because `models.Destinations` holds all the required fields for `algorithms.Destinations`
		- Plus add in ready-made maps for tags and activities so the tags and activities that directly hold that destination can then be added to the destination correctly


### 14/09 
- Having to call all the functions every time we want to load a destination can be a long task. Putting them into a load function can ensure they all run in the correct order and only one function needs to be called - creating `LoadDestinations`
- Build `TestLoadDestinations` to query if this functionality operates as expected

### 03/11
- Piloting in Colombia and limiting focus to more destinations across Colombia
- Added regions as a category to ensure a specific region is covered to account for the land layout across Columbia with mountain regions, coffee farms etc...
- LLM free-text used in user search to personalise the trip further - Anything you can't miss? box to add any must-see locations to the itinerary

### 06/12
- Begining UML considerations: use case diagrams, reqs
- Additional technical requirements decisions such as starting location, trip duration limits, transport legs and conditions

### 09/12
- Adding replacement destinations to the scope - when a user removes a destination, nearby destinations can be offered as replacements
- Ability to save the route via URL or browsers local storage? Leaving sign ins out of scope
- Regions removed again as the lon and lats will be used to determine locations, leaving regions out of scope as we will only have a fixed number of destinations

### 14/12
- Use-case diagram and reqs drafts
- Editing current loader tests and data.go to focus on Colombian destinations and activities

## 17/12 
- Front-end react and ts added
- building test in main - load destinations, add 'user' input
TODO: scoring algorithm

## 19/12
- creating scoring functions - comparing user input with the destinations tags, activity tags, days to pace, budget to cost level and tests
- funcs for ranking destinations and storing their scores

## 20/12
- transport leg implementation, mapping database to algo ready structs - including database additions and changes to cost level
- func for days per destination suggestion
