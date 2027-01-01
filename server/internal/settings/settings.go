// Package settings holds the numbers operators may change without a release: matchmaking, limits,
// rating constants, listing conditions and penalties. Their history is public (table
// settings_changes), except for detection thresholds.
package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/massun-onibakuchi/facetline/server/internal/rating"
)

// Band is how far apart two general bots may be rated once the first has waited long enough.
type Band struct {
	AfterS     int     `json:"after_s"`
	Difference float64 `json:"difference"`
}

// Settings are the values in force. The tag `lead` is the notice in days a change needs, and
// `secret` marks what is not published.
type Settings struct {
	// Matchmaking (PRD 7).
	MatchBands      []Band  `json:"match_bands" lead:"7"`
	MatchHouseAfter int     `json:"match_house_after_s" lead:"7"`
	MatchHouseReach float64 `json:"match_house_reach" lead:"7"`
	MatchPairCap    int     `json:"match_pair_cap_per_day" lead:"7"`
	MatchAssurance  int     `json:"match_assurance_games" lead:"7"`
	ReadyCheckMS    int     `json:"ready_check_ms" lead:"7"`

	// Play (PRD 6.3, 10.1).
	DisconnectGraceMS int `json:"disconnect_grace_ms" lead:"7"`
	Violations        int `json:"violations" lead:"7"`
	AccountAgeDays    int `json:"account_age_days" lead:"7"`

	// Capacity.
	GamesMax             int `json:"games_max"`
	PracticeMax          int `json:"practice_max"`
	PracticePerAccount   int `json:"practice_per_account"`
	PracticePerHour      int `json:"practice_per_hour"`
	RankedPerDay         int `json:"ranked_per_day" lead:"7"`
	ConnectionsMax       int `json:"connections_max"`
	ConnectionsPerIP     int `json:"connections_per_ip"`
	CalibrationPerDay    int `json:"calibration_per_day"`
	StreamsMax           int `json:"streams_max"`
	StreamsPerIP         int `json:"streams_per_ip"`
	OutageMinOwners      int `json:"outage_min_owners"`
	OutageMaxS           int `json:"outage_max_s"`
	BotsPerLadder        int `json:"bots_per_ladder"`
	BotsCreatedPer30Days int `json:"bots_created_per_30_days"`

	// Ratings (PRD 8, appendix B).
	Quick             rating.QuickConstants    `json:"rating_quick" lead:"7"`
	Official          rating.OfficialConstants `json:"rating_official" lead:"7"`
	Listing           rating.ListingConditions `json:"rating_listing" lead:"7"`
	QuickFinalityDays int                      `json:"quick_finality_days" lead:"7"`

	// Candidates for staff (PRD 10.2).
	Detection Detection `json:"detection" secret:"true"`
}

// Detection holds the scores from which jobs raises a flag. The defaults are public with this source: an
// arena in operation sets its own.
type Detection struct {
	PairZ         float64 `json:"pair_z"`
	PairGames     int     `json:"pair_games"`
	HouseZ        float64 `json:"house_z"`
	SwingPoints   float64 `json:"swing_points"`
	SwingErrors   float64 `json:"swing_errors"`
	SharedIPDays  int     `json:"shared_ip_days"`
	Revalidations int     `json:"revalidations_per_30_days"`
	CoplayZ       float64 `json:"coplay_z"`
}

// Default returns the initial values.
func Default() Settings {
	return Settings{
		MatchBands:      []Band{{0, 100}, {10, 200}, {20, 400}},
		MatchHouseAfter: 20,
		MatchHouseReach: 400,
		MatchPairCap:    30,
		MatchAssurance:  10,
		ReadyCheckMS:    3000,

		DisconnectGraceMS: 30_000,
		Violations:        3,
		AccountAgeDays:    30,

		GamesMax:             300,
		PracticeMax:          30,
		PracticePerAccount:   3,
		PracticePerHour:      30,
		RankedPerDay:         300,
		ConnectionsMax:       1000,
		ConnectionsPerIP:     32,
		CalibrationPerDay:    480,
		StreamsMax:           3000,
		StreamsPerIP:         10,
		OutageMinOwners:      3,
		OutageMaxS:           120,
		BotsPerLadder:        5,
		BotsCreatedPer30Days: 5,

		Quick:             rating.DefaultQuick,
		Official:          rating.DefaultOfficial,
		Listing:           rating.DefaultListing,
		QuickFinalityDays: 30,

		Detection: Detection{
			PairZ: 4, PairGames: 20, HouseZ: 4, SwingPoints: 200, SwingErrors: 4, SharedIPDays: 3, Revalidations: 5, CoplayZ: 4,
		},
	}
}

// ReadyCheck and the like are the durations the numbers stand for.
func (s *Settings) ReadyCheck() time.Duration {
	return time.Duration(s.ReadyCheckMS) * time.Millisecond
}
func (s *Settings) DisconnectGrace() time.Duration {
	return time.Duration(s.DisconnectGraceMS) * time.Millisecond
}
func (s *Settings) OutageMax() time.Duration { return time.Duration(s.OutageMaxS) * time.Second }

// Key describes one setting.
type Key struct {
	Name   string
	Lead   time.Duration // notice a change needs
	Secret bool
	index  int
}

// Keys lists the settings in the order of the struct.
var Keys = func() (keys []Key) {
	t := reflect.TypeFor[Settings]()
	for i := range t.NumField() {
		f := t.Field(i)
		var days int
		fmt.Sscan(f.Tag.Get("lead"), &days)
		keys = append(keys, Key{f.Tag.Get("json"), time.Duration(days) * 24 * time.Hour, f.Tag.Get("secret") == "true", i})
	}
	return keys
}()

// Lookup finds a setting by name.
func Lookup(name string) (Key, bool) {
	for _, k := range Keys {
		if k.Name == name {
			return k, true
		}
	}
	return Key{}, false
}

// Value returns a setting's value as JSON.
func (s *Settings) Value(k Key) json.RawMessage {
	text, err := json.Marshal(reflect.ValueOf(s).Elem().Field(k.index).Interface())
	if err != nil {
		panic(err) // the fields are plain data
	}
	return text
}

// Set replaces a setting's value by one given as JSON, which has to be of the setting's type and
// name no unknown members.
func (s *Settings) Set(k Key, value json.RawMessage) error {
	field := reflect.ValueOf(s).Elem().Field(k.index)
	fresh := reflect.New(field.Type())
	if bands, ok := field.Interface().([]Band); ok {
		fresh.Elem().Set(reflect.ValueOf(slices.Clone(bands))) // decoding a slice can reuse its elements
	} else {
		fresh.Elem().Set(field)
	}
	if err := decode(k.Name, value, fresh.Interface()); err != nil {
		return err
	}
	field.Set(fresh.Elem())
	return nil
}

func decode(name string, value json.RawMessage, into any) error {
	if err := strictUnmarshal(value, into); err != nil {
		return fmt.Errorf("setting %s: %w", name, err)
	}
	if !usable(into) {
		return fmt.Errorf("setting %s: a number is out of range, or a list empty or unsorted", name)
	}
	return nil
}

// usable tells whether a value is one the code can compute with. Whether it is wise is for the
// operator to judge.
func usable(value any) bool {
	switch v := value.(type) {
	case *int:
		return *v >= 0
	case *float64:
		return *v >= 0
	case *[]Band:
		return len(*v) > 0 && slices.IsSortedFunc(*v, func(a, b Band) int { return a.AfterS - b.AfterS })
	case *rating.QuickConstants:
		return v.Sigma0 > 0 && v.Provisional > 0 && v.Tau >= 0 && v.Nu >= 0 && v.IdleDays >= 0 && v.HouseFloor >= 0 && v.Kappa > 0 && v.Kappa < 1
	case *rating.OfficialConstants:
		return v.WindowDays > 0 && v.WindowDays <= 64 && v.DailyDrift > 0 && v.Prior > 0 && v.Bootstrap > 0
	}
	return true
}

// QuickHistory holds the quick rating's constants with the times they came into force, oldest first. A
// game is rated by those in force when it ended, whenever that is computed.
type QuickHistory []struct {
	from      time.Time
	constants rating.QuickConstants
}

// At returns the constants in force at a time.
func (h QuickHistory) At(t time.Time) *rating.QuickConstants {
	for i := len(h) - 1; i > 0; i-- {
		if !h[i].from.After(t) {
			return &h[i].constants
		}
	}
	return &h[0].constants
}

// LoadQuick returns the history of the quick rating's constants, changes to come included.
func LoadQuick(ctx context.Context, db Querier) (QuickHistory, error) {
	h := make(QuickHistory, 1, 4)
	h[0].constants = rating.DefaultQuick
	const name = "rating_quick"
	rows, err := db.Query(ctx, `SELECT value, effective_at FROM settings_changes WHERE key = $1 ORDER BY effective_at`, name)
	if err != nil {
		return nil, err
	}
	var value json.RawMessage
	var from time.Time
	_, err = pgx.ForEachRow(rows, []any{&value, &from}, func() error {
		constants := h[0].constants
		if err := decode(name, value, &constants); err != nil {
			return err
		}
		h = append(h, QuickHistory{{from, constants}}...)
		return nil
	})
	return h, err
}

// Querier is a connection, a pool or a transaction.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Load returns the settings in force at the given time.
func Load(ctx context.Context, db Querier, at time.Time) (Settings, error) {
	s := Default()
	rows, err := db.Query(ctx, `
		SELECT DISTINCT ON (key) key, value FROM settings_changes
		WHERE effective_at <= $1 ORDER BY key, effective_at DESC`, at)
	if err != nil {
		return s, err
	}
	var name string
	var value json.RawMessage
	_, err = pgx.ForEachRow(rows, []any{&name, &value}, func() error {
		if k, ok := Lookup(name); ok {
			return s.Set(k, value)
		}
		return nil // a setting of a newer version
	})
	return s, err
}
