# Use Cases and Functional Requirements

## Overview

The User Guide has 12 use cases and 40 functional requirements. Each use case (UC-xx) describes what an actor wants to achieve and the steps of the interaction. Each functional requirement (FR-xx) is a single testable "the system shall…" statement derived from those steps.

The two lists are kept separate and linked by the Source UC column in the requirements table, because some FRs serve more than one use case. FR numbering is flat, so IDs stay stable when use cases are added or reordered. Priorities use MoSCoW: Must, Should, Could, Won't (this release).

The use cases match the use case diagram (use-case.drawio) and the screen designs in UI design decisions.

## Use case summary

| ID | Use case                 | Primary actor  | Secondary actor | Relationship              |
|--------|------------------------------|--------------------|---------------------|-------------------------------|
| UC-01  | Plan a trip                  | User               |                     | Includes UC-02                |
| UC-02  | Generate route               | System (via UC-01) |                     | Included by UC-01             |
| UC-03  | Add must-see stop            | User               |                     | Extends UC-01, includes UC-04 |
| UC-04  | Match keyword to destination | System (via UC-03) | LLM API             | Included by UC-03             |
| UC-05  | View route on map            | User               |                     |                               |
| UC-06  | View stop profile            | User               |                     |                               |
| UC-07  | Adjust stay length           | User               |                     |                               |
| UC-08  | Remove or swap stop          | User               |                     |                               |
| UC-09  | Share route link             | User               |                     |                               |
| UC-10  | Manage destinations          | Admin              |                     |                               |
| UC-11  | Manage tags                  | Admin              |                     |                               |
| UC-12  | Manage transport legs        | Admin              |                     |                               |

## Trip planning

### UC-01 Plan a trip

- **Actor:** User
- **Goal:** Get a suggested Colombia route that fits their time, budget, pace and interests.
- **Preconditions:** At least one country is active and has destinations.
- **Trigger:** User opens the Plan a trip page.

**Main flow**

1. System shows the trip filters, each with short helper text.
2. User sets trip length using a quick pick (1 week, 2 weeks, 3 weeks, 1 month) or the -/+ stepper.
3. User chooses a budget: Low, Medium or High.
4. User chooses a pace: Fast, Balanced or Slow.
5. User selects one or more interests (Hiking, Watersports, Adrenaline, Culture, Food, Nightlife, Nature, Beach).
6. User optionally sets where they fly into and out of; the default is "Not sure yet".
7. User submits.
8. System generates a route (includes UC-02) and opens My route (UC-05).

**Alternative flows**

- 6a. User enters a must-see place: UC-03 extends this use case.
- 7a. No interest selected: system shows an inline message and does not submit.
- 8a. User later changes any filter: system rebuilds the whole route from scratch.

**Postcondition:** A route is shown and its filters are stored in the page URL.

**Derived FRs:** FR-01 to FR-07

### UC-02 Generate route

- **Actor:** System (included by UC-01)
- **Goal:** Turn the user's filters into an ordered list of stops with days and transport legs.
- **Preconditions:** Valid filters received from UC-01.

**Main flow**

1. System scores every destination in the active country on interest match, budget fit and time needed.
2. System sets the start city: the chosen arrival city, or Bogótá as default if unknown.
3. System adds highest scoring destinations near the current stop until the trip length is used up.
4. System gives each stop a stay length between its minimum and maximum days, closer to the minimum for Fast pace and the maximum for Slow.
5. System orders the stops so the route ends near the departure city.
6. System picks a transport mode for each leg (bus, plane or boat), flying when the bus journey is too long.
7. System returns the route.

**Alternative flows**

- 1a. A must-see destination exists (UC-03): it is always included.
- 1b. The URL holds removed stops: those destinations are excluded.
- 3a. No destinations match the filters: system returns a message suggesting which filter to relax.

**Postcondition:** A route of stops, stay lengths and legs is returned to the client.

**Derived FRs:** FR-08 to FR-16

### UC-03 Add must-see stop

- **Actor:** User
- **Goal:** Make sure one specific place is in the route.
- **Preconditions:** User is on the Plan a trip page.
- **Extension point:** UC-01, before submit.

**Main flow**

1. User types a place or landmark into "Anything you can't miss?".
2. User submits the trip filters.
3. System matches the text to a destination (includes UC-04).
4. System always includes that destination in the generated route.
5. System highlights it on the map and in the stop list as "Your must-see".

**Alternative flows**

- 3a. No destination matches: system builds the route without it and tells the User it could not find the place.

**Postcondition:** The route contains the must-see stop, marked as such.

**Derived FRs:** FR-17 to FR-19

### UC-04 Match keyword to destination

- **Actor:** System (included by UC-03)
- **Secondary actor:** LLM API
- **Goal:** Map free text, such as "Lost City trek", to a destination ID in the database.

**Main flow**

1. System sends the text and the list of active destination names to the LLM API.
2. LLM API returns the best matching destination ID, or none.
3. System checks the ID exists in the database.
4. System passes the destination ID to UC-02.

**Alternative flows**

- 2a. LLM API times out or errors: system returns no match and UC-03 alternative 3a applies.
- 3a. Returned ID is not a real destination: treated as no match.

**Postcondition:** A valid destination ID, or no match, is returned.

**Derived FRs:** FR-20, FR-21

## Viewing the route

### UC-05 View route on map

- **Actor:** User
- **Goal:** See where the route goes and how to get between stops.
- **Preconditions:** A route exists, from UC-01 or from a shared link.

**Main flow**

1. System shows an interactive map with a numbered pin for each stop in route order.
2. System draws each leg by transport mode: bus as a solid green line, plane as a dashed blue line, boat as a dotted brown line, with a legend.
3. System lists the stops in order with their stay length and the leg between them (for example "Bus, about 7 h").
4. Each stop shows "why it's here" chips, such as Hiking or Fits budget.
5. If the start city was chosen by the system, the page explains why.

**Alternative flows**

- 1a. The map tiles fail to load: the stop list is still shown.

**Postcondition:** User can see the full route.

**Derived FRs:** FR-22 to FR-25

### UC-06 View stop profile

- **Actor:** User
- **Goal:** Learn what a stop is like before committing to it.
- **Preconditions:** A route is shown (UC-05).

**Main flow**

1. User clicks a stop in the list or a pin on the map.
2. System opens the destination profile card.
3. Card shows minimum days, maximum days, cost level (£, ££ or £££), a short description, the region and "You're staying X days".
4. User closes the card.

**Postcondition:** Route is unchanged.

**Derived FRs:** FR-26, FR-27

## Editing and sharing

### UC-07 Adjust stay length

- **Actor:** User
- **Goal:** Spend more or fewer days at a stop than suggested.
- **Preconditions:** A route is shown (UC-05).

**Main flow**

1. User presses − or + on a stop.
2. System updates that stop's days immediately, without rerunning the algorithm.
3. System updates the running total, for example "23 / 21 days".
4. System saves the change to the URL and local storage.

**Alternative flows**

- 3a. Total exceeds trip length: system shows a non-blocking heads-up.
- 3b. Total is under trip length: system shows "X days spare, add them or rebuild".
- 2a. New stay is outside the stop's recommended minimum–maximum: system shows a warning on that stop.

**Postcondition:** Route shows the new stay lengths.

**Derived FRs:** FR-28 to FR-30

### UC-08 Remove or swap stop

- **Actor:** User
- **Goal:** Drop a stop they don't want, or replace it with a similar one.
- **Preconditions:** A route is shown (UC-05).

**Main flow (remove)**

1. User presses × on a stop.
2. System removes the stop and reconnects the legs either side of it.
3. System shows a "Removed X · Undo" message and lowers the day total.
4. System adds the stop to the excluded list in the URL, so a rebuild does not bring it back.

**Main flow (swap)**

1. User presses Swap on a stop.
2. System shows 2–3 of the next-best scoring destinations nearby that are not already in the route.
3. User picks one.
4. System replaces the stop and reconnects the legs.

**Alternative flows**

- Remove 3a. User presses Undo: system restores the stop and its legs.
- Swap 1a. The stop is the must-see: Swap is not available.
- Swap 2a. No alternatives found: system says so and keeps the stop.
- Remove 2a. No stored leg exists for the new pair: system estimates the leg from distance.

**Postcondition:** Route reflects the removal or swap.

**Derived FRs:** FR-31 to FR-34

### UC-09 Share route link

- **Actor:** User
- **Goal:** Come back to the route later or send it to a travel partner, without an account.
- **Preconditions:** A route is shown (UC-05).

**Main flow**

1. System keeps the filters and edited route in the page URL as IDs (stops with days, must-see, excluded stops).
2. User copies the URL and shares it.
3. Someone opens the link.
4. System rebuilds exactly the same route from the URL.

**Alternative flows**

- 3a. User returns on the same browser without the link: system restores the last route from local storage.
- 4a. URL is invalid or refers to deleted destinations: system drops those stops and tells the user.

**Postcondition:** The same route is shown on another visit or device.

**Derived FRs:** FR-35, FR-36

## Admin

The admin use cases keep the travel data correct and let a new country be added without code changes. They share one flow, so they are described together.

### UC-10 Manage destinations

- **Actor:** Admin
- **Goal:** Add, edit or deactivate destinations and their activities.
- **Preconditions:** Admin has access to the admin tools.

**Main flow**

1. Admin selects a country and views its destinations.
2. Admin adds or edits a destination: name, region, coordinates, minimum and maximum days, cost level (1–3), description.
3. Admin adds or edits the destination's activities and average prices.
4. System validates the data (for example minimum days not above maximum days, coordinates in range) and saves it.
5. Admin sets a country to active when its data is complete.

**Alternative flows**

- 4a. Validation fails: system shows which field is wrong and does not save.

**Postcondition:** New data is used by the next route generated.

**Derived FRs:** FR-37, FR-38

### UC-11 Manage tags

- **Actor:** Admin
- **Goal:** Keep the interest tags that drive scoring up to date.

**Main flow**

1. Admin views the tag list.
2. Admin adds a tag or renames one; tag names must be unique.
3. Admin assigns tags to destinations and activities.
4. System saves the links.

**Alternative flows**

- 2a. Tag name already exists: system rejects it.

**Postcondition:** Tags appear as interest options and affect scoring.

**Derived FRs:** FR-39

### UC-12 Manage transport legs

- **Actor:** Admin
- **Goal:** Record how travellers get between destinations.

**Main flow**

1. Admin selects a pair of destinations.
2. Admin enters the transport mode (bus, plane or boat), typical journey hours and cost level.
3. System validates and saves the leg.

**Alternative flows**

- 3a. A leg for the same pair and mode already exists: system updates it instead of adding a duplicate.

**Postcondition:** Route generation uses the new leg.

**Derived FRs:** FR-40

## Functional requirements

All 40 requirements trace to at least one use case. The Must set is the core flow from filters to a route on the map, plus the data it depends on.

| ID | Requirement                                                                                                                                                              | Source UC | Priority (MoSCoW) |
|--------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|---------------|-----------------------|
| FR-01  | The system shall let the user set a trip length with quick picks (1 week, 2 weeks, 3 weeks, 1 month) or a -/+ stepper, between 5 days and 60 days.                           | UC-01         | Must                  |
| FR-02  | The system shall let the user choose one budget level: Low, Medium, High.                                                                                                    | UC-01         | Must                  |
| FR-03  | The system shall let the user choose one pace: Fast, Balanced or Slow.                                                                                                       | UC-01         | Must                  |
| FR-04  | The system shall let the user select one or more interests from the stored tag list.                                                                                         | UC-01, UC-11  | Must                  |
| FR-05  | The system shall let the user optionally choose arrival and departure cities, defaulting to "Not sure yet".                                                                  | UC-01         | Should                |
| FR-06  | The system shall show short helper text for each filter.                                                                                                                     | UC-01         | Should                |
| FR-07  | The system shall block submission without at least one interest and show an error message.                                                                                   | UC-01         | Must                  |
| FR-08  | The system shall score each destination in the active country on interest match, budget fit and time needed.                                                                 | UC-02, UC-08  | Must                  |
| FR-09  | The system shall select stops so the total stay length fits the chosen trip length.                                                                                          | UC-02         | Must                  |
| FR-10  | The system shall set each stop's stay between its minimum and maximum days, nearer the minimum for Fast pace and the maximum for Slow.                                       | UC-02         | Must                  |
| FR-11  | The system shall order stops from the start city so the route ends near the departure city.                                                                                  | UC-02         | Must                  |
| FR-12  | The system shall use Bogotá as the start city when the arrival city is unknown.                                                                                              | UC-02, UC-05  | Should                |
| FR-13  | The system shall assign a transport mode to each leg from stored leg data, choosing plane when the bus journey is too long.                                                  | UC-02, UC-12  | Must                  |
| FR-14  | The system shall exclude destinations the user has removed when it regenerates a route.                                                                                      | UC-02, UC-08  | Should                |
| FR-15  | The system shall attach "why it's here" reasons to each stop, based on matched tags and budget fit.                                                                          | UC-02, UC-05  | Could                 |
| FR-16  | The system shall show a message suggesting which filter to relax when no route can be generated.                                                                             | UC-02         | Must                  |
| FR-17  | The system shall provide an optional free-text field "Anything you can't miss?".                                                                                             | UC-03         | Should                |
| FR-18  | The system shall always include a matched must-see destination in the generated route.                                                                                       | UC-02, UC-03  | Should                |
| FR-19  | The system shall highlight the must-see stop on the map and in the stop list.                                                                                                | UC-03, UC-05  | Should                |
| FR-20  | The system shall send the must-see text to the LLM API and accept only a returned destination ID that exists in the database.                                                | UC-04         | Should                |
| FR-21  | The system shall generate the route without a must-see, and tell the user, when no match is found or the LLM API fails.                                                      | UC-03, UC-04  | Should                |
| FR-22  | The system shall show the route on an interactive map with a numbered pin for each stop.                                                                                     | UC-05         | Must                  |
| FR-23  | The system shall draw each leg by transport mode using both line style and colour, with a key list.                                                                          | UC-05         | Should                |
| FR-24  | The system shall list the stops in order with their stay lengths and the transport mode and typical time between them.                                                       | UC-05         | Must                  |
| FR-25  | The system shall not display numeric destination scores to the user.                                                                                                         | UC-05         | Should                |
| FR-26  | The system shall open a destination profile card when the user clicks a stop or a map pin.                                                                                   | UC-06         | Must                  |
| FR-27  | The profile card shall show minimum days, maximum days, cost level (£ to £££), description, region and the days allocated.                                                   | UC-06         | Must                  |
| FR-28  | The system shall let the user change a stop's days with -/+ and update the route immediately, without regenerating it.                                                       | UC-07         | Should                |
| FR-29  | The system shall show a running day total, with a non-blocking warning when over the trip length and a spare-days message when under.                                        | UC-07         | Should                |
| FR-30  | The system shall warn the user when a stop's stay is outside its recommended minimum–maximum days.                                                                           | UC-07         | Could                 |
| FR-31  | The system shall let the user remove a stop and undo the removal.                                                                                                            | UC-08         | Should                |
| FR-32  | The system shall reconnect the legs after a stop is removed or swapped, estimating from distance when no stored leg exists.                                                  | UC-08         | Should                |
| FR-33  | The system shall offer 2-3 nearby next-best destinations not already in the route when the user swaps a stop.                                                                | UC-08         | Could                 |
| FR-34  | The system shall not allow the must-see stop to be swapped.                                                                                                                  | UC-08         | Could                 |
| FR-35  | The system shall store the filters and edited route in the URL, so opening the URL shows the same route.                                                                     | UC-09         | Should                |
| FR-36  | The system shall autosave the current route in the browser's local storage and restore it on return.                                                                         | UC-09         | Could                 |
| FR-37  | The system shall let an admin create, edit and deactivate destinations and activities, validating that minimum days do not exceed maximum days and coordinates are in range. | UC-10         | Must                  |
| FR-38  | The system shall only use destinations from countries marked active.                                                                                                         | UC-10, UC-02  | Must                  |
| FR-39  | The system shall let an admin add or rename tags, keeping names unique, and assign tags to destinations and activities.                                                      | UC-11         | Should                |
| FR-40  | The system shall let an admin add or update a transport leg (mode, typical hours, cost level) between two destinations, without duplicating a pair and mode.                 | UC-12         | Must                  |

## Non-Functional Requirements

These are derived from how well the system should perform

| ID | Requirement                     | Category        | Measure                                                                               | Related UC | Priority (MoSCoW) |
|--------|-------------------------------------|---------------------|-------------------------------------------------------------------------------------------|----------------|-----------------------|
| NFR-01 | Route generation responds quickly   | Performance         | 95% of requests under 10 seconds                                                          | UC-02          | Must                  |
| NFR-02 | Usable on mobile                    | Usability           | All screens work at 375px width                                                           | All            | Must                  |
| NFR-03 | Works without an account            | Usability / privacy | No personal data stored                                                                   | UC-09          | Must                  |
| NFR-04 | Degrades gracefully if the AI fails | Reliability         | Route still returned within 10 seconds if the LLM times out                               | UC-04          | Should                |
| NFR-05 | LLM cost kept low                   | Constraint          | One LLM call per route, only when must-see is filled                                      | UC-04          | Should                |
| NFR-06 | Accessible                          | Usability           | Colours used are user-friendly and also transport leg routes to have different line types | UC-05          | Should                |
| NFR-07 | Core logic tested                   | Maintainability     | At least 80% unit test coverage on the Go scoring package                                 | UC-02          | Should                |
