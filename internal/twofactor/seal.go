package twofactor

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"
)

const (
	encryptionKeyBytes = 32
)

func newSealer(encodedKey string) (cipher.AEAD, error) {
	key, err := base64.StdEncoding.DecodeString(encodedKey)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrEncryptionKey, err)
	}

	if len(key) != encryptionKeyBytes {
		return nil, fmt.Errorf("%w: it decodes to %d bytes", ErrEncryptionKey, len(key))
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("build the two-factor cipher: %w", err)
	}

	sealer, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, fmt.Errorf("build the two-factor sealer: %w", err)
	}

	return sealer, nil
}
