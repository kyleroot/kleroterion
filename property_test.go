package kleroterion

import (
	"fmt"
	"math/big"
	"reflect"
	"sort"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// genNames draws a pool of distinct names.
func genNames(t *rapid.T, max int) []string {
	names := make([]string, rapid.IntRange(0, max).Draw(t, "pool size"))
	for i := range names {
		names[i] = fmt.Sprintf("name-%d", i)
	}
	return names
}

// genDecimal draws a plain decimal number as text, sometimes very long, with
// or without a fractional part and stray zeros.
func genDecimal() *rapid.Generator[string] {
	digits := func(min, max int) *rapid.Generator[string] {
		return rapid.StringOfN(rapid.RuneFrom([]rune("0123456789")), min, max, -1)
	}
	return rapid.OneOf(
		digits(1, 30),
		rapid.Custom(func(t *rapid.T) string {
			return digits(1, 25).Draw(t, "whole") + "." + digits(0, 25).Draw(t, "fraction")
		}),
		rapid.Custom(func(t *rapid.T) string { return "." + digits(1, 25).Draw(t, "fraction") }),
	)
}

// genSources draws one to four random sources.
func genSources(t *rapid.T) []string {
	return rapid.SliceOfN(rapid.Custom(func(t *rapid.T) string {
		return strings.Join(rapid.SliceOfN(genDecimal(), 1, 8).Draw(t, "numbers"), ", ")
	}), 1, 4).Draw(t, "sources")
}

func draw(t *rapid.T, sources, names []string, n int) []string {
	lottery, err := NewLottery(sources, names)
	if err != nil {
		t.Fatalf("NewLottery(%q): %v", sources, err)
	}
	selected, err := lottery.Draw(n)
	if err != nil {
		t.Fatalf("Draw(%d) from %d names: %v", n, len(names), err)
	}
	return selected
}

// rat is the exact value of a decimal written as text.
func rat(t *rapid.T, text string) *big.Rat {
	if strings.HasPrefix(text, ".") {
		text = "0" + text
	}
	value, ok := new(big.Rat).SetString(strings.TrimSuffix(text, "."))
	if !ok {
		t.Fatalf("cannot read %q as a number", text)
	}
	return value
}

// Property: the key holds exactly the numbers that were given, in ascending
// order, each in the RFC's canonical form. Checked against exact rational
// arithmetic, so numbers too long for floating point are covered.
func TestKeyHoldsTheNumbersExactlyAndInOrder(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		numbers := rapid.SliceOfN(genDecimal(), 1, 10).Draw(t, "numbers")
		key, err := format([]string{strings.Join(numbers, " ")})
		if err != nil {
			t.Fatalf("format(%q): %v", numbers, err)
		}

		want := make([]*big.Rat, len(numbers))
		for i, n := range numbers {
			want[i] = rat(t, n)
		}
		sort.Slice(want, func(i, j int) bool { return want[i].Cmp(want[j]) < 0 })

		// Rebuild the expected key from the exact values.
		var expected strings.Builder
		for _, v := range want {
			whole := new(big.Int).Quo(v.Num(), v.Denom())
			fraction := strings.TrimRight(strings.SplitN(v.FloatString(60), ".", 2)[1], "0")
			expected.WriteString(whole.String() + "." + fraction)
		}
		expected.WriteString("/")
		if key != expected.String() {
			t.Fatalf("format(%q) = %q, want %q", numbers, key, expected.String())
		}
	})
}

// Property: within one source, neither the order of the numbers, nor the
// separators, nor leading and trailing zeros change the key.
func TestKeyIgnoresOrderSeparatorsAndPadding(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		numbers := rapid.SliceOfN(genDecimal(), 1, 10).Draw(t, "numbers")
		shuffled := rapid.Permutation(numbers).Draw(t, "shuffled")
		separator := rapid.SampledFrom([]string{", ", " ", ";", " ; ", "\t", "\n", " and ", ",,"}).Draw(t, "separator")
		padded := make([]string, len(shuffled))
		for i, n := range shuffled {
			padded[i] = strings.Repeat("0", rapid.IntRange(0, 3).Draw(t, "leading zeros")) + n
			if strings.Contains(n, ".") {
				padded[i] += strings.Repeat("0", rapid.IntRange(0, 3).Draw(t, "trailing zeros"))
			}
		}
		a, errA := format([]string{strings.Join(numbers, ", ")})
		b, errB := format([]string{strings.Join(padded, separator)})
		if errA != nil || errB != nil {
			t.Fatalf("format failed: %v, %v", errA, errB)
		}
		if a != b {
			t.Fatalf("keys differ: %q from %q, %q from %q", a, numbers, b, padded)
		}
	})
}

// Property: a source is accepted exactly when it holds at least one number
// and every token with a digit, a numeral or a point in it is a plain decimal.
func TestSourcesAreAcceptedExactlyWhenTheyAreNumbers(t *testing.T) {
	good := []string{"7", "12", "0", "3.5", "5.", ".5", "007", "and", "or"}
	bad := []string{"1.5.2", ".", "..", "4..2", "-3", "+4", "1e9", "0x10", "5%", "2-5", "２", "٣", "½", "no２"}
	rapid.Check(t, func(t *rapid.T) {
		tokens := rapid.SliceOfN(rapid.SampledFrom(append(append([]string{}, good...), bad...)), 0, 6).Draw(t, "tokens")
		separator := rapid.SampledFrom([]string{", ", " ", "; "}).Draw(t, "separator")
		valid, numbers := true, 0
		for _, token := range tokens {
			for _, b := range bad {
				if token == b {
					valid = false
				}
			}
			if token != "and" && token != "or" {
				numbers++
			}
		}
		valid = valid && numbers > 0
		_, err := NewLottery([]string{strings.Join(tokens, separator)}, []string{"a", "b"})
		if valid != (err == nil) {
			t.Fatalf("tokens %q: valid = %v, but err = %v", tokens, valid, err)
		}
	})
}

// Property: modulo agrees with arbitrary-precision arithmetic for every
// 128-bit dividend and every non-zero 16-bit divisor.
func TestModuloMatchesBigArithmetic(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		var dividend [16]byte
		copy(dividend[:], rapid.SliceOfN(rapid.Byte(), 16, 16).Draw(t, "dividend"))
		divisor := rapid.Uint16Range(1, 65535).Draw(t, "divisor")

		want := new(big.Int).Mod(new(big.Int).SetBytes(dividend[:]), big.NewInt(int64(divisor)))
		got, err := modulo(divisor, dividend)
		if err != nil || int64(got) != want.Int64() {
			t.Fatalf("modulo(%d, %x) = %d, %v; want %s", divisor, dividend, got, err, want)
		}
	})
}

// Property: a draw of n yields n distinct names from the pool, and drawing
// again gives the same answer.
func TestDrawSelectsDistinctNamesRepeatably(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		names := genNames(t, 400)
		sources := genSources(t)
		n := rapid.IntRange(0, len(names)).Draw(t, "n")

		first := draw(t, sources, names, n)
		if len(first) != n {
			t.Fatalf("Draw(%d) selected %d names", n, len(first))
		}
		inPool := map[string]bool{}
		for _, name := range names {
			inPool[name] = true
		}
		seen := map[string]bool{}
		for i, name := range first {
			if !inPool[name] || seen[name] {
				t.Fatalf("selection %d is %q, which is not a fresh name from the pool", i+1, name)
			}
			seen[name] = true
		}
		if second := draw(t, sources, names, n); !reflect.DeepEqual(first, second) {
			t.Fatal("the same draw gave two different selections")
		}
	})
}

// Property: drawing the whole pool yields every name exactly once.
func TestDrawingEverythingIsAPermutation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		names := genNames(t, 300)
		all := draw(t, genSources(t), names, len(names))
		sorted := append([]string(nil), all...)
		sort.Strings(sorted)
		want := append([]string(nil), names...)
		sort.Strings(want)
		if !reflect.DeepEqual(sorted, want) {
			t.Fatalf("drawing all %d names gave %d names that are not the pool", len(names), len(all))
		}
	})
}

// Property: selection is in order, so a longer draw starts with the shorter
// one. RFC 3797 relies on this: if someone selected is ineligible, the next
// name is taken without disturbing the names already chosen.
func TestLongerDrawExtendsShorterDraw(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		names := genNames(t, 300)
		sources := genSources(t)
		long := rapid.IntRange(0, len(names)).Draw(t, "long")
		short := rapid.IntRange(0, long).Draw(t, "short")
		longDraw, shortDraw := draw(t, sources, names, long), draw(t, sources, names, short)
		if !reflect.DeepEqual(longDraw[:short], shortDraw) {
			t.Fatalf("a draw of %d does not begin with the draw of %d", long, short)
		}
	})
}

// Property: DrawEligible returns the eligible names in selection order: the
// full order with the ineligible struck out, cut to length.
func TestDrawEligibleSkipsIneligibleNamesInOrder(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		names := genNames(t, 200)
		sources := genSources(t)
		ineligible := map[string]bool{}
		for _, name := range names {
			if rapid.IntRange(0, 3).Draw(t, "ineligible "+name) == 0 {
				ineligible[name] = true
			}
		}
		var want []string
		for _, name := range draw(t, sources, names, len(names)) {
			if !ineligible[name] {
				want = append(want, name)
			}
		}
		n := rapid.IntRange(0, len(want)).Draw(t, "n")

		lottery, _ := NewLottery(sources, names)
		got, err := lottery.DrawEligible(n, func(name string) bool { return !ineligible[name] })
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != n || !reflect.DeepEqual(append([]string(nil), got...), append([]string(nil), want[:n]...)) {
			t.Fatalf("DrawEligible(%d) = %v, want %v", n, got, want[:n])
		}
		if _, err := lottery.DrawEligible(len(want)+1, func(name string) bool { return !ineligible[name] }); err == nil {
			t.Fatalf("DrawEligible(%d) with only %d eligible returned no error", len(want)+1, len(want))
		}
	})
}

// Property: each step's working is consistent: the divisor counts down from
// the pool size, the hash is the one derived for that index, and the
// position is the name's place in the published list.
func TestStepsShowConsistentWorking(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		names := genNames(t, 200)
		sources := genSources(t)
		n := rapid.IntRange(0, len(names)).Draw(t, "n")
		lottery, err := NewLottery(sources, names)
		if err != nil {
			t.Fatal(err)
		}
		steps, err := lottery.Steps(n)
		if err != nil || len(steps) != n {
			t.Fatalf("Steps(%d) = %d steps, %v", n, len(steps), err)
		}
		for i, s := range steps {
			if s.Index != i+1 || s.Remaining != len(names)-i || s.Hash != hash(lottery.Key(), i) {
				t.Fatalf("step %d has index %d, remaining %d or the wrong hash", i+1, s.Index, s.Remaining)
			}
			if s.Position < 1 || s.Position > len(names) || names[s.Position-1] != s.Name {
				t.Fatalf("step %d: position %d does not hold %q", i+1, s.Position, s.Name)
			}
		}
	})
}

// Property: EntropyNeeded(n, p) is the smallest b with 2^b >= C(p, n), and
// choosing n is as hard as choosing the p-n to leave out.
func TestEntropyNeededIsBitsOfBinomial(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		p := rapid.IntRange(0, 2000).Draw(t, "p")
		n := rapid.IntRange(0, p).Draw(t, "n")
		bits, err := EntropyNeeded(n, p)
		if err != nil {
			t.Fatal(err)
		}
		ways := new(big.Int).Binomial(int64(p), int64(n))
		enough := new(big.Int).Lsh(big.NewInt(1), uint(bits))
		if enough.Cmp(ways) < 0 {
			t.Fatalf("EntropyNeeded(%d, %d) = %d bits, too few for %s outcomes", n, p, bits, ways)
		}
		if bits > 0 && new(big.Int).Lsh(big.NewInt(1), uint(bits-1)).Cmp(ways) >= 0 {
			t.Fatalf("EntropyNeeded(%d, %d) = %d bits, but %d would do", n, p, bits, bits-1)
		}
		if mirror, _ := EntropyNeeded(p-n, p); mirror != bits {
			t.Fatalf("EntropyNeeded(%d, %d) = %d but EntropyNeeded(%d, %d) = %d", n, p, bits, p-n, p, mirror)
		}
	})
}
