package kleroterion

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// verifierPython returns the path to python3, or skips the test when it is
// not available. It stats verify/verify.py so go test invalidates cached
// results whenever the script changes.
func verifierPython(t *testing.T) string {
	t.Helper()
	script := filepath.Join("verify", "verify.py")
	if _, err := os.Stat(script); err != nil {
		t.Fatalf("stat %s: %v", script, err)
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on PATH; skipping comparisons against verify/verify.py")
	}
	return python
}

func runVerifier(python string, stdin string, args ...string) (stdout, stderr string, err error) {
	cmdArgs := append([]string{filepath.Join("verify", "verify.py")}, args...)
	cmd := exec.Command(python, cmdArgs...)
	cmd.Stdin = strings.NewReader(stdin)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err = cmd.Run()
	return outBuf.String(), errBuf.String(), err
}

// Property: for arbitrary-precision decimal sources, either hash, and random
// ineligible names, verify/verify.py independently reproduces and accepts
// every transcript produced by WriteTranscriptEligible.
func TestAgainstVerifier(t *testing.T) {
	python := verifierPython(t)
	namesPath := filepath.Join(t.TempDir(), "names.txt")
	separators := []string{" ", ", ", "; ", "\t", " and "}

	rapid.Check(t, func(t *rapid.T) {
		h := genHash(t)
		names := genNames(t, 200)
		sources := rapid.SliceOfN(rapid.Custom(func(t *rapid.T) string {
			nums := rapid.SliceOfN(genDecimal(), 1, 6).Draw(t, "numbers")
			var b strings.Builder
			for i, num := range nums {
				if i > 0 {
					b.WriteString(rapid.SampledFrom(separators).Draw(t, "sep"))
				}
				b.WriteString(num)
			}
			return b.String()
		}), 1, 4).Draw(t, "sources")

		ineligibleSet := map[string]bool{}
		var ineligibleList []string
		for _, name := range names {
			if len(ineligibleList) < 10 && rapid.IntRange(0, 9).Draw(t, "ineligible") == 0 {
				ineligibleSet[name] = true
				ineligibleList = append(ineligibleList, name)
			}
		}
		n := rapid.IntRange(0, len(names)-len(ineligibleList)).Draw(t, "n")

		lottery, err := NewLottery(sources, names, WithHash(h))
		if err != nil {
			t.Fatalf("NewLottery(%q): %v", sources, err)
		}
		var transcript strings.Builder
		if err := lottery.WriteTranscriptEligible(&transcript, n, func(name string) bool { return !ineligibleSet[name] }); err != nil {
			t.Fatalf("WriteTranscriptEligible(%d): %v", n, err)
		}
		fingerprint, err := ListFingerprint(names)
		if err != nil {
			t.Fatalf("ListFingerprint: %v", err)
		}

		content := strings.Join(names, "\n")
		if len(names) > 0 {
			content += "\n"
		}
		if err := os.WriteFile(namesPath, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}

		args := []string{
			"--names=" + namesPath,
			fmt.Sprintf("-n=%d", n),
			"--hash=" + h.get().flag,
			"--fingerprint=" + fingerprint,
			"--transcript=-",
		}
		for _, s := range sources {
			args = append(args, "--source="+s)
		}
		for _, name := range ineligibleList {
			args = append(args, "--ineligible="+name)
		}

		stdout, stderr, err := runVerifier(python, transcript.String(), args...)
		if err != nil || !strings.HasPrefix(stdout, "OK:") {
			t.Fatalf("verifier failed for %v, pool %d, n %d, sources %q:\nerr: %v\nstdout: %s\nstderr: %s",
				h, len(names), n, sources, err, stdout, stderr)
		}
	})
}

// Both Go and verify/verify.py refuse the same malformed sources and foreign
// Unicode numerals.
func TestAgainstVerifierInvalidSources(t *testing.T) {
	python := verifierPython(t)
	namesPath := filepath.Join(t.TempDir(), "names.txt")
	if err := os.WriteFile(namesPath, []byte("a\nb\nc\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, sources := range [][]string{
		{"1.5.2"}, {"9319", "."}, {"9319", "..."}, {"9319", ""}, {"9319", "none"}, {"7", "3, 4, 5.6.7"},
		{"-3"}, {"+4"}, {"1e9"}, {"0x10"}, {"5%"}, {"#7"}, {"1,000.5a"}, {"2-5-12"}, {"٣"}, {"½"},
		{"1 ２ 3"}, {"1 ٣ 3"}, {"1 ५ 3"}, {"1 ½ 3"}, {"1 ² 3"}, {"1 Ⅳ 3"}, {"1 ② 3"}, {"1 〇 3"},
		{"1 ２５ 3"}, {"1 ．５ 3"}, {"1 no２ 3"}, {"1 2５ 3"}, {"9319", "4 and ５"},
	} {
		if _, err := NewLottery(sources, []string{"a", "b", "c"}); !errors.Is(err, ErrInvalidSource) {
			t.Errorf("NewLottery(%q) err = %v, want ErrInvalidSource", sources, err)
		}
		args := []string{"--names=" + namesPath, "-n=1"}
		for _, s := range sources {
			args = append(args, "--source="+s)
		}
		stdout, stderr, err := runVerifier(python, "", args...)
		if err == nil {
			t.Errorf("verify.py accepted invalid sources %q (stdout %q)", sources, stdout)
			continue
		}
		exitErr, ok := err.(*exec.ExitError)
		if !ok || exitErr.ExitCode() != 1 || !strings.HasPrefix(stderr, "verify.py: source ") || strings.Contains(stderr, "Traceback") {
			t.Errorf("verify.py(%q): err=%v, stderr=%q; want exit 1 with 'verify.py: source ' error", sources, err, stderr)
		}
	}
}

// Edge cases: numbers over 4,300 digits, non-UTF-8 (Latin-1) names, and ASCII
// separator controls (\x1c-\x1f) at the edges of names.
func TestAgainstVerifierEdgeCases(t *testing.T) {
	python := verifierPython(t)
	names := []string{"Ren\xe9", "Łukasz", "\x1cAlice\x1f", "\x1dBob\x1e"}
	namesPath := filepath.Join(t.TempDir(), "names.txt")
	if err := os.WriteFile(namesPath, []byte(strings.Join(names, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fingerprint, err := ListFingerprint(names)
	if err != nil {
		t.Fatal(err)
	}
	sources := []string{
		strings.Repeat("9", 5000) + "2 " + strings.Repeat("9", 5000) + "1",
		"0." + strings.Repeat("0", 5000) + "2 0." + strings.Repeat("0", 5000) + "10",
	}
	lottery, err := NewLottery(sources, names, WithHash(SHA256()))
	if err != nil {
		t.Fatal(err)
	}
	var transcript strings.Builder
	if err := lottery.WriteTranscript(&transcript, len(names)); err != nil {
		t.Fatal(err)
	}
	args := []string{
		"--names=" + namesPath,
		fmt.Sprintf("-n=%d", len(names)),
		"--hash=sha256",
		"--fingerprint=" + fingerprint,
		"--transcript=-",
	}
	for _, s := range sources {
		args = append(args, "--source="+s)
	}
	stdout, stderr, err := runVerifier(python, transcript.String(), args...)
	if err != nil || !strings.HasPrefix(stdout, "OK:") {
		t.Fatalf("verifier failed on edge cases: %v\nstdout: %s\nstderr: %s", err, stdout, stderr)
	}
}

// Boundary check at MaxPoolSize (65,535 names): exercises 5-digit divisors,
// 5-digit positions, ListFingerprint, EntropyNeeded, and ineligible
// replacement for both MD5 and SHA-256.
func TestAgainstVerifierAtMaxPoolSize(t *testing.T) {
	python := verifierPython(t)
	names := make([]string, MaxPoolSize)
	var list strings.Builder
	for i := range names {
		names[i] = fmt.Sprintf("member-%d", i+1)
		list.WriteString(names[i])
		list.WriteByte('\n')
	}
	namesPath := filepath.Join(t.TempDir(), "names.txt")
	if err := os.WriteFile(namesPath, []byte(list.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	fingerprint, err := ListFingerprint(names)
	if err != nil {
		t.Fatal(err)
	}
	sources := []string{"9319", "2, 5, 12, 8, 10", "0.123456789012345678901 0.123456789012345678900"}

	for _, h := range hashes {
		t.Run(h.String(), func(t *testing.T) {
			lottery, err := NewLottery(sources, names, WithHash(h))
			if err != nil {
				t.Fatal(err)
			}
			preview, err := lottery.Draw(5)
			if err != nil {
				t.Fatal(err)
			}
			passOver := preview[2] // guaranteed to be reached in a draw of 20
			var transcript strings.Builder
			if err := lottery.WriteTranscriptEligible(&transcript, 20, func(name string) bool { return name != passOver }); err != nil {
				t.Fatal(err)
			}
			args := []string{
				"--names=" + namesPath,
				"-n=20",
				"--hash=" + h.get().flag,
				"--fingerprint=" + fingerprint,
				"--ineligible=" + passOver,
				"--transcript=-",
			}
			for _, s := range sources {
				args = append(args, "--source="+s)
			}
			stdout, stderr, err := runVerifier(python, transcript.String(), args...)
			if err != nil || !strings.HasPrefix(stdout, "OK:") {
				t.Fatalf("verifier failed at MaxPoolSize (%v): %v\nstdout: %s\nstderr: %s", h, err, stdout, stderr)
			}
		})
	}
}
