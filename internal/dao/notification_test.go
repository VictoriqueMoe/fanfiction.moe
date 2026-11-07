package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNotificationDAO_ListByUserCanLeaveOutWhatIsRead(t *testing.T) {
	// given three notes, the oldest one read
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	reader, writer := daotest.CreateUser(t, repos), daotest.CreateUser(t, repos)
	ids := make([]int, 0, 3)
	for range 3 {
		created, err := repos.Notification.Create(ctx, spec.NewNotification{UserID: reader.ID, Type: dto.NotifFanficCommented, ReferenceID: uuid.New(), ReferenceType: "fanfic", ActorID: writer.ID})
		require.NoError(t, err)
		ids = append(ids, created.ID)
	}
	require.NoError(t, repos.Notification.MarkRead(ctx, spec.NotificationLookup{ID: ids[0], UserID: reader.ID}))

	// when
	unread, unreadTotal, err := repos.Notification.ListByUser(ctx, spec.NotificationListing{UserID: reader.ID, UnreadOnly: true, Limit: 10})
	require.NoError(t, err)
	all, allTotal, err := repos.Notification.ListByUser(ctx, spec.NotificationListing{UserID: reader.ID, Limit: 10})
	require.NoError(t, err)

	// then
	assert.Equal(t, 2, unreadTotal)
	require.Len(t, unread, 2)
	for _, note := range unread {
		assert.False(t, note.Read)
	}
	assert.Equal(t, 3, allTotal)
	assert.Len(t, all, 3)
}
