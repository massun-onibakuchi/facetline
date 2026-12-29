// Package names decides which names bots may have and when two are the same.
package names

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// Key folds what looks or sounds the same into one text: width, case and compatibility forms. It is
// for comparing and searching, not for showing.
func Key(s string) string { return cases.Fold().String(norm.NFKC.String(s)) }

// ErrBot says what a bot's name has to be.
var ErrBot = errors.New("a name has 3 to 24 letters, digits, spaces or . _ - and starts and ends with a letter or digit")

// Bot checks a bot's name and returns it in the form to store, with its key.
func Bot(s string) (name, key string, err error) {
	name = norm.NFC.String(s)
	if n := utf8.RuneCountInString(name); n < 3 || n > 24 {
		return "", "", ErrBot
	}
	plain := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsNumber(r) }
	marks := 0
	for i, r := range name {
		last := i+utf8.RuneLen(r) == len(name)
		switch {
		case unicode.IsMark(r):
			// Stacked marks spill over the lines around them.
			if marks++; i == 0 || marks > 2 {
				return "", "", ErrBot
			}
			continue
		case plain(r):
		case i > 0 && !last && strings.ContainsRune(" ._-", r) && name[i-1] != ' ':
		default:
			return "", "", ErrBot
		}
		marks = 0
	}
	return name, Key(name), nil
}
