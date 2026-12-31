package kleroterion

import (
	"crypto/md5"
	"encoding/base64"
	"errors"
	"fmt"
	"hash"
	"reflect"
	"strings"
	"testing"
)

// The worked example of draft-eastlake-rfc3797bis-06, section 7: a pool of
// 31, and three sources. The draft's text and program use HMAC-SHA-256, but
// the values printed in this example are plain SHA-256, used as RFC 3797 uses
// MD5, which is what this package does.
// https://www.ietf.org/archive/id/draft-eastlake-rfc3797bis-06.txt
var (
	draftSources = []string{"29319", "9, 61, 26, 34, 42, 41", "55"}
	draftKey     = "29319./9.26.34.41.42.61./55./"
	draftTable   = []struct {
		hash     string // base64, as in the draft
		div, pos int
	}{
		{"fgSNUcziqvUcd1j46xGZdpLQmgyW+OZzGfJAx2/EyS0=", 31, 4},
		{"kMd2sgTSiCF1o11lM6Rs8yeQeRMLPnZo5k0wSFPMjHw=", 30, 30},
		{"pwrk69jq8cUF5KrD0vg31SQMOvtf5117Y6Ox5cm38f0=", 29, 19},
		{"KRXZEdXGiprKvqQ2aSnzYQpzaE0YwlfyDTBBI+R8kv8=", 28, 13},
		{"K2qq2NImq28ESPaVB9uCVrI0tPT/NOYAtryUcjGpzt8=", 27, 7},
		{"8PQ4tm652Kr8yV2D2OBKAYrKxWtkddxqtiMvIuknhgU=", 26, 22},
		{"fJQRVYErqgAmJAs7a01/SoACdnCBNcqzrGbUsFticjM=", 25, 12},
		{"wlfiQaw6S/bxcbT2u+7oshpAFxrsy6wIZyFD+uWle80=", 24, 28},
		{"ekEoRHYTkT6p5m2fP3mn354kQSI1pz/B1RKC+Fa8YXA=", 23, 15},
		{"ggmvds6SzOGPwr8vUwSPNHtk7WIsQLYiO2tl0V3yzZQ=", 22, 11},
		{"ntjVm6AGBtydG6l9aiTSSojdcp6UcYhk55Rg71y0Z+s=", 21, 5},
		{"CE14MeW+JUzb+D/gQ82dJF62NBapfROt7Ff2ngkT/XE=", 20, 27},
		{"ZRYzTo0OZ0ASx5keWlh3YH1Di4o9p5jefz+MCWmWjFk=", 19, 23},
		{"lvA2rjCw7sT0+SVNOZB29HZOVvIAiS3yA85wqE9ugPk=", 18, 6},
		{"aQy+Eof9q4MbDZam/D+Sxc5yLixLYdArJ6kr1KmrbKA=", 17, 14},
	}
)

func draftLottery(t *testing.T) *Lottery {
	t.Helper()
	names := make([]string, 31)
	for i := range names {
		names[i] = fmt.Sprintf("chair %d", i+1)
	}
	lottery, err := NewLottery(draftSources, names, WithHash(SHA256()))
	if err != nil {
		t.Fatal(err)
	}
	return lottery
}

func TestSHA256AgainstThePublishedExample(t *testing.T) {
	lottery := draftLottery(t)
	if lottery.Key() != draftKey {
		t.Errorf("key = %q, want %q", lottery.Key(), draftKey)
	}
	steps, err := lottery.Steps(len(draftTable))
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range draftTable {
		got := steps[i]
		if h := base64.StdEncoding.EncodeToString(got.Hash); h != want.hash || got.Remaining != want.div || got.Position != want.pos {
			t.Errorf("step %d = hash %s, div %d, position %d; want hash %s, div %d, position %d",
				i+1, h, got.Remaining, got.Position, want.hash, want.div, want.pos)
		}
	}
}

// The table says which hash it shows, and is wide enough for it.
func TestSHA256Transcript(t *testing.T) {
	var out strings.Builder
	if err := draftLottery(t).WriteTranscript(&out, 2); err != nil {
		t.Fatal(err)
	}
	want := `Key is:
 29319./9.26.34.41.42.61./55./
index                      hex value of SHA-256                      div  selected
 1  7E048D51CCE2AAF51C7758F8EB11997692D09A0C96F8E67319F240C76FC4C92D  31  ->  4 <-
 2  90C776B204D2882175A35D6533A46CF3279079130B3E7668E64D304853CC8C7C  30  -> 30 <-

Selected, in order:
 1. chair 4 (4)
 2. chair 30 (30)
`
	if out.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}

// MD5 is what the RFC specifies, so it is what a caller gets by not choosing.
func TestMD5IsTheDefault(t *testing.T) {
	plain := rfcLottery(t)
	if plain.Hash() != MD5() || MD5() != (Hash{}) {
		t.Errorf("the default hash is %v, want MD5, the zero value", plain.Hash())
	}
	want, _ := plain.Steps(25)
	for _, h := range []Hash{MD5(), {}} {
		lottery, err := NewLottery(rfcSources, rfcNames, WithHash(h))
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := lottery.Steps(25); !reflect.DeepEqual(got, want) {
			t.Errorf("WithHash(%v) changes the draw", h)
		}
	}
}

// A caller may leave an Option unset, so nil sets nothing.
func TestNilOptionSetsNothing(t *testing.T) {
	for _, tc := range []struct {
		options []Option
		want    Hash
	}{
		{[]Option{nil}, MD5()},
		{[]Option{WithHash(SHA256()), nil}, SHA256()},
	} {
		lottery, err := NewLottery(rfcSources, rfcNames, tc.options...)
		if err != nil || lottery.Hash() != tc.want {
			t.Errorf("hash is %v, %v; want %v", lottery.Hash(), err, tc.want)
		}
	}
}

func TestParseHash(t *testing.T) {
	for name, want := range map[string]Hash{"md5": MD5(), "sha256": SHA256()} {
		if got, err := ParseHash(name); err != nil || got != want {
			t.Errorf("ParseHash(%q) = %v, %v; want %v", name, got, err, want)
		}
	}
	for _, name := range []string{"", "MD5", "SHA-256", "sha-256", " md5", "sha1", "sha512"} {
		if got, err := ParseHash(name); !errors.Is(err, ErrInvalidHash) {
			t.Errorf("ParseHash(%q) = %v, %v; want ErrInvalidHash", name, got, err)
		}
	}
}

// Every hash on offer can be told from the others, by value and by name.
func TestHashesAreDistinct(t *testing.T) {
	names, flags := map[string]bool{}, map[string]bool{}
	for i, h := range hashes {
		if names[h.String()] || flags[h.get().flag] {
			t.Errorf("%v shares a name with another hash", h)
		}
		names[h.String()], flags[h.get().flag] = true, true
		for j, other := range hashes {
			if (h == other) != (i == j) {
				t.Errorf("%v == %v is %v", h, other, h == other)
			}
		}
	}
}

// oneByte is MD5 cut to its first byte.
type oneByte struct{ hash.Hash }

func (o oneByte) Sum(b []byte) []byte { return append(b, o.Hash.Sum(nil)[0]) }
func (o oneByte) Size() int           { return 1 }

// The size of the hash does not limit a draw, because each name has a hash
// of its own. With a hash of 8 bits, which has 256 values, four names in
// order from eight still come out in every one of the 1,680 ways.
func TestDrawIsNotLimitedByTheSizeOfOneHash(t *testing.T) {
	tiny := Hash{&hashFunction{name: "tiny", new: func() hash.Hash { return oneByte{md5.New()} }}}
	names := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	seen := map[string]bool{}
	for i := 0; i < 40000; i++ {
		lottery, err := NewLottery([]string{fmt.Sprint(i)}, names, WithHash(tiny))
		if err != nil {
			t.Fatal(err)
		}
		selected, err := lottery.Draw(4)
		if err != nil {
			t.Fatal(err)
		}
		seen[strings.Join(selected, "")] = true
	}
	if want := 8 * 7 * 6 * 5; len(seen) != want {
		t.Errorf("%d different draws, want all %d", len(seen), want)
	}
}

// A draw that uses SHA-256 in place of MD5.
func ExampleWithHash() {
	names := []string{"Ada", "Grace", "Edsger", "Barbara", "Donald"}
	lottery, err := NewLottery([]string{"9319", "2, 5, 12, 8, 10"}, names, WithHash(SHA256()))
	if err != nil {
		fmt.Println(err)
		return
	}
	selected, err := lottery.Draw(2)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(lottery.Hash(), selected)
	// Output: SHA-256 [Ada Barbara]
}
