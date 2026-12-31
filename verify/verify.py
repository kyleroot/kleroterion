#!/usr/bin/env python3
"""Independent RFC 3797 verifier for kleroterion draws.

Requires Python 3.8 or later and uses only the Python standard library
(decimal.Decimal, hashlib, math.comb, and arbitrary-precision integers) so
participants can read the whole script and check a published transcript without
trusting the Go binary or toolchain.

Examples:
    # Verify a published transcript:
    python3 verify/verify.py --names volunteers.txt -n 10 \\
        --source "9319" --source "2, 5, 12, 8, 10" \\
        --source "9, 18, 26, 34, 41, 45" --transcript result.txt

    # Recompute the draw independently (same format as cmd/kleroterion):
    python3 verify/verify.py --names volunteers.txt -n 10 \\
        --source "9319" --source "2, 5, 12, 8, 10" \\
        --source "9, 18, 26, 34, 41, 45"
"""

from __future__ import annotations

import argparse
from decimal import Decimal
import difflib
import hashlib
import math
import re
import struct
import sys
from typing import NamedTuple, TextIO
import unicodedata

HASHES: dict[str, tuple[str, int]] = {
    "md5": ("MD5", 16),
    "sha256": ("SHA-256", 32),
}
MAX_POOL_SIZE = 65535
DECIMAL_RE = re.compile(r"^(?:[0-9]+\.?[0-9]*|\.[0-9]+)$")
SEPARATOR_RE = re.compile(r"[ \t\n\r,;]+")
HEX64_RE = re.compile(r"^[0-9a-fA-F]{64}$")


class Step(NamedTuple):
    index: int
    hex_hash: str
    remaining: int
    position: int
    name: str
    passed_over: bool


def _is_space(ch: str) -> bool:
    # Match Go's strings.TrimSpace / unicode.IsSpace, which does not strip
    # ASCII separator controls \x1c-\x1f.
    return ch.isspace() and not ("\x1c" <= ch <= "\x1f")


def _trim_space(s: str) -> str:
    start, end = 0, len(s)
    while start < end and _is_space(s[start]):
        start += 1
    while end > start and _is_space(s[end - 1]):
        end -= 1
    return s[start:end]


def read_names(text: str) -> list[str]:
    """Read a published list of names: one per line, skipping blanks."""
    names = [name for line in text.split("\n") if (name := _trim_space(line))]
    if len(names) > MAX_POOL_SIZE:
        raise ValueError(f"{len(names)} names, more than the {MAX_POOL_SIZE} supported")
    seen: dict[str, int] = {}
    for i, name in enumerate(names, start=1):
        if name in seen:
            raise ValueError(f"{name!r} is listed twice, at {seen[name]} and {i}")
        seen[name] = i
    return names


def list_fingerprint(names: list[str]) -> str:
    """Return the SHA-256 fingerprint of names in order, each followed by LF."""
    for i, name in enumerate(names, start=1):
        if "\n" in name:
            raise ValueError(f"name {i} ({name!r}) has a newline in it")
    payload = "".join(f"{name}\n" for name in names).encode("utf-8", "surrogateescape")
    return hashlib.sha256(payload).hexdigest()


def format_key(sources: list[str]) -> str:
    """Derive the canonical RFC 3797 key string from the random sources."""
    if not sources:
        raise ValueError("no sources given")
    fields: list[str] = []
    for i, source in enumerate(sources, start=1):
        numbers: list[tuple[Decimal, str]] = []
        for token in SEPARATOR_RE.split(source):
            if not token:
                continue
            for ch in token:
                if ord(ch) > 127 and unicodedata.category(ch).startswith("N"):
                    raise ValueError(
                        f"source {i} ({source!r}): {token!r} is not a plain decimal number: "
                        f"U+{ord(ch):04X} is not one of the digits 0 to 9"
                    )
            if not any(ch in "0123456789." for ch in token):
                continue
            if not DECIMAL_RE.match(token):
                raise ValueError(
                    f"source {i} ({source!r}): {token!r} is not a plain decimal number"
                )
            whole, _, frac = token.partition(".")
            canonical = f"{whole.lstrip('0') or '0'}.{frac.rstrip('0')}"
            numbers.append((Decimal(token), canonical))
        if not numbers:
            raise ValueError(f"source {i} ({source!r}) holds no numbers")
        numbers.sort(key=lambda item: item[0])
        fields.append("".join(canonical for _, canonical in numbers) + "/")
    return "".join(fields)


def parse_ineligible(given: list[str], published: list[str]) -> set[str]:
    """Validate --ineligible names against the published list."""
    listed = set(published)
    result: set[str] = set()
    for raw in given:
        name = _trim_space(raw)
        if name not in listed:
            raise ValueError(f"ineligible name {name!r} is not in the list")
        if name in result:
            raise ValueError(f"ineligible name {name!r} is given twice")
        result.add(name)
    return result


def entropy_needed(n: int, pool: int) -> int:
    """Return ceil(log2(C(pool, n))), the bits of entropy needed."""
    if n < 0 or n > pool:
        raise ValueError(f"cannot select {n} from a pool of {pool}")
    return (math.comb(pool, n) - 1).bit_length()


def draw(
    key: str,
    names: list[str],
    hash_name: str,
    n: int,
    ineligible: set[str],
) -> list[Step]:
    """Run the RFC 3797 selection procedure and return every turn taken."""
    if hash_name not in HASHES:
        raise ValueError(f"invalid hash: {hash_name!r} is not one of {', '.join(HASHES)}")
    if n < 0 or n > len(names):
        raise ValueError(f"cannot select {n} from a pool of {len(names)}")
    remaining = list(enumerate(names, start=1))
    key_bytes = key.encode("utf-8")
    steps: list[Step] = []
    selected_count = 0
    turn = 0
    while selected_count < n and remaining:
        affix = struct.pack(">H", turn)
        digest = hashlib.new(hash_name, affix + key_bytes + affix).digest()
        divisor = len(remaining)
        skip = int.from_bytes(digest, "big") % divisor
        pos, name = remaining.pop(skip)
        is_passed = name in ineligible
        steps.append(Step(turn + 1, digest.hex().upper(), divisor, pos, name, is_passed))
        if not is_passed:
            selected_count += 1
        turn += 1
    if selected_count < n:
        raise ValueError(
            f"only {selected_count} of the {len(names)} names are eligible, and {n} were wanted"
        )
    return steps


def table_heading(hash_name: str) -> str:
    display, size = HASHES[hash_name]
    label = f"hex value of {display}"
    space = max(2 * size - len(label), 2)
    return f"index{' ' * (space // 2)}{label}{' ' * (space - space // 2)}div  selected\n"


def render_bare(key: str, hash_name: str, steps: list[Step]) -> str:
    """Render the transcript in the layout of Lottery.WriteTranscriptEligible."""
    lines = [f"Key is:\n {key}\n", table_heading(hash_name)]
    for s in steps:
        mark = "  passed over" if s.passed_over else ""
        lines.append(f"{s.index:2d}  {s.hex_hash}  {s.remaining:2d}  -> {s.position:2d} <-{mark}\n")
    selected = [s for s in steps if not s.passed_over]
    passed_over = [s for s in steps if s.passed_over]
    if selected:
        lines.append("\nSelected, in order:\n")
        for i, s in enumerate(selected, start=1):
            lines.append(f"{i:2d}. {s.name} ({s.position})\n")
    if passed_over:
        lines.append("\nPassed over as ineligible:\n")
        for s in passed_over:
            lines.append(f" {s.name} ({s.position})\n")
    return "".join(lines)


def render_cli(names: list[str], key: str, hash_name: str, n: int, steps: list[Step]) -> str:
    """Render the full output of cmd/kleroterion."""
    fingerprint = list_fingerprint(names)
    bits = entropy_needed(n, len(names))
    header = (
        f"Pool of {len(names)}, selecting {n}.\n"
        f"List fingerprint (SHA-256): {fingerprint}\n"
        f"{bits} bits of entropy needed.\n\n"
    )
    return header + render_bare(key, hash_name, steps)


def _escape_char(ch: str) -> str:
    code = ord(ch)
    if 0xDC80 <= code <= 0xDCFF:
        return f"\\x{code - 0xDC00:02x}"
    if unicodedata.category(ch) in ("Cc", "Cf"):
        return f"\\x{code:02x}" if code < 0x100 else f"\\u{code:04x}"
    return ch


def _sanitize_text(text: str) -> str:
    return "".join(_escape_char(ch) for ch in text)


def _split_lines(text: str) -> list[str]:
    """Split after each newline only; str.splitlines also splits at \\r, \\x1c and others."""
    return re.findall(r"[^\n]*\n|[^\n]+", text)


def _sanitize_diff_line(line: str) -> str:
    has_nl = line.endswith("\n")
    body = line[:-1] if has_nl else line
    escaped = _sanitize_text(body)
    if has_nl:
        return escaped + "\n"
    return escaped + "\n\\ No newline at end of file\n"


def verify_transcript(
    expected_cli: str,
    expected_bare: str,
    actual: str,
    label: str,
) -> str | None:
    """Compare actual against expected CLI or bare transcript.

    Returns None on exact match (after CRLF normalization and allowing a single
    missing trailing newline), or an error message with a sanitized unified
    diff on mismatch.
    """
    normalized = actual.replace("\r\n", "\n")
    if normalized.startswith("Pool of "):
        expected = expected_cli
    elif normalized.startswith("Key is:\n"):
        expected = expected_bare
    else:
        return (
            f"{_sanitize_text(label)}: unrecognized transcript "
            "(must begin with 'Pool of ' or 'Key is:')"
        )
    if normalized == expected or (not normalized.endswith("\n") and normalized + "\n" == expected):
        return None
    diff = "".join(
        _sanitize_diff_line(line)
        for line in difflib.unified_diff(
            _split_lines(expected),
            _split_lines(normalized),
            fromfile="expected",
            tofile=label,
        )
    )
    return f"transcript does not match expected RFC 3797 draw:\n{diff}"


class _CLIExit(Exception):
    def __init__(self, status: int) -> None:
        super().__init__(status)
        self.status = status


class _Parser(argparse.ArgumentParser):
    def __init__(self, stdout: TextIO, stderr: TextIO) -> None:
        super().__init__(
            prog="verify.py",
            description=(
                "Independently verify an RFC 3797 transcript or recompute a draw "
                "from the published list and random sources."
            ),
            allow_abbrev=False,
        )
        self._out = stdout
        self._err = stderr

    def _print_message(self, message: str, file: TextIO | None = None) -> None:
        if message:
            if file is sys.stdout:
                _write_stdout(self._out, message)
            else:
                _write_stderr(self._err, message)

    def exit(self, status: int = 0, message: str | None = None) -> None:  # type: ignore[override]
        if message:
            _write_stderr(self._err, message)
        raise _CLIExit(status)


def _read_text(path: str, stdin: TextIO) -> str:
    if path == "-":
        buf = getattr(stdin, "buffer", None)
        if buf is not None:
            return buf.read().decode("utf-8", "surrogateescape")
        return stdin.read()
    with open(path, "r", encoding="utf-8", errors="surrogateescape", newline="") as f:
        return f.read()


def _write_stdout(stdout: TextIO, text: str) -> None:
    buf = getattr(stdout, "buffer", None)
    if buf is not None:
        buf.write(text.encode("utf-8", "surrogateescape"))
        buf.flush()
        return
    stdout.write(text)


def _write_stderr(stderr: TextIO, text: str) -> None:
    safe = "".join(
        f"\\x{ord(ch) - 0xDC00:02x}" if 0xDC80 <= ord(ch) <= 0xDCFF else ch
        for ch in text
    )
    enc = getattr(stderr, "encoding", None)
    if enc:
        safe = safe.encode(enc, "backslashreplace").decode(enc)
    stderr.write(safe)


def run(argv: list[str], stdin: TextIO, stdout: TextIO, stderr: TextIO) -> int:
    parser = _Parser(stdout, stderr)
    parser.add_argument(
        "--names",
        required=True,
        metavar="FILE",
        help="file with the published list, one name per line, or - for standard input",
    )
    parser.add_argument(
        "-n",
        type=int,
        required=True,
        metavar="COUNT",
        help="how many names to select; 0 shows the key and selects nobody",
    )
    parser.add_argument(
        "--source",
        action="append",
        required=True,
        metavar="NUMBERS",
        help="one source of randomness, as its numbers; repeat for each source, in order",
    )
    parser.add_argument(
        "--ineligible",
        action="append",
        default=[],
        metavar="NAME",
        help="a name in the list to pass over; repeat for each person",
    )
    parser.add_argument(
        "--hash",
        choices=list(HASHES),
        default="md5",
        help="hash announced for the draw: md5 (default, per RFC 3797) or sha256",
    )
    parser.add_argument(
        "--fingerprint",
        metavar="HEX",
        help="pre-announced SHA-256 list fingerprint to check the names file against",
    )
    parser.add_argument(
        "--transcript",
        metavar="FILE",
        help="transcript to verify (or - for standard input); omit to print the recomputed draw",
    )
    try:
        args = parser.parse_args(argv)
    except _CLIExit as exc:
        return exc.status

    if args.names == "-" and args.transcript == "-":
        _write_stderr(
            stderr,
            "verify.py: cannot read both --names and --transcript from standard input\n",
        )
        return 2

    try:
        names = read_names(_read_text(args.names, stdin))
        fingerprint = list_fingerprint(names)
        if args.fingerprint is not None:
            if not HEX64_RE.match(args.fingerprint):
                raise ValueError(
                    f"invalid fingerprint {args.fingerprint!r}: expected 64 hex digits"
                )
            if fingerprint != args.fingerprint.lower():
                raise ValueError(
                    f"list fingerprint mismatch: computed {fingerprint}, "
                    f"expected {args.fingerprint.lower()}"
                )
        key = format_key(args.source)
        ineligible = parse_ineligible(args.ineligible, names)
        steps = draw(key, names, args.hash, args.n, ineligible)
        expected_bare = render_bare(key, args.hash, steps)
        expected_cli = render_cli(names, key, args.hash, args.n, steps)
    except (OSError, ValueError) as exc:
        _write_stderr(stderr, f"verify.py: {exc}\n")
        return 1

    if args.transcript is None:
        _write_stdout(stdout, expected_cli)
        return 0

    try:
        actual = _read_text(args.transcript, stdin)
    except OSError as exc:
        _write_stderr(stderr, f"verify.py: {exc}\n")
        return 1

    label = "<stdin>" if args.transcript == "-" else args.transcript
    mismatch = verify_transcript(expected_cli, expected_bare, actual, label)
    if mismatch is not None:
        suffix = "" if mismatch.endswith("\n") else "\n"
        _write_stderr(stderr, f"verify.py: {mismatch}{suffix}")
        return 1

    display_hash = HASHES[args.hash][0]
    _write_stdout(
        stdout,
        f"OK: verified {args.n} selected from pool of {len(names)} "
        f"({display_hash}, fingerprint {fingerprint})\n",
    )
    return 0


def main() -> None:
    sys.exit(run(sys.argv[1:], sys.stdin, sys.stdout, sys.stderr))


if __name__ == "__main__":
    main()
