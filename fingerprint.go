package kleroterion

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// ListFingerprint returns a short value that identifies a list of names in
// its order, so that two people can confirm they are using the same list.
// Key does not show that: it depends only on the random sources. A list can
// be fingerprinted when it is published, before the sources are known.
//
// The fingerprint is the SHA-256 of the names, in order, each followed by
// one newline byte (0x0A), written as 64 lower-case hexadecimal digits. For
// a text file with one name to a line, that is the SHA-256 of the file. The
// names are used byte for byte: a difference in case, spacing or Unicode
// form gives a different fingerprint, as does a different order.
//
// A name with a newline in it could be mistaken for two names, so it is
// refused with ErrInvalidPool. Nothing else about the list is checked;
// NewLottery does that.
func ListFingerprint(names []string) (string, error) {
	h := sha256.New()
	for i, name := range names {
		if strings.Contains(name, "\n") {
			return "", fmt.Errorf("%w: name %d (%q) has a newline in it", ErrInvalidPool, i+1, name)
		}
		h.Write([]byte(name))
		h.Write([]byte{'\n'})
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
