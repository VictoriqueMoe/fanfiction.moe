package password

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	wellFormed = "$argon2id$v=19$m=19456,t=2,p=1$c2FsdHNhbHRzYWx0c2FsdA$a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2U"
)

var (
	weaker = Params{Memory: 8 * 1024, Iterations: 1, Parallelism: 1, KeyLength: 32}
)

func TestHash_WritesAPHCStringWithTheCurrentParameters(t *testing.T) {
	// when
	encoded, err := Current().Hash(t.Context(), "correct horse battery staple")

	// then the algorithm, version, parameters, salt and key travel together
	require.NoError(t, err)
	assert.Regexp(t, `^\$argon2id\$v=19\$m=65536,t=3,p=1\$[A-Za-z0-9+/]{22}\$[A-Za-z0-9+/]{43}$`, encoded)
}

func TestHash_DrawsAFreshSaltEveryTime(t *testing.T) {
	// when
	first, firstErr := weaker.Hash(t.Context(), "same password")
	second, secondErr := weaker.Hash(t.Context(), "same password")

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	assert.NotEqual(t, strings.Split(first, "$")[4], strings.Split(second, "$")[4])
}

func TestHash_RefusesParametersArgon2CannotRun(t *testing.T) {
	tests := []struct {
		name   string
		params Params
	}{
		{name: "zero passes", params: Params{Memory: 8 * 1024, Iterations: 0, Parallelism: 1, KeyLength: 32}},
		{name: "zero lanes", params: Params{Memory: 8 * 1024, Iterations: 1, Parallelism: 0, KeyLength: 32}},
		{name: "less memory than the lanes need", params: Params{Memory: 7, Iterations: 1, Parallelism: 1, KeyLength: 32}},
		{name: "more memory than the budget", params: Params{Memory: maxMemoryKiB + 1, Iterations: 1, Parallelism: 1, KeyLength: 32}},
		{name: "a key too short to resist guessing", params: Params{Memory: 8 * 1024, Iterations: 1, Parallelism: 1, KeyLength: 8}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			encoded, err := tc.params.Hash(t.Context(), "pw")

			// then it is refused before argon2 can panic or run away
			require.ErrorIs(t, err, ErrInvalidParams)
			assert.Empty(t, encoded)
		})
	}
}

func TestVerify(t *testing.T) {
	encoded, err := Current().Hash(t.Context(), "correct horse battery staple")
	require.NoError(t, err)

	tests := []struct {
		name      string
		plaintext string
		want      bool
	}{
		{name: "the right password matches", plaintext: "correct horse battery staple", want: true},
		{name: "a wrong password does not", plaintext: "correct horse battery stapler", want: false},
		{name: "an empty password does not", plaintext: "", want: false},
		{name: "case matters", plaintext: "Correct horse battery staple", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got, err := Verify(t.Context(), encoded, tc.plaintext)

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestVerify_ReadsTheParametersStoredInTheHash(t *testing.T) {
	// given a hash written before the parameters were raised
	encoded, err := weaker.Hash(t.Context(), "old password")
	require.NoError(t, err)

	// when
	got, err := Verify(t.Context(), encoded, "old password")

	// then it still verifies with the settings it was made with
	require.NoError(t, err)
	assert.True(t, got)
}

func TestVerify_AWellFormedForeignHashIsAMismatch(t *testing.T) {
	// when
	got, err := Verify(t.Context(), wellFormed, "anything")

	// then
	require.NoError(t, err)
	assert.False(t, got)
}

func TestVerify_RefusesHashesItCannotRead(t *testing.T) {
	longSalt := base64.RawStdEncoding.EncodeToString(make([]byte, maxSalt+1))

	tests := []struct {
		name    string
		encoded string
	}{
		{name: "a bcrypt hash", encoded: "$2a$12$abcdefghijklmnopqrstuuuvwxyzABCDEFGHIJKLMNOPQRSTUVWXy"},
		{name: "argon2i rather than argon2id", encoded: strings.Replace(wellFormed, "argon2id", "argon2i", 1)},
		{name: "an older argon2 version", encoded: strings.Replace(wellFormed, "v=19", "v=16", 1)},
		{name: "missing parameters", encoded: strings.Replace(wellFormed, "m=19456,t=2,p=1$", "", 1)},
		{name: "unreadable parameters", encoded: strings.Replace(wellFormed, "m=19456", "m=lots", 1)},
		{name: "trailing text after the last parameter", encoded: strings.Replace(wellFormed, "p=1", "p=1junk", 1)},
		{name: "an extra parameter", encoded: strings.Replace(wellFormed, "p=1", "p=1,x=9", 1)},
		{name: "parameters in another order", encoded: strings.Replace(wellFormed, "m=19456,t=2", "t=2,m=19456", 1)},
		{name: "a space before a number", encoded: strings.Replace(wellFormed, "m=19456", "m= 19456", 1)},
		{name: "a leading zero", encoded: strings.Replace(wellFormed, "m=19456", "m=019456", 1)},
		{name: "a signed number", encoded: strings.Replace(wellFormed, "t=2", "t=+2", 1)},
		{name: "memory beyond what the server will spend", encoded: strings.Replace(wellFormed, "m=19456", "m=4194304", 1)},
		{name: "zero passes", encoded: strings.Replace(wellFormed, "t=2", "t=0", 1)},
		{name: "zero lanes", encoded: strings.Replace(wellFormed, "p=1", "p=0", 1)},
		{name: "a salt that is not base64", encoded: strings.Replace(wellFormed, "c2FsdHNhbHRzYWx0c2FsdA", "not*base64", 1)},
		{name: "a padded salt", encoded: strings.Replace(wellFormed, "c2FsdHNhbHRzYWx0c2FsdA", "c2FsdHNhbHRzYWx0c2FsdA==", 1)},
		{name: "a salt longer than any real one", encoded: strings.Replace(wellFormed, "c2FsdHNhbHRzYWx0c2FsdA", longSalt, 1)},
		{name: "a key too short to be real", encoded: strings.Replace(wellFormed, "a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2U", "a2V5", 1)},
		{name: "an encoded hash far longer than any real one", encoded: wellFormed + strings.Repeat("A", maxEncodedBytes)},
		{name: "an empty string", encoded: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got, err := Verify(t.Context(), tc.encoded, "anything")

			// then
			require.ErrorIs(t, err, ErrMalformedHash)
			assert.False(t, got)
		})
	}
}

func TestVerify_ManyAtOnceAllComplete(t *testing.T) {
	// given more simultaneous sign-ins than the memory budget holds at once
	heavy := Params{Memory: memoryBudgetKiB / 2, Iterations: 1, Parallelism: 1, KeyLength: 32}
	encoded, err := heavy.Hash(t.Context(), "crowd")
	require.NoError(t, err)
	results := make(chan bool, 6)

	// when
	for range cap(results) {
		go func() {
			matches, verifyErr := Verify(context.Background(), encoded, "crowd")
			results <- verifyErr == nil && matches
		}()
	}

	// then every one waits its turn and none is dropped
	for range cap(results) {
		assert.True(t, <-results)
	}
}

func TestVerify_ACancelledRequestStopsWaitingForMemory(t *testing.T) {
	// given every byte of the budget already in use
	require.NoError(t, budget.Acquire(context.Background(), memoryBudgetKiB))
	t.Cleanup(func() {
		budget.Release(memoryBudgetKiB)
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// when
	got, err := Verify(ctx, wellFormed, "pw")

	// then the request gives up instead of queueing behind work it no longer needs
	require.ErrorIs(t, err, context.Canceled)
	assert.False(t, got)
}

func TestNeedsRehash(t *testing.T) {
	current, err := Current().Hash(t.Context(), "pw")
	require.NoError(t, err)
	stale, err := weaker.Hash(t.Context(), "pw")
	require.NoError(t, err)

	tests := []struct {
		name    string
		encoded string
		want    bool
	}{
		{name: "a hash with the current parameters is kept", encoded: current, want: false},
		{name: "a hash with weaker parameters is upgraded", encoded: stale, want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got, err := Current().NeedsRehash(tc.encoded)

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestNeedsRehash_ReportsAnUnreadableHashAsAnError(t *testing.T) {
	// when
	got, err := Current().NeedsRehash("$2a$12$whatever")

	// then corrupt data is never mistaken for an old hash
	require.ErrorIs(t, err, ErrMalformedHash)
	assert.False(t, got)
}
