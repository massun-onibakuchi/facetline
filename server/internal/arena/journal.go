package arena

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/conduct"
	"github.com/massun-onibakuchi/facetline/server/internal/table"
)

// A journal is the file of one game in progress, one line per change, from which a restarted arena
// takes the game up again. A line is written before anyone learns of the change. It is one write to
// the page cache, which survives the process though not the host; only a planned stop waits for the
// disk. A line holds all that one event caused, so a torn last line loses an event as a whole.
//
// The files hold the order of the decks: nobody but the arena may read them.
type journal struct {
	path string
	file *os.File
	line []byte
}

// opening is the first line: the table as it was formed.
type opening struct {
	GameID    int64              `json:"game_id"`
	Ladder    string             `json:"ladder"`
	Mode      string             `json:"mode"`
	Ruleset   string             `json:"ruleset"`
	Control   engine.TimeControl `json:"time_control"`
	Setup     json.RawMessage    `json:"setup"`
	Seats     []sitter           `json:"seats"`
	Band      int                `json:"band"`
	StartedAt time.Time          `json:"started_at"`
}

// sitter is who sits in a seat.
type sitter struct {
	Bot     int64         `json:"bot"`
	Name    string        `json:"name"`
	Owner   int64         `json:"owner"`
	House   bool          `json:"house,omitempty"`
	Options table.Options `json:"options"`
}

// entry is a further line.
type entry struct {
	Decisions    []engine.Decision    `json:"decisions,omitempty"`
	Eliminations []engine.Elimination `json:"eliminations,omitempty"`
	Penalties    []penalty            `json:"penalties,omitempty"`
	Reports      []report             `json:"reports,omitempty"`
	Violation    *int                 `json:"violation,omitempty"` // seat
	SpentMS      *uint32              `json:"spent_ms,omitempty"`  // on the open decision when the arena stopped
	At           time.Time            `json:"at"`
}

// penalty is what an elimination cost a bot.
type penalty struct {
	Bot int64 `json:"bot"`
	conduct.Penalty
}

type report struct {
	Decision uint32          `json:"decision"`
	Seat     uint8           `json:"seat"`
	Report   json.RawMessage `json:"report"`
}

func (o *opening) file(dir string) string {
	return filepath.Join(dir, strconv.FormatInt(o.GameID, 10)+".journal")
}

func createJournal(dir string, o *opening) (*journal, error) {
	file, err := os.OpenFile(o.file(dir), os.O_WRONLY|os.O_CREATE|os.O_EXCL|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	j := &journal{path: file.Name(), file: file}
	if err := j.write(o); err != nil {
		j.remove()
		return nil, err
	}
	return j, nil
}

// write appends a line: its length and checksum in hexadecimal, a space, and JSON.
func (j *journal) write(v any) error {
	text, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var head [8]byte
	binary.BigEndian.PutUint32(head[:4], uint32(len(text)))
	binary.BigEndian.PutUint32(head[4:], crc32.ChecksumIEEE(text))
	j.line = hex.AppendEncode(j.line[:0], head[:])
	j.line = append(j.line, ' ')
	j.line = append(j.line, text...)
	j.line = append(j.line, '\n')
	_, err = j.file.Write(j.line)
	return err
}

// sync waits until the file is on the disk, and closes it.
func (j *journal) sync() error { return errors.Join(j.file.Sync(), j.file.Close()) }

func (j *journal) remove() {
	j.file.Close()
	if err := os.Remove(j.path); err != nil {
		slog.Error("journal left behind", "path", j.path, "error", err)
	}
}

const headSize = 17

// nextLine splits the first whole line off data.
func nextLine(data []byte) (text, rest []byte, ok bool) {
	if len(data) < headSize {
		return nil, nil, false
	}
	var head [8]byte
	if _, err := hex.Decode(head[:], data[:headSize-1]); err != nil {
		return nil, nil, false
	}
	length := int(binary.BigEndian.Uint32(head[:4]))
	if length < 0 || len(data) < headSize+length+1 || data[headSize+length] != '\n' {
		return nil, nil, false
	}
	text = data[headSize : headSize+length]
	return text, data[headSize+length+1:], crc32.ChecksumIEEE(text) == binary.BigEndian.Uint32(head[4:])
}

// saved is a game read back from its journal.
type saved struct {
	journal     *journal
	opening     opening
	record      engine.Record
	penalties   []penalty
	reports     []report
	violations  []int
	reportBytes []int
	spentMS     uint32
	lastAt      time.Time
	dropped     map[uint8]time.Time // when each eliminated seat left
}

// readJournals reads every game in dir. A journal that cannot be read is set aside, not deleted.
func readJournals(dir string) ([]*saved, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var games []*saved
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".journal") {
			continue
		}
		path := filepath.Join(dir, f.Name())
		game, err := readJournal(path)
		if err != nil {
			slog.Error("journal unreadable, set aside", "path", path, "error", err)
			if err := os.Rename(path, path+".unreadable"); err != nil {
				return nil, err
			}
			continue
		}
		games = append(games, game)
	}
	slices.SortFunc(games, func(a, b *saved) int { return int(a.opening.GameID - b.opening.GameID) })
	return games, nil
}

func readJournal(path string) (*saved, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text, rest, ok := nextLine(data)
	if !ok {
		return nil, errors.New("no first line")
	}
	s := &saved{dropped: map[uint8]time.Time{}}
	if err := json.Unmarshal(text, &s.opening); err != nil {
		return nil, err
	}
	s.record = engine.Record{Ruleset: s.opening.Ruleset, Control: s.opening.Control}
	if err := json.Unmarshal(s.opening.Setup, &s.record.Setup); err != nil {
		return nil, err
	}
	seats := len(s.opening.Seats)
	s.violations, s.reportBytes, s.lastAt = make([]int, seats), make([]int, seats), s.opening.StartedAt
	for {
		text, after, ok := nextLine(rest)
		if !ok {
			break
		}
		rest = after
		var e entry
		if err := json.Unmarshal(text, &e); err != nil {
			return nil, err
		}
		s.record.Decisions = append(s.record.Decisions, e.Decisions...)
		s.record.Eliminations = append(s.record.Eliminations, e.Eliminations...)
		s.penalties = append(s.penalties, e.Penalties...)
		s.reports = append(s.reports, e.Reports...)
		for _, e2 := range e.Eliminations {
			s.dropped[e2.Seat] = e.At
		}
		for _, r := range e.Reports {
			if int(r.Seat) >= seats {
				return nil, fmt.Errorf("report of seat %d", r.Seat)
			}
			s.reportBytes[r.Seat] += len(r.Report)
		}
		if e.Violation != nil && *e.Violation < seats {
			s.violations[*e.Violation]++
		}
		if e.SpentMS != nil {
			s.spentMS = *e.SpentMS
		} else if len(e.Decisions) > 0 {
			s.spentMS = 0 // a new decision is open
		}
		s.lastAt = e.At
	}
	if len(rest) > 0 {
		// The process died while writing the last line. What it says happened to nobody.
		if err := os.Truncate(path, int64(len(data)-len(rest))); err != nil {
			return nil, err
		}
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	s.journal = &journal{path: path, file: file}
	return s, nil
}

// reportsJSON is the GameReports file of api/openapi.yaml, or nil without reports.
func reportsJSON(gameID int64, reports []report) []byte {
	if len(reports) == 0 {
		return nil
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, `{"format":"facetline-reports-v1","game_id":%d,"reports":`, gameID)
	if err := json.NewEncoder(&b).Encode(reports); err != nil {
		panic("arena: " + err.Error()) // the reports were checked when they came in
	}
	b.Truncate(b.Len() - 1)
	b.WriteByte('}')
	return b.Bytes()
}
