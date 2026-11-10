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

func suggestionBodies(rows []model.Suggestion) []string {
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.Body)
	}

	return out
}

func TestSuggestionDAO_ListsNewestFirstInsideEachStatus(t *testing.T) {
	// given three suggestions, the oldest one marked done and the middle one archived
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	author := daotest.CreateUser(t, repos)
	admin := daotest.CreateUser(t, repos)
	var ids []uuid.UUID
	for _, body := range []string{"Oldest", "Middle", "Newest"} {
		id, err := repos.Suggestion.Create(ctx, spec.NewSuggestion{AuthorID: author.ID, Body: body})
		require.NoError(t, err)
		_, err = repos.DB().ExecContext(ctx, `UPDATE suggestions SET created_at = NOW() - make_interval(mins => $2) WHERE id = $1`, id, 10-len(ids))
		require.NoError(t, err)
		ids = append(ids, id)
	}
	require.NoError(t, repos.Suggestion.SetStatus(ctx, spec.SuggestionStatusChange{ID: ids[0], Status: model.SuggestionDone, ResolvedBy: admin.ID}))
	require.NoError(t, repos.Suggestion.SetStatus(ctx, spec.SuggestionStatusChange{ID: ids[1], Status: model.SuggestionArchived, ResolvedBy: admin.ID}))

	tests := []struct {
		name   string
		status string
		want   []string
	}{
		{name: "open", status: model.SuggestionOpen, want: []string{"Newest"}},
		{name: "done", status: model.SuggestionDone, want: []string{"Oldest"}},
		{name: "archived", status: model.SuggestionArchived, want: []string{"Middle"}},
		{name: "all", want: []string{"Newest", "Middle", "Oldest"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got, total, err := repos.Suggestion.List(ctx, spec.SuggestionPage{Status: tc.status, Limit: 20})

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.want, suggestionBodies(got))
			assert.Equal(t, len(tc.want), total)
		})
	}
}

func TestSuggestionDAO_PagesAndCountsThemAll(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	author := daotest.CreateUser(t, repos)
	for _, body := range []string{"One", "Two", "Three"} {
		_, err := repos.Suggestion.Create(ctx, spec.NewSuggestion{AuthorID: author.ID, Body: body})
		require.NoError(t, err)
	}

	// when
	got, total, err := repos.Suggestion.List(ctx, spec.SuggestionPage{Limit: 2, Offset: 2})

	// then
	require.NoError(t, err)
	assert.Len(t, got, 1)
	assert.Equal(t, 3, total)
}

func TestSuggestionDAO_GetsItWithItsAuthorAndWhenItWasDealtWith(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	author := daotest.CreateUser(t, repos)
	admin := daotest.CreateUser(t, repos)
	id, err := repos.Suggestion.Create(ctx, spec.NewSuggestion{AuthorID: author.ID, Body: "A dark theme"})
	require.NoError(t, err)

	// when
	before, beforeErr := repos.Suggestion.Get(ctx, id)
	setErr := repos.Suggestion.SetStatus(ctx, spec.SuggestionStatusChange{ID: id, Status: model.SuggestionDone, ResolvedBy: admin.ID})
	after, afterErr := repos.Suggestion.Get(ctx, id)

	// then
	require.NoError(t, beforeErr)
	require.NoError(t, setErr)
	require.NoError(t, afterErr)
	assert.Equal(t, author.ID, before.Author.ID)
	assert.Equal(t, author.Username, before.Author.Username)
	assert.Equal(t, model.SuggestionOpen, before.Status)
	assert.Nil(t, before.ResolvedAt)
	assert.Equal(t, model.SuggestionDone, after.Status)
	assert.NotNil(t, after.ResolvedAt)
}

func TestSuggestionDAO_SavesAnEditAndCountsItsComments(t *testing.T) {
	// given a suggestion with one comment on it
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	author := daotest.CreateUser(t, repos)
	id, err := repos.Suggestion.Create(ctx, spec.NewSuggestion{AuthorID: author.ID, Body: "A dark theme"})
	require.NoError(t, err)
	_, err = repos.DB().ExecContext(ctx, `INSERT INTO suggestion_comments (suggestion_id, user_id, body) VALUES ($1, $2, 'Seconded')`, id, author.ID)
	require.NoError(t, err)

	// when
	updateErr := repos.Suggestion.Update(ctx, spec.SuggestionEdit{ID: id, Body: "A dark theme, and a sepia one"})
	got, getErr := repos.Suggestion.Get(ctx, id)
	listed, _, listErr := repos.Suggestion.List(ctx, spec.SuggestionPage{Limit: 20})

	// then
	require.NoError(t, updateErr)
	require.NoError(t, getErr)
	require.NoError(t, listErr)
	assert.Equal(t, "A dark theme, and a sepia one", got.Body)
	assert.NotNil(t, got.EditedAt)
	assert.Equal(t, 1, got.CommentCount)
	require.Len(t, listed, 1)
	assert.Equal(t, 1, listed[0].CommentCount)
}

func TestSuggestionDAO_TellsAMissingSuggestionApart(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	admin := daotest.CreateUser(t, repos)
	missing := uuid.New()

	// when
	_, getErr := repos.Suggestion.Get(ctx, missing)
	setErr := repos.Suggestion.SetStatus(ctx, spec.SuggestionStatusChange{ID: missing, Status: model.SuggestionDone, ResolvedBy: admin.ID})

	// then
	assert.ErrorIs(t, getErr, daoerr.ErrNotFound)
	assert.ErrorIs(t, setErr, daoerr.ErrNotFound)
}

func TestSuggestionDAO_GoesWithItsAuthorsAccount(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	author := daotest.CreateUser(t, repos)
	id, err := repos.Suggestion.Create(ctx, spec.NewSuggestion{AuthorID: author.ID, Body: "A dark theme"})
	require.NoError(t, err)

	// when
	_, deleteErr := repos.DB().ExecContext(ctx, `DELETE FROM users WHERE id = $1`, author.ID)
	_, getErr := repos.Suggestion.Get(ctx, id)

	// then
	require.NoError(t, deleteErr)
	assert.ErrorIs(t, getErr, daoerr.ErrNotFound)
}
