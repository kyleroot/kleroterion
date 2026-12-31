package kleroterion

import (
	"crypto/md5" //nolint:gosec // RFC 3797 specifies MD5. It mixes public inputs here; nothing secret depends on it.
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"strings"
)

// ErrInvalidHash reports the name of a hash that this package does not offer.
var ErrInvalidHash = errors.New("kleroterion: invalid hash")

// Hash is a hash function that a Lottery can use. Two values can be compared
// with ==. The zero value is MD5.
//
// The same list and sources give a different selection with a different
// hash, so the choice has to be announced along with them, before the random
// numbers are known.
type Hash struct {
	// function is nil for MD5, so that the zero value is what the RFC
	// specifies. Otherwise it points at one of the variables below, which
	// is what makes == work.
	function *hashFunction
}

// hashFunction is all the package knows about a hash. Nothing else depends
// on which hash is used, or on how long its values are.
type hashFunction struct {
	name string // as printed, such as "SHA-256"
	flag string // as ParseHash reads it, such as "sha256"
	new  func() hash.Hash
}

var (
	md5Function    = hashFunction{name: "MD5", flag: "md5", new: md5.New}
	sha256Function = hashFunction{name: "SHA-256", flag: "sha256", new: sha256.New}
)

// hashes lists every hash on offer.
var hashes = []Hash{MD5(), SHA256()}

// MD5 is the hash that RFC 3797 specifies, and the one used unless another
// is asked for.
func MD5() Hash { return Hash{} }

// SHA256 is SHA-256, used exactly as the RFC uses MD5. Section 3.3 of the RFC
// allows a stronger hash than MD5 but does not say which.
func SHA256() Hash { return Hash{&sha256Function} }

// ParseHash returns the hash with the given name: "md5" or "sha256". Any
// other name is refused with ErrInvalidHash, including the names that String
// gives, "MD5" and "SHA-256".
func ParseHash(name string) (Hash, error) {
	known := make([]string, len(hashes))
	for i, h := range hashes {
		if h.get().flag == name {
			return h, nil
		}
		known[i] = h.get().flag
	}
	return Hash{}, fmt.Errorf("%w: %q is not one of %s", ErrInvalidHash, name, strings.Join(known, ", "))
}

// String returns the usual name of the hash, such as "MD5" or "SHA-256". It is
// for people to read; ParseHash does not accept it.
func (h Hash) String() string { return h.get().name }

func (h Hash) get() *hashFunction {
	if h.function == nil {
		return &md5Function
	}
	return h.function
}

// sum returns the hash of data.
func (h Hash) sum(data []byte) []byte {
	state := h.get().new()
	state.Write(data)
	return state.Sum(nil)
}

// tableHeading is the heading of a transcript's table: for MD5, the one the
// RFC prints. The name of the hash is centred over its values.
func (h Hash) tableHeading() string {
	label := "hex value of " + h.String()
	space := 2*h.get().new().Size() - len(label)
	return "index" + strings.Repeat(" ", space/2) + label + strings.Repeat(" ", space-space/2) + "div  selected\n"
}
