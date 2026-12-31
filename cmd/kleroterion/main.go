// Command kleroterion runs the publicly verifiable random selection of
// RFC 3797 and prints its working, so that anyone can check the result.
//
//	kleroterion -names volunteers.txt -n 10 \
//	    -source "9319" -source "2, 5, 12, 8, 10" -source "9, 18, 26, 34, 41, 45"
//
// The names file holds the published list, one name to a line, in the
// published order. Each -source is one source of randomness, given as the
// numbers it produced; sources are used in the order given.
//
// Those three flags are required. -n 0 selects nobody but still prints the
// key, which shows how the sources were read.
//
// If someone selected cannot serve, run it again with the same list and
// sources and add -ineligible with their name, once for each such person:
//
//	kleroterion -names volunteers.txt -n 10 -source ... -ineligible "Charity"
//
// They are passed over, marked so in the working, and the next in the order
// is taken. Leave the names file as published: removing a name from it would
// change the whole selection.
//
// The hash is MD5, as RFC 3797 specifies. -hash sha256 uses SHA-256 in its
// place, which gives a different selection: announce it with the list and the
// sources, before the numbers are known.
//
// The list's fingerprint is printed before the working. Two people who get
// the same fingerprint used the same names in the same order.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/kyleroot/kleroterion"
)

// stringList collects the values of a repeated flag.
type stringList []string

func (s *stringList) String() string     { return strings.Join(*s, " / ") }
func (s *stringList) Set(v string) error { *s = append(*s, v); return nil }

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run is the program: it returns the exit status. 0 is success, 1 a problem
// with the names, sources or size, and 2 a mistake in how it was called.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("kleroterion", flag.ContinueOnError)
	flags.SetOutput(stderr)
	namesPath := flags.String("names", "", "file with the published list, one name per line, or - for standard input")
	n := flags.Int("n", 0, "how many names to select; 0 shows the key and selects nobody")
	var sources, ineligible stringList
	flags.Var(&sources, "source", "one source of randomness, as its numbers, e.g. \"2, 5, 12, 8, 10\"; repeat for each source, in order")
	flags.Var(&ineligible, "ineligible", "a `name` in the list to pass over, taking the next in the order; repeat for each person")
	var hash kleroterion.Hash // MD5 unless -hash says otherwise
	flags.Func("hash", "the `hash` to use: md5, as RFC 3797 specifies, or sha256 (default md5)", func(name string) (err error) {
		hash, err = kleroterion.ParseHash(name)
		return err
	})
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: kleroterion -names FILE -n COUNT -source NUMBERS [-source NUMBERS ...] [-ineligible NAME ...] [-hash md5|sha256]")
		fmt.Fprintln(stderr, "Selects COUNT names from FILE as RFC 3797 specifies, and prints the working.")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	// A missing -n is a mistake, but -n 0 is a request like any other, so the
	// two are told apart by whether the flag was given, not by its value.
	nGiven := false
	flags.Visit(func(f *flag.Flag) { nGiven = nGiven || f.Name == "n" })
	if *namesPath == "" || !nGiven || len(sources) == 0 || flags.NArg() > 0 {
		flags.Usage()
		return 2
	}

	names, err := readNames(*namesPath, stdin)
	if err != nil {
		fmt.Fprintln(stderr, "kleroterion:", err)
		return 1
	}
	lottery, err := kleroterion.NewLottery(sources, names, kleroterion.WithHash(hash))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	passOver, err := ineligibleNames(ineligible, names)
	if err != nil {
		fmt.Fprintln(stderr, "kleroterion:", err)
		return 1
	}
	bits, err := kleroterion.EntropyNeeded(*n, lottery.Size())
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	// Worked out before anything is printed, so that a failure prints no
	// part of a result.
	var transcript strings.Builder
	if err := lottery.WriteTranscriptEligible(&transcript, *n, func(name string) bool { return !passOver[name] }); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fingerprint, err := kleroterion.ListFingerprint(names)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	fmt.Fprintf(stdout, "Pool of %d, selecting %d.\n", lottery.Size(), *n)
	fmt.Fprintf(stdout, "List fingerprint (SHA-256): %s\n", fingerprint)
	fmt.Fprintf(stdout, "%d bits of entropy needed.\n", bits)
	fmt.Fprintln(stdout)
	if _, err := io.WriteString(stdout, transcript.String()); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

// ineligibleNames returns the set of names given with -ineligible. Each must
// be in the published list, spelled as it is there, and given once: anything
// else is probably a typing mistake, and would pass over the wrong people.
func ineligibleNames(given, published []string) (map[string]bool, error) {
	listed := make(map[string]bool, len(published))
	for _, name := range published {
		listed[name] = true
	}
	set := make(map[string]bool, len(given))
	for _, name := range given {
		name = strings.TrimSpace(name)
		if !listed[name] {
			return nil, fmt.Errorf("ineligible name %q is not in the list", name)
		}
		if set[name] {
			return nil, fmt.Errorf("ineligible name %q is given twice", name)
		}
		set[name] = true
	}
	return set, nil
}

// readNames reads the published list: one name per line, in order. Blank
// lines are skipped, and space around a name is dropped.
func readNames(path string, stdin io.Reader) ([]string, error) {
	in := stdin
	if path != "-" {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		in = f
	}
	var names []string
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		if name := strings.TrimSpace(scanner.Text()); name != "" {
			names = append(names, name)
		}
	}
	return names, scanner.Err()
}
