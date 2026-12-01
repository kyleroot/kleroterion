package kleroterion

import (
	"fmt"
	"math/big"
	"reflect"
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

// genInputs draws the random sources: one to four lists of numbers.
func genInputs(t *rapid.T) []string {
	return rapid.SliceOfN(rapid.Custom(func(t *rapid.T) string {
		numbers := rapid.SliceOfN(rapid.IntRange(0, 99999), 1, 8).Draw(t, "numbers")
		parts := make([]string, len(numbers))
		for i, n := range numbers {
			parts[i] = fmt.Sprint(n)
		}
		return strings.Join(parts, ", ")
	}), 1, 4).Draw(t, "inputs")
}

// draw makes a lottery and draws n names from it.
func draw(inputs, names []string, n int) (map[int]string, error) {
	lottery, err := NewLottery(inputs, names)
	if err != nil {
		return nil, err
	}
	return lottery.Draw(n)
}

// Property: a source is accepted exactly when it holds at least one number
// and every run of digits and points in it is a number.
func TestSourcesAreAcceptedExactlyWhenTheyAreNumbers(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		tokens := rapid.SliceOfN(rapid.SampledFrom([]string{"7", "12", "0", "3.5", "5.", ".5", "1.5.2", ".", "..", "4..2"}), 0, 6).Draw(t, "tokens")
		separator := rapid.SampledFrom([]string{", ", " ", "; ", " and "}).Draw(t, "separator")
		valid := len(tokens) > 0
		for _, token := range tokens {
			if strings.Count(token, ".") > 1 || token == "." {
				valid = false
			}
		}
		_, err := NewLottery([]string{strings.Join(tokens, separator)}, []string{"a", "b"})
		if valid && err != nil {
			t.Fatalf("rejected %q: %v", tokens, err)
		}
		if !valid && err == nil {
			t.Fatalf("accepted %q", tokens)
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

// Property: a draw of n yields n distinct names from the pool at positions
// 1 to n, and drawing again gives the same answer.
func TestDrawSelectsDistinctNamesRepeatably(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		names := genNames(t, 400)
		inputs := genInputs(t)
		n := rapid.IntRange(0, len(names)).Draw(t, "n")

		first, err := draw(inputs, names, n)
		if err != nil {
			t.Fatalf("Draw(%d) from %d names: %v", n, len(names), err)
		}
		if len(first) != n {
			t.Fatalf("Draw(%d) selected %d names", n, len(first))
		}
		inPool := map[string]bool{}
		for _, name := range names {
			inPool[name] = true
		}
		seen := map[string]bool{}
		for position := 1; position <= n; position++ {
			name, ok := first[position]
			if !ok {
				t.Fatalf("no name at position %d", position)
			}
			if !inPool[name] || seen[name] {
				t.Fatalf("position %d holds %q, which is not a fresh name from the pool", position, name)
			}
			seen[name] = true
		}
		second, _ := draw(inputs, names, n)
		if !reflect.DeepEqual(first, second) {
			t.Fatal("the same draw gave two different selections")
		}
	})
}

// Property: selection is in order, so a longer draw starts with the shorter
// one. RFC 3797 relies on this: if someone selected is ineligible, the next
// name is taken without disturbing the names already chosen.
func TestLongerDrawExtendsShorterDraw(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		names := genNames(t, 300)
		inputs := genInputs(t)
		long := rapid.IntRange(0, len(names)).Draw(t, "long")
		short := rapid.IntRange(0, long).Draw(t, "short")

		longDraw, err := draw(inputs, names, long)
		if err != nil {
			t.Fatal(err)
		}
		shortDraw, err := draw(inputs, names, short)
		if err != nil {
			t.Fatal(err)
		}
		for position := 1; position <= short; position++ {
			if shortDraw[position] != longDraw[position] {
				t.Fatalf("position %d is %q in a draw of %d but %q in a draw of %d",
					position, shortDraw[position], short, longDraw[position], long)
			}
		}
	})
}

// Property: within one source, neither the order of the numbers nor what
// separates them changes the key. The RFC has the numbers sorted so that a
// lottery's numbers can be entered as drawn or as published.
func TestKeyIgnoresOrderAndSeparators(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		numbers := rapid.SliceOfN(rapid.IntRange(0, 99999), 1, 10).Draw(t, "numbers")
		shuffled := rapid.Permutation(numbers).Draw(t, "shuffled")
		separator := rapid.SampledFrom([]string{", ", " ", ";", " - ", "\t", "\n", " and "}).Draw(t, "separator")

		join := func(ns []int, sep string) string {
			parts := make([]string, len(ns))
			for i, n := range ns {
				parts[i] = fmt.Sprint(n)
			}
			return strings.Join(parts, sep)
		}
		a, errA := format([]string{join(numbers, ", ")})
		b, errB := format([]string{join(shuffled, separator)})
		if errA != nil || errB != nil {
			t.Fatalf("format failed: %v, %v", errA, errB)
		}
		if a != b {
			t.Fatalf("keys differ: %q and %q", a, b)
		}
	})
}

// Property: entropy(n, p) is the number of bits needed to tell apart every
// way of choosing n from p: the smallest b with 2^b >= C(p, n).
func TestEntropyIsBitsOfBinomial(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		p := rapid.IntRange(2, 150).Draw(t, "p")
		n := rapid.IntRange(1, p-1).Draw(t, "n")

		bits, err := entropy(n, p)
		if err != nil {
			t.Fatal(err)
		}
		ways := new(big.Int).Binomial(int64(p), int64(n))
		want := new(big.Int).Sub(ways, big.NewInt(1)).BitLen() // ceil(log2(ways))
		if bits != want {
			t.Fatalf("entropy(%d, %d) = %d bits; choosing has %s ways, which needs %d", n, p, bits, ways, want)
		}
	})
}
