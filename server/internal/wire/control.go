package wire

import (
	"encoding/json"
	"time"

	"github.com/massun-onibakuchi/facetline/engine"
)

// Protocol names the version of the protocol, and Path is where a server speaks it.
const (
	Protocol = "facetline-bot-v1"
	Path     = "/v1/bot"
)

// Close codes of the protocol, beyond the standard 1012 for a restarting arena.
const (
	CloseReplaced = 4001 // a newer connection took over
	CloseLimit    = 4002 // too large or too many messages
	CloseRevoked  = 4003 // token revoked, bot retired or account banned for good
)

// The messages outside the playing loop. They are few per game and only have a JSON form.
type (
	Hello struct {
		Type        string             `json:"type"`
		Protocol    string             `json:"protocol"`
		ServerTime  time.Time          `json:"server_time"`
		Bot         HelloBot           `json:"bot"`
		Ruleset     Ruleset            `json:"ruleset"`
		Colors      []string           `json:"colors"`
		TimeControl engine.TimeControl `json:"time_control"`
		Limits      Limits             `json:"limits"`
		GameIDs     []int64            `json:"game_ids"`
	}
	HelloBot struct {
		ID         int64      `json:"id"`
		Name       string     `json:"name"`
		Ladder     string     `json:"ladder"`
		Status     string     `json:"status"`
		QueueAfter *time.Time `json:"queue_after"`
	}
	Ruleset struct {
		ID                  string  `json:"id"`
		Seats               int     `json:"seats"`
		ActionContract      string  `json:"action_contract"`
		ObservationContract string  `json:"observation_contract"`
		RecordContract      string  `json:"record_contract"`
		TurnCap             int     `json:"turn_cap"`
		Catalog             Catalog `json:"catalog"`
	}
	Catalog struct {
		SHA256 string `json:"sha256"`
		URL    string `json:"url"`
	}
	Limits struct {
		ConcurrentGames   int `json:"concurrent_games"`
		MessageBytes      int `json:"message_bytes"`
		MessagesPerSecond int `json:"messages_per_second"`
		ReadyCheckMS      int `json:"ready_check_ms"`
		DisconnectGraceMS int `json:"disconnect_grace_ms"`
		Violations        int `json:"violations"`
		ReportBytes       int `json:"report_bytes"`
		ReportGameBytes   int `json:"report_game_bytes"`
		RankedGamesPerDay int `json:"ranked_games_per_day"`
	}
	ReadyCheck struct {
		Type            string `json:"type"`
		Check           string `json:"check"`
		RespondWithinMS int    `json:"respond_within_ms"`
	}
	GameStart struct {
		Type        string              `json:"type"`
		GameID      int64               `json:"game_id"`
		Mode        string              `json:"mode"`
		Seat        uint8               `json:"seat"`
		Seats       int                 `json:"seats"`
		Ruleset     string              `json:"ruleset"`
		TimeControl engine.TimeControl  `json:"time_control"`
		Resumed     bool                `json:"resumed"`
		Observation *engine.Observation `json:"observation"`
		Opponents   []string            `json:"opponents,omitempty"`
	}
	Eliminated struct {
		Type       string        `json:"type"`
		GameID     int64         `json:"game_id"`
		Seat       uint8         `json:"seat"`
		Reason     engine.Reason `json:"reason"`
		Decision   uint32        `json:"decision"`
		QueueAfter *time.Time    `json:"queue_after"`
	}
	GameEnd struct {
		Type   string          `json:"type"`
		GameID int64           `json:"game_id"`
		Result json.RawMessage `json:"result"`
		Seats  []EndSeat       `json:"seats"`
		URLs   EndURLs         `json:"urls"`
	}
	EndSeat struct {
		Seat  int       `json:"seat"`
		Bot   EndBot    `json:"bot"`
		Owner EndOwner  `json:"owner"`
		Quick *EndQuick `json:"quick,omitempty"`
	}
	EndBot struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	EndOwner struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
	}
	EndQuick struct {
		Before float64 `json:"before"`
		After  float64 `json:"after"`
	}
	EndURLs struct {
		Game   string `json:"game"`
		Record string `json:"record"`
	}
	Notice struct {
		Type    string     `json:"type"`
		Code    string     `json:"code"`
		Reason  string     `json:"reason,omitempty"`
		Message string     `json:"message"`
		Until   *time.Time `json:"until,omitempty"`
		Status  string     `json:"status,omitempty"`
	}
)

// Contracts describes the engine's ruleset for a number of seats.
func Contracts(seats int, catalogURL string) Ruleset {
	rules := engine.RulesetFor(seats)
	return Ruleset{
		ID: rules.ID, Seats: seats, TurnCap: rules.TurnCap,
		ActionContract: engine.ActionContract, ObservationContract: engine.ObservationContract, RecordContract: engine.RecordContract,
		Catalog: Catalog{SHA256: engine.CatalogSHA256, URL: catalogURL},
	}
}

// Encode returns the JSON form of one of the messages above.
func Encode(message any) []byte {
	b, err := json.Marshal(message)
	if err != nil {
		panic("wire: " + err.Error()) // the message types hold nothing that can fail
	}
	return b
}
