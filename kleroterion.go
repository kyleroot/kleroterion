// Package kleroterion implements the random selection procedure of RFC 3797,
// "Publicly Verifiable Nominations Committee (NomCom) Random Selection".
//
// The procedure picks people from a published list using numbers that
// nobody controls and anybody can check afterwards, such as lottery results:
// given the same list and the same numbers, everyone computes the same
// selection.
package kleroterion

import (
	"crypto/md5"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// MaxBitsEntropy is limited by the checksum algorithm used, in this case MD5.
const MaxBitsEntropy = 128

// Lottery represents an individual use of the sortition process.
type Lottery struct {
	pool map[int]string
	key  string
}

// nonNumeric matches everything that cannot be part of a decimal number.
var nonNumeric = regexp.MustCompile(`[^0-9.]+`)

// NewLottery creates a Lottery over names, in the order published, keyed by
// inputs. Each input is one source of randomness, given as the numbers it
// produced, for example "9319" or "2, 5, 12, 8, 10". The numbers of an input
// may be in any order and separated by anything that is not a digit or a
// decimal point; RFC 3797 has them sorted before use.
//
// It returns an error if a source holds no number, or holds something that
// is not a number, such as "1.5.2". A selection is only verifiable if
// everyone derives the same key, so a typing mistake must not pass quietly.
func NewLottery(inputs []string, names []string) (*Lottery, error) {
	key, err := format(inputs)
	if err != nil {
		return nil, err
	}
	l := Lottery{key: key, pool: make(map[int]string)}
	for i, name := range names {
		l.pool[i] = name
	}
	return &l, nil
}

// Draw selects n names from the pool. The result maps each position in the
// selection, counting from 1, to the name selected at that position: RFC 3797
// selects in order, so that the first names stand if a later one is
// disqualified.
//
// It returns an error if n is negative or larger than the pool.
func (l *Lottery) Draw(n int) (map[int]string, error) {
	results := make(map[int]string)
	remaining := len(l.pool)
	if n < 0 || n > remaining {
		return nil, fmt.Errorf("kleroterion: cannot draw %d from a pool of %d", n, remaining)
	}
	if remaining > math.MaxUint16 {
		return nil, fmt.Errorf("kleroterion: a pool of %d is larger than the %d supported", remaining, math.MaxUint16)
	}

	// Initialize selected.
	selected := make([]int, remaining)
	for i := 0; i < remaining; i++ {
		// Map 0 to 1, 1 to 2, 2 to 3, ...
		selected[i] = i + 1
	}

	for i := 0; i < n; i, remaining = i+1, remaining-1 {
		hash := hash(l.key, i)
		rem, err := modulo(uint16(remaining), hash)
		if err != nil {
			return nil, err
		}
		for j := 0; j < len(l.pool); j++ {
			if selected[j] > 0 {
				rem--
				if rem < 0 {
					results[i+1] = l.pool[j]
					selected[j] = 0
					break
				}
			}
		}
	}
	return results, nil
}

// format builds the key string of RFC 3797, section 4, step 3: the numbers
// of each source in ascending order, each followed by a point, and each
// source followed by a slash.
func format(inputs []string) (string, error) {
	var key string
	inputSuffix := "/"

	for i, input := range inputs {
		// Everything that cannot be part of a number separates numbers.
		values := strings.Fields(nonNumeric.ReplaceAllString(input, " "))
		if len(values) == 0 {
			return "", fmt.Errorf("kleroterion: source %d (%q) holds no numbers", i+1, input)
		}

		// Parse floats and sort.
		var floats []float64
		for _, value := range values {
			float, err := strconv.ParseFloat(value, 64)
			if err != nil {
				return "", fmt.Errorf("kleroterion: source %d (%q): %q is not a number", i+1, input, value)
			}
			floats = append(floats, float)
		}
		sort.Float64s(floats)

		// Format floats as specified by the RFC.
		input = ""
		for _, float := range floats {
			// Strip trailing zeros.
			trimmed := strings.TrimRight(fmt.Sprintf("%f", float), "0")
			input = input + trimmed
		}

		// Assemble the key string.
		key = key + input + inputSuffix
	}

	return key, nil
}

func hash(key string, iter int) [16]byte {
	affix := make([]byte, 2)
	binary.BigEndian.PutUint16(affix, uint16(iter))

	// Add two-byte prefix and suffix.
	data := append(affix, []byte(key)...)
	data = append(data, affix...)

	return md5.Sum(data)
}

// Modulo operation for a very large 16-byte dividend by a comparatively small 16-bit divisor.
func modulo(divisor uint16, dividend [16]byte) (int, error) {
	var rem uint32

	// Cannot divide by zero.
	if divisor == 0 {
		return 0, errors.New("kleroterion: cannot divide by zero")
	}

	for i := 0; i < 16; i++ {
		rem = (rem << 8) + uint32(dividend[i])
		rem %= uint32(divisor)
	}

	return int(rem), nil
}

// Determines the number of bits of entropy required to select N candidates from a pool of size P.
func entropy(n int, p int) (int, error) {
	i := 0
	result := 0.0

	// These cases represent invalid input values.
	if (n < 1) || (n >= p) {
		return 0, errors.New("kleroterion: invalid selection size")
	}

	for i = p; i > (p - n); i-- {
		result += math.Log(float64(i))
	}

	for i = n; i > 1; i-- {
		result -= math.Log(float64(i))
	}

	// Convert to the number of bits required.
	result /= math.Log(float64(2))

	return int(math.Ceil(result)), nil
}
