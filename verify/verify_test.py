"""Standalone tests for verify/verify.py (no Go toolchain required)."""

from __future__ import annotations

import base64
import hashlib
import io
import os
import subprocess
import sys
import tempfile
import unittest

import verify

RFC_NAMES = """John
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
"""

RFC_SOURCES = ["9319", "2, 5, 12, 8, 10", "9, 18, 26, 34, 41, 45"]
RFC_KEY = "9319./2.5.8.10.12./9.18.26.34.41.45./"
RFC_FINGERPRINT = "1b58e51b4163894cf0ee5ee43c5203d7b3e9c61593040442f032c5aeddcf0150"

RFC_TABLE = [
    ("990DD0A5692A029A98B5E01AA28F3459", 25, 17),
    ("3691E55CB63FCC37914430B2F70B5EC6", 24, 7),
    ("FE814EDF564C190AC1D25753979990FA", 23, 2),
    ("1863CCACEB568C31D7DDBDF1D4E91387", 22, 16),
    ("F4AB33DF4889F0AF29C513905BE1D758", 21, 25),
    ("13EAEB529F61ACFB9A29D0BA3A60DE4A", 20, 23),
    ("992DB77C382CA2BDB9727001F3CDCCD9", 19, 8),
    ("63AB4258ECA922976811C7F55C383CE7", 18, 24),
    ("DFBC5AC97CED01B3A6E348E3CC63F40D", 17, 19),
    ("31CB111C4A4EBE9287CEAE16FE51B909", 16, 13),
    ("07FA46C122F164C215BBC72793B189A3", 15, 22),
    ("AC52F8D75CCBE2E61AFEB3387637D501", 14, 5),
    ("53306F73E14FC0B2FBF434218D25948E", 13, 18),
    ("B5D1403501A81F9A47318BE7893B347C", 12, 9),
    ("85B10B356AA06663EF1B1B407765100A", 11, 1),
    ("3269E6CE559ABD57E2BA6AAB495EB9BD", 10, 4),
]

RFC_CLI_OUTPUT = """Pool of 25, selecting 10.
List fingerprint (SHA-256): 1b58e51b4163894cf0ee5ee43c5203d7b3e9c61593040442f032c5aeddcf0150
22 bits of entropy needed.

Key is:
 9319./2.5.8.10.12./9.18.26.34.41.45./
index        hex value of MD5        div  selected
 1  990DD0A5692A029A98B5E01AA28F3459  25  -> 17 <-
 2  3691E55CB63FCC37914430B2F70B5EC6  24  ->  7 <-
 3  FE814EDF564C190AC1D25753979990FA  23  ->  2 <-
 4  1863CCACEB568C31D7DDBDF1D4E91387  22  -> 16 <-
 5  F4AB33DF4889F0AF29C513905BE1D758  21  -> 25 <-
 6  13EAEB529F61ACFB9A29D0BA3A60DE4A  20  -> 23 <-
 7  992DB77C382CA2BDB9727001F3CDCCD9  19  ->  8 <-
 8  63AB4258ECA922976811C7F55C383CE7  18  -> 24 <-
 9  DFBC5AC97CED01B3A6E348E3CC63F40D  17  -> 19 <-
10  31CB111C4A4EBE9287CEAE16FE51B909  16  -> 13 <-

Selected, in order:
 1. Lee (17)
 2. Doc (7)
 3. Mary (2)
 4. Charity (16)
 5. Kasczynski (25)
 6. Envy (23)
 7. Sneazy (8)
 8. Anger (24)
 9. Chastity (19)
10. Pandora (13)
"""

RFC_REPLACEMENT_OUTPUT = """Pool of 25, selecting 10.
List fingerprint (SHA-256): 1b58e51b4163894cf0ee5ee43c5203d7b3e9c61593040442f032c5aeddcf0150
22 bits of entropy needed.

Key is:
 9319./2.5.8.10.12./9.18.26.34.41.45./
index        hex value of MD5        div  selected
 1  990DD0A5692A029A98B5E01AA28F3459  25  -> 17 <-
 2  3691E55CB63FCC37914430B2F70B5EC6  24  ->  7 <-
 3  FE814EDF564C190AC1D25753979990FA  23  ->  2 <-
 4  1863CCACEB568C31D7DDBDF1D4E91387  22  -> 16 <-  passed over
 5  F4AB33DF4889F0AF29C513905BE1D758  21  -> 25 <-
 6  13EAEB529F61ACFB9A29D0BA3A60DE4A  20  -> 23 <-
 7  992DB77C382CA2BDB9727001F3CDCCD9  19  ->  8 <-
 8  63AB4258ECA922976811C7F55C383CE7  18  -> 24 <-
 9  DFBC5AC97CED01B3A6E348E3CC63F40D  17  -> 19 <-
10  31CB111C4A4EBE9287CEAE16FE51B909  16  -> 13 <-
11  07FA46C122F164C215BBC72793B189A3  15  -> 22 <-

Selected, in order:
 1. Lee (17)
 2. Doc (7)
 3. Mary (2)
 4. Kasczynski (25)
 5. Envy (23)
 6. Sneazy (8)
 7. Anger (24)
 8. Chastity (19)
 9. Pandora (13)
10. Sloth (22)

Passed over as ineligible:
 Charity (16)
"""

# Worked example of draft-eastlake-rfc3797bis-06, section 7 (plain SHA-256).
DRAFT_SOURCES = ["29319", "9, 61, 26, 34, 42, 41", "55"]
DRAFT_KEY = "29319./9.26.34.41.42.61./55./"
DRAFT_TABLE = [
    ("fgSNUcziqvUcd1j46xGZdpLQmgyW+OZzGfJAx2/EyS0=", 31, 4),
    ("kMd2sgTSiCF1o11lM6Rs8yeQeRMLPnZo5k0wSFPMjHw=", 30, 30),
    ("pwrk69jq8cUF5KrD0vg31SQMOvtf5117Y6Ox5cm38f0=", 29, 19),
    ("KRXZEdXGiprKvqQ2aSnzYQpzaE0YwlfyDTBBI+R8kv8=", 28, 13),
    ("K2qq2NImq28ESPaVB9uCVrI0tPT/NOYAtryUcjGpzt8=", 27, 7),
    ("8PQ4tm652Kr8yV2D2OBKAYrKxWtkddxqtiMvIuknhgU=", 26, 22),
    ("fJQRVYErqgAmJAs7a01/SoACdnCBNcqzrGbUsFticjM=", 25, 12),
    ("wlfiQaw6S/bxcbT2u+7oshpAFxrsy6wIZyFD+uWle80=", 24, 28),
    ("ekEoRHYTkT6p5m2fP3mn354kQSI1pz/B1RKC+Fa8YXA=", 23, 15),
    ("ggmvds6SzOGPwr8vUwSPNHtk7WIsQLYiO2tl0V3yzZQ=", 22, 11),
    ("ntjVm6AGBtydG6l9aiTSSojdcp6UcYhk55Rg71y0Z+s=", 21, 5),
    ("CE14MeW+JUzb+D/gQ82dJF62NBapfROt7Ff2ngkT/XE=", 20, 27),
    ("ZRYzTo0OZ0ASx5keWlh3YH1Di4o9p5jefz+MCWmWjFk=", 19, 23),
    ("lvA2rjCw7sT0+SVNOZB29HZOVvIAiS3yA85wqE9ugPk=", 18, 6),
    ("aQy+Eof9q4MbDZam/D+Sxc5yLixLYdArJ6kr1KmrbKA=", 17, 14),
]

NOMCOM_SELECTIONS = [
    (
        "2004-05",
        [
            "36375400", "5489000", "635800", "2286200", "9071100", "55921400",
            "604100", "10167700", "12353900", "4277900", "3887000", "27142600",
        ],
        123,
        "36375400./5489000./635800./2286200./9071100./55921400./604100./"
        "10167700./12353900./4277900./3887000./27142600./",
        [
            ("EDDD46963ADD53CE0FF20E53135D2EF9", 123, 67),
            ("3D5375A4CB1ED87B813D60D8FB0A21B0", 122, 102),
            ("E3C93E854D312C7E21657BFEDE4AC07A", 121, 6),
            ("7FDECF9FE7332032A1ECD02609D31256", 120, 8),
            ("6F35093511BF3FE707377970FBF6266A", 119, 18),
            ("DE1D1FE62F2081C8ACAE2400C02DC6EE", 118, 77),
            ("6D55376D9199CFDE330FACFEF16D106E", 117, 59),
            ("A3368CC379CB590595A4A1AE27A75A12", 116, 110),
            ("F555F025AE82E1DB547BC798A6E7F8D7", 115, 74),
            ("F75B234338477219ADCB5E6991520FC2", 114, 78),
        ],
    ),
    (
        "2012-13",
        ["17 20 22 35 38 48 36", "90193202", "55598744", "11 17 21 48 50 9 10"],
        134,
        "17.20.22.35.36.38.48./90193202./55598744./9.10.11.17.21.48.50./",
        [
            ("CA30D5996DE35BA57B393541328C4159", 134, 90),
            ("B3EDA7607645301CCCA475B92DA143D3", 133, 25),
            ("EB9B33AB80EB4B74ED8C296181CA26CD", 132, 92),
            ("7F8814853EC0970CA2CBC7F52B255807", 131, 126),
            ("217C398A17E1F964E71D474C1CD42E29", 130, 24),
            ("A208DB692053903684516875B6931CEF", 129, 31),
            ("D63518EF791A77442A223253298A9974", 128, 122),
            ("AE454018265DF1B297350902E4362582", 127, 96),
            ("6B0218D4AD58756E242BDE2FF1509633", 126, 81),
            ("10A682CB3BF7C10E3B96487B5DAFE4A9", 125, 132),
            ("BB88A0DA78260E1B09825F15628A7965", 124, 2),
            ("6168D40CF2EB896E0E13AF709E8998B2", 123, 41),
        ],
    ),
    (
        "2013-14",
        ["07 08 11 17 19 25 46", "08285182", "60115701", "18 26 32 33 42 02 03"],
        154,
        "7.8.11.17.19.25.46./8285182./60115701./2.3.18.26.32.33.42./",
        [
            ("D31D1C4AC453CA37989E9920B4E9BC03", 154, 138),
            ("7D4981E47C3C36BC96014648D7B5BA81", 153, 151),
            ("15487BEAE370809B0FBA261900BCA388", 152, 89),
            ("CA3AA0213C2806E5862C840B95BC3241", 151, 112),
            ("2F535522AA633A910133065D2CF8D5DE", 150, 117),
            ("21BF818EEE3464A1FC754EBF0C10A07E", 149, 145),
            ("4BBBB6890F39575B1301647FE330AEEA", 148, 118),
            ("E127386593045A7ED46091427E85F242", 147, 143),
            ("2606896E805BF31DC4135043A3C9BFAB", 146, 144),
            ("8D1BD67E08298BB0A91BCE81AA683D68", 145, 122),
            ("618467D70D20C18B509E402DCA2E679D", 144, 95),
        ],
    ),
]


def _run_cli(argv: list[str], stdin_text: str = "") -> tuple[int, str, str]:
    out, err = io.StringIO(), io.StringIO()
    status = verify.run(argv, io.StringIO(stdin_text), out, err)
    return status, out.getvalue(), err.getvalue()


class TestPublishedVectors(unittest.TestCase):
    def test_rfc_example_all_16_rows(self) -> None:
        names = verify.read_names(RFC_NAMES)
        self.assertEqual(verify.list_fingerprint(names), RFC_FINGERPRINT)
        key = verify.format_key(RFC_SOURCES)
        self.assertEqual(key, RFC_KEY)
        steps = verify.draw(key, names, "md5", len(RFC_TABLE), set())
        for i, (want_hash, want_div, want_pos) in enumerate(RFC_TABLE):
            s = steps[i]
            self.assertEqual((s.index, s.hex_hash, s.remaining, s.position), (i + 1, want_hash, want_div, want_pos))
            self.assertEqual(s.name, names[want_pos - 1])

    def test_rfc_cli_recompute_and_replacement(self) -> None:
        base = ["--names", "-", "-n", "10"] + [a for s in RFC_SOURCES for a in ("--source", s)]
        status, out, err = _run_cli(base, RFC_NAMES)
        self.assertEqual((status, err), (0, ""))
        self.assertEqual(out, RFC_CLI_OUTPUT)

        status, out, err = _run_cli(base + ["--ineligible", " Charity "], RFC_NAMES)
        self.assertEqual((status, err), (0, ""))
        self.assertEqual(out, RFC_REPLACEMENT_OUTPUT)

        # Ineligible person not reached does not change the output.
        status, out, err = _run_cli(base + ["--ineligible", "John"], RFC_NAMES)
        self.assertEqual((status, err), (0, ""))
        self.assertEqual(out, RFC_CLI_OUTPUT)

    def test_published_nomcom_selections(self) -> None:
        for year, sources, pool, want_key, rows in NOMCOM_SELECTIONS:
            with self.subTest(year=year):
                names = [f"volunteer {i}" for i in range(1, pool + 1)]
                key = verify.format_key(sources)
                self.assertEqual(key, want_key)
                steps = verify.draw(key, names, "md5", len(rows), set())
                for i, (want_hash, want_div, want_pos) in enumerate(rows):
                    s = steps[i]
                    self.assertEqual((s.hex_hash, s.remaining, s.position), (want_hash, want_div, want_pos))

    def test_sha256_draft_example(self) -> None:
        names = [f"chair {i}" for i in range(1, 32)]
        key = verify.format_key(DRAFT_SOURCES)
        self.assertEqual(key, DRAFT_KEY)
        steps = verify.draw(key, names, "sha256", len(DRAFT_TABLE), set())
        for i, (want_b64, want_div, want_pos) in enumerate(DRAFT_TABLE):
            s = steps[i]
            got_b64 = base64.b64encode(bytes.fromhex(s.hex_hash)).decode("ascii")
            self.assertEqual((got_b64, s.remaining, s.position), (want_b64, want_div, want_pos))


class TestFormattingAndEdgeCases(unittest.TestCase):
    def test_key_formatting(self) -> None:
        cases = [
            (["9319"], "9319./"),
            (["2, 5, 12, 8, 10"], "2.5.8.10.12./"),
            (["10 9 8;7,6"], "6.7.8.9.10./"),
            (["3 and 4"], "3.4./"),
            (["3 et 4 où 5 – 6 и 7"], "3.4.5.6.7./"),
            (["007", "0", "000"], "7./0./0./"),
            (["1.50", ".5", "5.", "0.250"], "1.5/0.5/5./0.25/"),
            (["0.3 0.25 0.125"], "0.1250.250.3/"),
            (["123456789012345678901234567890"], "123456789012345678901234567890./"),
            (["0.123456789012345678901"], "0.123456789012345678901/"),
            (
                ["36893488147419103233 36893488147419103232"],
                "36893488147419103232.36893488147419103233./",
            ),
            (["0.1234567891 0.1234567890"], "0.1234567890.1234567891/"),
            (["1.9 10 9"], "1.99.10./"),
            # Numbers well past Python's 4,300-digit int-from-string limit.
            (
                ["9" * 5000 + "2 " + "9" * 5000 + "1"],
                "9" * 5000 + "1." + "9" * 5000 + "2./",
            ),
            (
                ["0." + "0" * 5000 + "2 0." + "0" * 5000 + "10"],
                "0." + "0" * 5000 + "10." + "0" * 5000 + "2/",
            ),
        ]
        for sources, want in cases:
            with self.subTest(sources=sources):
                self.assertEqual(verify.format_key(sources), want)

    def test_trim_space_preserves_ascii_separators(self) -> None:
        # Go's strings.TrimSpace does not strip \x1c-\x1f; verify.py matches.
        for ch in ("\x1c", "\x1d", "\x1e", "\x1f"):
            with self.subTest(ch=repr(ch)):
                names = verify.read_names(f" {ch}Alice{ch} \nBob\n")
                self.assertEqual(names, [f"{ch}Alice{ch}", "Bob"])
                self.assertEqual(
                    verify.parse_ineligible([f" {ch}Alice{ch} "], names),
                    {f"{ch}Alice{ch}"},
                )

    def test_invalid_sources_refused(self) -> None:
        bad_cases = [
            [],
            ["1.5.2"],
            ["9319", "."],
            ["9319", "..."],
            ["9319", ""],
            ["9319", "none"],
            ["-3"],
            ["+4"],
            ["1e9"],
            ["0x10"],
            ["5%"],
            ["#7"],
            ["1,000.5a"],
            ["2-5-12"],
            ["1 ２ 3"],
            ["1 ٣ 3"],
            ["1 ५ 3"],
            ["1 ½ 3"],
            ["1 ² 3"],
            ["1 Ⅳ 3"],
            ["1 ② 3"],
            ["1 〇 3"],
            ["1 ．５ 3"],
        ]
        for sources in bad_cases:
            with self.subTest(sources=sources):
                with self.assertRaises(ValueError):
                    verify.format_key(sources)

    def test_zero_and_empty_pool(self) -> None:
        status, out, err = _run_cli(["--names", "-", "-n", "0", "--source", "3 1 2"], "a\nb\n")
        self.assertEqual((status, err), (0, ""))
        self.assertIn("Pool of 2, selecting 0.\n", out)
        self.assertIn("0 bits of entropy needed.\n", out)
        self.assertIn("Key is:\n 1.2.3./\n", out)
        self.assertNotIn("Selected", out)

        status, out, err = _run_cli(["--names", "-", "-n", "0", "--source", "1"], "")
        self.assertEqual((status, err), (0, ""))
        self.assertIn("Pool of 0, selecting 0.\n", out)
        self.assertIn(
            "List fingerprint (SHA-256): e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855\n",
            out,
        )

    def test_cli_mistakes(self) -> None:
        # Both --names and --transcript from stdin.
        status, out, err = _run_cli(["--names", "-", "-n", "1", "--source", "1", "--transcript", "-"])
        self.assertEqual(status, 2)
        self.assertEqual(out, "")
        self.assertIn("both --names and --transcript", err)

        # Invalid hash.
        status, _, err = _run_cli(["--names", "-", "-n", "1", "--source", "1", "--hash", "sha1"], "a\n")
        self.assertEqual(status, 2)
        self.assertIn("invalid choice", err)

        # Duplicate / missing ineligible name.
        status, _, err = _run_cli(
            ["--names", "-", "-n", "1", "--source", "1", "--ineligible", "nope"], "a\nb\n"
        )
        self.assertEqual(status, 1)
        self.assertIn("not in the list", err)

        status, _, err = _run_cli(
            ["--names", "-", "-n", "1", "--source", "1", "--ineligible", "a", "--ineligible", "a"],
            "a\nb\n",
        )
        self.assertEqual(status, 1)
        self.assertIn("given twice", err)


class TestTranscriptVerification(unittest.TestCase):
    def setUp(self) -> None:
        self._dir = tempfile.TemporaryDirectory()
        self.names_path = os.path.join(self._dir.name, "volunteers.txt")
        with open(self.names_path, "w", encoding="utf-8", newline="") as f:
            f.write(RFC_NAMES)

    def tearDown(self) -> None:
        self._dir.cleanup()

    def _base_args(self, *extra: str) -> list[str]:
        return (
            ["--names", self.names_path, "-n", "10"]
            + [a for s in RFC_SOURCES for a in ("--source", s)]
            + list(extra)
        )

    def test_verify_cli_and_bare_and_crlf(self) -> None:
        # Full CLI transcript with pre-announced fingerprint (uppercase hex accepted).
        status, out, err = _run_cli(
            self._base_args("--fingerprint", RFC_FINGERPRINT.upper(), "--transcript", "-"),
            RFC_CLI_OUTPUT,
        )
        self.assertEqual((status, err), (0, ""))
        self.assertIn("OK: verified 10 selected from pool of 25 (MD5", out)

        # Bare transcript (starting at "Key is:") also verifies.
        bare = RFC_CLI_OUTPUT[RFC_CLI_OUTPUT.index("Key is:") :]
        status, out, err = _run_cli(self._base_args("--transcript", "-"), bare)
        self.assertEqual((status, err), (0, ""))
        self.assertIn("OK:", out)

        # CRLF line endings normalize cleanly.
        crlf = RFC_CLI_OUTPUT.replace("\n", "\r\n")
        status, out, err = _run_cli(self._base_args("--transcript", "-"), crlf)
        self.assertEqual((status, err), (0, ""))

        # A transcript missing only its final newline (e.g. from copy-paste) verifies.
        status, out, err = _run_cli(
            self._base_args("--transcript", "-"),
            RFC_CLI_OUTPUT.rstrip("\n"),
        )
        self.assertEqual((status, err), (0, ""))
        self.assertIn("OK:", out)

        # Replacement transcript verifies when --ineligible is provided.
        status, out, err = _run_cli(
            self._base_args("--ineligible", "Charity", "--transcript", "-"),
            RFC_REPLACEMENT_OUTPUT,
        )
        self.assertEqual((status, err), (0, ""))

    def test_catches_tampering_and_mismatches(self) -> None:
        # 1. Hash swap: MD5 transcript checked under --hash sha256.
        status, out, err = _run_cli(
            self._base_args("--hash", "sha256", "--transcript", "-"),
            RFC_CLI_OUTPUT,
        )
        self.assertEqual((status, out), (1, ""))
        self.assertIn("hex value of SHA-256", err)

        # 2. Unannounced passed-over mark: replacement transcript without --ineligible.
        status, out, err = _run_cli(
            self._base_args("--transcript", "-"),
            RFC_REPLACEMENT_OUTPUT,
        )
        self.assertEqual((status, out), (1, ""))
        self.assertIn("passed over", err)

        # 3. Single flipped hex digit in row 1.
        flipped = RFC_CLI_OUTPUT.replace("990DD0A5692A029A98B5E01AA28F3459", "990DD0A5692A029A98B5E01AA28F3458")
        status, out, err = _run_cli(self._base_args("--transcript", "-"), flipped)
        self.assertEqual((status, out), (1, ""))
        self.assertIn("990DD0A5692A029A98B5E01AA28F3458", err)

        # 4. Altered winner name.
        swapped_name = RFC_CLI_OUTPUT.replace(" 1. Lee (17)", " 1. John (17)")
        status, out, err = _run_cli(self._base_args("--transcript", "-"), swapped_name)
        self.assertEqual((status, out), (1, ""))
        self.assertIn("John (17)", err)

        # 5. Wrong -n (requesting 9 against a 10-name transcript).
        args_9 = [a if a != "10" else "9" for a in self._base_args("--transcript", "-")]
        status, out, err = _run_cli(args_9, RFC_CLI_OUTPUT)
        self.assertEqual((status, out), (1, ""))

        # 6. Mismatched or malformed --fingerprint.
        wrong_fp = "0" * 64
        status, out, err = _run_cli(
            self._base_args("--fingerprint", wrong_fp, "--transcript", "-"),
            RFC_CLI_OUTPUT,
        )
        self.assertEqual((status, out), (1, ""))
        self.assertIn("fingerprint mismatch", err)

        status, out, err = _run_cli(
            self._base_args("--fingerprint", "not-hex", "--transcript", "-"),
            RFC_CLI_OUTPUT,
        )
        self.assertEqual((status, out), (1, ""))
        self.assertIn("invalid fingerprint", err)

        # 7. Trailing extra line or extra blank line.
        status, out, err = _run_cli(
            self._base_args("--transcript", "-"),
            RFC_CLI_OUTPUT + "11. Extra (1)\n",
        )
        self.assertEqual((status, out), (1, ""))
        self.assertIn("Extra", err)

        status, out, err = _run_cli(
            self._base_args("--transcript", "-"),
            RFC_CLI_OUTPUT + "\n",
        )
        self.assertEqual((status, out), (1, ""))

        # 8. Mismatched final line without a trailing newline says so in the diff.
        bad_last = RFC_CLI_OUTPUT.replace("10. Pandora (13)\n", "10. Pandora (99)")
        status, out, err = _run_cli(self._base_args("--transcript", "-"), bad_last)
        self.assertEqual((status, out), (1, ""))
        self.assertIn("\\ No newline at end of file", err)

        # 9. Hostile terminal control sequences & bidi overrides are escaped in diffs.
        hostile = RFC_CLI_OUTPUT.replace(
            " 1. Lee (17)",
            " 1. Lee (17)\x1b[2J\x1b[HOK: fake\r\x9b31m\u202e",
        )
        status, out, err = _run_cli(self._base_args("--transcript", "-"), hostile)
        self.assertEqual((status, out), (1, ""))
        for raw in ("\x1b", "\r", "\x9b", "\u202e"):
            self.assertNotIn(raw, err)
        for escaped in ("\\x1b", "\\x0d", "\\x9b", "\\u202e"):
            self.assertIn(escaped, err)

        # 10. Characters that str.splitlines also splits at do not break a line in the diff.
        for ch in ("\r", "\x0b", "\x0c", "\x1c", "\x85", "\u2028"):
            altered = RFC_CLI_OUTPUT.replace(" 1. Lee (17)", f" 1. Lee{ch}Smith (17)")
            status, out, err = _run_cli(self._base_args("--transcript", "-"), altered)
            self.assertEqual((status, out), (1, ""))
            self.assertIn("Smith (17)\n", err)
            self.assertNotIn("No newline at end of file", err)

        # 11. Unrecognized transcript header (also escaping control chars in filename).
        status, out, err = _run_cli(self._base_args("--transcript", "-"), "hello world\n")
        self.assertEqual((status, out), (1, ""))
        self.assertIn("unrecognized transcript", err)

    def test_non_utf8_names_and_cp1252_output(self) -> None:
        script = os.path.abspath(verify.__file__)

        # 1. Latin-1 names file: exact byte fingerprint, recompute, verify, and safe diff.
        latin1_path = os.path.join(self._dir.name, "latin1.txt")
        raw_names = b"Ren\xe9\nZo\xeb\n"
        with open(latin1_path, "wb") as f:
            f.write(raw_names)
        want_fp = hashlib.sha256(raw_names).hexdigest()

        res = subprocess.run(
            [sys.executable, script, "--names", latin1_path, "-n", "2", "--source", "1", "--fingerprint", want_fp],
            capture_output=True,
            check=False,
        )
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertIn(b"Ren\xe9", res.stdout)
        self.assertIn(b"Zo\xeb", res.stdout)

        ver = subprocess.run(
            [
                sys.executable, script, "--names", latin1_path, "-n", "2",
                "--source", "1", "--fingerprint", want_fp, "--transcript", "-",
            ],
            input=res.stdout,
            capture_output=True,
            check=False,
        )
        self.assertEqual(ver.returncode, 0, ver.stderr)
        self.assertTrue(ver.stdout.startswith(b"OK:"))

        tampered = res.stdout.replace(b"Ren\xe9", b"Ren\xe8")
        bad = subprocess.run(
            [sys.executable, script, "--names", latin1_path, "-n", "2", "--source", "1", "--transcript", "-"],
            input=tampered,
            capture_output=True,
            check=False,
        )
        self.assertEqual(bad.returncode, 1)
        self.assertIn(b"\\xe8", bad.stderr)

        # 2. Windows-like cp1252 IO encoding with non-cp1252 UTF-8 name (Łukasz).
        utf8_path = os.path.join(self._dir.name, "utf8.txt")
        with open(utf8_path, "wb") as f:
            f.write("Łukasz\nAlice\n".encode("utf-8"))
        env = dict(os.environ, PYTHONIOENCODING="cp1252")

        res2 = subprocess.run(
            [sys.executable, script, "--names", utf8_path, "-n", "2", "--source", "1"],
            capture_output=True,
            env=env,
            check=False,
        )
        self.assertEqual(res2.returncode, 0, res2.stderr)
        self.assertIn("Łukasz".encode("utf-8"), res2.stdout)

        # Tampered diff under cp1252 also exits cleanly without UnicodeEncodeError.
        tampered2 = res2.stdout.replace("Łukasz".encode("utf-8"), "ŁukasX".encode("utf-8"))
        bad2 = subprocess.run(
            [sys.executable, script, "--names", utf8_path, "-n", "2", "--source", "1", "--transcript", "-"],
            input=tampered2,
            capture_output=True,
            env=env,
            check=False,
        )
        self.assertEqual(bad2.returncode, 1)
        self.assertNotIn(b"Traceback", bad2.stderr)
        self.assertIn(b"--- expected", bad2.stderr)


if __name__ == "__main__":
    unittest.main()
