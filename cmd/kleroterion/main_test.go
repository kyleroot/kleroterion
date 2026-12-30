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

func TestWarnsWhenMoreEntropyIsNeededThanTheHashHolds(t *testing.T) {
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
	if !strings.Contains(out.String(), "more than the 128 bits") {
		t.Errorf("no warning in:\n%.300s", out.String())
	}
}
