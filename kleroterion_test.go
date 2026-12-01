package kleroterion

import (
	"fmt"
	"reflect"
	"testing"
)

func TestEntropy(t *testing.T) {
	// Values taken from Section 3.3 of the RFC.
	m := map[int]int{
		20:  18,
		25:  22,
		30:  25,
		35:  28,
		40:  30,
		50:  34,
		60:  37,
		75:  40,
		100: 44,
		120: 47,
	}

	for key, value := range m {
		bits, _ := entropy(10, key)
		if bits != value {
			t.Fail()
		}
	}
}

func TestEntropyNGreaterThanP(t *testing.T) {
	// Trying to select more items than are in the pool.
	_, err := entropy(10, 5)
	if err == nil {
		t.Fail()
	}
}

func TestEntropyNoSelectedItems(t *testing.T) {
	// Cannot select less than one item.
	_, err := entropy(0, 5)
	if err == nil {
		t.Fail()
	}
}

func TestHash(t *testing.T) {
	// Values taken Section 6 of the RFC.
	inputs := "9319./2.5.8.10.12./9.18.26.34.41.45./"
	m := map[int][16]byte{
		0: [16]byte{0x99, 0x0D, 0xD0, 0xA5, 0x69, 0x2A, 0x02, 0x9A, 0x98, 0xB5, 0xE0, 0x1A, 0xA2, 0x8F, 0x34, 0x59},
		1: [16]byte{0x36, 0x91, 0xE5, 0x5C, 0xB6, 0x3F, 0xCC, 0x37, 0x91, 0x44, 0x30, 0xB2, 0xF7, 0x0B, 0x5E, 0xC6},
		2: [16]byte{0xFE, 0x81, 0x4E, 0xDF, 0x56, 0x4C, 0x19, 0x0A, 0xC1, 0xD2, 0x57, 0x53, 0x97, 0x99, 0x90, 0xFA},
	}

	for iter, exampleHash := range m {
		hash := hash(inputs, iter)
		if hash != exampleHash {
			t.Fail()
		}
	}
}

func TestModulo(t *testing.T) {
	// Values taken Section 6 of the RFC.
	var examples = []struct {
		dividend  [16]byte
		divisor   uint16
		remainder int
	}{
		{[16]byte{0x99, 0x0D, 0xD0, 0xA5, 0x69, 0x2A, 0x02, 0x9A, 0x98, 0xB5, 0xE0, 0x1A, 0xA2, 0x8F, 0x34, 0x59}, 25, 16},
		{[16]byte{0x36, 0x91, 0xE5, 0x5C, 0xB6, 0x3F, 0xCC, 0x37, 0x91, 0x44, 0x30, 0xB2, 0xF7, 0x0B, 0x5E, 0xC6}, 24, 6},
		{[16]byte{0xFE, 0x81, 0x4E, 0xDF, 0x56, 0x4C, 0x19, 0x0A, 0xC1, 0xD2, 0x57, 0x53, 0x97, 0x99, 0x90, 0xFA}, 23, 1},
		{[16]byte{0x18, 0x63, 0xCC, 0xAC, 0xEB, 0x56, 0x8C, 0x31, 0xD7, 0xDD, 0xBD, 0xF1, 0xD4, 0xE9, 0x13, 0x87}, 22, 13},
	}

	for _, expl := range examples {
		rem, _ := modulo(expl.divisor, expl.dividend)
		if rem != expl.remainder {
			t.Fail()
		}
	}
}

func TestModuloByZero(t *testing.T) {
	dividend := [16]byte{0x99, 0x0D, 0xD0, 0xA5, 0x69, 0x2A, 0x02, 0x9A, 0x98, 0xB5, 0xE0, 0x1A, 0xA2, 0x8F, 0x34, 0x59}

	_, err := modulo(0, dividend)
	if err == nil {
		t.Fail()
	}
}

func TestFormat(t *testing.T) {
	// Values taken Section 6 of the RFC.
	inputs := []string{"9319", "2, 5, 12, 8, 10", "9, 18, 26, 34, 41, 45"}
	key, err := format(inputs)
	if err != nil || key != "9319./2.5.8.10.12./9.18.26.34.41.45./" {
		t.Errorf("format = %q, %v", key, err)
	}
}

func TestDraw(t *testing.T) {
	names := []string{
		"John",
		"Mary",
		"Bashful",
		"Dopey",
		"Sleepy",
		"Grouchy",
		"Doc",
		"Sneazy",
		"Handsome",
		"Cassandra",
		"Pollyanna",
		"Pendragon",
		"Pandora",
		"Faith",
		"Hope",
		"Charity",
		"Lee",
		"Longsuffering",
		"Chastity",
		"Smith",
		"Pride",
		"Sloth",
		"Envy",
		"Anger",
		"Kasczynski",
	}
	inputs := []string{
		"9319",
		"2, 5, 12, 8, 10",
		"9, 18, 26, 34, 41, 45",
	}
	lotto, err := NewLottery(inputs, names)
	if err != nil {
		t.Fatal(err)
	}

	knownGoodResults := map[int]string{
		1:  "Lee",
		2:  "Doc",
		3:  "Mary",
		4:  "Charity",
		5:  "Kasczynski",
		6:  "Envy",
		7:  "Sneazy",
		8:  "Anger",
		9:  "Chastity",
		10: "Pandora",
	}
	actualResults, _ := lotto.Draw(10)
	if !reflect.DeepEqual(knownGoodResults, actualResults) {
		t.Fail()
	}
}

func TestDrawRejectsImpossibleSizes(t *testing.T) {
	lotto, err := NewLottery([]string{"1"}, []string{"a", "b", "c"})
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{-1, 4, 100} {
		if _, err := lotto.Draw(n); err == nil {
			t.Errorf("Draw(%d) from a pool of 3 returned no error", n)
		}
	}
	if got, err := lotto.Draw(0); err != nil || len(got) != 0 {
		t.Errorf("Draw(0) = %v, %v; want an empty selection", got, err)
	}
}

func TestNewLotteryRejectsSourcesThatAreNotNumbers(t *testing.T) {
	names := []string{"a", "b", "c"}
	for _, inputs := range [][]string{
		{"1.5.2"},        // two decimal points
		{"9319", "."},    // a lone point
		{"9319", "..."},  // points only
		{"9319", ""},     // an empty source
		{"9319", "none"}, // words only
		{"7", "3, 4, 5.6.7"},
	} {
		if lotto, err := NewLottery(inputs, names); err == nil {
			t.Errorf("NewLottery(%q) returned %v and no error", inputs, lotto)
		}
	}
	// Numbers written in the ways the RFC allows are still accepted.
	for _, inputs := range [][]string{
		{"9319"}, {"2, 5, 12, 8, 10"}, {"1.5 2.25"}, {"5."}, {".5"}, {"3 and 4"}, {"0"},
	} {
		if _, err := NewLottery(inputs, names); err != nil {
			t.Errorf("NewLottery(%q): %v", inputs, err)
		}
	}
}

// A divisor above 255 used to overflow the 16-bit running remainder.
func TestModuloWithLargeDivisor(t *testing.T) {
	dividend := [16]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}
	// 2^128 - 1 mod 65535 is 0, since 2^16 = 1 (mod 65535); mod 1000 it is 455.
	for divisor, want := range map[uint16]int{65535: 0, 1000: 455} {
		if got, _ := modulo(divisor, dividend); got != want {
			t.Errorf("modulo(%d) = %d, want %d", divisor, got, want)
		}
	}
}

// The example of RFC 3797, section 6.
func ExampleLottery_Draw() {
	names := []string{"John", "Mary", "Bashful", "Dopey", "Sleepy", "Grouchy", "Doc", "Sneazy", "Handsome",
		"Cassandra", "Pollyanna", "Pendragon", "Pandora", "Faith", "Hope", "Charity", "Lee", "Longsuffering",
		"Chastity", "Smith", "Pride", "Sloth", "Envy", "Anger", "Kasczynski"}
	inputs := []string{"9319", "2, 5, 12, 8, 10", "9, 18, 26, 34, 41, 45"}

	lottery, err := NewLottery(inputs, names)
	if err != nil {
		panic(err)
	}
	selected, err := lottery.Draw(3)
	if err != nil {
		panic(err)
	}
	for position := 1; position <= 3; position++ {
		fmt.Println(position, selected[position])
	}
	// Output:
	// 1 Lee
	// 2 Doc
	// 3 Mary
}
