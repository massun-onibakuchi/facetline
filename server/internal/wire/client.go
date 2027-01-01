package wire

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"unicode/utf8"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/internal/scan"
)

// Limits on what a bot may send.
const (
	MaxMessage    = 16 << 10
	MaxReport     = 4 << 10
	MaxGameReport = 64 << 10 // all reports of one seat in one game

	maxCandidates = 8
	maxNote       = 280

	// How far the chances of one seat may sum from 1: four of them rounded to two decimals.
	maxRounding = 0.02 + 1e-9
)

// Kind tells the messages a bot can send apart.
type Kind uint8

const (
	Unreadable Kind = iota // not a message; Act.GameID is set if at least that could be read
	Unknown                // well-formed, of a type to ignore
	KindReady
	KindReadyAck
	KindAct
)

// Act is a bot's answer to a request.
type Act struct {
	GameID    int64
	Decision  uint32
	Move      engine.Move
	Malformed bool // it has a game and a decision number, but no well-formed move
	// Report is the attached report as it was sent, not checked yet, or nil. It aliases the frame.
	Report []byte
}

// Ready asks for games.
type Ready struct {
	Practice bool
	Count    int
	Form     Form
	Updates  bool
	NoLegal  bool
}

// Incoming is one message from a bot.
type Incoming struct {
	Kind  Kind
	Act   Act
	Ready Ready
	Check string // of a ready_ack
}

// Frame iterates over the messages of one WebSocket frame.
type Frame struct {
	text   scan.Scanner
	bytes  []byte
	binary bool
	array  bool
	first  bool
	done   bool
}

// ReadFrame starts reading a frame: text, or binary if form is Binary.
func ReadFrame(form Form, data []byte) Frame {
	if form == Binary {
		return Frame{bytes: data, binary: true, done: len(data) == 0}
	}
	f := Frame{text: scan.New(data), bytes: data, first: true}
	f.array = f.text.Take('[')
	return f
}

// Next reads the next message into m and reports whether there was one. After an Unreadable message
// nothing more can be told from the frame.
func (f *Frame) Next(m *Incoming) bool {
	*m = Incoming{}
	if f.done {
		return false
	}
	if f.binary {
		f.nextBinary(m)
		return true
	}
	if !f.array && readAct(f.bytes, m) {
		f.done = true
		return true
	}
	if f.array {
		empty := f.first
		more, ok := f.text.More(']', &f.first)
		if !more {
			f.done = true
			// An array holds at least one message and ends the frame.
			return !ok || empty || !f.text.End()
		}
	}
	readText(&f.text, m)
	if m.Kind == Unreadable || !f.array && !f.text.End() {
		*m = Incoming{Act: Act{GameID: m.Act.GameID}}
	}
	f.done = !f.array || m.Kind == Unreadable
	return true
}

// readAct reads a lone act written the usual way: these members in this order, without white space
// between them or a report. It leaves everything else, faulty acts included, to readText.
func readAct(data []byte, m *Incoming) bool {
	data, ok := bytes.CutPrefix(data, []byte(`{"type":"act","game_id":`))
	if !ok {
		return false
	}
	s := scan.New(data)
	game, ok := s.Int()
	if !ok {
		return false
	}
	data, ok = bytes.CutPrefix(data[s.Pos():], []byte(`,"decision":`))
	if !ok {
		return false
	}
	s = scan.New(data)
	decision, ok := s.Int()
	if !ok || uint64(decision) > 1<<32-1 {
		return false
	}
	data, ok = bytes.CutPrefix(data[s.Pos():], []byte(`,"move":`))
	if !ok {
		return false
	}
	s = scan.New(data)
	move, ok := engine.ScanMove(&s)
	if !ok || !s.Take('}') || !s.End() {
		return false
	}
	m.Kind = KindAct
	m.Act = Act{GameID: game, Decision: uint32(decision), Move: move}
	return true
}

func (f *Frame) nextBinary(m *Incoming) {
	kind, flags, body, rest, err := splitHeader(f.bytes)
	if err != nil {
		f.done = true
		return
	}
	game := int64(binary.LittleEndian.Uint64(f.bytes[8:]))
	decision := binary.LittleEndian.Uint32(f.bytes[4:])
	f.bytes, f.done = rest, len(rest) == 0
	if kind != typeAct {
		m.Kind = Unknown
		return
	}
	m.Kind = KindAct
	m.Act = Act{GameID: game, Decision: decision}
	if len(body) < engine.MoveSize || m.Act.Move.UnmarshalBinary(body[:engine.MoveSize]) != nil {
		m.Act.Malformed = true
		return
	}
	if report := body[engine.MoveSize:]; flags&flagReport != 0 {
		m.Act.Report = bytes.TrimRight(report, "\x00")
	} else if len(report) > 0 {
		m.Act.Malformed = true
	}
}

// Members of the messages a bot sends, as bits.
const (
	memberType = 1 << iota
	memberGame
	memberDecision
	memberMove
	memberReport
	memberMode
	memberCheck
	memberCount
	memberWire
	memberUpdates
	memberLegal
)

// readText reads one message. Unknown members are ignored; known ones have to be of their type.
func readText(s *scan.Scanner, m *Incoming) {
	if !s.Take('{') {
		return
	}
	var kind Kind
	var move []byte
	var ranked bool
	ready := Ready{Count: 1}
	seen, bad := 0, 0
	for first := true; ; {
		more, ok := s.More('}', &first)
		if !ok {
			return
		}
		if !more {
			break
		}
		name, ok := s.Key()
		if !ok {
			return
		}
		at := *s
		member := 0
		switch string(name) {
		case "type":
			member = memberType
			var value []byte
			value, ok = s.Text()
			switch string(value) {
			case "act":
				kind = KindAct
			case "ready":
				kind = KindReady
			case "ready_ack":
				kind = KindReadyAck
			default:
				kind = Unknown
			}
		case "game_id":
			member = memberGame
			var id int64
			if id, ok = s.Int(); ok && seen&memberGame == 0 {
				m.Act.GameID = id
			}
		case "decision":
			member = memberDecision
			var n int64
			n, ok = s.Int()
			ok = ok && 0 <= n && n <= 1<<32-1
			m.Act.Decision = uint32(n)
		case "move":
			member = memberMove
			move, ok = s.Value()
		case "report":
			member = memberReport
			m.Act.Report, ok = s.Value()
		case "mode":
			member = memberMode
			var mode []byte
			mode, ok = s.Text()
			ready.Practice, ranked = string(mode) == "practice", string(mode) == "ranked"
		case "check":
			member = memberCheck
			var check []byte
			check, ok = s.Text()
			m.Check = string(check)
		case "count":
			member = memberCount
			var n int64
			n, ok = s.Int()
			ok = ok && 1 <= n && n <= 1<<15
			ready.Count = int(n)
		case "wire":
			member = memberWire
			var wire []byte
			wire, ok = s.Text()
			if string(wire) == "binary" {
				ready.Form = Binary
			} else if string(wire) != "json" {
				ok = false
			}
		case "updates":
			member = memberUpdates
			ready.Updates, ok = readBool(s)
		case "legal":
			member = memberLegal
			var legal bool
			legal, ok = readBool(s)
			ready.NoLegal = !legal
		default:
			if _, ok := s.Value(); !ok {
				return
			}
			continue
		}
		if !ok {
			// Of the wrong type: the text may still be sound JSON.
			*s = at
			if _, ok := s.Value(); !ok {
				return
			}
			bad |= member
		}
		if seen&member != 0 {
			bad |= member
		}
		seen |= member
	}
	seen &^= bad
	if seen&memberType == 0 {
		return
	}
	switch kind {
	case KindAct:
		if bad&memberGame != 0 {
			m.Act.GameID = 0
		}
		if seen&(memberGame|memberDecision) != memberGame|memberDecision {
			return
		}
		m.Kind = KindAct
		m.Act.Malformed = seen&memberMove == 0 || m.Act.Move.UnmarshalJSON(move) != nil
		if bad&memberReport != 0 {
			m.Act.Report = []byte("null") // two reports are no report
		}
	case KindReady:
		const options = memberCount | memberWire | memberUpdates | memberLegal
		if !ready.Practice && !ranked || bad&options != 0 {
			return
		}
		m.Kind, m.Ready = KindReady, ready
	case KindReadyAck:
		if seen&memberCheck == 0 {
			return
		}
		m.Kind = KindReadyAck
	default:
		m.Kind = Unknown
	}
}

func readBool(s *scan.Scanner) (value, ok bool) {
	text, ok := s.Value()
	return string(text) == "true", ok && (string(text) == "true" || string(text) == "false")
}

// AppendAct appends an act without a report, as Go bots send it.
func AppendAct(b []byte, form Form, game int64, decision uint32, m engine.Move) []byte {
	if form == Binary {
		return m.AppendBinary(appendHeader(b, typeAct, 0, headerSize+engine.MoveSize, decision, game))
	}
	b = append(b, `{"type":"act","game_id":`...)
	b = strconv.AppendInt(b, game, 10)
	b = append(b, `,"decision":`...)
	b = strconv.AppendUint(b, uint64(decision), 10)
	b = append(b, `,"move":`...)
	b = m.AppendJSON(b)
	return append(b, '}')
}

// report is the schema's Report.
type report struct {
	PlacementProbabilities [][]float64 `json:"placement_probabilities,omitempty"`
	Candidates             []candidate `json:"candidates,omitempty"`
	Nodes                  *uint64     `json:"nodes,omitempty"`
	Note                   string      `json:"note,omitempty"`
}

type candidate struct {
	Move   *engine.Move `json:"move"`
	Value  *float64     `json:"value,omitempty"`
	Visits *uint64      `json:"visits,omitempty"`
}

// CheckReport returns a report in the form it is kept and published in, or nil for anything the
// schema does not allow in a game with this many seats.
func CheckReport(raw []byte, seats int) []byte {
	if len(raw) > MaxReport || !utf8.Valid(raw) {
		return nil
	}
	if text := scan.New(raw); text.Peek() != '{' {
		return nil
	}
	var r report
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&r) != nil || decoder.More() {
		return nil
	}
	if r.PlacementProbabilities != nil && len(r.PlacementProbabilities) != seats || len(r.Candidates) > maxCandidates || utf8.RuneCountInString(r.Note) > maxNote ||
		slices.ContainsFunc(r.PlacementProbabilities, func(places []float64) bool { return !isDistribution(places, seats) }) ||
		slices.ContainsFunc(r.Candidates, func(c candidate) bool { return c.Move == nil }) {
		return nil
	}
	kept, err := json.Marshal(&r)
	if err != nil {
		return nil
	}
	return kept
}

// isDistribution says whether places holds a chance for each of n places, and they make a whole.
func isDistribution(places []float64, n int) bool {
	sum := 0.0
	for _, p := range places {
		if p < 0 || p > 1 {
			return false
		}
		sum += p
	}
	return len(places) == n && math.Abs(sum-1) <= maxRounding
}
