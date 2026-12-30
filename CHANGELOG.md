# Changelog

## Unreleased

The first version with a Go module. The API differs from the 2016 code, which had no releases.

### Fixed

- **Wrong selections from large pools.** The remainder of each hash was computed in 16 bits and overflowed once more than 255 names were left to choose from.
- **Numbers were rounded.** Sources were read as floating point and printed to six decimal places, so a number with more than six fractional digits, or a whole number beyond about sixteen digits, changed the key. Numbers are now kept exactly, at any length.
- **Mistyped sources were accepted.** `1.5.2` was read as zero, and `-3`, `1e9` and `0x10` as other numbers. They are now refused.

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
- `cmd/kleroterion`, a command-line tool. Its `-ineligible` flag passes over someone who cannot serve and takes the next in the order.
- Tests against the RFC's full example, three published IETF NomCom selections, and the RFC's reference program; property tests and fuzzing.
