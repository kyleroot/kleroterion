package kleroterion

import (
	"math/big"
	"strings"
	"testing"
)

// FuzzModulo checks the remainder against arbitrary-precision arithmetic.
func FuzzModulo(f *testing.F) {
	f.Add([]byte{0x99, 0x0D, 0xD0, 0xA5, 0x69, 0x2A, 0x02, 0x9A, 0x98, 0xB5, 0xE0, 0x1A, 0xA2, 0x8F, 0x34, 0x59}, uint16(25))
	f.Add([]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}, uint16(1000))
	f.Add([]byte{}, uint16(0))
	f.Fuzz(func(t *testing.T, raw []byte, divisor uint16) {
		var dividend [16]byte
		copy(dividend[:], raw)
		got, err := modulo(divisor, dividend)
		if divisor == 0 {
			if err == nil {
				t.Fatal("no error for a zero divisor")
			}
			return
		}
		want := new(big.Int).Mod(new(big.Int).SetBytes(dividend[:]), big.NewInt(int64(divisor)))
		if err != nil || int64(got) != want.Int64() {
			t.Fatalf("modulo(%d, %x) = %d, %v; want %s", divisor, dividend, got, err, want)
		}
	})
}

// FuzzFormat feeds arbitrary text as random sources. The key must have one
// "/"-terminated field per source and hold nothing but digits, points and
// slashes, whatever was typed.
func FuzzFormat(f *testing.F) {
	f.Add("9319", "2, 5, 12, 8, 10")
	f.Add("", "...")
	f.Add("1e9 -3 +4 0x10", "٣ 1.5.2 ½")
	f.Fuzz(func(t *testing.T, a, b string) {
		key := format([]string{a, b})
		if strings.Count(key, "/") != 2 || !strings.HasSuffix(key, "/") {
			t.Fatalf("format(%q, %q) = %q: want two fields, each ending in a slash", a, b, key)
		}
		if rest := strings.Trim(key, "0123456789./"); rest != "" {
			t.Fatalf("format(%q, %q) = %q holds something other than digits, points and slashes", a, b, key)
		}
	})
}

// FuzzDraw draws from pools of arbitrary size with arbitrary sources. It
// must never panic, must refuse impossible sizes, and otherwise must select
// exactly n distinct members of the pool.
func FuzzDraw(f *testing.F) {
	f.Add("9319", "2, 5, 12, 8, 10", uint16(25), int32(10))
	f.Add("", "", uint16(0), int32(0))
	f.Add("7", "x", uint16(300), int32(300))
	f.Add("1", "2", uint16(3), int32(-1))
	f.Fuzz(func(t *testing.T, a, b string, size uint16, n int32) {
		size %= 600 // keep each run quick
		names := make([]string, size)
		for i := range names {
			names[i] = string(rune('a'+i%26)) + "-" + strings.Repeat("x", i/26)
		}
		selected, err := NewLottery([]string{a, b}, names).Draw(int(n))
		if n < 0 || int(n) > len(names) {
			if err == nil {
				t.Fatalf("Draw(%d) from %d names returned no error", n, len(names))
			}
			return
		}
		if err != nil {
			t.Fatalf("Draw(%d) from %d names: %v", n, len(names), err)
		}
		if len(selected) != int(n) {
			t.Fatalf("Draw(%d) selected %d names", n, len(selected))
		}
		seen := map[string]bool{}
		for position := 1; position <= int(n); position++ {
			name, ok := selected[position]
			if !ok || seen[name] {
				t.Fatalf("position %d: missing or repeated name %q", position, name)
			}
			seen[name] = true
		}
	})
}
