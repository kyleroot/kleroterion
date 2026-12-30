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
// All three flags are required. -n 0 selects nobody but still prints the key,
// which shows how the sources were read.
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

// sourceList collects the values of a repeated -source flag.
type sourceList []string

func (s *sourceList) String() string     { return strings.Join(*s, " / ") }
func (s *sourceList) Set(v string) error { *s = append(*s, v); return nil }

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
	var sources sourceList
	flags.Var(&sources, "source", "one source of randomness, as its numbers, e.g. \"2, 5, 12, 8, 10\"; repeat for each source, in order")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: kleroterion -names FILE -n COUNT -source NUMBERS [-source NUMBERS ...]")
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
	lottery, err := kleroterion.NewLottery(sources, names)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	bits, err := kleroterion.EntropyNeeded(*n, lottery.Size())
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	fmt.Fprintf(stdout, "Pool of %d, selecting %d.\n", lottery.Size(), *n)
	fmt.Fprintf(stdout, "%d bits of entropy needed.\n", bits)
	if bits > kleroterion.MaxBitsEntropy {
		fmt.Fprintf(stdout, "Note: that is more than the %d bits the procedure can use, so not every possible selection can come up.\n", kleroterion.MaxBitsEntropy)
	}
	fmt.Fprintln(stdout)
	if err := lottery.WriteTranscript(stdout, *n); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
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
