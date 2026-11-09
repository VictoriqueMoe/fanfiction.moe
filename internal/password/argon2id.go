package password

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/sync/semaphore"
)

type (
	Params struct {
		Memory      uint32
		Iterations  uint32
		Parallelism uint8
		KeyLength   uint32
	}

	decoded struct {
		params Params
		salt   []byte
		key    []byte
	}
)

const (
	algorithm       = "argon2id"
	saltLength      = 16
	minSalt         = 8
	maxSalt         = 64
	minKey          = 16
	maxKey          = 64
	maxEncodedBytes = 256
	maxMemoryKiB    = 256 * 1024
	maxPasses       = 16
	maxLanes        = 16
	memoryBudgetKiB = 256 * 1024
)

var (
	encoding = base64.RawStdEncoding.Strict()
	version  = "v=" + strconv.Itoa(argon2.Version)
	budget   = semaphore.NewWeighted(memoryBudgetKiB)
)

func Current() Params {
	return Params{Memory: 64 * 1024, Iterations: 3, Parallelism: 1, KeyLength: 32}
}

func (p Params) Hash(ctx context.Context, plaintext string) (string, error) {
	if err := p.validate(); err != nil {
		return "", err
	}

	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("draw a password salt: %w", err)
	}

	key, err := derive(ctx, plaintext, salt, p)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"$%s$%s$m=%d,t=%d,p=%d$%s$%s",
		algorithm,
		version,
		p.Memory,
		p.Iterations,
		p.Parallelism,
		encoding.EncodeToString(salt),
		encoding.EncodeToString(key),
	), nil
}

func (p Params) NeedsRehash(encoded string) (bool, error) {
	stored, err := decode(encoded)
	if err != nil {
		return false, err
	}

	return stored.params != p, nil
}

func Verify(ctx context.Context, encoded, plaintext string) (bool, error) {
	stored, err := decode(encoded)
	if err != nil {
		return false, err
	}

	derived, err := derive(ctx, plaintext, stored.salt, stored.params)
	if err != nil {
		return false, err
	}

	return subtle.ConstantTimeCompare(derived, stored.key) == 1, nil
}

func (p Params) validate() error {
	if p.Iterations < 1 || p.Iterations > maxPasses {
		return fmt.Errorf("%w: %d passes", ErrInvalidParams, p.Iterations)
	}

	if p.Parallelism < 1 || p.Parallelism > maxLanes {
		return fmt.Errorf("%w: %d lanes", ErrInvalidParams, p.Parallelism)
	}

	if p.Memory < 8*uint32(p.Parallelism) || p.Memory > maxMemoryKiB {
		return fmt.Errorf("%w: %d KiB", ErrInvalidParams, p.Memory)
	}

	if p.KeyLength < minKey || p.KeyLength > maxKey {
		return fmt.Errorf("%w: %d byte key", ErrInvalidParams, p.KeyLength)
	}

	return nil
}

func derive(ctx context.Context, plaintext string, salt []byte, p Params) ([]byte, error) {
	weight := int64(p.Memory)
	if err := budget.Acquire(ctx, weight); err != nil {
		return nil, fmt.Errorf("wait for hashing memory: %w", err)
	}
	defer budget.Release(weight)

	return argon2.IDKey([]byte(plaintext), salt, p.Iterations, p.Memory, p.Parallelism, p.KeyLength), nil
}

func decode(encoded string) (decoded, error) {
	if len(encoded) > maxEncodedBytes {
		return decoded{}, fmt.Errorf("%w: %d bytes", ErrMalformedHash, len(encoded))
	}

	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != algorithm || parts[2] != version {
		return decoded{}, ErrMalformedHash
	}

	p, err := parseParams(parts[3])
	if err != nil {
		return decoded{}, err
	}

	salt, err := encoding.DecodeString(parts[4])
	if err != nil || len(salt) < minSalt || len(salt) > maxSalt {
		return decoded{}, fmt.Errorf("%w: salt", ErrMalformedHash)
	}

	key, err := encoding.DecodeString(parts[5])
	if err != nil {
		return decoded{}, fmt.Errorf("%w: key", ErrMalformedHash)
	}

	p.KeyLength = uint32(len(key))
	if err := p.validate(); err != nil {
		return decoded{}, fmt.Errorf("%w: %w", ErrMalformedHash, err)
	}

	return decoded{params: p, salt: salt, key: key}, nil
}

func parseParams(raw string) (Params, error) {
	fields := strings.Split(raw, ",")
	if len(fields) != 3 {
		return Params{}, fmt.Errorf("%w: parameters %q", ErrMalformedHash, raw)
	}

	memory, err := parseField(fields[0], "m", 32)
	if err != nil {
		return Params{}, err
	}

	iterations, err := parseField(fields[1], "t", 32)
	if err != nil {
		return Params{}, err
	}

	lanes, err := parseField(fields[2], "p", 8)
	if err != nil {
		return Params{}, err
	}

	return Params{Memory: uint32(memory), Iterations: uint32(iterations), Parallelism: uint8(lanes)}, nil
}

func parseField(field, name string, bits int) (uint64, error) {
	value, found := strings.CutPrefix(field, name+"=")
	if !found {
		return 0, fmt.Errorf("%w: expected %s= in %q", ErrMalformedHash, name, field)
	}

	n, err := strconv.ParseUint(value, 10, bits)
	if err != nil || strconv.FormatUint(n, 10) != value {
		return 0, fmt.Errorf("%w: %s is not a plain number in %q", ErrMalformedHash, name, field)
	}

	return n, nil
}
