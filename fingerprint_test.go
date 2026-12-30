package kleroterion

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// The fingerprint of the RFC's list, as sha256sum prints it for a file with
// those 25 names, one to a line.
const rfcFingerprint = "1b58e51b4163894cf0ee5ee43c5203d7b3e9c61593040442f032c5aeddcf0150"

func TestListFingerprint(t *testing.T) {
	for _, tc := range []struct {
		names []string
		want  string
	}{
		{rfcNames, rfcFingerprint},
		// The SHA-256 of nothing.
		{nil, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
	} {
		got, err := ListFingerprint(tc.names)
		if err != nil || got != tc.want {
			t.Errorf("ListFingerprint(%q) = %q, %v; want %q", tc.names, got, err, tc.want)
		}
	}
}

// Lists that could be taken for one another, but are not the same.
func TestDifferentListsHaveDifferentFingerprints(t *testing.T) {
	seen := map[string][]string{}
	for _, names := range [][]string{
		nil, {""}, {"", ""},
		{"Ann", "Bob"}, {"Bob", "Ann"}, {"AnnBob"}, {"An", "nBob"}, {"Ann Bob"}, {"Ann", "Bob", ""},
		{"ann", "Bob"}, {"Ann ", "Bob"}, {"Ann\r", "Bob"},
		{"Zo\u00eb"}, {"Zoe\u0308"}, // the same on the page, not in bytes
	} {
		got, err := ListFingerprint(names)
		if err != nil {
			t.Fatalf("ListFingerprint(%q): %v", names, err)
		}
		if other, dup := seen[got]; dup {
			t.Errorf("%q and %q have the same fingerprint", names, other)
		}
		seen[got] = names
	}
}

func TestListFingerprintRefusesANewlineInAName(t *testing.T) {
	for _, names := range [][]string{{"Ann\nBob"}, {"Ann", "Bob\n"}, {"\n"}} {
		got, err := ListFingerprint(names)
		if got != "" || !errors.Is(err, ErrInvalidPool) {
			t.Errorf("ListFingerprint(%q) = %q, %v; want ErrInvalidPool", names, got, err)
		}
	}
}

// Property: the fingerprint is the hash of the names as lines of text, and
// those lines split back into the same names, so no other list has them.
func TestListFingerprintIsOfTheListAsLines(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		name := rapid.String().Filter(func(s string) bool { return !strings.Contains(s, "\n") })
		names := rapid.SliceOfN(name, 1, 20).Draw(t, "names")
		text := strings.Join(names, "\n") + "\n"
		if lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n"); !reflect.DeepEqual(lines, names) {
			t.Fatalf("%q reads back as %q", names, lines)
		}
		sum := sha256.Sum256([]byte(text))
		if got, err := ListFingerprint(names); err != nil || got != hex.EncodeToString(sum[:]) {
			t.Fatalf("ListFingerprint(%q) = %q, %v; want %x", names, got, err, sum)
		}
	})
}

func ExampleListFingerprint() {
	fingerprint, err := ListFingerprint([]string{"John", "Mary", "Bashful"})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(fingerprint)
	// The same as: printf 'John\nMary\nBashful\n' | sha256sum
	// Output: fc18a401316133c2aa1a0a0005dceeb943f4d51ce21f039c40f3bcfdfe4d1feb
}
