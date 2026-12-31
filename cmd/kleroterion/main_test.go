package main

import (
	"strings"
	"testing"
)

const rfcNames = `John
Mary
Bashful
Dopey
Sleepy
Grouchy
Doc
Sneazy
Handsome
Cassandra
Pollyanna
Pendragon
Pandora
Faith
Hope
Charity
Lee
Longsuffering
Chastity
Smith
Pride
Sloth
Envy
Anger
Kasczynski
`

// The worked example of RFC 3797, section 6, from the command line.
func TestRFCExample(t *testing.T) {
	var out, errOut strings.Builder
	status := run([]string{"-names", "-", "-n", "10", "-source", "9319", "-source", "2, 5, 12, 8, 10", "-source", "9, 18, 26, 34, 41, 45"},
		strings.NewReader(rfcNames), &out, &errOut)
	if status != 0 || errOut.Len() != 0 {
		t.Fatalf("status %d, stderr %q", status, errOut.String())
	}
	for _, want := range []string{
		"Pool of 25, selecting 10.\n",
		"List fingerprint (SHA-256): 1b58e51b4163894cf0ee5ee43c5203d7b3e9c61593040442f032c5aeddcf0150\n",
		"22 bits of entropy needed.\n",
		"Key is:\n 9319./2.5.8.10.12./9.18.26.34.41.45./\n",
		" 1  990DD0A5692A029A98B5E01AA28F3459  25  -> 17 <-\n",
		"10  31CB111C4A4EBE9287CEAE16FE51B909  16  -> 13 <-\n",
		" 1. Lee (17)\n",
		"10. Pandora (13)\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}

var rfcArgs = []string{"-names", "-", "-n", "10", "-source", "9319", "-source", "2, 5, 12, 8, 10", "-source", "9, 18, 26, 34, 41, 45"}

// The whole output without -ineligible, byte for byte.
const rfcOutput = `Pool of 25, selecting 10.
List fingerprint (SHA-256): 1b58e51b4163894cf0ee5ee43c5203d7b3e9c61593040442f032c5aeddcf0150
22 bits of entropy needed.

Key is:
 9319./2.5.8.10.12./9.18.26.34.41.45./
index        hex value of MD5        div  selected
 1  990DD0A5692A029A98B5E01AA28F3459  25  -> 17 <-
 2  3691E55CB63FCC37914430B2F70B5EC6  24  ->  7 <-
 3  FE814EDF564C190AC1D25753979990FA  23  ->  2 <-
 4  1863CCACEB568C31D7DDBDF1D4E91387  22  -> 16 <-
 5  F4AB33DF4889F0AF29C513905BE1D758  21  -> 25 <-
 6  13EAEB529F61ACFB9A29D0BA3A60DE4A  20  -> 23 <-
 7  992DB77C382CA2BDB9727001F3CDCCD9  19  ->  8 <-
 8  63AB4258ECA922976811C7F55C383CE7  18  -> 24 <-
 9  DFBC5AC97CED01B3A6E348E3CC63F40D  17  -> 19 <-
10  31CB111C4A4EBE9287CEAE16FE51B909  16  -> 13 <-

Selected, in order:
 1. Lee (17)
 2. Doc (7)
 3. Mary (2)
 4. Charity (16)
 5. Kasczynski (25)
 6. Envy (23)
 7. Sneazy (8)
 8. Anger (24)
 9. Chastity (19)
10. Pandora (13)
`

// The same example with Charity, selected fourth, unable to serve. Every line
// of the table up to the tenth is as before, and an eleventh is added.
const rfcReplacementOutput = `Pool of 25, selecting 10.
List fingerprint (SHA-256): 1b58e51b4163894cf0ee5ee43c5203d7b3e9c61593040442f032c5aeddcf0150
22 bits of entropy needed.

Key is:
 9319./2.5.8.10.12./9.18.26.34.41.45./
index        hex value of MD5        div  selected
 1  990DD0A5692A029A98B5E01AA28F3459  25  -> 17 <-
 2  3691E55CB63FCC37914430B2F70B5EC6  24  ->  7 <-
 3  FE814EDF564C190AC1D25753979990FA  23  ->  2 <-
 4  1863CCACEB568C31D7DDBDF1D4E91387  22  -> 16 <-  passed over
 5  F4AB33DF4889F0AF29C513905BE1D758  21  -> 25 <-
 6  13EAEB529F61ACFB9A29D0BA3A60DE4A  20  -> 23 <-
 7  992DB77C382CA2BDB9727001F3CDCCD9  19  ->  8 <-
 8  63AB4258ECA922976811C7F55C383CE7  18  -> 24 <-
 9  DFBC5AC97CED01B3A6E348E3CC63F40D  17  -> 19 <-
10  31CB111C4A4EBE9287CEAE16FE51B909  16  -> 13 <-
11  07FA46C122F164C215BBC72793B189A3  15  -> 22 <-

Selected, in order:
 1. Lee (17)
 2. Doc (7)
 3. Mary (2)
 4. Kasczynski (25)
 5. Envy (23)
 6. Sneazy (8)
 7. Anger (24)
 8. Chastity (19)
 9. Pandora (13)
10. Sloth (22)

Passed over as ineligible:
 Charity (16)
`

func TestWholeOutput(t *testing.T) {
	for name, tc := range map[string]struct {
		extra []string
		want  string
	}{
		"nobody ineligible":            {nil, rfcOutput},
		"ineligible, but not selected": {[]string{"-ineligible", "John"}, rfcOutput},
		"one replaced":                 {[]string{"-ineligible", "Charity"}, rfcReplacementOutput},
		"space around the name":        {[]string{"-ineligible", " Charity "}, rfcReplacementOutput},
	} {
		var out, errOut strings.Builder
		args := append(append([]string(nil), rfcArgs...), tc.extra...)
		status := run(args, strings.NewReader(rfcNames), &out, &errOut)
		if status != 0 || errOut.Len() != 0 {
			t.Errorf("%s: status %d, stderr %q", name, status, errOut.String())
		}
		if out.String() != tc.want {
			t.Errorf("%s: output:\n%s\nwant:\n%s", name, out.String(), tc.want)
		}
	}
}

func TestIneligibleMistakesPrintNoResult(t *testing.T) {
	for name, tc := range map[string]struct {
		extra  []string
		stderr string
	}{
		"not in the list":  {[]string{"-ineligible", "Charlie"}, `"Charlie" is not in the list`},
		"different case":   {[]string{"-ineligible", "charity"}, `"charity" is not in the list`},
		"blank":            {[]string{"-ineligible", ""}, `"" is not in the list`},
		"given twice":      {[]string{"-ineligible", "Lee", "-ineligible", "Lee"}, `"Lee" is given twice`},
		"too few eligible": {[]string{"-n", "24", "-ineligible", "Lee", "-ineligible", "Doc"}, "only 23 of the 25 names are eligible, and 24 were wanted"},
	} {
		var out, errOut strings.Builder
		args := append(append([]string(nil), rfcArgs...), tc.extra...)
		status := run(args, strings.NewReader(rfcNames), &out, &errOut)
		if status != 1 || !strings.Contains(errOut.String(), tc.stderr) {
			t.Errorf("%s: status %d, stderr %q; want status 1 and %q", name, status, errOut.String(), tc.stderr)
		}
		if out.Len() != 0 {
			t.Errorf("%s: printed %q despite the mistake", name, out.String())
		}
	}
}

// -hash md5 is the default. SHA-256 keeps the key and the list, and says in
// the table that it was used.
func TestHash(t *testing.T) {
	output := func(extra ...string) string {
		var out, errOut strings.Builder
		args := append(append([]string(nil), rfcArgs...), extra...)
		if status := run(args, strings.NewReader(rfcNames), &out, &errOut); status != 0 || errOut.Len() != 0 {
			t.Fatalf("%q: status %d, stderr %q", extra, status, errOut.String())
		}
		return out.String()
	}
	if got := output("-hash", "md5"); got != rfcOutput {
		t.Errorf("-hash md5 printed:\n%s\nwant:\n%s", got, rfcOutput)
	}
	got := output("-hash", "sha256")
	before, _, _ := strings.Cut(rfcOutput, "index")
	if !strings.HasPrefix(got, before) {
		t.Errorf("-hash sha256 changes what comes before the table:\n%s", got)
	}
	if !strings.Contains(got, " hex value of SHA-256 ") || strings.Contains(got, "MD5") {
		t.Errorf("the table does not say that SHA-256 was used:\n%s", got)
	}
	// From: printf '\0\09319./2.5.8.10.12./9.18.26.34.41.45./\0\0' | sha256sum
	if first := " 1  2C387B04B3EC92A0E1361C2B44A552E020B918EA986A808E8392C70BC337D90F  25  -> "; !strings.Contains(got, first) {
		t.Errorf("output lacks %q:\n%s", first, got)
	}
}

func TestBlankLinesAndSpacesInTheNamesAreIgnored(t *testing.T) {
	var plain, spaced strings.Builder
	args := []string{"-names", "-", "-n", "2", "-source", "7 8 9"}
	run(args, strings.NewReader("a\nb\nc\n"), &plain, &strings.Builder{})
	run(args, strings.NewReader("\n  a  \r\n\nb\n\n c\n\n"), &spaced, &strings.Builder{})
	if plain.String() == "" || plain.String() != spaced.String() {
		t.Errorf("outputs differ:\n%s\n---\n%s", plain.String(), spaced.String())
	}
}

func TestMistakesAreReported(t *testing.T) {
	for name, tc := range map[string]struct {
		args   []string
		names  string
		status int
		stderr string
	}{
		"no arguments":     {nil, "", 2, "Usage:"},
		"no sources":       {[]string{"-names", "-", "-n", "1"}, "a\nb\n", 2, "Usage:"},
		"no count":         {[]string{"-names", "-", "-source", "1"}, "a\nb\n", 2, "Usage:"},
		"empty count":      {[]string{"-names", "-", "-n", "", "-source", "1"}, "a\nb\n", 2, "Usage:"},
		"full-width digit": {[]string{"-names", "-", "-n", "1", "-source", "1 ２ 3"}, "a\nb\n", 1, "U+FF12"},
		"unknown hash":     {[]string{"-names", "-", "-n", "1", "-source", "1", "-hash", "sha1"}, "a\nb\n", 2, `"sha1" is not one of md5, sha256`},
		"empty hash":       {[]string{"-names", "-", "-n", "1", "-source", "1", "-hash", ""}, "a\nb\n", 2, "invalid hash"},
		"stray argument":   {[]string{"-names", "-", "-n", "1", "-source", "1", "extra"}, "a\nb\n", 2, "Usage:"},
		"bad source":       {[]string{"-names", "-", "-n", "1", "-source", "1e9"}, "a\nb\n", 1, "not a plain decimal number"},
		"too many wanted":  {[]string{"-names", "-", "-n", "3", "-source", "1"}, "a\nb\n", 1, "cannot select 3 from a pool of 2"},
		"repeated name":    {[]string{"-names", "-", "-n", "1", "-source", "1"}, "a\nb\na\n", 1, "listed twice"},
		"missing file":     {[]string{"-names", "/no/such/file", "-n", "1", "-source", "1"}, "", 1, "no such file"},
		"negative request": {[]string{"-names", "-", "-n", "-1", "-source", "1"}, "a\nb\n", 1, "cannot select -1"},
	} {
		var out, errOut strings.Builder
		status := run(tc.args, strings.NewReader(tc.names), &out, &errOut)
		if status != tc.status || !strings.Contains(errOut.String(), tc.stderr) {
			t.Errorf("%s: status %d, stderr %q; want status %d and %q", name, status, errOut.String(), tc.status, tc.stderr)
		}
		if tc.status != 0 && strings.Contains(out.String(), "Key is") {
			t.Errorf("%s: a transcript was printed despite the mistake", name)
		}
	}
}

// Asking for nobody is not a mistake: it shows the key and selects no one.
func TestExplicitZeroShowsTheKeyAndSelectsNobody(t *testing.T) {
	var out, errOut strings.Builder
	status := run([]string{"-names", "-", "-n", "0", "-source", "3 1 2"}, strings.NewReader("a\nb\n"), &out, &errOut)
	if status != 0 || errOut.Len() != 0 {
		t.Fatalf("status %d, stderr %q", status, errOut.String())
	}
	if !strings.Contains(out.String(), "Key is:\n 1.2.3./\n") || strings.Contains(out.String(), "Selected") {
		t.Errorf("want the key and no selection:\n%s", out.String())
	}
}

// A draw can use more entropy than one hash holds, so the figure stands alone,
// with no warning.
func TestLargeDrawPrintsTheEntropyNeeded(t *testing.T) {
	var names strings.Builder
	for i := 0; i < 200; i++ {
		names.WriteString("name ")
		names.WriteString(strings.Repeat("x", i+1))
		names.WriteString("\n")
	}
	var out strings.Builder
	if status := run([]string{"-names", "-", "-n", "100", "-source", "1"}, strings.NewReader(names.String()), &out, &strings.Builder{}); status != 0 {
		t.Fatalf("status %d", status)
	}
	if !strings.Contains(out.String(), "\n196 bits of entropy needed.\n\nKey is:\n") {
		t.Errorf("unexpected output:\n%.300s", out.String())
	}
}
