package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func announcementTitles(rows []model.Announcement) []string {
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.Title)
	}

	return out
}

func TestAnnouncementDAO_ListsPinnedFirstThenNewestAndCountsThemAll(t *testing.T) {
	// given three announcements, the oldest one pinned
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	author := daotest.CreateUser(t, repos)
	var ids []uuid.UUID
	for _, title := range []string{"Oldest", "Middle", "Newest"} {
		id, err := repos.Announcement.Create(ctx, spec.NewAnnouncement{AuthorID: author.ID, Title: title, Body: "<p>words</p>"})
		require.NoError(t, err)
		_, err = repos.DB().ExecContext(ctx, `UPDATE announcements SET created_at = NOW() - make_interval(mins => $2) WHERE id = $1`, id, 10-len(ids))
		require.NoError(t, err)
		ids = append(ids, id)
	}
	require.NoError(t, repos.Announcement.SetPinned(ctx, spec.AnnouncementPin{ID: ids[0], Pinned: true}))

	// when
	first, firstTotal, firstErr := repos.Announcement.List(ctx, spec.AnnouncementPage{Limit: 2, Offset: 0})
	second, secondTotal, secondErr := repos.Announcement.List(ctx, spec.AnnouncementPage{Limit: 2, Offset: 2})
	latest, latestErr := repos.Announcement.Latest(ctx)

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	require.NoError(t, latestErr)
	assert.Equal(t, []string{"Oldest", "Newest"}, announcementTitles(first))
	assert.Equal(t, []string{"Middle"}, announcementTitles(second))
	assert.Equal(t, 3, firstTotal)
	assert.Equal(t, 3, secondTotal)
	assert.True(t, first[0].Pinned)
	require.NotNil(t, first[0].Author)
	assert.Equal(t, author.ID, first[0].Author.ID)
	assert.Equal(t, "Oldest", latest.Title, "a pinned announcement is the one shown as the latest")
}

func TestAnnouncementDAO_SavesAnEditAndCountsComments(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	author := daotest.CreateUser(t, repos)
	id, err := repos.Announcement.Create(ctx, spec.NewAnnouncement{AuthorID: author.ID, Title: "Doors open", Body: "<p>At nine.</p>"})
	require.NoError(t, err)
	_, err = repos.DB().ExecContext(ctx, `INSERT INTO announcement_comments (announcement_id, user_id, body) VALUES ($1, $2, 'Hooray')`, id, author.ID)
	require.NoError(t, err)

	// when
	updateErr := repos.Announcement.Update(ctx, spec.AnnouncementUpdate{ID: id, Title: "Doors open late", Body: "<p>At ten.</p>"})
	got, getErr := repos.Announcement.Get(ctx, id)

	// then
	require.NoError(t, updateErr)
	require.NoError(t, getErr)
	assert.Equal(t, "Doors open late", got.Title)
	assert.Equal(t, "<p>At ten.</p>", got.Body)
	assert.Equal(t, 1, got.CommentCount)
	assert.False(t, got.UpdatedAt.Before(got.CreatedAt))
}

func TestAnnouncementDAO_TellsAMissingAnnouncementApart(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	missing := uuid.New()

	// when
	_, getErr := repos.Announcement.Get(ctx, missing)
	_, latestErr := repos.Announcement.Latest(ctx)
	updateErr := repos.Announcement.Update(ctx, spec.AnnouncementUpdate{ID: missing, Title: "x", Body: "<p>x</p>"})
	pinErr := repos.Announcement.SetPinned(ctx, spec.AnnouncementPin{ID: missing, Pinned: true})
	deleteErr := repos.Announcement.Delete(ctx, missing)

	// then
	assert.ErrorIs(t, getErr, daoerr.ErrNotFound)
	assert.ErrorIs(t, latestErr, daoerr.ErrNotFound)
	assert.ErrorIs(t, updateErr, daoerr.ErrNotFound)
	assert.ErrorIs(t, pinErr, daoerr.ErrNotFound)
	assert.ErrorIs(t, deleteErr, daoerr.ErrNotFound)
}

func TestAnnouncementDAO_KeepsTheAnnouncementWhenItsAuthorIsDeleted(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	author := daotest.CreateUser(t, repos)
	id, err := repos.Announcement.Create(ctx, spec.NewAnnouncement{AuthorID: author.ID, Title: "Doors open", Body: "<p>At nine.</p>"})
	require.NoError(t, err)

	// when
	_, deleteErr := repos.DB().ExecContext(ctx, `DELETE FROM users WHERE id = $1`, author.ID)
	got, getErr := repos.Announcement.Get(ctx, id)

	// then
	require.NoError(t, deleteErr)
	require.NoError(t, getErr)
	assert.Nil(t, got.Author)
}
