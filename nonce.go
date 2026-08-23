package handovertoken

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func newSecret() (string, error) {
	var b [24]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("%w: secret: %v", ErrInvalid, err)
	}
	return hex.EncodeToString(b[:]), nil
}

func checkSecret(got, want string) error {
	if got == "" || want == "" || got != want {
		return ErrSecret
	}
	return nil
}
