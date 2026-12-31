// Package kleroterion implements the random selection procedure of RFC 3797,
// "Publicly Verifiable Nominations Committee (NomCom) Random Selection".
//
// The procedure picks people from a published list using numbers that
// nobody controls and anybody can check afterwards, such as lottery results:
// given the same list and the same numbers, everyone computes the same
// selection.
//
// A Lottery is made from the random sources and the published list. Draw
// gives the selection, Steps gives the working behind it, and
// WriteTranscript prints that working in the layout the RFC uses, so that
// anyone can check it.
//
// The RFC specifies MD5, which is the default. WithHash uses SHA-256 instead.
package kleroterion

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/big"
	"strings"
	"unicode"
)

// MaxPoolSize is the largest pool the procedure supports: the counter mixed
// into each hash is two bytes long.
const MaxPoolSize = 65535

var (
	// ErrInvalidSource reports a random source that holds no number, or
	// holds something that is not a plain decimal number. It also reports
	// that no sources were given.
	ErrInvalidSource = errors.New("kleroterion: invalid random source")
	// ErrInvalidPool reports a pool that cannot be drawn from: too large,
	// or with a blank or repeated name.
	ErrInvalidPool = errors.New("kleroterion: invalid pool")
	// ErrDrawSize reports a request for a negative number of names, or for
	// more names than are available.
	ErrDrawSize = errors.New("kleroterion: invalid draw size")
)

// Lottery is one use of the selection procedure: a published list of names
// and the key derived from the random sources. It does not change when
// drawn from, so every call gives the same answer.
type Lottery struct {
	names []string
	key   string
	settings
}

// settings are what the options of NewLottery set.
type settings struct {
	hash Hash
}

// Option is an optional setting of a Lottery, for NewLottery. A nil Option
// sets nothing.
type Option func(*settings)

// WithHash makes a Lottery use h in place of MD5.
func WithHash(h Hash) Option {
	return func(s *settings) { s.hash = h }
}

// NewLottery creates a Lottery over names, in the order published, keyed by
// sources. Each source is one source of randomness, given as the numbers it
// produced, for example "9319" or "2, 5, 12, 8, 10". Numbers are separated
// by spaces, commas or semicolons and may be in any order: RFC 3797 has them
// sorted before use. Words standing alone, as in "3 and 4", are ignored.
//
// Numbers are plain decimals such as "12", "0.5" or "3.25", of any length,
// and are used exactly as written apart from leading and trailing zeros.
// Anything else that contains a digit or a point, such as "-3", "1e9",
// "0x10" or "1.5.2", is refused with ErrInvalidSource, as is a source with
// no number in it. So are digits and numerals other than 0 to 9, such as a
// full-width "２" or "½": any character for which unicode.IsNumber is true.
// A selection is only verifiable if everyone derives the same key, so a
// typing mistake must not pass quietly.
//
// At least one source is needed, or the error is ErrInvalidSource: with none,
// anyone could work out the selection in advance.
//
// The pool may hold at most MaxPoolSize names, none blank and none repeated;
// otherwise the error is ErrInvalidPool.
//
// The hash is MD5, as the RFC specifies, unless WithHash gives another.
func NewLottery(sources []string, names []string, options ...Option) (*Lottery, error) {
	if len(sources) == 0 {
		return nil, fmt.Errorf("%w: no sources given", ErrInvalidSource)
	}
	key, err := format(sources)
	if err != nil {
		return nil, err
	}
	if len(names) > MaxPoolSize {
		return nil, fmt.Errorf("%w: %d names, more than the %d supported", ErrInvalidPool, len(names), MaxPoolSize)
	}
	seen := make(map[string]int, len(names))
	for i, name := range names {
		if strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("%w: name %d is blank", ErrInvalidPool, i+1)
		}
		if first, dup := seen[name]; dup {
			return nil, fmt.Errorf("%w: %q is listed twice, at %d and %d", ErrInvalidPool, name, first, i+1)
		}
		seen[name] = i + 1
	}
	lottery := &Lottery{names: append([]string(nil), names...), key: key}
	for _, option := range options {
		if option != nil {
			option(&lottery.settings)
		}
	}
	return lottery, nil
}

// Key returns the key string derived from the random sources, as in section
// 4 of the RFC: for example "9319./2.5.8.10.12./9.18.26.34.41.45./".
// Publishing it lets others confirm they read the sources the same way.
func (l *Lottery) Key() string {
	return l.key
}

// Hash returns the hash the Lottery uses. The key does not depend on it, so two
// people with the same key must also have the same hash to agree.
func (l *Lottery) Hash() Hash {
	return l.hash
}

// Size returns the number of names in the pool.
func (l *Lottery) Size() int {
	return len(l.names)
}

// Step is the working behind one selection.
type Step struct {
	// Index is the turn in the order of selection, counting from 1. A name
	// passed over uses up its turn.
	Index int
	// Hash is the hash value derived for this selection: 16 bytes for MD5,
	// 32 for SHA-256.
	Hash []byte
	// Remaining is how many names were still unselected: the divisor.
	Remaining int
	// Position is the selected name's place in the published list,
	// counting from 1.
	Position int
	// Name is the name selected.
	Name string
}

// Steps selects n names and returns the working for each, in order of
// selection. It returns ErrDrawSize if n is negative or larger than the pool.
func (l *Lottery) Steps(n int) ([]Step, error) {
	if n < 0 || n > len(l.names) {
		return nil, fmt.Errorf("%w: cannot select %d from a pool of %d", ErrDrawSize, n, len(l.names))
	}
	steps, _, err := l.walk(n, everyone)
	return steps, err
}

// everyone is the test of eligibility that passes nobody over.
func everyone(string) bool { return true }

// walk goes through the names in order of selection until n eligible ones
// have been found, or none are left. It returns the working for those, and
// for the ineligible names passed over on the way. Passing a name over
// changes nothing else: it uses up its turn like any other.
func (l *Lottery) walk(n int, eligible func(name string) bool) (selected, passedOver []Step, err error) {
	taken := make([]bool, len(l.names))
	selected = make([]Step, 0, n)
	for i, remaining := 0, len(l.names); len(selected) < n && remaining > 0; i, remaining = i+1, remaining-1 {
		sum := l.hash.sum(message(l.key, i))
		skip, err := modulo(uint16(remaining), sum)
		if err != nil {
			return nil, nil, err
		}
		// The selected name is the one at this offset among those left.
		for position, isTaken := range taken {
			if isTaken {
				continue
			}
			if skip == 0 {
				taken[position] = true
				step := Step{Index: i + 1, Hash: sum, Remaining: remaining, Position: position + 1, Name: l.names[position]}
				if eligible(step.Name) {
					selected = append(selected, step)
				} else {
					passedOver = append(passedOver, step)
				}
				break
			}
			skip--
		}
	}
	return selected, passedOver, nil
}

// Draw selects n names from the pool and returns them in order of selection.
// RFC 3797 selects in order so that the earlier choices stand if a later one
// turns out to be ineligible: a draw of five begins with the same names as a
// draw of three.
//
// It returns ErrDrawSize if n is negative or larger than the pool.
func (l *Lottery) Draw(n int) ([]string, error) {
	steps, err := l.Steps(n)
	if err != nil {
		return nil, err
	}
	names := make([]string, len(steps))
	for i, step := range steps {
		names[i] = step.Name
	}
	return names, nil
}

// DrawEligible selects the first n names, in order of selection, for which
// eligible returns true. It is the RFC's remedy for a selected person who
// turns out to be ineligible or declines: they are passed over and the next
// in the order is taken, without disturbing anyone already chosen.
//
// It returns the working for each name selected and, separately, for each
// name passed over on the way. Every Step is the one Steps gives for that
// turn, so in selected the Index skips the turns of those passed over.
//
// It returns ErrDrawSize if n is negative or fewer than n names are eligible.
func (l *Lottery) DrawEligible(n int, eligible func(name string) bool) (selected, passedOver []Step, err error) {
	if n < 0 || n > len(l.names) {
		return nil, nil, fmt.Errorf("%w: cannot select %d from a pool of %d", ErrDrawSize, n, len(l.names))
	}
	selected, passedOver, err = l.walk(n, eligible)
	if err != nil {
		return nil, nil, err
	}
	if len(selected) < n {
		return nil, nil, fmt.Errorf("%w: only %d of the %d names are eligible, and %d were wanted", ErrDrawSize, len(selected), len(l.names), n)
	}
	return selected, passedOver, nil
}

// WriteTranscript selects n names and writes the working in the layout of
// the RFC's own example: the key, then one line per selection with the hash,
// the divisor and the position selected, then the names. Anyone holding the
// published list and the sources can reproduce it.
func (l *Lottery) WriteTranscript(w io.Writer, n int) error {
	return l.WriteTranscriptEligible(w, n, everyone)
}

// WriteTranscriptEligible writes the working behind DrawEligible, in the
// layout of WriteTranscript. A name passed over keeps its line in the table,
// with the hash, divisor and position it would have had anyway, and is marked
// "passed over"; those names are listed after the names selected. If nobody
// is passed over, the output is that of WriteTranscript.
//
// It returns ErrDrawSize, and writes nothing, if n is negative or fewer than
// n names are eligible.
func (l *Lottery) WriteTranscriptEligible(w io.Writer, n int, eligible func(name string) bool) error {
	selected, passedOver, err := l.DrawEligible(n, eligible)
	if err != nil {
		return err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Key is:\n %s\n", l.key)
	b.WriteString(l.hash.tableHeading())
	row := func(s Step, mark string) {
		fmt.Fprintf(&b, "%2d  %X  %2d  -> %2d <-%s\n", s.Index, s.Hash, s.Remaining, s.Position, mark)
	}
	// The table has every turn in order. The last is always a selection.
	passed := passedOver
	for _, s := range selected {
		for len(passed) > 0 && passed[0].Index < s.Index {
			row(passed[0], "  passed over")
			passed = passed[1:]
		}
		row(s, "")
	}
	if len(selected) > 0 {
		b.WriteString("\nSelected, in order:\n")
		for i, s := range selected {
			fmt.Fprintf(&b, "%2d. %s (%d)\n", i+1, s.Name, s.Position)
		}
	}
	if len(passedOver) > 0 {
		b.WriteString("\nPassed over as ineligible:\n")
		for _, s := range passedOver {
			fmt.Fprintf(&b, " %s (%d)\n", s.Name, s.Position)
		}
	}
	_, err = io.WriteString(w, b.String())
	return err
}

// EntropyNeeded returns the number of bits of entropy it takes to select n
// names from a pool of p without favouring any outcome: the base-2 logarithm
// of the number of ways of choosing n from p, rounded up. Section 3.3 of the
// RFC explains why the random sources together should supply at least this
// much.
//
// The answer may exceed the size of the hash, such as 128 bits for MD5. That is not a limit on
// the selection: the whole key is hashed again for each name, so a draw can
// use more entropy than one hash holds.
//
// It returns ErrDrawSize if n is negative or larger than p.
func EntropyNeeded(n, p int) (int, error) {
	if n < 0 || n > p {
		return 0, fmt.Errorf("%w: cannot select %d from a pool of %d", ErrDrawSize, n, p)
	}
	ways := new(big.Int).Binomial(int64(p), int64(n))
	// The smallest b with 2^b >= ways.
	return new(big.Int).Sub(ways, big.NewInt(1)).BitLen(), nil
}

// decimal is a non-negative decimal number, kept as its digits so that no
// precision is lost however long it is. whole has no leading zeros (it is
// "0" for zero) and fraction has no trailing zeros.
type decimal struct {
	whole, fraction string
}

// parseDecimal reads a token such as "12", "0.50", ".5" or "5.".
func parseDecimal(token string) (decimal, bool) {
	whole, fraction, _ := strings.Cut(token, ".")
	if whole == "" && fraction == "" {
		return decimal{}, false
	}
	for _, r := range whole + fraction {
		if r < '0' || r > '9' {
			return decimal{}, false
		}
	}
	whole = strings.TrimLeft(whole, "0")
	if whole == "" {
		whole = "0"
	}
	return decimal{whole: whole, fraction: strings.TrimRight(fraction, "0")}, true
}

// less orders decimals by value.
func (d decimal) less(other decimal) bool {
	if len(d.whole) != len(other.whole) {
		return len(d.whole) < len(other.whole)
	}
	if d.whole != other.whole {
		return d.whole < other.whole
	}
	// Fractions compare digit by digit; a prefix is the smaller number.
	return d.fraction < other.fraction
}

// String formats the number as the RFC specifies: the whole part, a period,
// and the fractional part, without leading or trailing zeros.
func (d decimal) String() string {
	return d.whole + "." + d.fraction
}

// isSeparator reports whether a character separates the numbers of a source.
func isSeparator(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == ',' || r == ';'
}

// foreignNumeral returns the first digit or numeral in a token that is not
// one of 0 to 9, such as a full-width "２", an Arabic-Indic "٣" or "½".
func foreignNumeral(token string) (rune, bool) {
	for _, r := range token {
		if r > unicode.MaxASCII && unicode.IsNumber(r) {
			return r, true
		}
	}
	return 0, false
}

// format builds the key string of RFC 3797, section 4: the numbers of each
// source in ascending order, each ending in a period, and each source
// followed by a slash.
func format(sources []string) (string, error) {
	var key strings.Builder
	for i, source := range sources {
		var numbers []decimal
		for _, token := range strings.FieldsFunc(source, isSeparator) {
			if r, found := foreignNumeral(token); found {
				// Named by code point too: a full-width "２" looks like "2".
				return "", fmt.Errorf("%w: source %d (%q): %q is not a plain decimal number: %#U is not one of the digits 0 to 9", ErrInvalidSource, i+1, source, token, r)
			}
			if !strings.ContainsAny(token, "0123456789.") {
				continue // a word standing alone, as in "3 and 4"
			}
			number, ok := parseDecimal(token)
			if !ok {
				return "", fmt.Errorf("%w: source %d (%q): %q is not a plain decimal number", ErrInvalidSource, i+1, source, token)
			}
			numbers = append(numbers, number)
		}
		if len(numbers) == 0 {
			return "", fmt.Errorf("%w: source %d (%q) holds no numbers", ErrInvalidSource, i+1, source)
		}
		// An insertion sort: sources hold a handful of numbers.
		for a := 1; a < len(numbers); a++ {
			for b := a; b > 0 && numbers[b].less(numbers[b-1]); b-- {
				numbers[b], numbers[b-1] = numbers[b-1], numbers[b]
			}
		}
		for _, number := range numbers {
			key.WriteString(number.String())
		}
		key.WriteByte('/')
	}
	return key.String(), nil
}

// message is what is hashed for one selection: the key with the selection's
// number, as two big-endian bytes, before and after it.
func message(key string, iter int) []byte {
	affix := make([]byte, 2)
	binary.BigEndian.PutUint16(affix, uint16(iter))

	data := append(affix, []byte(key)...)
	return append(data, affix...)
}

// modulo returns the remainder of a big-endian dividend of any length divided
// by a 16-bit divisor.
func modulo(divisor uint16, dividend []byte) (int, error) {
	if divisor == 0 {
		return 0, errors.New("kleroterion: cannot divide by zero")
	}
	var rem uint32
	for _, b := range dividend {
		rem = (rem<<8 + uint32(b)) % uint32(divisor)
	}
	return int(rem), nil
}
