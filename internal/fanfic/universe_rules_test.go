package fanfic

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/subscription"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func closedUniverse(id, owner uuid.UUID) model.Category {
	return model.Category{ID: id, Kind: model.CategoryKindUniverse, Universe: &model.CategoryUniverse{Owner: model.UserSummary{ID: owner}, IsOpen: false}}
}

func TestCreateFanfic_RefusesAnotherWritersClosedUniverse(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	writer, owner, universeID := uuid.New(), uuid.New(), uuid.New()
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{universeID}).Return([]model.Category{closedUniverse(universeID, owner)}, nil)

	// when
	_, err := svc.CreateFanfic(context.Background(), writer, validCreate(universeID))

	// then
	assert.ErrorIs(t, err, ErrClosedUniverse)
}

func TestCreateFanfic_LetsTheOwnerWriteInTheirClosedUniverse(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	owner, universeID := uuid.New(), uuid.New()
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{universeID}).Return([]model.Category{closedUniverse(universeID, owner)}, nil)
	m.fanfics.EXPECT().CreateWithDetails(mock.Anything, mock.Anything).Return(uuid.New(), spec.FanficRelations{}, nil)
	m.inspire.EXPECT().Replace(mock.Anything, mock.Anything).Return(nil, nil)
	m.mention.EXPECT().NotifyAsync(mock.Anything, mock.Anything, owner, mock.Anything).Return()
	m.subscribe.EXPECT().StoryPosted(mock.Anything, mock.Anything, mock.Anything).Return()

	// when
	_, err := svc.CreateFanfic(context.Background(), owner, validCreate(universeID))

	// then
	require.NoError(t, err)
}

func TestCreateFanfic_RefusesAClosedOriginalCharacter(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	writer, creator, fandom, oc := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{fandom}).Return([]model.Category{{ID: fandom, Kind: model.CategoryKindMedia}}, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{oc}).Return([]model.CharacterSummary{
		{ID: oc, CategoryID: &fandom, IsOriginal: true, Owner: &model.UserSummary{ID: creator}, IsOpen: false},
	}, nil)
	req := validCreate(fandom)
	req.Characters = []dto.FanficCharacterChoice{{ID: oc}}

	// when
	_, err := svc.CreateFanfic(context.Background(), writer, req)

	// then
	assert.ErrorIs(t, err, ErrClosedCharacter)
}

func TestCreateFanfic_TellsUniverseFollowersAboutACharacterMadeWithTheStory(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	owner, universeID, made := uuid.New(), uuid.New(), uuid.New()
	universe := model.Category{ID: universeID, Name: "Lanterns", Kind: model.CategoryKindUniverse, Universe: &model.CategoryUniverse{Owner: model.UserSummary{ID: owner}, IsOpen: true}}
	character := spec.NewCharacter{CategoryID: &universeID, Name: "Avril", IsOriginal: true, OwnerID: &owner, Status: model.ReviewStatusReviewed, CreatedBy: owner}
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{universeID}).Return([]model.Category{universe}, nil)
	m.cast.EXPECT().CheckNew(mock.Anything, owner, &universe, dto.CreateCharacterRequest{Name: "Avril"}).Return(character, nil)
	m.fanfics.EXPECT().CreateWithDetails(mock.Anything, mock.Anything).Return(uuid.New(), spec.FanficRelations{
		CategoryIDs: []uuid.UUID{universeID},
		Characters:  []spec.FanficCharacterChoice{{CharacterID: made}},
	}, nil)
	m.subscribe.EXPECT().CharacterAdded(mock.Anything, subscription.UniverseRef{ID: universeID, OwnerID: owner, Name: "Lanterns"}, made, "Avril").Return()
	m.inspire.EXPECT().Replace(mock.Anything, mock.Anything).Return(nil, nil)
	m.mention.EXPECT().NotifyAsync(mock.Anything, mock.Anything, owner, mock.Anything).Return()
	m.subscribe.EXPECT().StoryPosted(mock.Anything, mock.Anything, mock.Anything).Return()
	req := validCreate(universeID)
	req.Characters = []dto.FanficCharacterChoice{{New: &dto.NewFanficCharacter{CreateCharacterRequest: dto.CreateCharacterRequest{Name: "Avril"}, CategoryID: &universeID}}}

	// when
	_, err := svc.CreateFanfic(context.Background(), owner, req)

	// then
	require.NoError(t, err)
}

func TestUpdateFanfic_KeepsAUniverseTheStoryWasAlreadyIn(t *testing.T) {
	// given the universe closed after the story was filed in it
	svc, m := newTestService(t)
	m.knowsEnglish()
	writer, owner, universeID := uuid.New(), uuid.New(), uuid.New()
	before := storyRow(writer, nil)
	before.Relations.Categories = []model.FanficCategory{{ID: universeID, Kind: model.CategoryKindUniverse}}
	m.fanfics.EXPECT().GetByID(mock.Anything, before.ID).Return(before, nil)
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{universeID}).Return([]model.Category{closedUniverse(universeID, owner)}, nil)
	m.fanfics.EXPECT().UpdateWithDetails(mock.Anything, mock.Anything).Return(false, spec.FanficRelations{}, nil)
	m.inspire.EXPECT().Replace(mock.Anything, mock.Anything).Return(nil, nil)
	m.subscribe.EXPECT().StoryChanged(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()

	// when
	err := svc.UpdateFanfic(context.Background(), before.ID, writer, dto.UpdateFanficRequest{
		Title:       "Edited",
		Language:    "en",
		CategoryIDs: []uuid.UUID{universeID},
	})

	// then
	require.NoError(t, err)
}

func TestCreateFanfic_TellsTheAuthorOfTheStoryThatInspiredIt(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	writer, fandom := uuid.New(), uuid.New()
	inspiring := storyRow(uuid.New(), func(r *model.FanficSummary) { r.Title = "The First Lamp" })
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{fandom}).Return([]model.Category{{ID: fandom, Kind: model.CategoryKindMedia}}, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, inspiring.ID).Return(inspiring, nil)
	created := uuid.New()
	m.fanfics.EXPECT().CreateWithDetails(mock.Anything, mock.Anything).Return(created, spec.FanficRelations{}, nil)
	m.inspire.EXPECT().Replace(mock.Anything, spec.FanficInspirations{FanficID: created, InspiredByIDs: []uuid.UUID{inspiring.ID}}).Return([]uuid.UUID{inspiring.ID}, nil)
	m.mention.EXPECT().NotifyAsync(mock.Anything, mock.Anything, writer, mock.Anything).Return()
	m.subscribe.EXPECT().StoryPosted(mock.Anything, subscription.StoryRef{ID: created, AuthorID: writer, Title: "The Grey Wolf"}, mock.Anything).Return()
	m.users.EXPECT().GetByID(mock.Anything, writer).Return(&model.User{ID: writer, Username: "lanternlight"}, nil)

	told := make(chan []dto.NotifyParams, 1)
	m.notify.EXPECT().NotifyMany(mock.Anything, mock.Anything).Run(func(_ context.Context, params []dto.NotifyParams) {
		told <- params
	}).Return()
	req := validCreate(fandom)
	req.InspiredByIDs = []uuid.UUID{inspiring.ID, inspiring.ID}

	// when
	_, err := svc.CreateFanfic(context.Background(), writer, req)

	// then
	require.NoError(t, err)

	sent := <-told
	require.Len(t, sent, 1)
	assert.Equal(t, inspiring.Author.ID, sent[0].RecipientID)
	assert.Equal(t, dto.NotifStoryInspired, sent[0].Type)
	assert.Equal(t, created, sent[0].ReferenceID)
}

func TestCreateFanfic_RefusesADraftAsAnInspiration(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	fandom := uuid.New()
	draft := storyRow(uuid.New(), func(r *model.FanficSummary) { r.Status = model.FanficStatusDraft })
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{fandom}).Return([]model.Category{{ID: fandom, Kind: model.CategoryKindMedia}}, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, draft.ID).Return(draft, nil)
	req := validCreate(fandom)
	req.InspiredByIDs = []uuid.UUID{draft.ID}

	// when
	_, err := svc.CreateFanfic(context.Background(), uuid.New(), req)

	// then
	assert.ErrorIs(t, err, ErrUnknownInspiration)
}
