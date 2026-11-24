package universe

import (
	"context"
	"strings"
	"testing"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/contentfilter"
	slursrule "fanfiction.moe/internal/contentfilter/rules/slurs"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/subscription"
	"fanfiction.moe/internal/upload"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	testMocks struct {
		repo       *repository.MockLorePageRepository
		categories *repository.MockCategoryRepository
		universes  *repository.MockUniverseRepository
		audit      *repository.MockAuditLogRepository
		comments   *comment.MockService
		subscribe  *subscription.MockService
		uploads    *upload.MockService
		blocks     *block.MockService
		settings   *settings.MockService
	}
)

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		repo:       repository.NewMockLorePageRepository(t),
		categories: repository.NewMockCategoryRepository(t),
		universes:  repository.NewMockUniverseRepository(t),
		audit:      repository.NewMockAuditLogRepository(t),
		comments:   comment.NewMockService(t),
		subscribe:  subscription.NewMockService(t),
		uploads:    upload.NewMockService(t),
		blocks:     block.NewMockService(t),
		settings:   settings.NewMockService(t),
	}
	names := category.NewService(m.categories, contentfilter.New(slursrule.New()), m.blocks)

	return NewService(m.repo, m.categories, m.universes, m.audit, names, m.comments, m.subscribe, m.uploads, m.blocks, m.settings).(*service), m
}

func TestList_CountsEachUniversesStoriesForTheReader(t *testing.T) {
	// given a reader who blocked one author
	svc, m := newTestService(t)
	reader := spec.Reader{ID: uuid.New(), HidesMature: true, Languages: []string{"de"}}
	blocked := []uuid.UUID{uuid.New()}
	m.blocks.EXPECT().GetBlockedIDs(mock.Anything, reader.ID).Return(blocked, nil)
	m.categories.EXPECT().ListUniverses(mock.Anything, spec.UniversePage{Reader: reader, ExcludeUserIDs: blocked, Search: "isle", Limit: 20}).
		Return([]model.UniverseSummary{{ID: uuid.New(), Name: "Lantern Isles", StoryCount: 2, HiddenCount: 3}}, 1, nil)

	// when
	got, err := svc.List(context.Background(), nil, reader, "isle", bounds.NewPage(20, 0))

	// then
	require.NoError(t, err)
	require.Len(t, got.Universes, 1)
	assert.Equal(t, 2, got.Universes[0].StoryCount)
	assert.Equal(t, 3, got.Universes[0].HiddenCount)
}

func universeRow(owner uuid.UUID) *model.Category {
	return &model.Category{ID: uuid.New(), Kind: model.CategoryKindUniverse, Universe: &model.CategoryUniverse{Owner: model.UserSummary{ID: owner}}, Name: "Lantern Isles"}
}

func TestCreate_SavesATidiedUniverseAndHandsItBack(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner, id := uuid.New(), uuid.New()
	m.categories.EXPECT().CreateUniverse(mock.Anything, spec.NewUniverse{OwnerID: owner, Name: "Lantern Isles", Overview: "A sea of lights."}).Return(id, nil)
	m.categories.EXPECT().GetByID(mock.Anything, id).Return(&model.Category{ID: id, Kind: model.CategoryKindUniverse, Name: "Lantern Isles"}, nil)

	// when
	got, err := svc.Create(context.Background(), owner, dto.CreateUniverseRequest{Name: "  Lantern   Isles ", Overview: " A sea of lights.\n"})

	// then
	require.NoError(t, err)
	assert.Equal(t, id, got.ID)
	assert.Equal(t, "Lantern Isles", got.Name)
}

func TestCreate_RefusesAnOverviewThatIsTooLong(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	_, err := svc.Create(context.Background(), uuid.New(), dto.CreateUniverseRequest{Name: "Lantern Isles", Overview: strings.Repeat("a", maxOverviewRunes+1)})

	// then
	assert.ErrorIs(t, err, ErrOverviewTooLong)
}

func TestCreate_RefusesABlankName(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	_, err := svc.Create(context.Background(), uuid.New(), dto.CreateUniverseRequest{Name: "   "})

	// then
	assert.ErrorIs(t, err, category.ErrEmptyName)
}

func TestDelete_WipesTheUniverseAndItsFilesAndRecordsIt(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	row := universeRow(owner)
	row.Universe.ID = uuid.New()
	m.categories.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.universes.EXPECT().DeleteUniverse(mock.Anything, spec.UniverseDelete{CategoryID: row.ID, UniverseID: row.Universe.ID, OwnerID: owner}).Return([]string{"covers/a.webp", "comments/b.png"}, nil)
	m.audit.EXPECT().Create(mock.Anything, mock.MatchedBy(func(entry audit.NewEntry) bool {
		return entry.Action == audit.ActionUniverseDelete && entry.TargetID == row.ID.String() && entry.ActorID == owner
	})).Return(nil)
	m.uploads.EXPECT().Delete([]string{"covers/a.webp", "comments/b.png"}).Return()

	// when
	err := svc.Delete(context.Background(), row.ID, owner)

	// then
	require.NoError(t, err)
}

func TestDelete_RefusesSomeoneOtherThanTheOwner(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := universeRow(uuid.New())
	m.categories.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	err := svc.Delete(context.Background(), row.ID, uuid.New())

	// then nothing is deleted, which the strict mocks enforce
	require.ErrorIs(t, err, ErrNotOwner)
}

func TestDelete_AnAlreadyDeletedUniverseIsGone(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	row := universeRow(owner)
	row.Universe.Deleted = true
	m.categories.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	err := svc.Delete(context.Background(), row.ID, owner)

	// then
	require.ErrorIs(t, err, ErrNotFound)
}

func TestUpdateDetails_SaysAUniverseNeedsAName(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	err := svc.UpdateDetails(context.Background(), uuid.New(), uuid.New(), dto.UniverseUpdateRequest{Name: "   "})

	// then
	assert.ErrorIs(t, err, ErrEmptyName)
}

func TestListMine_ListsTheOwnersUniversesForThePicker(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner, id := uuid.New(), uuid.New()
	m.categories.EXPECT().ListUniversesByOwner(mock.Anything, spec.UniversesOfOwner{OwnerID: owner}).Return([]model.FanficCategory{{ID: id, Name: "Lantern Isles", Kind: model.CategoryKindUniverse}}, nil)

	// when
	got, err := svc.ListMine(context.Background(), owner)

	// then
	require.NoError(t, err)
	assert.Equal(t, []dto.FanficCategory{{ID: id, Name: "Lantern Isles", Kind: model.CategoryKindUniverse}}, got)
}

func TestGetLorePage_ShowsThePagesEitherSideWithoutListingTheUniverse(t *testing.T) {
	// given a page whose neighbours came back with it
	svc, m := newTestService(t)
	pageID, previous, next := uuid.New(), uuid.New(), uuid.New()
	m.repo.EXPECT().GetLorePage(mock.Anything, pageID).Return(&model.LorePage{
		ID:       pageID,
		Title:    "Lamps",
		Position: 2,
		Previous: &model.LorePageSummary{ID: previous, Title: "Tides", Position: 1},
		Next:     &model.LorePageSummary{ID: next, Title: "Ships", Position: 3},
	}, nil)

	// when
	got, err := svc.GetLorePage(context.Background(), pageID)

	// then
	require.NoError(t, err)
	require.NotNil(t, got.Previous)
	require.NotNil(t, got.Next)
	assert.Equal(t, previous, got.Previous.ID)
	assert.Equal(t, "Tides", got.Previous.Title)
	assert.Equal(t, next, got.Next.ID)
	assert.Equal(t, 3, got.Next.Position)
}

func TestUpdateDetails_RefusesSomeoneOtherThanTheOwner(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := universeRow(uuid.New())
	m.categories.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	err := svc.UpdateDetails(context.Background(), row.ID, uuid.New(), dto.UniverseUpdateRequest{Name: "Mine now"})

	// then
	assert.ErrorIs(t, err, ErrNotOwner)
}

func TestUpdateDetails_SavesTidiedDetails(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	row := universeRow(owner)
	m.categories.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.categories.EXPECT().SaveUniverseDetails(mock.Anything, spec.UniverseDetails{
		CategoryID: row.ID,
		Name:       "Lantern Isles",
		Tagline:    "Islands lit from below.",
		Overview:   "A sea of lights.",
		IsOpen:     false,
	}).Return(nil)

	// when
	err := svc.UpdateDetails(context.Background(), row.ID, owner, dto.UniverseUpdateRequest{
		Name:     "  Lantern   Isles ",
		Tagline:  " Islands lit from below. ",
		Overview: "A sea of lights.\n",
	})

	// then
	require.NoError(t, err)
}

func TestCreateLorePage_StripsScriptsFromTheBody(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	row := universeRow(owner)
	m.categories.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.repo.EXPECT().ListLorePages(mock.Anything, row.ID).Return(nil, nil)
	pageID := uuid.New()
	m.repo.EXPECT().CreateLorePage(mock.Anything, spec.NewLorePage{CategoryID: row.ID, Title: "Tides", Body: "<p>Twice a day.</p>"}).Return(pageID, nil)
	m.subscribe.EXPECT().LorePageAdded(mock.Anything, subscription.UniverseRef{ID: row.ID, OwnerID: owner, Name: "Lantern Isles"}, pageID, "Tides").Return()

	// when
	_, err := svc.CreateLorePage(context.Background(), row.ID, owner, dto.LorePageRequest{
		Title: " Tides ",
		Body:  `<p>Twice a day.</p><script>alert(1)</script>`,
	})

	// then the page is saved clean and the universe's followers are told
	require.NoError(t, err)
}

func TestReorderLore_NeedsEveryPageOnce(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	row := universeRow(owner)
	first, second := uuid.New(), uuid.New()
	m.categories.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.repo.EXPECT().ListLorePages(mock.Anything, row.ID).Return([]model.LorePageSummary{{ID: first}, {ID: second}}, nil)

	// when
	err := svc.ReorderLore(context.Background(), row.ID, owner, []uuid.UUID{second, second})

	// then
	assert.ErrorIs(t, err, ErrOrderMismatch)
}

func TestCreateComment_RefusesAMissingLorePage(t *testing.T) {
	// given
	svc, m := newTestService(t)
	pageID := uuid.New()
	m.repo.EXPECT().GetLorePage(mock.Anything, pageID).Return(nil, ErrLorePageNotFound)

	// when
	_, err := svc.CreateComment(context.Background(), spec.CommentTarget{Kind: spec.CommentKindLorePage, ID: pageID}, uuid.New(), dto.CreateCommentRequest{Body: "Lovely"}, nil)

	// then
	assert.ErrorIs(t, err, ErrLorePageNotFound)
}

func TestUploadCover_SwapsInTheUniversesNewCoverAndDeletesTheOldOne(t *testing.T) {
	// given a universe that already has a cover
	svc, m := newTestService(t)
	owner := uuid.New()
	row := universeRow(owner)
	row.Universe.Cover = model.Image{URL: "/uploads/universes/old.webp"}
	file := strings.NewReader("picture")
	m.categories.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.settings.EXPECT().GetInt(mock.Anything, config.SettingMaxImageSize).Return(5 << 20)
	m.uploads.EXPECT().SaveImage(mock.Anything, coverSubDir, mock.Anything, int64(7), int64(5<<20), file).Return("/uploads/universes/new.webp", nil)
	m.categories.EXPECT().UpdateUniverseCover(mock.Anything, spec.UniverseCoverUpdate{CategoryID: row.ID, ImageURL: "/uploads/universes/new.webp"}).Return(nil)
	m.uploads.EXPECT().Delete([]string{"/uploads/universes/old.webp"}).Return()

	// when
	got, err := svc.UploadCover(context.Background(), row.ID, owner, 7, file)

	// then
	require.NoError(t, err)
	assert.Equal(t, "/uploads/universes/new.webp", got)
}

func TestRemoveCover_RefusesSomeoneOtherThanTheOwner(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := universeRow(uuid.New())
	m.categories.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	err := svc.RemoveCover(context.Background(), row.ID, uuid.New())

	// then nothing is changed, which the strict mocks enforce
	require.ErrorIs(t, err, ErrNotOwner)
}

func TestDelete_TakesTheCoverFileWithTheUniverse(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	row := universeRow(owner)
	row.Universe.ID = uuid.New()
	row.Universe.Cover = model.Image{URL: "/uploads/universes/isles.webp"}
	m.categories.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.universes.EXPECT().DeleteUniverse(mock.Anything, spec.UniverseDelete{CategoryID: row.ID, UniverseID: row.Universe.ID, OwnerID: owner}).Return([]string{"comments/b.png"}, nil)
	m.audit.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)
	m.uploads.EXPECT().Delete([]string{"comments/b.png", "/uploads/universes/isles.webp"}).Return()

	// when
	err := svc.Delete(context.Background(), row.ID, owner)

	// then
	require.NoError(t, err)
}
