package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kyleroot/kleroterion"
)

// verifierPython returns the path to python3, or skips the test when it is
// not available. It stats verify/verify.py so go test invalidates cached
// results whenever the script changes.
func verifierPython(t *testing.T) string {
	t.Helper()
	script := filepath.Join("..", "..", "verify", "verify.py")
	if _, err := os.Stat(script); err != nil {
		t.Fatalf("stat %s: %v", script, err)
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on PATH; skipping comparisons against verify/verify.py")
	}
	return python
}

func runVerifierCLI(python, stdin string, args ...string) (stdout, stderr string, err error) {
	cmdArgs := append([]string{filepath.Join("..", "..", "verify", "verify.py")}, args...)
	cmd := exec.Command(python, cmdArgs...)
	cmd.Stdin = strings.NewReader(stdin)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err = cmd.Run()
	return outBuf.String(), errBuf.String(), err
}

// cmd/kleroterion and verify/verify.py agree byte for byte across MD5, SHA-256,
// ineligible replacements, zero selections, empty pools, and MaxPoolSize.
func TestCLIAgainstVerifier(t *testing.T) {
	python := verifierPython(t)
	dir := t.TempDir()

	writeNames := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}

	rfcPath := writeNames("rfc.txt", rfcNames)
	emptyPath := writeNames("empty.txt", "")
	edgePath := writeNames("edge.txt", "Ren\xe9\nŁukasz\n\x1cAlice\x1f\n")

	var maxList strings.Builder
	for i := 1; i <= kleroterion.MaxPoolSize; i++ {
		fmt.Fprintf(&maxList, "member-%d\n", i)
	}
	maxPath := writeNames("max.txt", maxList.String())

	cases := []struct {
		name      string
		namesPath string
		n         string
		sources   []string
		hash      string
		inelig    []string
	}{
		{
			name:      "rfc md5",
			namesPath: rfcPath,
			n:         "10",
			sources:   []string{"9319", "2, 5, 12, 8, 10", "9, 18, 26, 34, 41, 45"},
		},
		{
			name:      "rfc replacement",
			namesPath: rfcPath,
			n:         "10",
			sources:   []string{"9319", "2, 5, 12, 8, 10", "9, 18, 26, 34, 41, 45"},
			inelig:    []string{"Charity"},
		},
		{
			name:      "rfc sha256",
			namesPath: rfcPath,
			n:         "10",
			sources:   []string{"9319", "2, 5, 12, 8, 10", "9, 18, 26, 34, 41, 45"},
			hash:      "sha256",
		},
		{
			name:      "select zero",
			namesPath: rfcPath,
			n:         "0",
			sources:   []string{"3 1 2"},
		},
		{
			name:      "empty pool",
			namesPath: emptyPath,
			n:         "0",
			sources:   []string{"1"},
		},
		{
			name:      "max pool sha256",
			namesPath: maxPath,
			n:         "20",
			sources:   []string{"9319", "0.50 .25 123456789012345678901234567890"},
			hash:      "sha256",
		},
		{
			name:      "latin1 unicode control edges and long numbers",
			namesPath: edgePath,
			n:         "3",
			sources:   []string{strings.Repeat("9", 5000) + "2 " + strings.Repeat("9", 5000) + "1"},
			hash:      "sha256",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			goArgs := []string{"-names", tc.namesPath, "-n", tc.n}
			pyArgs := []string{"--names=" + tc.namesPath, "-n=" + tc.n}
			for _, s := range tc.sources {
				goArgs = append(goArgs, "-source", s)
				pyArgs = append(pyArgs, "--source="+s)
			}
			if tc.hash != "" {
				goArgs = append(goArgs, "-hash", tc.hash)
				pyArgs = append(pyArgs, "--hash="+tc.hash)
			}
			for _, name := range tc.inelig {
				goArgs = append(goArgs, "-ineligible", name)
				pyArgs = append(pyArgs, "--ineligible="+name)
			}

			var goOut, goErr strings.Builder
			if status := run(goArgs, strings.NewReader(""), &goOut, &goErr); status != 0 || goErr.Len() != 0 {
				t.Fatalf("kleroterion status %d, stderr %q", status, goErr.String())
			}

			// 1. Recompute mode matches cmd/kleroterion byte for byte.
			pyOut, pyErr, err := runVerifierCLI(python, "", pyArgs...)
			if err != nil || pyErr != "" {
				t.Fatalf("verify.py recompute failed: %v, stderr %q", err, pyErr)
			}
			if pyOut != goOut.String() {
				t.Fatalf("recomputed output differs:\n--- kleroterion ---\n%s\n--- verify.py ---\n%s", goOut.String(), pyOut)
			}

			// 2. Verification mode accepts cmd/kleroterion's transcript (with its fingerprint).
			var fingerprint string
			for _, line := range strings.Split(goOut.String(), "\n") {
				if fp, ok := strings.CutPrefix(line, "List fingerprint (SHA-256): "); ok {
					fingerprint = fp
					break
				}
			}
			verifyArgs := append(append([]string(nil), pyArgs...), "--fingerprint="+fingerprint, "--transcript=-")
			okOut, verifyErr, err := runVerifierCLI(python, goOut.String(), verifyArgs...)
			if err != nil || !strings.HasPrefix(okOut, "OK:") {
				t.Fatalf("verify.py --transcript failed: %v\nstdout: %s\nstderr: %s", err, okOut, verifyErr)
			}
		})
	}
}

func TestCLIVerifierCatchesTampering(t *testing.T) {
	python := verifierPython(t)
	namesPath := filepath.Join(t.TempDir(), "rfc.txt")
	if err := os.WriteFile(namesPath, []byte(rfcNames), 0o600); err != nil {
		t.Fatal(err)
	}

	var out, errOut strings.Builder
	goArgs := append(append([]string(nil), rfcArgs...), "-names", namesPath, "-hash", "sha256")
	if status := run(goArgs, strings.NewReader(""), &out, &errOut); status != 0 {
		t.Fatalf("kleroterion status %d, stderr %q", status, errOut.String())
	}
	transcript := out.String()

	// Checking a SHA-256 transcript without --hash sha256 (default MD5) must fail with a diff.
	basePy := []string{
		"--names=" + namesPath, "-n=10",
		"--source=9319", "--source=2, 5, 12, 8, 10", "--source=9, 18, 26, 34, 41, 45",
		"--transcript=-",
	}
	stdout, stderr, err := runVerifierCLI(python, transcript, basePy...)
	if exitErr, ok := err.(*exec.ExitError); !ok || exitErr.ExitCode() != 1 || !strings.Contains(stderr, "--- expected") || strings.Contains(stderr, "Traceback") {
		t.Fatalf("verify.py did not report diff on MD5/SHA-256 mismatch: err=%v stdout=%q stderr=%q", err, stdout, stderr)
	}

	// Flipping one hex digit in row 1 under --hash sha256 must fail with a diff.
	tampered := strings.Replace(
		transcript,
		"2C387B04B3EC92A0E1361C2B44A552E020B918EA986A808E8392C70BC337D90F",
		"2C387B04B3EC92A0E1361C2B44A552E020B918EA986A808E8392C70BC337D90E",
		1,
	)
	if tampered == transcript {
		t.Fatal("failed to construct tampered transcript")
	}
	stdout, stderr, err = runVerifierCLI(python, tampered, append(basePy, "--hash=sha256")...)
	if exitErr, ok := err.(*exec.ExitError); !ok || exitErr.ExitCode() != 1 || !strings.Contains(stderr, "--- expected") || strings.Contains(stderr, "Traceback") {
		t.Fatalf("verify.py did not report diff on tampered transcript: err=%v stdout=%q stderr=%q", err, stdout, stderr)
	}
}
