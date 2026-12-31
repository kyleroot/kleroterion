package kleroterion

import (
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// The fully worked example of RFC 3797, section 6.
var (
	rfcNames = []string{"John", "Mary", "Bashful", "Dopey", "Sleepy", "Grouchy", "Doc", "Sneazy", "Handsome",
		"Cassandra", "Pollyanna", "Pendragon", "Pandora", "Faith", "Hope", "Charity", "Lee", "Longsuffering",
		"Chastity", "Smith", "Pride", "Sloth", "Envy", "Anger", "Kasczynski"}
	rfcSources = []string{"9319", "2, 5, 12, 8, 10", "9, 18, 26, 34, 41, 45"}
	rfcKey     = "9319./2.5.8.10.12./9.18.26.34.41.45./"
	// The RFC's table: hash, divisor and position selected, for 16 selections.
	rfcTable = []struct {
		hash     string
		div, pos int
	}{
		{"990DD0A5692A029A98B5E01AA28F3459", 25, 17},
		{"3691E55CB63FCC37914430B2F70B5EC6", 24, 7},
		{"FE814EDF564C190AC1D25753979990FA", 23, 2},
		{"1863CCACEB568C31D7DDBDF1D4E91387", 22, 16},
		{"F4AB33DF4889F0AF29C513905BE1D758", 21, 25},
		{"13EAEB529F61ACFB9A29D0BA3A60DE4A", 20, 23},
		{"992DB77C382CA2BDB9727001F3CDCCD9", 19, 8},
		{"63AB4258ECA922976811C7F55C383CE7", 18, 24},
		{"DFBC5AC97CED01B3A6E348E3CC63F40D", 17, 19},
		{"31CB111C4A4EBE9287CEAE16FE51B909", 16, 13},
		{"07FA46C122F164C215BBC72793B189A3", 15, 22},
		{"AC52F8D75CCBE2E61AFEB3387637D501", 14, 5},
		{"53306F73E14FC0B2FBF434218D25948E", 13, 18},
		{"B5D1403501A81F9A47318BE7893B347C", 12, 9},
		{"85B10B356AA06663EF1B1B407765100A", 11, 1},
		{"3269E6CE559ABD57E2BA6AAB495EB9BD", 10, 4},
	}
)

func rfcLottery(t testing.TB) *Lottery {
	t.Helper()
	lottery, err := NewLottery(rfcSources, rfcNames)
	if err != nil {
		t.Fatal(err)
	}
	return lottery
}

func TestRFCExampleKey(t *testing.T) {
	if got := rfcLottery(t).Key(); got != rfcKey {
		t.Errorf("key = %q, want %q", got, rfcKey)
	}
}

// Every row of the RFC's table: hash, divisor and position.
func TestRFCExampleSteps(t *testing.T) {
	steps, err := rfcLottery(t).Steps(len(rfcTable))
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != len(rfcTable) {
		t.Fatalf("%d steps, want %d", len(steps), len(rfcTable))
	}
	for i, want := range rfcTable {
		got := steps[i]
		if got.Index != i+1 || strings.ToUpper(hex.EncodeToString(got.Hash[:])) != want.hash || got.Remaining != want.div || got.Position != want.pos {
			t.Errorf("step %d = index %d, hash %X, div %d, position %d; want hash %s, div %d, position %d",
				i+1, got.Index, got.Hash, got.Remaining, got.Position, want.hash, want.div, want.pos)
		}
		if got.Name != rfcNames[want.pos-1] {
			t.Errorf("step %d selected %q, want %q", i+1, got.Name, rfcNames[want.pos-1])
		}
	}
}

func TestRFCExampleDraw(t *testing.T) {
	got, err := rfcLottery(t).Draw(10)
	want := []string{"Lee", "Doc", "Mary", "Charity", "Kasczynski", "Envy", "Sneazy", "Anger", "Chastity", "Pandora"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Draw(10) = %v, %v; want %v", got, err, want)
	}
}

// "Should one of the above turn out to be ineligible or decline to serve,
// the next would be Sloth, number 22."
func TestRFCExampleReplacement(t *testing.T) {
	lottery := rfcLottery(t)
	selected, passedOver, err := lottery.DrawEligible(10, func(name string) bool { return name != "Charity" })
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, step := range selected {
		names = append(names, step.Name)
	}
	want := []string{"Lee", "Doc", "Mary", "Kasczynski", "Envy", "Sneazy", "Anger", "Chastity", "Pandora", "Sloth"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("selected %v, want %v", names, want)
	}
	// Charity has the fourth turn, and everyone's working is as it was.
	steps, _ := lottery.Steps(11)
	if !reflect.DeepEqual(passedOver, steps[3:4]) || passedOver[0].Name != "Charity" {
		t.Errorf("passed over %v, want %v", passedOver, steps[3:4])
	}
	if !reflect.DeepEqual(selected[:3], steps[:3]) || !reflect.DeepEqual(selected[3:], steps[4:]) {
		t.Errorf("the working of those selected is %v, want that of %v without the fourth", selected, steps)
	}
}

// The table lines are laid out exactly as in the RFC.
func TestRFCExampleTranscript(t *testing.T) {
	var out strings.Builder
	if err := rfcLottery(t).WriteTranscript(&out, 16); err != nil {
		t.Fatal(err)
	}
	var want strings.Builder
	want.WriteString("Key is:\n " + rfcKey + "\n")
	want.WriteString("index        hex value of MD5        div  selected\n")
	for i, row := range rfcTable {
		fmt.Fprintf(&want, "%2d  %s  %2d  -> %2d <-\n", i+1, row.hash, row.div, row.pos)
	}
	if !strings.HasPrefix(out.String(), want.String()) {
		t.Errorf("transcript:\n%s\nwant it to begin:\n%s", out.String(), want.String())
	}
	for _, line := range []string{"Selected, in order:", " 1. Lee (17)", "10. Pandora (13)", "16. Dopey (4)"} {
		if !strings.Contains(out.String(), line+"\n") {
			t.Errorf("transcript lacks the line %q", line)
		}
	}
}

func TestKeyFormatting(t *testing.T) {
	for _, tc := range []struct {
		sources []string
		want    string
	}{
		{[]string{"9319"}, "9319./"},
		{[]string{"2, 5, 12, 8, 10"}, "2.5.8.10.12./"},
		{[]string{"10 9 8;7,6"}, "6.7.8.9.10./"},
		{[]string{"3 and 4"}, "3.4./"},
		{[]string{"3 et 4 où 5 – 6 и 7"}, "3.4.5.6.7./"},
		// Leading and trailing zeros go; a zero whole part keeps one zero.
		{[]string{"007", "0", "000"}, "7./0./0./"},
		{[]string{"1.50", ".5", "5.", "0.250"}, "1.5/0.5/5./0.25/"},
		{[]string{"0.3 0.25 0.125"}, "0.1250.250.3/"},
		// Numbers too long for a float are kept exactly.
		{[]string{"123456789012345678901234567890"}, "123456789012345678901234567890./"},
		{[]string{"0.123456789012345678901"}, "0.123456789012345678901/"},
		{[]string{"36893488147419103233 36893488147419103232"}, "36893488147419103232.36893488147419103233./"},
		{[]string{"0.1234567891 0.1234567890"}, "0.1234567890.1234567891/"},
		{[]string{"1.9 10 9"}, "1.99.10./"},
	} {
		got, err := format(tc.sources)
		if err != nil || got != tc.want {
			t.Errorf("format(%q) = %q, %v; want %q", tc.sources, got, err, tc.want)
		}
	}
}

func TestInvalidSourcesAreRefused(t *testing.T) {
	names := []string{"a", "b", "c"}
	for _, sources := range [][]string{
		// No sources at all: the key would be empty and the selection predictable.
		nil, {},
		{"1.5.2"}, {"9319", "."}, {"9319", "..."}, {"9319", ""}, {"9319", "none"}, {"7", "3, 4, 5.6.7"},
		// Not plain decimals: these used to be read as other numbers.
		{"-3"}, {"+4"}, {"1e9"}, {"0x10"}, {"5%"}, {"#7"}, {"1,000.5a"}, {"2-5-12"}, {"٣"}, {"½"},
		// Digits and numerals other than 0 to 9, beside good numbers: these
		// used to be skipped as if they were words.
		{"1 ２ 3"}, {"1 ٣ 3"}, {"1 ५ 3"}, {"1 ½ 3"}, {"1 ² 3"}, {"1 Ⅳ 3"}, {"1 ② 3"}, {"1 〇 3"},
		{"1 ２５ 3"}, {"1 ．５ 3"}, {"1 no２ 3"}, {"1 2５ 3"}, {"9319", "4 and ５"},
	} {
		lottery, err := NewLottery(sources, names)
		if !errors.Is(err, ErrInvalidSource) || lottery != nil {
			t.Errorf("NewLottery(%q) = %v, %v; want ErrInvalidSource", sources, lottery, err)
		}
	}
}

func TestInvalidPoolsAreRefused(t *testing.T) {
	for name, names := range map[string][]string{
		"blank":      {"a", "", "c"},
		"whitespace": {"a", " \t", "c"},
		"repeated":   {"a", "b", "a"},
		"too large":  make([]string, MaxPoolSize+1),
	} {
		if name == "too large" {
			for i := range names {
				names[i] = fmt.Sprint(i)
			}
		}
		if _, err := NewLottery([]string{"1"}, names); !errors.Is(err, ErrInvalidPool) {
			t.Errorf("%s pool: err = %v, want ErrInvalidPool", name, err)
		}
	}
	largest := make([]string, MaxPoolSize)
	for i := range largest {
		largest[i] = fmt.Sprint(i)
	}
	lottery, err := NewLottery([]string{"1"}, largest)
	if err != nil {
		t.Fatalf("a pool of %d: %v", MaxPoolSize, err)
	}
	if got, err := lottery.Draw(300); err != nil || len(got) != 300 {
		t.Errorf("Draw(300) from the largest pool = %d names, %v", len(got), err)
	}
}

func TestDrawSizes(t *testing.T) {
	lottery, err := NewLottery([]string{"1"}, []string{"a", "b", "c"})
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{-1, 4, 100} {
		if _, err := lottery.Draw(n); !errors.Is(err, ErrDrawSize) {
			t.Errorf("Draw(%d) from a pool of 3: err = %v, want ErrDrawSize", n, err)
		}
	}
	if got, err := lottery.Draw(0); err != nil || len(got) != 0 {
		t.Errorf("Draw(0) = %v, %v; want an empty selection", got, err)
	}
	if got, err := lottery.Draw(3); err != nil || len(got) != 3 {
		t.Errorf("Draw(3) = %v, %v; want all three", got, err)
	}
	if _, _, err := lottery.DrawEligible(2, func(name string) bool { return name == "b" }); !errors.Is(err, ErrDrawSize) {
		t.Errorf("DrawEligible(2) with one eligible name: err = %v, want ErrDrawSize", err)
	}
	if _, _, err := lottery.DrawEligible(-1, func(string) bool { return true }); !errors.Is(err, ErrDrawSize) {
		t.Errorf("DrawEligible(-1): err = %v, want ErrDrawSize", err)
	}
}

// The pool is copied: changing the caller's slice afterwards changes nothing.
func TestLotteryKeepsItsOwnCopyOfThePool(t *testing.T) {
	names := []string{"a", "b", "c", "d"}
	lottery, _ := NewLottery([]string{"7"}, names)
	before, _ := lottery.Draw(4)
	names[0], names[1] = "x", "y"
	after, _ := lottery.Draw(4)
	if !reflect.DeepEqual(before, after) {
		t.Errorf("the selection changed from %v to %v", before, after)
	}
}

// Values from section 3.3 of the RFC: bits needed to select 10 from a pool.
func TestEntropyNeeded(t *testing.T) {
	for pool, want := range map[int]int{20: 18, 25: 22, 30: 25, 35: 28, 40: 30, 50: 34, 60: 37, 75: 40, 100: 44, 120: 47} {
		if got, err := EntropyNeeded(10, pool); err != nil || got != want {
			t.Errorf("EntropyNeeded(10, %d) = %d, %v; want %d", pool, got, err, want)
		}
	}
	// Selecting nobody, or everybody, is no choice at all.
	for _, tc := range [][2]int{{0, 5}, {5, 5}, {0, 0}} {
		if got, err := EntropyNeeded(tc[0], tc[1]); err != nil || got != 0 {
			t.Errorf("EntropyNeeded(%d, %d) = %d, %v; want 0", tc[0], tc[1], got, err)
		}
	}
	for _, tc := range [][2]int{{10, 5}, {-1, 5}} {
		if _, err := EntropyNeeded(tc[0], tc[1]); !errors.Is(err, ErrDrawSize) {
			t.Errorf("EntropyNeeded(%d, %d): err = %v, want ErrDrawSize", tc[0], tc[1], err)
		}
	}
	// Half of a pool of 200 has more outcomes than a 128-bit hash can reach.
	if got, _ := EntropyNeeded(100, 200); got <= MaxBitsEntropy {
		t.Errorf("EntropyNeeded(100, 200) = %d, want more than %d", got, MaxBitsEntropy)
	}
}

func TestModulo(t *testing.T) {
	for _, tc := range []struct {
		dividend string
		divisor  uint16
		want     int
	}{
		// From the RFC's table.
		{"990DD0A5692A029A98B5E01AA28F3459", 25, 16},
		{"3691E55CB63FCC37914430B2F70B5EC6", 24, 6},
		{"FE814EDF564C190AC1D25753979990FA", 23, 1},
		{"1863CCACEB568C31D7DDBDF1D4E91387", 22, 13},
		// A divisor above 255 used to overflow a 16-bit running remainder.
		{"FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF", 65535, 0},
		{"FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF", 1000, 455},
	} {
		var dividend [16]byte
		raw, _ := hex.DecodeString(tc.dividend)
		copy(dividend[:], raw)
		if got, err := modulo(tc.divisor, dividend); err != nil || got != tc.want {
			t.Errorf("modulo(%d, %s) = %d, %v; want %d", tc.divisor, tc.dividend, got, err, tc.want)
		}
	}
	if _, err := modulo(0, [16]byte{1}); err == nil {
		t.Error("modulo by zero returned no error")
	}
}

// The example of RFC 3797, section 6.
func ExampleLottery_Draw() {
	names := []string{"John", "Mary", "Bashful", "Dopey", "Sleepy", "Grouchy", "Doc", "Sneazy", "Handsome",
		"Cassandra", "Pollyanna", "Pendragon", "Pandora", "Faith", "Hope", "Charity", "Lee", "Longsuffering",
		"Chastity", "Smith", "Pride", "Sloth", "Envy", "Anger", "Kasczynski"}
	sources := []string{"9319", "2, 5, 12, 8, 10", "9, 18, 26, 34, 41, 45"}

	lottery, err := NewLottery(sources, names)
	if err != nil {
		panic(err)
	}
	selected, err := lottery.Draw(3)
	if err != nil {
		panic(err)
	}
	fmt.Println(lottery.Key())
	fmt.Println(selected)
	// Output:
	// 9319./2.5.8.10.12./9.18.26.34.41.45./
	// [Lee Doc Mary]
}

func ExampleLottery_WriteTranscript() {
	lottery, err := NewLottery([]string{"9319", "2, 5, 12, 8, 10"}, []string{"Ada", "Grace", "Edsger", "Barbara"})
	if err != nil {
		panic(err)
	}
	var out strings.Builder
	if err := lottery.WriteTranscript(&out, 2); err != nil {
		panic(err)
	}
	fmt.Print(out.String())
	// Output:
	// Key is:
	//  9319./2.5.8.10.12./
	// index        hex value of MD5        div  selected
	//  1  DCCA2D7A9AF5D82EE22590E1C70CC247   4  ->  4 <-
	//  2  7E5E192D995E4E283CCCE95590D41A46   3  ->  1 <-
	//
	// Selected, in order:
	//  1. Barbara (4)
	//  2. Ada (1)
}

func ExampleEntropyNeeded() {
	bits, _ := EntropyNeeded(10, 100)
	fmt.Println(bits, "bits to select 10 of 100")
	// Output: 44 bits to select 10 of 100
}
