package model

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestUser_ToPublicResponse_KeepsStaffNotesOut(t *testing.T) {
	// given
	banned := "2026-11-01T00:00:00Z"
	locked := "2026-11-02T00:00:00Z"
	user := &User{ID: uuid.New(), Username: "alice", BannedAt: &banned, BanReason: "spam", LockedAt: &locked, LockReason: "chargeback"}

	// when
	got := user.ToPublicResponse()

	// then
	assert.True(t, got.Banned)
	assert.Empty(t, got.BanReason)
	assert.False(t, got.Locked)
	assert.Empty(t, got.LockReason)
}

func TestUser_ToProfileResponse_ShowsEmailOnlyWhenPublicOrOwn(t *testing.T) {
	// given
	user := &User{ID: uuid.New(), Username: "alice", Email: "a@x.com"}
	stats := &UserStats{}

	// when
	other := user.ToProfileResponse(stats, false)
	own := user.ToProfileResponse(stats, true)

	// then
	assert.Empty(t, other.Email)
	assert.Nil(t, other.Private)
	assert.Equal(t, "a@x.com", own.Email)
	assert.NotNil(t, own.Private)
}
