// Package scan reads small JSON messages in place, without allocating. It checks the syntax of all
// it passes over, so that a message is accepted or refused as a whole.
package scan

import (
	"encoding/json"
	"math"
	"strconv"
)

const maxDepth = 32

// Scanner reads one JSON text from its start. Every method skips leading white space and reports
// false when the text does not continue as asked; the scanner is then of no further use.
type Scanner struct {
	text []byte
	at   int
}

// New returns a scanner at the start of text.
func New(text []byte) Scanner { return Scanner{text: text} }

// Pos returns the offset of the next value or punctuation.
func (s *Scanner) Pos() int {
	s.space()
	return s.at
}

// End reports whether only white space is left.
func (s *Scanner) End() bool { return s.Pos() == len(s.text) }

func (s *Scanner) space() {
	for s.at < len(s.text) {
		switch s.text[s.at] {
		case ' ', '\t', '\n', '\r':
			s.at++
		default:
			return
		}
	}
}

// Peek returns the next byte that is not white space, or 0 at the end.
func (s *Scanner) Peek() byte {
	s.space()
	if s.at == len(s.text) {
		return 0
	}
	return s.text[s.at]
}

// Take consumes c if it comes next.
func (s *Scanner) Take(c byte) bool {
	if s.Peek() != c {
		return false
	}
	s.at++
	return true
}

// More steps through an object or array after its opening byte. It returns true when another
// element follows, consuming the comma before all but the first, and false after consuming end or
// on an error, which ok tells apart.
func (s *Scanner) More(end byte, first *bool) (more, ok bool) {
	if s.Take(end) {
		return false, true
	}
	if *first {
		*first = false
		return true, true
	}
	if !s.Take(',') || s.Peek() == end {
		return false, false
	}
	return true, true
}

// Key consumes a member name and its colon. The name aliases the text unless it has escapes.
func (s *Scanner) Key() (name []byte, ok bool) {
	if name, ok = s.Text(); !ok || !s.Take(':') {
		return nil, false
	}
	return name, true
}

// Text consumes a string. The result aliases the text unless the string has escapes.
func (s *Scanner) Text() (value []byte, ok bool) {
	start := s.Pos()
	escaped, ok := s.str()
	if !ok {
		return nil, false
	}
	if !escaped {
		return s.text[start+1 : s.at-1], true
	}
	var unquoted string
	if json.Unmarshal(s.text[start:s.at], &unquoted) != nil {
		return nil, false
	}
	return []byte(unquoted), true
}

func (s *Scanner) str() (escaped, ok bool) {
	if !s.Take('"') {
		return false, false
	}
	for s.at < len(s.text) {
		c := s.text[s.at]
		s.at++
		switch {
		case c == '"':
			return escaped, true
		case c < ' ':
			return false, false
		case c == '\\':
			escaped = true
			if s.at == len(s.text) {
				return false, false
			}
			c = s.text[s.at]
			s.at++
			switch c {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
			case 'u':
				for range 4 {
					if s.at == len(s.text) || !isHex(s.text[s.at]) {
						return false, false
					}
					s.at++
				}
			default:
				return false, false
			}
		}
	}
	return false, false
}

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

// Int consumes an integer. As in JSON Schema, a number with a zero fraction is one.
func (s *Scanner) Int() (value int64, ok bool) {
	start := s.Pos()
	// Most move components are a single digit followed by punctuation.
	if start+1 < len(s.text) && isDigit(s.text[start]) {
		switch s.text[start+1] {
		case ',', ']', '}':
			s.at++
			return int64(s.text[start] - '0'), true
		}
	}
	whole, ok := s.number()
	if !ok {
		return 0, false
	}
	digits := s.text[start:s.at]
	if !whole {
		f, err := strconv.ParseFloat(string(digits), 64)
		if err != nil || f != math.Trunc(f) || math.Abs(f) > 1<<53 {
			return 0, false
		}
		return int64(f), true
	}
	if len(digits) > 18 {
		value, err := strconv.ParseInt(string(digits), 10, 64)
		return value, err == nil
	}
	negative := digits[0] == '-'
	if negative {
		digits = digits[1:]
	}
	for _, c := range digits {
		value = value*10 + int64(c-'0')
	}
	if negative {
		value = -value
	}
	return value, true
}

// number consumes a number. whole is false if it has a fraction or an exponent.
func (s *Scanner) number() (whole, ok bool) {
	whole = true
	s.space()
	if s.at < len(s.text) && s.text[s.at] == '-' {
		s.at++
	}
	if s.at < len(s.text) && s.text[s.at] == '0' {
		s.at++
	} else if !s.digits() {
		return false, false
	}
	if s.at < len(s.text) && s.text[s.at] == '.' {
		whole = false
		s.at++
		if !s.digits() {
			return false, false
		}
	}
	if s.at < len(s.text) && s.text[s.at]|0x20 == 'e' {
		whole = false
		s.at++
		if s.at < len(s.text) && (s.text[s.at] == '+' || s.text[s.at] == '-') {
			s.at++
		}
		if !s.digits() {
			return false, false
		}
	}
	return whole, true
}

func (s *Scanner) digits() bool {
	start := s.at
	for s.at < len(s.text) && isDigit(s.text[s.at]) {
		s.at++
	}
	return s.at > start
}

// Value consumes any value and returns its text.
func (s *Scanner) Value() (text []byte, ok bool) {
	start := s.Pos()
	if !s.skip(0) {
		return nil, false
	}
	return s.text[start:s.at], true
}

func (s *Scanner) skip(depth int) bool {
	switch c := s.Peek(); {
	case c == '"':
		_, ok := s.str()
		return ok
	case c == '{', c == '[':
		if depth == maxDepth {
			return false
		}
		s.at++
		end := c + 2 // '}' and ']' follow their openings by two
		first := true
		for {
			more, ok := s.More(end, &first)
			if !more {
				return ok
			}
			if c == '{' {
				if _, ok := s.str(); !ok || !s.Take(':') {
					return false
				}
			}
			if !s.skip(depth + 1) {
				return false
			}
		}
	case c == 't':
		return s.word("true")
	case c == 'f':
		return s.word("false")
	case c == 'n':
		return s.word("null")
	default:
		_, ok := s.number()
		return ok
	}
}

func (s *Scanner) word(w string) bool {
	if len(s.text)-s.at < len(w) || string(s.text[s.at:s.at+len(w)]) != w {
		return false
	}
	s.at += len(w)
	return true
}
