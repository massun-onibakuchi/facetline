package replay

import (
	"encoding/json"
	"time"
)

// Facts is the arena object of a published record. Local games supply only
// the game ID, mode, start time and seats.
type Facts struct {
	GameID        int64     `json:"game_id"`
	Ladder        string    `json:"ladder"`
	Mode          string    `json:"mode"`
	Seq           *int64    `json:"seq"`
	StartedAt     time.Time `json:"started_at"`
	FinishedAt    time.Time `json:"finished_at"`
	Seats         []Seat    `json:"seats"`
	StandinPolicy *string   `json:"standin_policy"`
}

type Seat struct {
	Bot int64 `json:"bot"`
}

// Reports keeps each bot's JSON opaque in the journal and during recovery.
// Only redaction needs to decode the fields inside a report.
type Reports[T any] struct {
	Format  string      `json:"format"`
	GameID  int64       `json:"game_id"`
	Reports []Report[T] `json:"reports"`
}

type Report[T any] struct {
	Decision uint32 `json:"decision"`
	Seat     uint8  `json:"seat"`
	Report   T      `json:"report"`
}

// ReportsJSON returns the GameReports file, or nil if no seat reported.
func ReportsJSON(gameID int64, reports []Report[json.RawMessage]) []byte {
	if len(reports) == 0 {
		return nil
	}
	text, err := json.Marshal(Reports[json.RawMessage]{Format: "facetline-reports-v1", GameID: gameID, Reports: reports})
	if err != nil {
		panic(err) // the reports were checked when they came in
	}
	return text
}
