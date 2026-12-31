package kleroterion

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// referencePrograms returns the program printed in RFC 3797, section 8, built
// by hack/reference/build.sh, and the same program with another hash in place
// of MD5, which the script builds beside it. The comparisons below run only
// when the KLEROTERION_REFERENCE environment variable points at the first.
func referencePrograms(t *testing.T) map[Hash]string {
	path := os.Getenv("KLEROTERION_REFERENCE")
	if path == "" {
		t.Skip("KLEROTERION_REFERENCE is not set; build the RFC's program with hack/reference/build.sh to compare against it")
	}
	return map[Hash]string{MD5(): path, SHA256(): path + "-sha256"}
}

// runReference feeds the RFC's program a pool size, a number to select and
// the source lines, and returns what it printed from "Key is:" to the last
// row of its table.
func runReference(t *rapid.T, binary string, pool, n int, lines []string) string {
	input := fmt.Sprintf("%d\n%d\n%s\nend\nx\n", pool, n, strings.Join(lines, "\n"))
	cmd := exec.Command(binary)
	cmd.Stdin = strings.NewReader(input)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("reference program failed on input %q: %v\n%s", input, err, out.String())
	}
	text := out.String()
	start := strings.Index(text, "Key is:")
	end := strings.Index(text, "\nDone, type any character")
	if start < 0 || end < start {
		t.Fatalf("unexpected output from the reference program for input %q:\n%s", input, text)
	}
	return text[start:end]
}

// ours is this package's transcript, cut to the part the RFC's program
// prints: the key and the table.
func ours(t *rapid.T, h Hash, sources []string, pool, n int) string {
	names := make([]string, pool)
	for i := range names {
		names[i] = fmt.Sprintf("name-%d", i)
	}
	lottery, err := NewLottery(sources, names, WithHash(h))
	if err != nil {
		t.Fatalf("NewLottery(%q): %v", sources, err)
	}
	var out strings.Builder
	if err := lottery.WriteTranscript(&out, n); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	if i := strings.Index(text, "\nSelected, in order:"); i >= 0 {
		text = text[:i]
	}
	return text
}

// Property: for whole-number sources, this package and the RFC's program
// print the same key and the same table, line for line: the same hashes,
// divisors and positions, for pools up to several thousand.
func TestAgainstReferenceProgramWithIntegers(t *testing.T) {
	programs := referencePrograms(t)
	rapid.Check(t, func(t *rapid.T) {
		h := genHash(t)
		pool := rapid.OneOf(rapid.IntRange(1, 60), rapid.IntRange(1, 5000)).Draw(t, "pool")
		n := rapid.IntRange(1, min(pool, 120)).Draw(t, "n")
		// The program reads at most 16 numbers a line and stops taking
		// sources once its key passes 500 characters.
		sources := rapid.SliceOfN(rapid.Custom(func(t *rapid.T) string {
			numbers := rapid.SliceOfN(rapid.IntRange(0, 999_999_999), 1, 8).Draw(t, "numbers")
			parts := make([]string, len(numbers))
			for i, v := range numbers {
				parts[i] = fmt.Sprint(v)
			}
			return strings.Join(parts, " ")
		}), 1, 6).Draw(t, "sources")

		want := runReference(t, programs[h], pool, n, sources)
		if got := ours(t, h, sources, pool, n); got != want {
			t.Fatalf("%v, pool %d, select %d, sources %q\nthis package:\n%s\nRFC program:\n%s", h, pool, n, sources, got, want)
		}
	})
}

// Property: for sources with fractional numbers, typed in any order, both
// print the same key and table. The RFC's program as printed does not sort
// fractional numbers, though section 4 of the RFC says to order each
// source's values; hack/reference/build.sh corrects that, and this checks
// that the corrected program and this package then agree.
func TestAgainstReferenceProgramWithFractions(t *testing.T) {
	programs := referencePrograms(t)
	rapid.Check(t, func(t *rapid.T) {
		h := genHash(t)
		pool := rapid.IntRange(1, 2000).Draw(t, "pool")
		n := rapid.IntRange(1, min(pool, 60)).Draw(t, "n")
		sources := rapid.SliceOfN(rapid.Custom(func(t *rapid.T) string {
			count := rapid.IntRange(1, 6).Draw(t, "count")
			numbers := make([]string, count)
			for i := range numbers {
				// A non-zero last digit: the program mishandles a
				// fractional part that is all zeros.
				numbers[i] = fmt.Sprintf("%d.%s%d",
					rapid.IntRange(0, 99_999).Draw(t, "whole"),
					rapid.StringOfN(rapid.RuneFrom([]rune("0123456789")), 0, 5, -1).Draw(t, "fraction"),
					rapid.IntRange(1, 9).Draw(t, "last digit"))
			}
			numbers = rapid.Permutation(numbers).Draw(t, "as typed")
			return strings.Join(numbers, " ")
		}), 1, 5).Draw(t, "sources")

		lines := make([]string, len(sources))
		for i, source := range sources {
			lines[i] = "float " + source
		}
		want := runReference(t, programs[h], pool, n, lines)
		if got := ours(t, h, sources, pool, n); got != want {
			t.Fatalf("%v, pool %d, select %d, sources %q\nthis package:\n%s\nRFC program:\n%s", h, pool, n, sources, got, want)
		}
	})
}
