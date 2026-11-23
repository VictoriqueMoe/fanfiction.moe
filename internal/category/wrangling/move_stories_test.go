package wrangling

import (
	"context"
	"testing"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func castMember(id, categoryID uuid.UUID) model.CharacterSummary {
	return model.CharacterSummary{ID: id, CategoryID: &categoryID, Name: "Hawkeye", Status: model.ReviewStatusReviewed}
}

func TestMoveStories_MovesTheChosenStoriesBringingOverEveryCharacterNotMatched(t *testing.T) {
	// given a writer's story in the game fandom, with one typed character matched and one left alone
	svc, m := newWranglingService(t)
	actor, author := uuid.New(), uuid.New()
	game := fandom("M*A*S*H", model.ReviewStatusReviewed)
	show := fandom("M*A*S*H", model.ReviewStatusReviewed)
	hawkeye, klinger, official := uuid.New(), uuid.New(), uuid.New()
	story := model.StoryAuthor{FanficID: uuid.New(), AuthorID: author, Title: "Swamp Tales"}
	selection := spec.StorySelection{CategoryID: game.ID, FanficIDs: []uuid.UUID{story.FanficID}}
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	m.categories.EXPECT().GetByID(mock.Anything, game.ID).Return(game, nil)
	m.categories.EXPECT().GetByID(mock.Anything, show.ID).Return(show, nil)
	m.fanfics.EXPECT().ListWranglingStoryIDs(mock.Anything, selection).Return([]uuid.UUID{story.FanficID}, nil)
	m.fanfics.EXPECT().ListCharactersOfStories(mock.Anything, spec.StoryCharacters{CategoryID: game.ID, FanficIDs: []uuid.UUID{story.FanficID}}).
		Return([]model.StoryCharacter{{ID: hawkeye, Name: "Hawkeye"}, {ID: klinger, Name: "Klinger"}}, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{official}).Return([]model.CharacterSummary{castMember(official, show.ID)}, nil)
	m.repo.EXPECT().MoveStories(mock.Anything, spec.StoryMove{
		ActorID:    actor,
		SourceID:   game.ID,
		TargetID:   show.ID,
		FanficIDs:  []uuid.UUID{story.FanficID},
		Characters: []spec.CharacterChoice{{SourceID: hawkeye, TargetID: official}, {SourceID: klinger}},
	}).Return([]model.StoryAuthor{story}, nil)
	m.audit.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)
	m.notify.EXPECT().NotifyMany(mock.Anything, []dto.NotifyParams{{
		RecipientID:   author,
		ActorID:       actor,
		Type:          dto.NotifStoryRefiled,
		ReferenceID:   story.FanficID,
		ReferenceType: "fanfic",
		Message:       "“Swamp Tales” is now filed under M*A*S*H instead of M*A*S*H.",
	}}).Return()

	// when
	moved, err := svc.MoveStories(context.Background(), actor, selection, show.ID, []spec.CharacterChoice{{SourceID: hawkeye, TargetID: official}})

	// then
	require.NoError(t, err)
	assert.Equal(t, 1, moved)
}

func TestMoveStories_RefusesAMatchFromAnotherFandom(t *testing.T) {
	// given a match that belongs to neither fandom
	svc, m := newWranglingService(t)
	actor := uuid.New()
	game := fandom("M*A*S*H", model.ReviewStatusReviewed)
	show := fandom("M*A*S*H", model.ReviewStatusReviewed)
	hawkeye, elsewhere, storyID := uuid.New(), uuid.New(), uuid.New()
	selection := spec.StorySelection{CategoryID: game.ID, FanficIDs: []uuid.UUID{storyID}}
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	m.categories.EXPECT().GetByID(mock.Anything, game.ID).Return(game, nil)
	m.categories.EXPECT().GetByID(mock.Anything, show.ID).Return(show, nil)
	m.fanfics.EXPECT().ListWranglingStoryIDs(mock.Anything, selection).Return([]uuid.UUID{storyID}, nil)
	m.fanfics.EXPECT().ListCharactersOfStories(mock.Anything, mock.Anything).Return([]model.StoryCharacter{{ID: hawkeye, Name: "Hawkeye"}}, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{elsewhere}).Return([]model.CharacterSummary{castMember(elsewhere, uuid.New())}, nil)

	// when
	moved, err := svc.MoveStories(context.Background(), actor, selection, show.ID, []spec.CharacterChoice{{SourceID: hawkeye, TargetID: elsewhere}})

	// then the strict repository mock sees no move
	require.ErrorIs(t, err, ErrBadCharacter)
	assert.Zero(t, moved)
}

func TestMoveStories_Refuses(t *testing.T) {
	game := fandom("M*A*S*H", model.ReviewStatusReviewed)
	universe := &model.Category{ID: uuid.New(), Kind: model.CategoryKindUniverse, Name: "My world"}

	tests := []struct {
		name    string
		target  *model.Category
		stories []uuid.UUID
		wantErr error
	}{
		{name: "the same fandom", target: game, wantErr: ErrBadTarget},
		{name: "a universe", target: universe, wantErr: ErrBadTarget},
		{name: "no stories chosen", target: fandom("M*A*S*H", model.ReviewStatusReviewed), stories: []uuid.UUID{}, wantErr: ErrNoStories},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newWranglingService(t)
			actor := uuid.New()
			selection := spec.StorySelection{CategoryID: game.ID}
			m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
			m.categories.EXPECT().GetByID(mock.Anything, game.ID).Return(game, nil)
			if tc.target != game {
				m.categories.EXPECT().GetByID(mock.Anything, tc.target.ID).Return(tc.target, nil)
			}
			if tc.stories != nil {
				m.fanfics.EXPECT().ListWranglingStoryIDs(mock.Anything, selection).Return(tc.stories, nil)
			}

			// when
			moved, err := svc.MoveStories(context.Background(), actor, selection, tc.target.ID, nil)

			// then
			require.ErrorIs(t, err, tc.wantErr)
			assert.Zero(t, moved)
		})
	}
}

func TestListStoryCharacters_RanksEachCharactersLikelyMatchesInTheDestination(t *testing.T) {
	// given
	svc, m := newWranglingService(t)
	actor := uuid.New()
	game := fandom("M*A*S*H", model.ReviewStatusReviewed)
	showID, storyID, hawkeye, klinger, official := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	selection := spec.StorySelection{CategoryID: game.ID, FanficIDs: []uuid.UUID{storyID}}
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	m.categories.EXPECT().GetByID(mock.Anything, game.ID).Return(game, nil)
	m.fanfics.EXPECT().ListWranglingStoryIDs(mock.Anything, selection).Return([]uuid.UUID{storyID}, nil)
	m.fanfics.EXPECT().ListCharactersOfStories(mock.Anything, spec.StoryCharacters{CategoryID: game.ID, FanficIDs: []uuid.UUID{storyID}}).
		Return([]model.StoryCharacter{{ID: hawkeye, Name: "Hawkeye"}, {ID: klinger, Name: "Klinger"}}, nil)
	m.characters.EXPECT().ListLikelyMatches(mock.Anything, spec.LikelyMatches{CharacterIDs: []uuid.UUID{hawkeye, klinger}, CategoryID: showID}).
		Return(map[uuid.UUID][]uuid.UUID{hawkeye: {official}}, nil)

	// when
	got, err := svc.ListStoryCharacters(context.Background(), actor, selection, showID)

	// then
	require.NoError(t, err)
	assert.Equal(t, 1, got.Stories)
	require.Len(t, got.Characters, 2)
	assert.Equal(t, []uuid.UUID{official}, got.Characters[0].Likely)
	assert.Equal(t, []uuid.UUID{}, got.Characters[1].Likely)
}

func TestListStories_RefusesAUniverse(t *testing.T) {
	// given
	svc, m := newWranglingService(t)
	actor := uuid.New()
	universe := &model.Category{ID: uuid.New(), Kind: model.CategoryKindUniverse, Name: "My world"}
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	m.categories.EXPECT().GetByID(mock.Anything, universe.ID).Return(universe, nil)

	// when
	got, err := svc.ListStories(context.Background(), actor, spec.WranglingStoryQuery{CategoryID: universe.ID, Limit: 20})

	// then
	require.ErrorIs(t, err, ErrNotWranglable)
	assert.Nil(t, got)
}
