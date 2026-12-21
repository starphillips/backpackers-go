package models

type Countries struct {
	Name      string
	CountryID int
	IsActive  bool
}

type Destinations struct {
	Name          string
	DestinationID int // only reference other structs when creating instances of it i.e. Countries.CountryID
	CountryID     int
	Latitude      float64
	Longitude     float64
	MinDays       int
	MaxDays       int
	Description   string
	CostLevel     int
}

type Tag struct {
	Name  string
	TagID int
}

type DestinationTag struct {
	DestinationID int
	TagID         int
}

type ActivityTag struct {
	ActivityID int
	TagID      int
}

type Activity struct {
	Name          string
	ActivityID    int
	DestinationID int
	Description   string
	PriceAverage  float64
}

type TransportLeg struct {
	ID              int
	FromDestination int
	ToDestination   int
	Mode            string
	TypicalTime     float64
	CostLevel       int
}

// Database structs mirror tables.
// Database structs represent raw data
