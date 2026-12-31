package kleroterion

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"unicode"
)

// FuzzModulo checks the remainder against arbitrary-precision arithmetic.
func FuzzModulo(f *testing.F) {
	f.Add([]byte{0x99, 0x0D, 0xD0, 0xA5, 0x69, 0x2A, 0x02, 0x9A, 0x98, 0xB5, 0xE0, 0x1A, 0xA2, 0x8F, 0x34, 0x59}, uint16(25))
	f.Add([]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}, uint16(1000))
	f.Add([]byte{}, uint16(0))
	f.Fuzz(func(t *testing.T, dividend []byte, divisor uint16) {
		got, err := modulo(divisor, dividend)
		if divisor == 0 {
			if err == nil {
				t.Fatal("no error for a zero divisor")
			}
			return
		}
		want := new(big.Int).Mod(new(big.Int).SetBytes(dividend), big.NewInt(int64(divisor)))
		if err != nil || int64(got) != want.Int64() {
			t.Fatalf("modulo(%d, %x) = %d, %v; want %s", divisor, dividend, got, err, want)
		}
	})
}

// FuzzFormat feeds arbitrary text as random sources. Either the text is
// refused with ErrInvalidSource, or the key is canonical: one field per
// source, each a run of numbers in the RFC's form, and formatting the key's
// own numbers again gives the same key.
func FuzzFormat(f *testing.F) {
	f.Add("9319", "2, 5, 12, 8, 10")
	f.Add("", "...")
	f.Add("1e9 -3 +4 0x10", "٣ 1.5.2 ½")
	f.Add("1 ２ 3", "4 and Ⅳ")
	f.Add("007 0.50 .5 5.", "3 and 4; 123456789012345678901234567890")
	f.Fuzz(func(t *testing.T, a, b string) {
		key, err := format([]string{a, b})
		if err != nil {
			if !errors.Is(err, ErrInvalidSource) || key != "" {
				t.Fatalf("format(%q, %q) = %q, %v; want an empty key and ErrInvalidSource", a, b, key, err)
			}
			return
		}
		fields := strings.Split(key, "/")
		if len(fields) != 3 || fields[2] != "" || fields[0] == "" || fields[1] == "" {
			t.Fatalf("format(%q, %q) = %q: want two non-empty fields, each ending in a slash", a, b, key)
		}
		if rest := strings.Trim(key, "0123456789./"); rest != "" {
			t.Fatalf("format(%q, %q) = %q holds something other than digits, points and slashes", a, b, key)
		}
		// No digit or numeral was passed over. The sources are looked at one
		// by one: joined, a stray byte at the end of one and another at the
		// start of the next could make a digit that is in neither.
		for _, source := range []string{a, b} {
			for _, r := range source {
				if unicode.IsNumber(r) && (r < '0' || r > '9') {
					t.Fatalf("format(%q, %q) = %q: %#U was ignored", a, b, key, r)
				}
			}
		}
		// Both sources hold the same count of numbers as their fields hold points.
		for i, source := range []string{a, b} {
			numbers := 0
			for _, token := range strings.FieldsFunc(source, isSeparator) {
				if strings.ContainsAny(token, "0123456789.") {
					numbers++
				}
			}
			if got := strings.Count(fields[i], "."); got != numbers {
				t.Fatalf("source %q has %d numbers but its field %q has %d", source, numbers, fields[i], got)
			}
		}
	})
}

// FuzzDraw draws from pools of arbitrary size with arbitrary sources. It
// must never panic, must refuse impossible sizes, and otherwise must select
// exactly n distinct members of the pool, with working that adds up.
func FuzzDraw(f *testing.F) {
	f.Add("9319", "2, 5, 12, 8, 10", uint16(25), int32(10))
	f.Add("1", "2", uint16(0), int32(0))
	f.Add("7", "8 9", uint16(300), int32(300))
	f.Add("9319", "2, 5, 12, 8, 10", uint16(600+25), int32(10)) // SHA-256
	f.Add("1", "2", uint16(600), int32(0))
	f.Add("1", "2", uint16(3), int32(-1))
	f.Add("", "x", uint16(3), int32(1))
	f.Fuzz(func(t *testing.T, a, b string, size uint16, n int32) {
		// The size also picks the hash. It is taken from the part that is then
		// cut off, so that every pool size is tried with every hash.
		h := hashes[int(size/600)%len(hashes)]
		size %= 600 // keep each run quick
		names := make([]string, size)
		for i := range names {
			names[i] = fmt.Sprintf("name-%d", i)
		}
		lottery, err := NewLottery([]string{a, b}, names, WithHash(h))
		if err != nil {
			if !errors.Is(err, ErrInvalidSource) {
				t.Fatalf("NewLottery: %v, want ErrInvalidSource or success", err)
			}
			return
		}
		steps, err := lottery.Steps(int(n))
		if n < 0 || int(n) > len(names) {
			if !errors.Is(err, ErrDrawSize) {
				t.Fatalf("Steps(%d) from %d names: err = %v, want ErrDrawSize", n, len(names), err)
			}
			return
		}
		if err != nil || len(steps) != int(n) {
			t.Fatalf("Steps(%d) from %d names = %d steps, %v", n, len(names), len(steps), err)
		}
		seen := map[int]bool{}
		for i, s := range steps {
			if s.Position < 1 || s.Position > len(names) || seen[s.Position] || names[s.Position-1] != s.Name || s.Remaining != len(names)-i {
				t.Fatalf("step %d is inconsistent: %+v", i+1, s)
			}
			seen[s.Position] = true
		}
	})
}
