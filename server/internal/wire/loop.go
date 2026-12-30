// Package wire is the bot protocol as bytes: the JSON and binary forms of
// api/bot-protocol.schema.yaml and api/bot-wire.layout.yaml.
package wire

import (
	"encoding/binary"
	"errors"
	"slices"
	"strconv"

	"github.com/massun-onibakuchi/facetline/engine"
)

// Form is the encoding of the playing loop, which a bot chooses per game.
type Form uint8

const (
	JSON Form = iota
	Binary
)

// Position is the body of a request, or of an update if Kind is PhaseOver.
type Position struct {
	GameID      int64
	Decision    uint32
	Kind        engine.Phase
	Observation engine.Observation
	// Events are given as the referee keeps them; the encoders hide what Observation.Viewer may not
	// see.
	Events     []engine.Event
	ClocksMS   [engine.MaxSeats]uint32
	TimeLeftMS uint32
	Legal      []engine.Move // nil if the bot asked not to get them
}

// Ack answers an act.
type Ack struct {
	GameID        int64
	Decision      uint32
	Status        engine.Status
	ElapsedMS     uint32
	TimeLeftMS    uint32
	Violations    uint8
	ReportDropped bool
}

var statusNames = [...]string{
	engine.Malformed: "malformed", engine.IllegalMove: "illegal_move", engine.StaleDecision: "stale_decision",
	engine.NotYourTurn: "not_your_turn", engine.TimedOut: "timed_out", engine.GameOver: "game_over",
}

// AppendPosition appends a request or an update.
func AppendPosition(b []byte, form Form, p *Position) []byte {
	if form == Binary {
		return appendPositionBinary(b, p)
	}
	return appendPositionJSON(b, p)
}

// AppendAck appends an ack.
func AppendAck(b []byte, form Form, a *Ack) []byte {
	if form == Binary {
		b = appendHeader(b, typeAck, 0, headerSize+verdictSize, a.Decision, a.GameID)
		b = append(b, uint8(a.Status), a.Violations, flag(a.ReportDropped), 0)
		b = binary.LittleEndian.AppendUint32(b, a.ElapsedMS)
		b = binary.LittleEndian.AppendUint32(b, a.TimeLeftMS)
		return append(b, 0, 0, 0, 0)
	}
	b = append(b, `{"type":"ack","game_id":`...)
	b = strconv.AppendInt(b, a.GameID, 10)
	b = append(b, `,"decision":`...)
	b = strconv.AppendUint(b, uint64(a.Decision), 10)
	if a.Status == engine.Accepted {
		b = append(b, `,"accepted":true,"elapsed_ms":`...)
		b = strconv.AppendUint(b, uint64(a.ElapsedMS), 10)
	} else {
		b = append(b, `,"accepted":false,"error":"`...)
		b = append(b, statusNames[a.Status]...)
		b = append(b, '"')
	}
	b = append(b, `,"time_left_ms":`...)
	b = strconv.AppendUint(b, uint64(a.TimeLeftMS), 10)
	b = append(b, `,"violations":`...)
	b = strconv.AppendUint(b, uint64(a.Violations), 10)
	if a.ReportDropped {
		b = append(b, `,"report_dropped":true`...)
	}
	return append(b, '}')
}

func appendPositionJSON(b []byte, p *Position) []byte {
	if p.Kind == engine.PhaseOver {
		b = append(b, `{"type":"update","game_id":`...)
	} else {
		b = append(b, `{"type":"request","game_id":`...)
	}
	b = strconv.AppendInt(b, p.GameID, 10)
	b = append(b, `,"decision":`...)
	b = strconv.AppendUint(b, uint64(p.Decision), 10)
	if p.Kind != engine.PhaseOver {
		b = append(b, `,"kind":"`...)
		b = append(b, p.Kind.String()...)
		b = append(b, '"')
	}
	b = append(b, `,"observation":`...)
	b = p.Observation.AppendJSON(b)
	b = append(b, `,"events":[`...)
	for i := range p.Events {
		if i > 0 {
			b = append(b, ',')
		}
		e := p.Events[i].For(p.Observation.Viewer)
		b = e.AppendJSON(b)
	}
	b = append(b, `],"clocks_ms":[`...)
	for seat := range p.Observation.Seats {
		if seat > 0 {
			b = append(b, ',')
		}
		b = strconv.AppendUint(b, uint64(p.ClocksMS[seat]), 10)
	}
	b = append(b, ']')
	if p.Kind != engine.PhaseOver {
		b = append(b, `,"time_left_ms":`...)
		b = strconv.AppendUint(b, uint64(p.TimeLeftMS), 10)
	}
	if len(p.Legal) > 0 {
		b = append(b, `,"legal":[`...)
		for i, m := range p.Legal {
			if i > 0 {
				b = append(b, ',')
			}
			b = m.AppendJSON(b)
		}
		b = append(b, ']')
	}
	return append(b, '}')
}

// Binary layout.
const (
	typeRequest = 1
	typeUpdate  = 2
	typeAck     = 3
	typeAct     = 4

	headerSize   = 16
	positionSize = 32 + engine.ObservationSize
	verdictSize  = 16

	flagReport = 1 // act: a JSON report follows the move
)

func flag(set bool) uint8 {
	if set {
		return 1
	}
	return 0
}

func appendHeader(b []byte, kind, flags uint8, length int, decision uint32, game int64) []byte {
	b = append(b, kind, flags)
	b = binary.LittleEndian.AppendUint16(b, uint16(length))
	b = binary.LittleEndian.AppendUint32(b, decision)
	return binary.LittleEndian.AppendUint64(b, uint64(game))
}

func appendPositionBinary(b []byte, p *Position) []byte {
	kind := uint8(typeRequest)
	if p.Kind == engine.PhaseOver {
		kind = typeUpdate
	}
	length := headerSize + positionSize + len(p.Events)*engine.EventSize + len(p.Legal)*engine.MoveSize
	b = appendHeader(b, kind, 0, length, p.Decision, p.GameID)
	b = append(b, uint8(p.Kind), 0)
	b = binary.LittleEndian.AppendUint16(b, uint16(len(p.Events)))
	b = binary.LittleEndian.AppendUint16(b, uint16(len(p.Legal)))
	b = append(b, 0, 0)
	b = binary.LittleEndian.AppendUint32(b, p.TimeLeftMS)
	b = append(b, 0, 0, 0, 0)
	for _, ms := range p.ClocksMS {
		b = binary.LittleEndian.AppendUint32(b, ms)
	}
	b = p.Observation.AppendBinary(b)
	for i := range p.Events {
		e := p.Events[i].For(p.Observation.Viewer)
		b = e.AppendBinary(b)
	}
	for _, m := range p.Legal {
		b = m.AppendBinary(b)
	}
	return b
}

var errFrame = errors.New("wire: malformed binary message")

// ServerMessage is one binary message as a bot reads it: exactly one of its fields is set.
type ServerMessage struct {
	Position *Position
	Ack      *Ack
}

// DecodeServer reads the binary message at the start of frame into m, whose Position and Ack it
// reuses, and returns the rest. A type it does not know leaves both nil.
func DecodeServer(frame []byte, m *ServerMessage, position *Position, ack *Ack) (rest []byte, err error) {
	*m = ServerMessage{}
	kind, _, body, rest, err := splitHeader(frame)
	if err != nil {
		return nil, err
	}
	decision := binary.LittleEndian.Uint32(frame[4:])
	game := int64(binary.LittleEndian.Uint64(frame[8:]))
	switch kind {
	case typeRequest, typeUpdate:
		if len(body) < positionSize {
			return nil, errFrame
		}
		events, legal := int(binary.LittleEndian.Uint16(body[2:])), int(binary.LittleEndian.Uint16(body[4:]))
		if len(body) != positionSize+events*engine.EventSize+legal*engine.MoveSize {
			return nil, errFrame
		}
		p := position
		p.GameID, p.Decision, p.Kind = game, decision, engine.Phase(body[0])
		p.TimeLeftMS = binary.LittleEndian.Uint32(body[8:])
		for seat := range p.ClocksMS {
			p.ClocksMS[seat] = binary.LittleEndian.Uint32(body[16+4*seat:])
		}
		if err := p.Observation.UnmarshalBinary(body[32:positionSize]); err != nil {
			return nil, err
		}
		tail := body[positionSize:]
		p.Events = slices.Grow(p.Events[:0], events)[:events]
		for i := range p.Events {
			if err := p.Events[i].UnmarshalBinary(tail[:engine.EventSize]); err != nil {
				p.Events = p.Events[:i]
				return nil, err
			}
			tail = tail[engine.EventSize:]
		}
		p.Legal = slices.Grow(p.Legal[:0], legal)[:legal]
		for i := range p.Legal {
			if err := p.Legal[i].UnmarshalBinary(tail[:engine.MoveSize]); err != nil {
				p.Legal = p.Legal[:i]
				return nil, err
			}
			tail = tail[engine.MoveSize:]
		}
		m.Position = p
	case typeAck:
		if len(body) != verdictSize || body[0] > uint8(engine.GameOver) {
			return nil, errFrame
		}
		*ack = Ack{
			GameID: game, Decision: decision, Status: engine.Status(body[0]), Violations: body[1], ReportDropped: body[2] != 0,
			ElapsedMS: binary.LittleEndian.Uint32(body[4:]), TimeLeftMS: binary.LittleEndian.Uint32(body[8:]),
		}
		m.Ack = ack
	}
	return rest, nil
}

// splitHeader checks a message's header and separates its body from the rest of the frame.
func splitHeader(frame []byte) (kind, flags uint8, body, rest []byte, err error) {
	if len(frame) < headerSize {
		return 0, 0, nil, nil, errFrame
	}
	length := int(binary.LittleEndian.Uint16(frame[2:]))
	if length < headerSize || length%8 != 0 || length > len(frame) {
		return 0, 0, nil, nil, errFrame
	}
	return frame[0], frame[1], frame[headerSize:length], frame[length:], nil
}
