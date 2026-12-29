package rating

// OfficialConstants are the constants of the official estimate.
type OfficialConstants struct {
	WindowDays int     `json:"window_days"`
	DailyDrift float64 `json:"daily_drift"` // standard deviation of a general bot's change per day
	Prior      float64 `json:"prior"`       // standard deviation of the weak prior around Origin
	Bootstrap  int     `json:"bootstrap"`   // resamples behind the intervals
}

// DefaultOfficial holds the initial constants.
var DefaultOfficial = OfficialConstants{WindowDays: 14, DailyDrift: 40, Prior: 350, Bootstrap: 1000}

// ListingConditions decide who is ranked (PRD [RAT-5]).
type ListingConditions struct {
	Games         int     `json:"games"`          // in the window
	RecentGames   int     `json:"recent_games"`   // in the last seven days
	HouseGames    int     `json:"house_games"`    // with a house bot at the table
	GeneralGames  int     `json:"general_games"`  // with another owner's general bot at the table
	GeneralOwners int     `json:"general_owners"` // different owners among those, if the ladder has them
	HouseZ        float64 `json:"house_z"`        // results against house bots below which staff decide
	HouseCap      float64 `json:"house_cap"`      // greatest win rate the consistency check expects
}

// DefaultListing holds the initial conditions.
var DefaultListing = ListingConditions{
	Games: 100, RecentGames: 10, HouseGames: 10, GeneralGames: 20, GeneralOwners: 2, HouseZ: -4, HouseCap: 0.75,
}
