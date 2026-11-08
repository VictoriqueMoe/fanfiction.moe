package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newUniverse(t *testing.T, w storyWorld, name string) uuid.UUID {
	t.Helper()

	id, err := w.repos.Category.CreateUniverse(context.Background(), spec.NewUniverse{OwnerID: w.author, Name: name})
	require.NoError(t, err)

	return id
}

func TestUniverseDAO_SavesDetailsAndShowsThemOnTheCategory(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	universe := newUniverse(t, w, "Lantern Isles")

	// when
	err := w.repos.Category.SaveUniverseDetails(ctx, spec.UniverseDetails{CategoryID: universe, Name: "The Lantern Isles", Tagline: "Lit from below", Overview: "Sea.", IsOpen: false})
	row, getErr := w.repos.Category.GetByID(ctx, universe)
	listed, total, listErr := w.repos.Category.ListUniverses(ctx, spec.UniversePage{Limit: 10})

	// then
	require.NoError(t, err)
	require.NoError(t, getErr)
	require.NoError(t, listErr)
	assert.Equal(t, "The Lantern Isles", row.Name)
	require.NotNil(t, row.Universe)
	assert.Equal(t, "Lit from below", row.Universe.Tagline)
	assert.False(t, row.Universe.IsOpen)
	assert.Equal(t, 1, total)
	require.Len(t, listed, 1)
	assert.Equal(t, "Lit from below", listed[0].Tagline)
}

func TestUniverseDAO_KeepsLorePagesNumberedThroughDeletesAndReorders(t *testing.T) {
	// given three pages
	w := newStoryWorld(t)
	ctx := context.Background()
	universe := newUniverse(t, w, "Lantern Isles")
	var pages []uuid.UUID
	for _, title := range []string{"Tides", "Lamps", "Ships"} {
		id, err := w.repos.Universe.CreateLorePage(ctx, spec.NewLorePage{CategoryID: universe, Title: title, Body: "<p>.</p>"})
		require.NoError(t, err)
		pages = append(pages, id)
	}

	// when the first goes and the other two swap
	removeErr := w.repos.Universe.RemoveLorePage(ctx, universe, pages[0])
	reorderErr := w.repos.Universe.ReorderLore(ctx, spec.LoreOrder{CategoryID: universe, PageIDs: []uuid.UUID{pages[2], pages[1]}})
	listed, listErr := w.repos.Universe.ListLorePages(ctx, universe)

	// then
	require.NoError(t, removeErr)
	require.NoError(t, reorderErr)
	require.NoError(t, listErr)
	require.Len(t, listed, 2)
	assert.Equal(t, "Ships", listed[0].Title)
	assert.Equal(t, 1, listed[0].Position)
	assert.Equal(t, "Lamps", listed[1].Title)
	assert.Equal(t, 2, listed[1].Position)
}

func TestUniverseDAO_ListsRelationshipsFromBothSides(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	require.NoError(t, w.repos.Character.ReplaceRelationships(ctx, spec.CharacterRelationships{
		CharacterID:   w.victorique,
		Relationships: []spec.CharacterRelationship{{RelatedID: w.grevil, Label: "sister of"}},
	}))

	// when
	victorique, err := w.repos.Character.GetByID(ctx, w.victorique)
	grevil, otherErr := w.repos.Character.GetByID(ctx, w.grevil)

	// then
	require.NoError(t, err)
	require.NoError(t, otherErr)
	require.Len(t, victorique.Relationships, 1)
	assert.Equal(t, "Grevil de Blois", victorique.Relationships[0].RelatedName)
	require.Len(t, grevil.Relationships, 1)
	assert.Equal(t, w.victorique, grevil.Relationships[0].CharacterID)
}

func TestCharacterDAO_GetByIDReturnsTheWholeCharacter(t *testing.T) {
	// given a universe character with a profile, aliases and an owner
	w := newStoryWorld(t)
	ctx := context.Background()
	universe, err := w.repos.Category.CreateUniverse(ctx, spec.NewUniverse{OwnerID: w.author, Name: "Saubure"})
	require.NoError(t, err)
	id, err := w.repos.Character.Create(ctx, spec.NewCharacter{CategoryID: universe, Name: "Mira", IsOriginal: true, OwnerID: &w.author, Status: "reviewed", CreatedBy: w.author})
	require.NoError(t, err)
	require.NoError(t, w.repos.Character.UpdateProfile(ctx, spec.CharacterProfile{ID: id, Description: "A keeper.", Backstory: "<p>Born at low tide.</p>", IsOpen: true}))
	require.NoError(t, w.repos.Character.SetImage(ctx, spec.CharacterImage{ID: id, ImageURL: "/uploads/mira.webp", ThumbnailURL: "/uploads/mira-small.webp"}))
	require.NoError(t, w.repos.Character.AddAlias(ctx, id, "Mirabel"))

	// when
	got, err := w.repos.Character.GetByID(ctx, id)

	// then
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Mira", got.Name)
	assert.Equal(t, "<p>Born at low tide.</p>", got.Backstory)
	assert.Equal(t, []string{"Mirabel"}, got.Aliases)
	assert.Equal(t, model.Image{URL: "/uploads/mira.webp", ThumbnailURL: "/uploads/mira-small.webp"}, got.Image)
	require.NotNil(t, got.Owner)
	assert.Equal(t, w.author, got.Owner.ID)
	require.NotNil(t, got.UniverseOwnerID)
	assert.Equal(t, w.author, *got.UniverseOwnerID)
	assert.Empty(t, got.Relationships)
}

func TestCharacterDAO_AFandomCharacterHasNoUniverseOwner(t *testing.T) {
	// given
	w := newStoryWorld(t)

	// when
	got, err := w.repos.Character.GetByID(context.Background(), w.victorique)

	// then
	require.NoError(t, err)
	assert.Nil(t, got.UniverseOwnerID)
}

func TestInspirationRepository_ReportsOnlyNewlyAddedLinks(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	story, first, second := w.story(t, "Sequel", nil), w.story(t, "First", nil), w.story(t, "Second", nil)
	_, err := w.repos.Inspiration.Replace(ctx, spec.FanficInspirations{FanficID: story, InspiredByIDs: []uuid.UUID{first}})
	require.NoError(t, err)

	// when the author swaps the first for the second
	added, replaceErr := w.repos.Inspiration.Replace(ctx, spec.FanficInspirations{FanficID: story, InspiredByIDs: []uuid.UUID{second}})
	links, listErr := w.repos.Inspiration.ListLinks(ctx, second)

	// then
	require.NoError(t, replaceErr)
	require.NoError(t, listErr)
	assert.Equal(t, []uuid.UUID{second}, added)
	require.Len(t, links, 1)
	assert.Equal(t, story, links[0].ID)
	assert.Equal(t, "to", links[0].Direction)
}

func TestCommentDAO_TakesCommentsOnACanonCharacterWithNoOwner(t *testing.T) {
	// given a canon character, which has no owner to notify
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos).ID
	target := spec.CommentTarget{Kind: spec.CommentKindCharacter, ID: w.kazuya}

	// when
	_, err := w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, UserID: reader, Body: "Best boy"})
	rows, total, listErr := w.repos.Comment.GetComments(ctx, spec.CommentQuery{Target: target, Limit: 10})

	// then
	require.NoError(t, err)
	require.NoError(t, listErr)
	assert.Equal(t, 1, total)
	require.Len(t, rows, 1)
}
