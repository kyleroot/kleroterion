# kleroterion

[![Go Reference](https://pkg.go.dev/badge/github.com/kyleroot/kleroterion.svg)](https://pkg.go.dev/github.com/kyleroot/kleroterion)

A Go implementation of [RFC 3797](https://www.rfc-editor.org/rfc/rfc3797), "Publicly Verifiable Nominations Committee (NomCom) Random Selection".

The procedure picks people from a published list using numbers that nobody controls and anybody can check afterwards, such as lottery results. Given the same list and the same numbers, everyone computes the same selection, so nobody has to trust whoever ran the draw.

The name is that of the [allotment machine](https://en.wikipedia.org/wiki/Kleroterion) the Athenians used to pick citizens for public office.

## From the command line

```sh
go install github.com/kyleroot/kleroterion/cmd/kleroterion@latest

kleroterion -names volunteers.txt -n 10 \
    -source "9319" -source "2, 5, 12, 8, 10" -source "9, 18, 26, 34, 41, 45"
```

`volunteers.txt` holds the published list, one name to a line, in the published order. Each `-source` is one source of randomness, given as the numbers it produced. All three flags are required; `-n 0` selects nobody but still prints the key, to check how the sources are read. With the list and numbers of the RFC's own example, it prints:

```
Pool of 25, selecting 10.
List fingerprint (SHA-256): 1b58e51b4163894cf0ee5ee43c5203d7b3e9c61593040442f032c5aeddcf0150
22 bits of entropy needed.

Key is:
 9319./2.5.8.10.12./9.18.26.34.41.45./
index        hex value of MD5        div  selected
 1  990DD0A5692A029A98B5E01AA28F3459  25  -> 17 <-
 2  3691E55CB63FCC37914430B2F70B5EC6  24  ->  7 <-
 ...
10  31CB111C4A4EBE9287CEAE16FE51B909  16  -> 13 <-

Selected, in order:
 1. Lee (17)
 2. Doc (7)
 ...
10. Pandora (13)
```

The key and the table are laid out as the RFC's reference program prints them, so the output can be compared with a run of that program, or checked by hand.

### When someone selected cannot serve

Run it again with the same list and sources, and name them with `-ineligible`, once for each person. With `-ineligible "Charity"`, the example above becomes:

```
 3  FE814EDF564C190AC1D25753979990FA  23  ->  2 <-
 4  1863CCACEB568C31D7DDBDF1D4E91387  22  -> 16 <-  passed over
 5  F4AB33DF4889F0AF29C513905BE1D758  21  -> 25 <-
 ...
11  07FA46C122F164C215BBC72793B189A3  15  -> 22 <-

Selected, in order:
 1. Lee (17)
 2. Doc (7)
 3. Mary (2)
 4. Kasczynski (25)
 ...
10. Sloth (22)

Passed over as ineligible:
 Charity (16)
```

Everyone else keeps their place, and the next in the order is added at the end. Do not take the person out of the names file instead: that changes the divisors and positions, and so the whole selection.

A name must be spelled as it is in the list. One that is not in the list, or is given twice, is refused, and so is a draw for which too few eligible names remain. Someone named with `-ineligible` whom the draw never reaches does not appear in the output.

### Checking that you have the same list

The key depends only on the sources, so it cannot show that two people used the same list. The list fingerprint can: if yours matches, you have the same names in the same order. Publish it with the list, before the random numbers are known.

It is the SHA-256 of the names in order, each followed by a single newline byte (`0x0A`). For a file with one name to a line and nothing else, that is the SHA-256 of the file, so it can be checked without this program:

```sh
sha256sum volunteers.txt    # on a Mac: shasum -a 256 volunteers.txt
```

The command skips blank lines and drops space around a name before it takes the fingerprint. If the file has either, or Windows line endings, or no newline after the last name, tidy it the same way first:

```sh
awk '{ gsub(/^[[:space:]]+|[[:space:]]+$/, "") } length' volunteers.txt | sha256sum
```

Otherwise names are compared byte for byte. Two lists that look alike can still differ, for example in capitals, in the spaces inside a name, or in whether `ë` is stored as one character or as `e` and an accent.

### Using SHA-256 instead of MD5

RFC 3797 specifies MD5, and that is what is used unless you ask for something else. It also says that a stronger hash can be used if desired. `-hash sha256` uses SHA-256, and the table then says so:

```
index                      hex value of SHA-256                      div  selected
```

A different hash gives a different selection. **Announce the hash along with the list and the sources, before the numbers are known**; otherwise whoever runs the draw has two results to choose from. If nothing was announced, it is MD5.

The key is the same for both, so it does not show which hash was used. The table does.

SHA-256 is no fairer than MD5 here: everything hashed is public, and what protects a draw is that nobody controls the sources. It is there for those who cannot use MD5, or would rather not have to explain it. Other RFC 3797 programs may offer only MD5, so check that others can verify your draw.

Any row can be checked without this program. The hash is taken of the key with the row's number, counting from 0, before and after it as two big-endian bytes: `\0\0` for the first row, `\0\1` for the second.

```sh
printf '\0\0%s\0\0' '9319./2.5.8.10.12./9.18.26.34.41.45./' | sha256sum    # row 1; md5sum for MD5
```

### Verifying a transcript independently

`verify/verify.py` is a short, standalone script for Python 3.8 or later that uses only the Python standard library (`decimal`, `hashlib`, `math.comb`). Anyone can fetch and read it without cloning the repository or installing Go, and check a published transcript without trusting the Go binary:

```sh
curl -fsSLO https://raw.githubusercontent.com/kyleroot/kleroterion/master/verify/verify.py
less verify.py   # read it first

python3 verify.py \
    --names volunteers.txt -n 10 \
    --fingerprint 1b58e51b4163894cf0ee5ee43c5203d7b3e9c61593040442f032c5aeddcf0150 \
    --source "9319" --source "2, 5, 12, 8, 10" --source "9, 18, 26, 34, 41, 45" \
    --transcript result.txt
```

Add `--hash sha256` if SHA-256 was announced, and `--ineligible NAME` for anyone passed over. The verifier never guesses the hash or exclusions from the transcript: any mismatch exits with status 1 — a `--fingerprint` mismatch prints both fingerprints, and any difference in the transcript prints a unified diff. Leaving out `--transcript` prints the recomputed draw in the same format as `kleroterion`.

## As a library

```go
lottery, err := kleroterion.NewLottery(
	[]string{"9319", "2, 5, 12, 8, 10", "9, 18, 26, 34, 41, 45"}, // the sources, in order
	names, // the published list, in order
)
if err != nil {
	return err // a source was not numbers, or the list had a blank or repeated name
}

selected, err := lottery.Draw(10) // []string, in order of selection
```

| | |
|---|---|
| `NewLottery(sources, names, WithHash(SHA256()))` | A lottery that uses SHA-256 in place of MD5 |
| `Hash()` | The hash the lottery uses |
| `Draw(n)` | The `n` names selected, in order |
| `DrawEligible(n, eligible)` | The working for the first `n` whom `eligible` accepts and, separately, for those passed over, as the RFC prescribes when someone selected cannot serve |
| `Steps(n)` | The working for each selection: hash, divisor, position in the list |
| `WriteTranscript(w, n)` | That working, printed as above |
| `WriteTranscriptEligible(w, n, eligible)` | The working of `DrawEligible`, with those passed over marked |
| `Key()` | The key string derived from the sources |
| `ListFingerprint(names)` | A SHA-256 fingerprint of the list and its order, to confirm that two people have the same one |
| `EntropyNeeded(n, p)` | Bits of entropy needed to select `n` of `p` fairly (section 3.3 of the RFC) |

Selection is in order, and a longer draw begins with the shorter one: if a selected person is ineligible, the next is taken without disturbing those already chosen.

## How sources are read

- Numbers are separated by spaces, commas or semicolons, and may be given in any order: the RFC sorts them, because the same lottery result is reported sometimes as drawn and sometimes in numeric order.
- A comma always separates, so write large numbers without thousands separators: `90193202` is one number, but `90,193,202` is read as three, `90`, `193` and `202`, and gives a different key.
- A number is a plain decimal: `12`, `0.5`, `3.25`. It may be of any length and is used exactly as written, apart from leading and trailing zeros. Nothing is rounded.
- A word standing alone, as in `3 and 4`, is ignored. That includes numbers written as words, such as `three` or `三`.
- Anything else that contains a digit or a point is refused: `-3`, `1e9`, `0x10`, `1.5.2`, `5%`. So is any digit or numeral other than 0 to 9, such as a full-width `２`, `٣`, `½` or `Ⅳ`, and a source with no number in it. A selection is only verifiable if everyone derives the same key, so a typing mistake is reported and never guessed at.

## What it does not do

- It does not gather the random numbers, or judge how much entropy your sources hold. Section 3 of the RFC explains how to choose them. `EntropyNeeded` tells you how much you need.
- The hash, MD5 or SHA-256, is used to mix public numbers, not to protect anything. Its size does not limit the entropy a selection can use, because the whole key is hashed again for each name.
- Pools of up to 65,535 names.
- Alphanumeric sources, which the RFC strongly advises against, are not supported.

## How it is checked

- **The RFC's worked example**, all sixteen rows of its table.
- **Real selections.** Three IETF Nominations Committee draws, as announced by their chairs (2004, 2012 and 2013), are reproduced exactly: key, hashes and positions.
- **A published SHA-256 example**, all fifteen rows. It is the worked example of [draft-eastlake-rfc3797bis-06](https://www.ietf.org/archive/id/draft-eastlake-rfc3797bis-06.txt), an expired proposal to replace the RFC. The draft's text describes HMAC-SHA-256, which this package does not offer, but the values in its example are plain SHA-256, used as the RFC uses MD5.
- **The RFC's own program.** The C program printed in the RFC can be built with `hack/reference/build.sh`, and the tests then compare this package's output with its output, line for line, on thousands of generated cases. The script also builds it with SHA-256 in place of MD5, and that is compared in the same way. See below for two corrections made to that program.
- **An independent Python verifier.** `verify/verify.py` re-implements RFC 3797 using only the Python standard library (`decimal.Decimal`, `hashlib`, `math.comb`), and has its own `unittest` suite (`verify/verify_test.py`). The Go tests compare `kleroterion` and its CLI against it across arbitrary-precision decimals, ineligible replacements, both hashes, fingerprints, invalid sources, and pools up to `MaxPoolSize` (65,535).
- **Properties**, with [rapid](https://pgregory.net/rapid): the key holds exactly the numbers given, in order, checked against exact rational arithmetic; a draw selects distinct members of the pool; drawing everything is a permutation; a longer draw extends a shorter one; the working in each step is consistent; the entropy figure is exact.
- **Fuzzing** of the number parser, the remainder and the draw.

```sh
go test ./...
python3 -m unittest discover -s verify -p '*_test.py' -v

# against the RFC's program (needs a C compiler and OpenSSL headers)
hack/reference/build.sh /tmp/rfc3797 && KLEROTERION_REFERENCE=/tmp/rfc3797 go test . -run Reference -rapid.checks=2000

go test . -run '^$' -fuzz '^FuzzDraw$' -fuzztime 30s   # also FuzzFormat, FuzzModulo
```

rapid is used only by the tests; the package itself needs nothing beyond the standard library.

### The RFC's reference program, and two corrections to it

The comparison builds the program exactly as the RFC prints it, with two corrections, made by `hack/reference/build.sh` and described there:

- **Its table of selections is given enough memory.** As printed, the program allocates half of what the table needs and writes past the end. For small pools that goes unnoticed; at the largest pool size the program crashes. The correction changes the size of one allocation and nothing else, and where the uncorrected program runs at all, the two print identical results.
- **Fractional numbers are sorted.** The RFC's text says to order each source's values; the program as printed sorts whole numbers but leaves fractional ones in the order typed. With the correction it sorts both, as this package does.

With those, the two agree on whole and fractional sources alike. Where they still differ is only in limits: the program reads at most 16 sources of 16 numbers, with whole numbers that fit a machine word, and this package has no such limits.

Neither correction is in the RFC's [errata](https://www.rfc-editor.org/errata/rfc3797) at the time of writing. If you use the program as printed with fractional sources typed out of order, it will give a different selection from this package.

## Licence

ISC. See [LICENSE](LICENSE).
