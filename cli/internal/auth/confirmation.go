package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
)

// confirmationAlphabet leaves out 0, 1, I, L and O, which are easy to misread.
const confirmationAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"

const confirmationLength = 8

// newConfirmationCode returns the code the user types on the sign-in page, as
// two groups of four. Only its hash goes into the sign-in link, so a process
// that sees the browser's arguments learns nothing it can type.
func newConfirmationCode() (string, error) {
	max := big.NewInt(int64(len(confirmationAlphabet)))
	code := make([]byte, confirmationLength)
	for i := range code {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("generating confirmation code: %w", err)
		}
		code[i] = confirmationAlphabet[n.Int64()]
	}
	return string(code[:4]) + "-" + string(code[4:]), nil
}

// confirmationHash is the SHA-256 hex of the code without dashes or spaces,
// upper-cased. The sign-in page hashes what the user types the same way.
func confirmationHash(code string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(code) {
		if (r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') {
			b.WriteRune(r)
		}
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}
