package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserRepository_RemovingAUniverseOwnerWithStoriesDeletesTheAccountAndRecordsIt(t *testing.T) {
	// given an owner whose universe holds two of their stories and a character
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	owner := daotest.CreateUser(t, repos)
	categoryID, err := repos.Category.CreateUniverse(ctx, spec.NewUniverse{OwnerID: owner.ID, Name: "The Saltmarsh"})
	require.NoError(t, err)
	heron := daotest.CreateCharacter(t, repos, categoryID, owner.ID, "Heron")
	for _, title := range []string{"Mudflats", "High Water"} {
		daotest.CreateFanfic(t, repos, daotest.PublishedFanfic(owner.ID, title, spec.FanficRelations{
			CategoryIDs: []uuid.UUID{categoryID},
			Characters:  []spec.FanficCharacterChoice{{CharacterID: heron}},
		}))
	}
	entry := audit.NewEntry{ActorID: owner.ID, Action: audit.ActionDeleteAccount, TargetType: audit.TargetUser, TargetID: owner.ID.String()}

	// when
	err = repos.User.RemoveAccount(ctx, spec.AccountDeletion{UserID: owner.ID, Audit: entry})

	// then the account and its universe are gone and the deletion is on record
	require.NoError(t, err)
	gone, err := repos.User.GetByID(ctx, owner.ID)
	require.NoError(t, err)
	assert.Nil(t, gone)
	universe, err := repos.Category.GetByID(ctx, categoryID)
	require.NoError(t, err)
	assert.Nil(t, universe)
	entries, _, err := repos.AuditLog.List(ctx, spec.AuditLogListing{Action: audit.ActionDeleteAccount, Page: bounds.NewPage(10, 0)})
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, owner.ID.String(), entries[0].TargetID)
}

func TestUniverseRepository_DeletingAUniverseKeepsOnlyWhatOtherWritersStillUse(t *testing.T) {
	// given an owner's universe with a story, lore, comments and two characters, one of them in another writer's story
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	owner := daotest.CreateUser(t, repos)
	guest := daotest.CreateUser(t, repos)
	categoryID, err := repos.Category.CreateUniverse(ctx, spec.NewUniverse{OwnerID: owner.ID, Name: "The Lantern Isles", Overview: "A sea of lights."})
	require.NoError(t, err)
	universe, err := repos.Category.GetByID(ctx, categoryID)
	require.NoError(t, err)

	keeper := daotest.CreateCharacter(t, repos, categoryID, owner.ID, "Ione the Keeper")
	ferryman := daotest.CreateCharacter(t, repos, categoryID, owner.ID, "Ferryman Oro")
	require.NoError(t, repos.Character.UpdateProfile(ctx, spec.CharacterProfile{ID: keeper, Name: "Ione the Keeper", Description: "Keeps the lights.", Backstory: "Born on the pier.", IsOpen: true}))
	require.NoError(t, repos.Character.AddAlias(ctx, keeper, "Ione"))
	require.NoError(t, repos.Character.AddRelationship(ctx, keeper, spec.CharacterRelationship{RelatedID: ferryman, Label: "rival"}))

	ownStory := daotest.CreateFanfic(t, repos, daotest.PublishedFanfic(owner.ID, "Low Tide", spec.FanficRelations{
		CategoryIDs: []uuid.UUID{categoryID},
		Characters:  []spec.FanficCharacterChoice{{CharacterID: keeper}, {CharacterID: ferryman}},
	}))
	guestStory := daotest.CreateFanfic(t, repos, daotest.PublishedFanfic(guest.ID, "A Visitor's Lantern", spec.FanficRelations{
		CategoryIDs: []uuid.UUID{categoryID},
		Characters:  []spec.FanficCharacterChoice{{CharacterID: keeper}},
	}))

	_, err = repos.LorePage.CreateLorePage(ctx, spec.NewLorePage{CategoryID: categoryID, Title: "Tides", Body: "<p>Twice a day.</p>"})
	require.NoError(t, err)
	_, err = repos.Comment.CreateComment(ctx, spec.NewComment{Target: spec.CommentTarget{Kind: spec.CommentKindUniverse, ID: categoryID}, UserID: guest.ID, Body: "Lovely world"})
	require.NoError(t, err)

	// when
	_, err = repos.Universe.DeleteUniverse(ctx, spec.UniverseDelete{CategoryID: categoryID, UniverseID: universe.Universe.ID, OwnerID: owner.ID})
	require.NoError(t, err)

	// then the universe is a name-only tombstone
	tombstone, err := repos.Category.GetByID(ctx, categoryID)
	require.NoError(t, err)
	require.NotNil(t, tombstone)
	assert.Equal(t, "The Lantern Isles", tombstone.Name)
	assert.True(t, tombstone.Universe.Deleted)
	assert.Empty(t, tombstone.Universe.Overview)

	// the owner's story is gone and the guest's story keeps the universe and its character
	gone, err := repos.Fanfic.GetByID(ctx, ownStory)
	require.NoError(t, err)
	assert.Nil(t, gone)
	kept, err := repos.Fanfic.GetByID(ctx, guestStory)
	require.NoError(t, err)
	require.NotNil(t, kept)
	require.Len(t, kept.Relations.Categories, 1)
	assert.Equal(t, categoryID, kept.Relations.Categories[0].ID)
	require.Len(t, kept.Relations.Characters, 1)
	assert.Equal(t, keeper, kept.Relations.Characters[0].ID)

	// the character the guest used is reduced to its name, and the one nobody else used is deleted
	named, err := repos.Character.GetByID(ctx, keeper)
	require.NoError(t, err)
	require.NotNil(t, named)
	assert.Equal(t, "Ione the Keeper", named.Name)
	assert.Empty(t, named.Description)
	assert.Empty(t, named.Backstory)
	assert.Empty(t, named.Aliases)
	assert.Empty(t, named.Relationships)
	deleted, err := repos.Character.GetByID(ctx, ferryman)
	require.NoError(t, err)
	assert.Nil(t, deleted)

	// its lore and comments are gone, and it no longer shows in the owner's universes
	pages, err := repos.LorePage.ListLorePages(ctx, categoryID)
	require.NoError(t, err)
	assert.Empty(t, pages)
	comments, total, err := repos.Comment.GetComments(ctx, spec.CommentQuery{Target: spec.CommentTarget{Kind: spec.CommentKindUniverse, ID: categoryID}, Limit: 10})
	require.NoError(t, err)
	assert.Empty(t, comments)
	assert.Zero(t, total)
	mine, err := repos.Category.ListUniversesByOwner(ctx, spec.UniversesOfOwner{OwnerID: owner.ID})
	require.NoError(t, err)
	assert.Empty(t, mine)
}
