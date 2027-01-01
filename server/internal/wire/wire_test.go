package wire

import (
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/massun-onibakuchi/facetline/engine"
)

func positions(tb testing.TB, seats, count int) []Position {
	tb.Helper()
	rng := rand.New(rand.NewPCG(3, uint64(seats)))
	uniform := func(legal []engine.Move) engine.Move { return legal[rng.IntN(len(legal))] }
	var all []Position
	for len(all) < count {
		r, err := engine.NewReferee(engine.RulesetFor(seats), engine.TimeControl{InitialMS: 120_000, IncrementMS: 3000}, engine.Shuffle(seats, rng), uniform)
		if err != nil {
			tb.Fatal(err)
		}
		seen := make([]int, seats)
		for !r.Over() && len(all) < count {
			seat, decision, _ := r.Asked()
			p := Position{
				GameID: 860, Decision: decision, Kind: r.Phase(), ClocksMS: r.Remaining(0), TimeLeftMS: uint32(r.Left(0).Milliseconds()),
				Events: slices.Clone(r.Events()[seen[seat]:]), Legal: slices.Clone(r.Legal()),
			}
			seen[seat] = len(r.Events())
			r.Observe(seat, &p.Observation)
			all = append(all, p)
			r.Act(seat, decision, uniform(r.Legal()), 0)
		}
	}
	return all
}

// Both forms must say the same thing: what a bot reads from the binary form, written as JSON, is the
// JSON form.
func TestFormsAgree(t *testing.T) {
	for seats := 2; seats <= 4; seats++ {
		for _, p := range positions(t, seats, 600) {
			for _, kind := range []engine.Phase{p.Kind, engine.PhaseOver} {
				p := p
				if p.Kind = kind; kind == engine.PhaseOver {
					p.Legal, p.TimeLeftMS = nil, 0
				}
				text := AppendPosition(nil, JSON, &p)
				if !json.Valid(text) {
					t.Fatalf("invalid JSON: %s", text)
				}
				frame := AppendPosition(nil, Binary, &p)
				frame = AppendAck(frame, Binary, &Ack{GameID: 5, Decision: 9, Status: engine.IllegalMove, TimeLeftMS: 7, Violations: 2, ReportDropped: true})
				var m ServerMessage
				var position Position
				var ack Ack
				rest, err := DecodeServer(frame, &m, &position, &ack)
				if err != nil || m.Position == nil {
					t.Fatalf("decoding a position: %v", err)
				}
				if got := AppendPosition(nil, JSON, m.Position); !bytes.Equal(got, text) {
					t.Fatalf("binary says\n%s\nJSON says\n%s", got, text)
				}
				rest, err = DecodeServer(rest, &m, &position, &ack)
				if err != nil || m.Ack == nil || len(rest) != 0 {
					t.Fatalf("decoding an ack: %v", err)
				}
				if got := string(AppendAck(nil, JSON, m.Ack)); got != `{"type":"ack","game_id":5,"decision":9,"accepted":false,"error":"illegal_move","time_left_ms":7,"violations":2,"report_dropped":true}` {
					t.Fatalf("ack %s", got)
				}
			}
		}
	}
}

func read(form Form, frame string) []Incoming {
	var all []Incoming
	f := ReadFrame(form, []byte(frame))
	for m := (Incoming{}); f.Next(&m); {
		all = append(all, m)
	}
	return all
}

func TestReadText(t *testing.T) {
	take := engine.TakeMove([engine.Colors]int8{1, 1, 1})
	act := Incoming{Kind: KindAct, Act: Act{GameID: 860, Decision: 14, Move: take}}
	withReport := act
	withReport.Act.Report = []byte(`{"nodes": 5}`)
	malformed := Incoming{Kind: KindAct, Act: Act{GameID: 860, Decision: 14, Malformed: true}}
	lost := Incoming{Act: Act{GameID: 860}}
	const move = `"move":{"take":[1,1,1,0,0,0]}`
	for text, want := range map[string][]Incoming{
		`{"type":"act","game_id":860,"decision":14,` + move + `}`:                                   {act},
		` { "decision" : 14 , ` + move + `, "x":[{"a":null}], "game_id":860, "type":"act" } `:       {act},
		`{"type":"act","game_id":860,"decision":14,` + move + `,"report":{"nodes": 5}}`:             {withReport},
		`{"ty\u0070e":"act","game_id":860,"decision":14.0,"move":{"t\u0061ke":[1,1,1,0,0,0]}}`:      {act},
		`{"type":"act","game_id":860,"decision":14,` + move + `,"x":[1,]}`:                          {lost},
		`{"type":"act","game_id":860,"decision":14,` + move + `,"decisio\u006e":14}`:                {lost},
		`[{"type":"act","game_id":860,"decision":14,` + move + `},{"type":"future","a":1}]`:         {act, {Kind: Unknown}},
		`{"type":"act","game_id":860,"decision":14,"move":{"take":[1,1,1]}}`:                        {malformed},
		`{"type":"act","game_id":860,"decision":14}`:                                                {malformed},
		`{"type":"act","game_id":860,"decision":14,` + move + `,` + move + `}`:                      {malformed},
		`{"type":"act","game_id":860,` + move + `}`:                                                 {lost},
		`{"type":"act","game_id":860,"decision":-1,` + move + `}`:                                   {lost},
		`{"type":"act","decision":14,` + move + `}`:                                                 {{}},
		`{"type":"act","game_id":860,"decision":14,` + move + `} x`:                                 {lost},
		`{"type":"act","game_id":860,"decision":14,` + move:                                         {lost},
		`{"type":"ready","mode":"ranked"}`:                                                          {{Kind: KindReady, Ready: Ready{Count: 1}}},
		`{"type":"ready","mode":"practice","count":4,"wire":"binary","updates":true,"legal":false}`: {{Kind: KindReady, Ready: Ready{Practice: true, Count: 4, Form: Binary, Updates: true, NoLegal: true}}},
		`{"type":"ready","mode":"casual"}`:                                                          {{}},
		`{"type":"ready","mode":"ranked","wire":"morse"}`:                                           {{}},
		`{"type":"ready","mode":"ranked","count":0}`:                                                {{}},
		`{"type":"ready_ack","check":"c-\u0037"}`:                                                   {{Kind: KindReadyAck, Check: "c-7"}},
		`{"type":"ready_ack"}`: {{}},
		`[]`:                   {{}},
		`[{"type":"later"}`:    {{Kind: Unknown}, {}},
		`[{"type":"later"},]`:  {{Kind: Unknown}, {}},
		``:                     {{}},
		`7`:                    {{}},
		strings.Repeat(`{"a":`, 100) + `1` + strings.Repeat(`}`, 100): {{}},
	} {
		if got := read(JSON, text); !reflect.DeepEqual(got, want) {
			t.Errorf("%s\n got %+v\nwant %+v", text, got, want)
		}
	}
}

func TestReadBinary(t *testing.T) {
	m := engine.ReserveDeckMove(2)
	frame := AppendAct(nil, Binary, 860, 14, m)
	two := AppendAct(slices.Clone(frame), Binary, 861, 3, m)
	want := []Incoming{{Kind: KindAct, Act: Act{GameID: 860, Decision: 14, Move: m}}, {Kind: KindAct, Act: Act{GameID: 861, Decision: 3, Move: m}}}
	if got := read(Binary, string(two)); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
	if got := read(JSON, string(AppendAct(nil, JSON, 860, 14, m))); !reflect.DeepEqual(got, want[:1]) {
		t.Fatalf("got %+v", got)
	}
	report := slices.Clone(frame)
	report[1], report[2] = flagReport, 48
	report = append(report, "{\"nodes\":5}\x00\x00\x00\x00\x00"...)
	if got := read(Binary, string(report)); len(got) != 1 || string(got[0].Act.Report) != `{"nodes":5}` {
		t.Fatalf("got %+v", got)
	}
	for name, damage := range map[string]func([]byte) []byte{
		"short":    func(b []byte) []byte { return b[:20] },
		"length 0": func(b []byte) []byte { b[2] = 0; return b },
		"long":     func(b []byte) []byte { b[2] = 40; return b },
	} {
		if got := read(Binary, string(damage(slices.Clone(frame)))); !reflect.DeepEqual(got, []Incoming{{}}) {
			t.Errorf("%s: got %+v", name, got)
		}
	}
	bad := slices.Clone(frame)
	bad[17] = 9
	if got := read(Binary, string(bad)); len(got) != 1 || !got[0].Act.Malformed || got[0].Act.GameID != 860 {
		t.Errorf("a bad move: %+v", got)
	}
}

func TestCheckReport(t *testing.T) {
	for raw, want := range map[string]string{
		`{ "placement_probabilities": [[0.38, 0.62], [0.62, 0.38]], "nodes": 512, "note": "a <b>" }`: `{"placement_probabilities":[[0.38,0.62],[0.62,0.38]],"nodes":512,"note":"a \u003cb\u003e"}`,
		`{"candidates":[{"move":{"reserve_deck":2},"value":-0.5,"visits":3}]}`:                       `{"candidates":[{"move":{"reserve_deck":2},"value":-0.5,"visits":3}]}`,
		`{"placement_probabilities":[[0.38,0.6],[0.62,0.38]]}`:                                       `{"placement_probabilities":[[0.38,0.6],[0.62,0.38]]}`, // rounding
		`{"placement_probabilities":[[0.38,0.5],[0.62,0.38]]}`:                                       "",
		`{"placement_probabilities":[[1.2,-0.2],[0,1]]}`:                                             "",
		`{"placement_probabilities":[[0.38,0.62]]}`:                                                  "",
		`{"placement_probabilities":[[1],[1]]}`:                                                      "",
		`{"placement_probabilities":[[1,0,0],[0,1,0],[0,0,1]]}`:                                      "",
		`{"candidates":[{"value":1}]}`:                                                               "",
		`{"candidates":[{"move":{"take":[1]}}]}`:                                                     "",
		`{"nodes":-1}`:                                                                               "",
		`{"extra":1}`:                                                                                "",
		`null`:                                                                                       "",
		`{"nodes":1} {}`:                                                                             "",
		`{"note":"` + strings.Repeat("あ", 281) + `"}`:                                                "",
	} {
		if got := string(CheckReport([]byte(raw), 2)); got != want {
			t.Errorf("%s: got %q, want %q", raw, got, want)
		}
	}
}

// Whatever arrives, the reader must end, and what it accepts must mean the same when sent again.
func FuzzReadFrame(f *testing.F) {
	f.Add([]byte(`{"type":"act","game_id":860,"decision":14,"move":{"buy":2,"pay":[0,0,1,0,2,1],"noble":4},"report":{"nodes":1}}`), false)
	f.Add([]byte(`[{"type":"ready","mode":"ranked","count":2},{"type":"ready_ack","check":"c"}]`), false)
	f.Add(AppendAct(nil, Binary, 860, 14, engine.ReserveMove(3)), true)
	f.Fuzz(func(t *testing.T, data []byte, isBinary bool) {
		form := JSON
		if isBinary {
			form = Binary
		}
		frame := ReadFrame(form, data)
		var m Incoming
		// Of an array, the messages before a fault stand; a lone message is all or nothing.
		for n := 0; frame.Next(&m); n++ {
			if n > len(data)+1 {
				t.Fatal("the reader does not end")
			}
			if form == JSON && m.Kind != Unreadable && !json.Valid(data) && bytes.TrimLeft(data, " \t\r\n")[0] != '[' {
				t.Fatalf("read a message from invalid JSON %q", data)
			}
			if m.Kind == KindAct && !m.Act.Malformed {
				for _, again := range []Form{JSON, Binary} {
					got := read(again, string(AppendAct(nil, again, m.Act.GameID, m.Act.Decision, m.Act.Move)))
					if len(got) != 1 || got[0].Act.Move != m.Act.Move || got[0].Act.GameID != m.Act.GameID || got[0].Act.Decision != m.Act.Decision {
						t.Fatalf("%+v became %+v", m.Act, got)
					}
				}
			}
		}
	})
}

func BenchmarkCodec(b *testing.B) {
	all := positions(b, 4, 512)
	for _, c := range []struct {
		name  string
		form  Form
		legal bool
	}{{"json", JSON, true}, {"json-nolegal", JSON, false}, {"binary", Binary, true}, {"binary-nolegal", Binary, false}} {
		requests := slices.Clone(all)
		if !c.legal {
			for i := range requests {
				requests[i].Legal = nil
			}
		}
		b.Run("encode-request/"+c.name, func(b *testing.B) {
			buf := make([]byte, 0, 1<<16)
			total, i := 0, 0
			b.ReportAllocs()
			for b.Loop() {
				buf = AppendPosition(buf[:0], c.form, &requests[i%len(requests)])
				total += len(buf)
				i++
			}
			b.ReportMetric(float64(total)/float64(i), "bytes/msg")
		})
	}
	for name, form := range map[string]Form{"json": JSON, "binary": Binary} {
		b.Run("decode-act/"+name, func(b *testing.B) {
			var frames [][]byte
			for i := range all {
				frames = append(frames, AppendAct(nil, form, all[i].GameID, all[i].Decision, all[i].Legal[len(all[i].Legal)-1]))
			}
			var m Incoming
			i := 0
			b.ReportAllocs()
			for b.Loop() {
				f := ReadFrame(form, frames[i%len(frames)])
				if !f.Next(&m) || m.Kind != KindAct || m.Act.Malformed {
					b.Fatal("unread")
				}
				i++
			}
		})
	}
	b.Run("decode-request/binary", func(b *testing.B) {
		var frames [][]byte
		for i := range all {
			frames = append(frames, AppendPosition(nil, Binary, &all[i]))
		}
		var m ServerMessage
		var p Position
		var a Ack
		i := 0
		b.ReportAllocs()
		for b.Loop() {
			if _, err := DecodeServer(frames[i%len(frames)], &m, &p, &a); err != nil {
				b.Fatal(err)
			}
			i++
		}
	})
}
