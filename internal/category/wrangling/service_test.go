package wrangling

import (
	"context"
	"testing"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/contentfilter"
	slursrule "fanfiction.moe/internal/contentfilter/rules/slurs"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	wranglingMocks struct {
		repo       *repository.MockWranglingRepository
		categories *repository.MockCategoryRepository
		characters *repository.MockCharacterRepository
		fanfics    *repository.MockFanficRepository
		authz      *authz.MockService
		audit      *repository.MockAuditLogRepository
		notify     *notification.MockService
	}
)

func newWranglingService(t *testing.T) (Service, *wranglingMocks) {
	t.Helper()

	m := &wranglingMocks{
		repo:       repository.NewMockWranglingRepository(t),
		categories: repository.NewMockCategoryRepository(t),
		characters: repository.NewMockCharacterRepository(t),
		fanfics:    repository.NewMockFanficRepository(t),
		authz:      authz.NewMockService(t),
		audit:      repository.NewMockAuditLogRepository(t),
		notify:     notification.NewMockService(t),
	}
	names := category.NewService(m.categories, contentfilter.New(slursrule.New()), block.NewMockService(t))

	return NewService(m.repo, m.categories, m.characters, m.fanfics, names, m.audit, m.authz, m.notify), m
}

func fandom(name, status string) *model.Category {
	return &model.Category{ID: uuid.New(), Kind: model.CategoryKindMedia, MediaType: new("anime"), Name: name, Status: status}
}

func TestWrangling_RefusesSomeoneWithoutThePermission(t *testing.T) {
	// given
	svc, m := newWranglingService(t)
	actor := uuid.New()
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(false)

	// when
	err := svc.ApproveCategory(context.Background(), actor, uuid.New())

	// then
	assert.ErrorIs(t, err, ErrForbidden)
}

func TestRejectCategory_RefilesTheStoriesAndTellsTheirAuthors(t *testing.T) {
	// given an unreviewed fandom with one story, and the fandom it should have been
	svc, m := newWranglingService(t)
	actor, author := uuid.New(), uuid.New()
	typo := fandom("Gosik", model.ReviewStatusUnreviewed)
	right := fandom("Gosick", model.ReviewStatusReviewed)
	story := model.StoryAuthor{FanficID: uuid.New(), AuthorID: author, Title: "A Library Tower"}
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	m.categories.EXPECT().GetByID(mock.Anything, typo.ID).Return(typo, nil)
	m.categories.EXPECT().GetByID(mock.Anything, right.ID).Return(right, nil)
	m.repo.EXPECT().RejectCategory(mock.Anything, spec.CategoryReject{SourceID: typo.ID, TargetID: right.ID}).Return([]model.StoryAuthor{story}, nil)
	m.audit.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)
	m.notify.EXPECT().NotifyMany(mock.Anything, []dto.NotifyParams{{
		RecipientID:   author,
		ActorID:       actor,
		Type:          dto.NotifStoryRefiled,
		ReferenceID:   story.FanficID,
		ReferenceType: "fanfic",
		Message:       "“A Library Tower” is now filed under Gosick instead of Gosik.",
	}}).Return()

	// when
	err := svc.RejectCategory(context.Background(), actor, typo.ID, right.ID)

	// then
	require.NoError(t, err)
}

func TestRejectCategory_LeavesAReviewedFandomAlone(t *testing.T) {
	// given
	svc, m := newWranglingService(t)
	actor := uuid.New()
	reviewed := fandom("Gosick", model.ReviewStatusReviewed)
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	m.categories.EXPECT().GetByID(mock.Anything, reviewed.ID).Return(reviewed, nil)

	// when
	err := svc.RejectCategory(context.Background(), actor, reviewed.ID, uuid.New())

	// then
	assert.ErrorIs(t, err, ErrAlreadyReviewed)
}

func TestRenameCategory_ReportsANameAlreadyTaken(t *testing.T) {
	// given
	svc, m := newWranglingService(t)
	actor := uuid.New()
	row := fandom("Gosik", model.ReviewStatusUnreviewed)
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	m.categories.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.categories.EXPECT().Rename(mock.Anything, spec.CategoryRename{ID: row.ID, Name: "Gosick"}).Return(daoerr.ErrConflict)

	// when
	err := svc.RenameCategory(context.Background(), actor, row.ID, "  Gosick ")

	// then
	assert.ErrorIs(t, err, category.ErrAlreadyExists)
}

func TestSetMediaType_RefusesAnUnknownMediaType(t *testing.T) {
	// given
	svc, m := newWranglingService(t)
	actor := uuid.New()
	row := fandom("Gosick", model.ReviewStatusUnreviewed)
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	m.categories.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.categories.EXPECT().GetMediaType(mock.Anything, "radio").Return(nil, nil)

	// when
	err := svc.SetMediaType(context.Background(), actor, row.ID, "radio")

	// then
	assert.ErrorIs(t, err, category.ErrUnknownMediaType)
}

func TestMergeCategory_NeedsTheWranglingPermission(t *testing.T) {
	// given
	svc, m := newWranglingService(t)
	actor := uuid.New()
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(false)

	// when
	err := svc.MergeCategory(context.Background(), actor, uuid.New(), uuid.New())

	// then
	assert.ErrorIs(t, err, ErrForbidden)
}

func TestMergeCategory_RefusesAUniverse(t *testing.T) {
	// given
	svc, m := newWranglingService(t)
	actor := uuid.New()
	source := uuid.New()
	target := uuid.New()
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{source, target}).Return([]model.Category{
		{ID: source, Kind: model.CategoryKindUniverse},
		{ID: target, Kind: model.CategoryKindMedia},
	}, nil)

	// when
	err := svc.MergeCategory(context.Background(), actor, source, target)

	// then
	assert.ErrorIs(t, err, ErrCannotMerge)
}

func TestMergeCategory_MergesAndAuditsIt(t *testing.T) {
	// given
	svc, m := newWranglingService(t)
	actor := uuid.New()
	source := uuid.New()
	target := uuid.New()
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{source, target}).Return([]model.Category{
		{ID: source, Kind: model.CategoryKindMedia},
		{ID: target, Kind: model.CategoryKindMedia},
	}, nil)
	m.repo.EXPECT().MergeCategory(mock.Anything, spec.CategoryMerge{SourceID: source, TargetID: target}).Return(nil)
	m.audit.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)

	// when
	err := svc.MergeCategory(context.Background(), actor, source, target)

	// then
	assert.NoError(t, err)
}

func TestWrangling_LeavesOriginalCharactersToTheirWriters(t *testing.T) {
	// given
	svc, m := newWranglingService(t)
	actor := uuid.New()
	oc := &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), Name: "Mira", IsOriginal: true, Status: model.ReviewStatusUnreviewed}}
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	m.characters.EXPECT().GetByID(mock.Anything, oc.ID).Return(oc, nil)

	// when
	err := svc.RejectCharacter(context.Background(), actor, oc.ID)

	// then
	assert.ErrorIs(t, err, ErrNotWranglable)
}

func TestRejectCharacter_RemovesItAndTellsTheAuthors(t *testing.T) {
	// given
	svc, m := newWranglingService(t)
	actor, author := uuid.New(), uuid.New()
	character := &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), Name: "Kazuya Kujo", Status: model.ReviewStatusUnreviewed}}
	story := model.StoryAuthor{FanficID: uuid.New(), AuthorID: author, Title: "The Grey Wolf"}
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	m.characters.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)
	m.repo.EXPECT().RejectCharacter(mock.Anything, character.ID).Return([]model.StoryAuthor{story}, nil)
	m.audit.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)
	m.notify.EXPECT().NotifyMany(mock.Anything, mock.MatchedBy(func(params []dto.NotifyParams) bool {
		return len(params) == 1 && params[0].RecipientID == author && params[0].Type == dto.NotifCharacterRemoved
	})).Return()

	// when
	err := svc.RejectCharacter(context.Background(), actor, character.ID)

	// then
	require.NoError(t, err)
}

func TestApproveFanMade_FilesAFanMadeCharacterOnTheRecord(t *testing.T) {
	// given a character the fans made up, added as if from the source
	svc, m := newWranglingService(t)
	actor := uuid.New()
	character := &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), Name: "Dracia Malfoy", Status: model.ReviewStatusUnreviewed}}
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	m.characters.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)
	m.characters.EXPECT().MarkFanMade(mock.Anything, character.ID).Return(true, nil)
	m.audit.EXPECT().Create(mock.Anything, mock.MatchedBy(func(entry audit.NewEntry) bool {
		return entry.Action == audit.ActionCharacterFanMade && entry.Details == "name=Dracia Malfoy"
	})).Return(nil)

	// when
	err := svc.ApproveFanMade(context.Background(), actor, character.ID)

	// then
	require.NoError(t, err)
}

func TestMakeOriginal_HandsTheCharacterToWhoeverAddedIt(t *testing.T) {
	// given a writer's own character filed as if from the source
	svc, m := newWranglingService(t)
	actor, writer := uuid.New(), uuid.New()
	character := &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), Name: "Mira Vale", Status: model.ReviewStatusUnreviewed}}
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	m.characters.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)
	m.characters.EXPECT().MakeOriginal(mock.Anything, character.ID).Return(&writer, nil)
	m.audit.EXPECT().Create(mock.Anything, mock.MatchedBy(func(entry audit.NewEntry) bool {
		return entry.Action == audit.ActionCharacterOriginal && entry.SubjectID == writer
	})).Return(nil)

	// when
	err := svc.MakeOriginal(context.Background(), actor, character.ID)

	// then
	require.NoError(t, err)
}

func TestMakeOriginal_RefusesACharacterNoMemberAdded(t *testing.T) {
	// given a character that came from a source's cast list, or whose writer left
	svc, m := newWranglingService(t)
	actor := uuid.New()
	character := &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), Name: "Victorique de Blois", Status: model.ReviewStatusReviewed}}
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	m.characters.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)
	m.characters.EXPECT().MakeOriginal(mock.Anything, character.ID).Return(nil, nil)

	// when
	err := svc.MakeOriginal(context.Background(), actor, character.ID)

	// then
	assert.ErrorIs(t, err, ErrNoCreator)
}

func TestMoveCharacter_RefusesAUniverseAsTheDestination(t *testing.T) {
	// given
	svc, m := newWranglingService(t)
	actor := uuid.New()
	character := &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), CategoryID: new(uuid.New()), Name: "Avril"}}
	universe := &model.Category{ID: uuid.New(), Kind: model.CategoryKindUniverse, Name: "Station Nine-Below"}
	m.authz.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	m.characters.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)
	m.categories.EXPECT().GetByID(mock.Anything, universe.ID).Return(universe, nil)

	// when
	err := svc.MoveCharacter(context.Background(), actor, character.ID, universe.ID)

	// then
	assert.ErrorIs(t, err, ErrBadTarget)
}
