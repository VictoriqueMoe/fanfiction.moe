package auth

import (
	"errors"
	"testing"

	"fanfiction.moe/internal/auth/engine"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newNamedEngine(t *testing.T, name string) *engine.MockEngine {
	t.Helper()

	named := engine.NewMockEngine(t)
	named.EXPECT().Name().Return(name).Maybe()

	return named
}

func TestManager_Credential_ComesFromTheFirstEngineThatCarriesOne(t *testing.T) {
	// given
	c := newRequest(t)
	session := newNamedEngine(t, "session")
	bearer := newNamedEngine(t, "bearer")
	session.EXPECT().Token(c).Return("", nil)
	bearer.EXPECT().Token(c).Return("bearer-token", nil)
	manager := NewManager(NewFactory(session, bearer), NewMockDisconnector(t))

	// when
	got, err := manager.Credential(c)

	// then
	require.NoError(t, err)
	assert.Equal(t, engine.Credential{Engine: "bearer", Token: "bearer-token"}, got)
}

func TestManager_Credential_IsEmptyWhenNoEngineCarriesOne(t *testing.T) {
	// given
	c := newRequest(t)
	session := newNamedEngine(t, "session")
	session.EXPECT().Token(c).Return("", nil)
	manager := NewManager(NewFactory(session), NewMockDisconnector(t))

	// when
	got, err := manager.Credential(c)

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestManager_User_AsksTheEngineTheCredentialCameFrom(t *testing.T) {
	// given
	session := newNamedEngine(t, "session")
	bearer := newNamedEngine(t, "bearer")
	found := &model.User{ID: uuid.New()}
	bearer.EXPECT().User(mock.Anything, "bearer-token").Return(found, nil)
	manager := NewManager(NewFactory(session, bearer), NewMockDisconnector(t))

	// when
	got, err := manager.User(t.Context(), engine.Credential{Engine: "bearer", Token: "bearer-token"})

	// then
	require.NoError(t, err)
	assert.Same(t, found, got)
}

func TestManager_User_RefusesACredentialFromNoKnownEngine(t *testing.T) {
	// given
	manager := NewManager(NewFactory(newNamedEngine(t, "session")), NewMockDisconnector(t))

	// when
	got, err := manager.User(t.Context(), engine.Credential{Engine: "bearer", Token: "bearer-token"})

	// then
	require.ErrorIs(t, err, ErrNoEngine)
	assert.Nil(t, got)
}

func TestManager_Grant_IssuesWithTheFirstEngine(t *testing.T) {
	// given
	c := newRequest(t)
	session := newNamedEngine(t, "session")
	bearer := newNamedEngine(t, "bearer")
	grant := spec.LoginGrant{UserID: uuid.New(), Remember: true}
	session.EXPECT().Grant(c, grant).Return(nil)
	manager := NewManager(NewFactory(session, bearer), NewMockDisconnector(t))

	// when
	err := manager.Grant(c, grant)

	// then the strict bearer mock is never asked
	require.NoError(t, err)
}

func TestManager_Clear_ClearsEveryEngine(t *testing.T) {
	// given
	c := newRequest(t)
	session := newNamedEngine(t, "session")
	bearer := newNamedEngine(t, "bearer")
	session.EXPECT().Clear(c).Return(nil)
	bearer.EXPECT().Clear(c).Return(nil)
	manager := NewManager(NewFactory(session, bearer), NewMockDisconnector(t))

	// when
	err := manager.Clear(c)

	// then
	require.NoError(t, err)
}

func TestManager_RevokeAll_RevokesEveryEngineAndClosesTheSockets(t *testing.T) {
	// given
	userID := uuid.New()
	session := newNamedEngine(t, "session")
	bearer := newNamedEngine(t, "bearer")
	disconnector := NewMockDisconnector(t)
	session.EXPECT().RevokeAll(mock.Anything, userID).Return(nil)
	bearer.EXPECT().RevokeAll(mock.Anything, userID).Return(nil)
	disconnector.EXPECT().DisconnectUser(userID).Return(2)
	manager := NewManager(NewFactory(session, bearer), disconnector)

	// when
	err := manager.RevokeAll(t.Context(), userID)

	// then
	require.NoError(t, err)
}

func TestManager_RevokeAll_LeavesTheSocketsOpenWhenTheLoginsWereNotRevoked(t *testing.T) {
	// given
	userID := uuid.New()
	errDatabaseDown := errors.New("database down")
	session := newNamedEngine(t, "session")
	session.EXPECT().RevokeAll(mock.Anything, userID).Return(errDatabaseDown)
	manager := NewManager(NewFactory(session), NewMockDisconnector(t))

	// when
	err := manager.RevokeAll(t.Context(), userID)

	// then the strict disconnector sees no call
	require.ErrorIs(t, err, errDatabaseDown)
}

func TestManager_RevokeOthers_KeepsOnlyTheCurrentLoginOfItsOwnEngine(t *testing.T) {
	// given
	userID := uuid.New()
	session := newNamedEngine(t, "session")
	bearer := newNamedEngine(t, "bearer")
	disconnector := NewMockDisconnector(t)
	session.EXPECT().RevokeOthers(mock.Anything, userID, "current-token").Return(nil)
	bearer.EXPECT().RevokeOthers(mock.Anything, userID, "").Return(nil)
	disconnector.EXPECT().DisconnectUser(userID).Return(1)
	manager := NewManager(NewFactory(session, bearer), disconnector)

	// when
	err := manager.RevokeOthers(t.Context(), userID, engine.Credential{Engine: "session", Token: "current-token"})

	// then
	require.NoError(t, err)
}
