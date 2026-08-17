package hasher

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	memory      = 64 * 1024
	iteration   = 2
	parallelism = 3
	saltLength  = 16
	keyLength   = 32
)

type Hasher struct{}

func NewHasher() *Hasher {
	return &Hasher{}
}

func (h *Hasher) Hash(password string) (string, error) {
	// Generate a 16 byte salt
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}

	// hash the salt using argon
	hash := argon2.IDKey([]byte(password), salt, iteration, memory, parallelism, keyLength)

	// Encode the salt and hash
	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf(
		"$argon2id$v=19$m=%d, t=%d, p=%d$%s$%s",
		memory,
		iteration,
		parallelism,
		encodedSalt,
		encodedHash,
	), nil
}

func (h *Hasher) Compare(encodedHash string, password string) error {
	// Split the encoded hash
	parts := strings.Split(encodedHash, "$")

	// check if the split length is equal to 6
	if len(parts) != 6 {
		return errors.New("Invalid password format")
	}

	// check if the algorithm is an argon2 algo
	if parts[1] != "argon2id" {
		return errors.New("unsupported hash algorithm")
	}

	// check the memory iteration and parallelism type
	var memory, iteration uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(
		parts[3],
		"m=%d, t=%d, p=%d",
		&memory,
		&iteration,
		&parallelism,
	); err != nil {
		return errors.New("invalid argon parameters")
	}

	// decode the hash
	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return errors.New("invalid hash")
	}

	// decode the salt
	expectedSalt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return errors.New("invalid salt")
	}

	// hash the  new password with our salt
	actualHash := argon2.IDKey(
		[]byte(password),
		expectedSalt,
		iteration,
		memory,
		parallelism,
		uint32(len(expectedHash)),
	)

	// compare the actualHash ad the expectedHash
	if subtle.ConstantTimeCompare(actualHash, expectedHash) != 1 {
		return errors.New("password mismatch")
	}

	return nil
}
