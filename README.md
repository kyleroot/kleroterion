# kleroterion

A Go implementation of [RFC 3797](https://www.rfc-editor.org/rfc/rfc3797), "Publicly Verifiable Nominations Committee (NomCom) Random Selection".

The procedure picks people from a published list using numbers that nobody controls and anybody can check afterwards, such as lottery results. Given the same list and the same numbers, everyone computes the same selection, so nobody has to trust whoever ran the draw.

The name is that of the [allotment machine](https://en.wikipedia.org/wiki/Kleroterion) the Athenians used to pick citizens for public office.

## Use

```sh
go get github.com/kyleroot/kleroterion
```

```go
package main

import (
	"fmt"

	"github.com/kyleroot/kleroterion"
)

func main() {
	// The pool, in the order it was published.
	names := []string{"John", "Mary", "Bashful", "Dopey", "Sleepy"}

	// One string per source of randomness, holding the numbers it produced.
	inputs := []string{"9319", "2, 5, 12, 8, 10", "9, 18, 26, 34, 41, 45"}

	lottery, err := kleroterion.NewLottery(inputs, names)
	if err != nil {
		panic(err) // a source held something that is not a number
	}
	selected, err := lottery.Draw(2)
	if err != nil {
		panic(err)
	}
	fmt.Println(selected[1], selected[2]) // first and second selected
}
```

`NewLottery` refuses a source that holds no number, or something that is not one, such as `1.5.2`. A selection is only verifiable if everyone derives the same key, so a typing mistake is reported rather than read as zero.

`Draw(n)` returns the selection in order: position 1 is the first name selected. RFC 3797 selects in order so that the earlier choices stand if a later one turns out to be ineligible.

## What it does and does not do

- Follows the RFC's algorithm: the numbers of each source are sorted and formatted into a key, and each selection is an MD5 hash of that key reduced modulo the number of names remaining.
- Reproduces the worked example in section 6 of the RFC; the tests check it.
- Pools of up to 65,535 names.
- It does not gather the random numbers or judge whether they hold enough entropy for your pool. Section 3 of the RFC explains how to choose sources. MD5 limits the usable entropy to 128 bits.

## Development

```sh
go test ./...                                  # unit, example and property tests
go test . -run '^$' -fuzz '^FuzzDraw$' -fuzztime 30s   # also FuzzModulo, FuzzFormat
```

Besides the RFC's worked example, the tests state properties with [rapid](https://pgregory.net/rapid) and check them on generated inputs: the remainder agrees with arbitrary-precision arithmetic, a draw selects distinct members of the pool, a longer draw extends a shorter one, the key ignores the order and separators of a source's numbers, and the entropy estimate equals the bits needed to tell every possible selection apart. rapid is a test dependency only; the package itself uses the standard library alone.

## Licence

ISC. See [LICENSE](LICENSE).
