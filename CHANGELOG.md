# Changelog

## 0.2.0 - 2026-12-31

### Changed

- `Step.Hash` is a `[]byte`, as long as the hash used, where it was a `[16]byte`. Two `Step` values can no longer be compared with `==`.
- `NewLottery` takes options after the names. Calls without them work as before.

### Fixed

- **A wrong warning about large draws.** When a selection needed more than 128 bits of entropy, the command said that not every selection could come up. The size of an MD5 hash limits one hash, not the whole draw: the key is hashed again for each name. The warning is gone. No selection changes.

### Removed

- `MaxBitsEntropy`, which stated the same limit.

### Added

- `verify/verify.py`: a standalone, dependency-free Python 3 verifier that checks published transcripts (CLI or `WriteTranscript`, MD5 or SHA-256, with optional `--fingerprint` and `--ineligible`) or recomputes draws independently, plus standalone Python tests (`verify/verify_test.py`) and Go differential tests up to `MaxPoolSize`. The command in 0.1.0 printed no list fingerprint, so give the verifier its output from `Key is:` on.
- SHA-256 as an alternative to MD5, which stays the default: `WithHash(SHA256())` for `NewLottery`, and `-hash sha256` for the command. The hash is used as RFC 3797 uses MD5, and the table names it. Keys, selections and output with MD5 are unchanged.
- `Hash`, `MD5`, `SHA256`, `ParseHash`, `ErrInvalidHash`, and `Lottery.Hash`, which returns the hash in use.
- `ListFingerprint`: a SHA-256 fingerprint of the published list and its order, so that two people can confirm they used the same one. The command prints it on a new line above the working; keys, selections and the working are unchanged.

## 0.1.0 - 2026-12-30

The first release, and the first version with a Go module. The API differs from the 2016 code, which had no releases.

### Fixed

- **Wrong selections from large pools.** The remainder of each hash was computed in 16 bits and overflowed once more than 255 names were left to choose from.
- **Numbers were rounded.** Sources were read as floating point and printed to six decimal places, so a number with more than six fractional digits, or a whole number beyond about sixteen digits, changed the key. Numbers are now kept exactly, at any length.
- **Mistyped sources were accepted.** `1.5.2` was read as zero, and `-3`, `1e9` and `0x10` as other numbers. They are now refused.
- **A lottery could be made with no sources.** Its key was empty, so anyone could work out the selection in advance. `NewLottery` now returns `ErrInvalidSource`.
- **Digits other than 0 to 9 were skipped.** A token such as a full-width `２`, `٣` or `½` was ignored as if it were a word, so `1 ２ 3` gave the key `1.3./`. It is now refused with `ErrInvalidSource`. Sources written with the digits 0 to 9 give the same key as before.

### Changed

- `NewLottery` returns `(*Lottery, error)`. It refuses invalid sources (`ErrInvalidSource`) and a pool that is too large or has a blank or repeated name (`ErrInvalidPool`).
- `Draw` returns the names as a slice in order of selection, where it returned a map keyed by position. It returns `ErrDrawSize` for an impossible size, where it returned a wrong or partial selection.
- Only spaces, commas and semicolons separate the numbers of a source.

### Added

- `Steps` and `WriteTranscript`: the working behind a selection, in the layout of the RFC's own example.
- `Key`: the key string derived from the sources.
- `DrawEligible`: selection that passes over ineligible names, as the RFC prescribes. It returns the working for each name selected and for each passed over.
- `EntropyNeeded`: the bits of entropy a selection needs, computed exactly.
- `WriteTranscriptEligible`: the working behind `DrawEligible`, with the names passed over marked.
- `cmd/kleroterion`, a command-line tool. `-names`, `-n` and `-source` are all required, and leaving one out is a usage error with status 2. An explicit `-n 0` is accepted: it prints the key and selects nobody. `-ineligible` passes over someone who cannot serve and takes the next in the order.
- Tests against the RFC's full example, three published IETF NomCom selections, and the RFC's reference program; property tests and fuzzing.
