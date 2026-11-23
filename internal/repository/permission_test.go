package repository

import (
	"context"
	"errors"
	"testing"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/valkey-io/valkey-go"
	valkeymock "github.com/valkey-io/valkey-go/mock"
	"go.uber.org/mock/gomock"
)

func newCachedPermissionRepo(t *testing.T) (PermissionRepository, *MockPermissionRepository, *MockRoleRepository, *valkeymock.Client) {
	t.Helper()

	client := valkeymock.NewClient(gomock.NewController(t))
	permissionDAO := NewMockPermissionRepository(t)
	roles := NewMockRoleRepository(t)

	return NewPermissionRepo(permissionDAO, roles, cache.NewManager(engines.NewValkeyWithClient(client))), permissionDAO, roles, client
}

func expectDel(t *testing.T, client *valkeymock.Client, keys ...cache.Key) *gomock.Call {
	t.Helper()

	command := []string{"DEL"}
	for _, key := range keys {
		command = append(command, key.String())
	}

	return client.EXPECT().
		Do(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, cmd valkey.Completed) valkey.ValkeyResult {
			assert.Equal(t, command, cmd.Commands())

			return valkeymock.Result(valkeymock.ValkeyInt64(1))
		}).
		Times(1)
}

func TestSetRolePermissions_ClearsTheRolePermissionsAndEveryCachedUserHoldingTheRole(t *testing.T) {
	// given two moderators
	repo, permissionDAO, roles, client := newCachedPermissionRepo(t)
	first, second := uuid.New(), uuid.New()
	permissionDAO.EXPECT().SetRolePermissions(mock.Anything, spec.RolePermissionsUpdate{RoleName: "moderator", Permissions: []string{"ban_user"}}).Return(nil)
	roles.EXPECT().GetUsersByRoles(mock.Anything, []role.Role{role.RoleModerator}).Return([]uuid.UUID{first, second}, nil)
	expectDel(t, client, cache.RolePermissions.Key(), cache.User.Key(first.String()), cache.User.Key(second.String()))

	// when
	err := repo.SetRolePermissions(context.Background(), spec.RolePermissionsUpdate{RoleName: "moderator", Permissions: []string{"ban_user"}})

	// then
	require.NoError(t, err)
}

func TestSetRolePermissions_DaoErrorSkipsInvalidation(t *testing.T) {
	// given
	repo, permissionDAO, _, client := newCachedPermissionRepo(t)
	permissionDAO.EXPECT().SetRolePermissions(mock.Anything, spec.RolePermissionsUpdate{RoleName: "moderator", Permissions: nil}).Return(errors.New("db down"))
	client.EXPECT().Do(gomock.Any(), gomock.Any()).Times(0)

	// when
	err := repo.SetRolePermissions(context.Background(), spec.RolePermissionsUpdate{RoleName: "moderator", Permissions: nil})

	// then
	require.Error(t, err)
}

func TestPermissionCacheKeys_DoNotCollide(t *testing.T) {
	// given
	userA := uuid.New()
	userB := uuid.New()

	// when
	keys := []cache.Key{
		cache.RolePermissions.Key(),
		cache.UserRole.Key(userA.String()),
		cache.UserRole.Key(userB.String()),
		cache.SiteInfo.Key(),
	}

	// then
	seen := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		_, dupe := seen[key.String()]
		assert.False(t, dupe, "cache key %q is not unique", key)
		seen[key.String()] = struct{}{}
	}
}

func TestGetRolePermissions_CachesDaoResult(t *testing.T) {
	// given
	repo, permissionDAO, _, client := newCachedPermissionRepo(t)
	permissionDAO.EXPECT().GetRolePermissions(mock.Anything).Return(map[string][]string{"moderator": {"ban_user"}}, nil)

	var commands [][]string
	client.EXPECT().
		Do(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, cmd valkey.Completed) valkey.ValkeyResult {
			commands = append(commands, cmd.Commands())

			if cmd.Commands()[0] == "GET" {
				return valkeymock.ErrorResult(valkey.Nil)
			}

			return valkeymock.Result(valkeymock.ValkeyString("OK"))
		}).
		Times(2)

	// when
	got, err := repo.GetRolePermissions(context.Background())

	// then
	require.NoError(t, err)
	assert.Equal(t, map[string][]string{"moderator": {"ban_user"}}, got)
	require.Len(t, commands, 2)
	assert.Equal(t, []string{"GET", cache.RolePermissions.Key().String()}, commands[0])
	assert.Equal(t, "SET", commands[1][0])
	assert.Equal(t, cache.RolePermissions.Key().String(), commands[1][1])
}
