package fanfic

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"testing"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/contentfilter"
	slursrule "fanfiction.moe/internal/contentfilter/rules/slurs"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	fanficparams "fanfiction.moe/internal/fanfic/params"
	"fanfiction.moe/internal/mention"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/subscription"
	"fanfiction.moe/internal/upload"
	"fanfiction.moe/internal/viewhash"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	testMocks struct {
		fanfics    *repository.MockFanficRepository
		search     *repository.MockSearchRepository
		categories *repository.MockCategoryRepository
		characters *repository.MockCharacterRepository
		users      *repository.MockUserRepository
		audit      *repository.MockAuditLogRepository
		authz      *authz.MockService
		block      *block.MockService
		mention    *mention.MockService
		comment    *comment.MockService
		upload     *upload.MockService
		settings   *settings.MockService
		kudos      *repository.MockKudosRepository
		bookmarks  *repository.MockBookmarkRepository
		series     *repository.MockSeriesRepository
		subscribe  *subscription.MockService
		inspire    *repository.MockInspirationRepository
		notify     *notification.MockService
	}
)

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		fanfics:    repository.NewMockFanficRepository(t),
		search:     repository.NewMockSearchRepository(t),
		categories: repository.NewMockCategoryRepository(t),
		characters: repository.NewMockCharacterRepository(t),
		users:      repository.NewMockUserRepository(t),
		audit:      repository.NewMockAuditLogRepository(t),
		authz:      authz.NewMockService(t),
		block:      block.NewMockService(t),
		mention:    mention.NewMockService(t),
		comment:    comment.NewMockService(t),
		upload:     upload.NewMockService(t),
		settings:   settings.NewMockService(t),
		kudos:      repository.NewMockKudosRepository(t),
		bookmarks:  repository.NewMockBookmarkRepository(t),
		series:     repository.NewMockSeriesRepository(t),
		subscribe:  subscription.NewMockService(t),
		inspire:    repository.NewMockInspirationRepository(t),
		notify:     notification.NewMockService(t),
	}

	hasher := viewhash.New(cache.NewManager(engines.NewInMemory(1 << 20)))
	svc := NewService(m.fanfics, m.search, m.categories, m.characters, m.users, m.audit, m.authz, m.block, m.mention, m.comment, m.upload, m.settings,
		contentfilter.New(slursrule.New()), hasher, m.kudos, m.bookmarks, m.series, m.subscribe, m.inspire, m.notify).(*service)

	return svc, m
}

func storyRow(authorID uuid.UUID, edit func(*model.FanficRow)) *model.FanficRow {
	row := &model.FanficRow{
		ID:         uuid.New(),
		UserID:     authorID,
		Title:      "The Grey Wolf",
		Rating:     "general",
		Language:   "en",
		Status:     statusInProgress,
		Visibility: defaultVisibility,
	}
	if edit != nil {
		edit(row)
	}

	return row
}

func (m *testMocks) knowsEnglish() {
	m.fanfics.EXPECT().GetLanguages(mock.Anything).Return([]model.LanguageRow{{Code: "en", Name: "English"}}, nil).Maybe()
}

func TestGetFanfic_HidesARegisteredOnlyStoryFromAnonymousReadersWithoutCountingAView(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := storyRow(uuid.New(), func(r *model.FanficRow) { r.Visibility = "registered" })
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	_, err := svc.GetFanfic(context.Background(), row.ID, Viewer{Identity: "ip:203.0.113.9"})

	// then RecordView is never expected, so the mock fails the test if it is called
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestGetFanfic_HidesADraftFromEveryoneButItsAuthorAndStaff(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	row := storyRow(uuid.New(), func(r *model.FanficRow) { r.Status = statusDraft })
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.authz.EXPECT().Can(mock.Anything, reader, authz.PermEditAnyFanfic).Return(false)

	// when
	_, err := svc.GetFanfic(context.Background(), row.ID, Viewer{ID: reader, Identity: "user:" + reader.String()})

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestGetFanfic_CountsAReadersViewOncePerDay(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := storyRow(uuid.New(), nil)
	viewer := Viewer{Identity: "ip:203.0.113.9"}

	var hashes []string
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).RunAndReturn(func(context.Context, uuid.UUID, ...*sql.Tx) (*model.FanficRow, error) {
		copied := *row
		return &copied, nil
	}).Twice()
	m.fanfics.EXPECT().RecordView(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, v spec.ViewRecord, _ ...*sql.Tx) (bool, error) {
		hashes = append(hashes, v.ViewerHash)
		return len(hashes) == 1, nil
	}).Twice()
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, []uuid.UUID{row.ID}).Return(model.FanficRelationsBatch{}, nil).Twice()
	m.fanfics.EXPECT().ListChapters(mock.Anything, row.ID).Return(nil, nil).Twice()
	m.series.EXPECT().ListPlaces(mock.Anything, spec.SeriesPlacesLookup{FanficID: row.ID}).Return(nil, nil).Twice()
	m.inspire.EXPECT().ListLinks(mock.Anything, row.ID).Return(nil, nil).Twice()

	// when
	first, firstErr := svc.GetFanfic(context.Background(), row.ID, viewer)
	second, secondErr := svc.GetFanfic(context.Background(), row.ID, viewer)

	// then the same reader hashes the same way, and the raw address never reaches the repository
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	assert.Equal(t, 1, first.ViewCount)
	assert.Equal(t, 0, second.ViewCount)
	require.Len(t, hashes, 2)
	assert.Equal(t, hashes[0], hashes[1])
	assert.NotContains(t, hashes[0], "203.0.113.9")
}

func validCreate(categoryID uuid.UUID) dto.CreateFanficRequest {
	return dto.CreateFanficRequest{
		Title:       "The Grey Wolf",
		Rating:      "teen",
		Language:    "en",
		CategoryIDs: []uuid.UUID{categoryID},
	}
}

func TestCreateFanfic_RefusesACharacterFromAnotherFandom(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	gosick := uuid.New()
	stranger := uuid.New()
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{gosick}).Return([]model.CategoryRow{{ID: gosick, Kind: model.CategoryKindMedia}}, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{stranger}).Return([]model.CharacterRow{{ID: stranger, CategoryID: uuid.New()}}, nil)

	req := validCreate(gosick)
	req.Characters = []dto.FanficCharacterChoice{{ID: stranger}}

	// when
	_, err := svc.CreateFanfic(context.Background(), uuid.New(), req)

	// then
	assert.ErrorIs(t, err, ErrUnknownCharacter)
}

func TestCreateFanfic_RefusesAPairingOfOne(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	gosick := uuid.New()
	victorique := uuid.New()
	kazuya := uuid.New()
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{gosick}).Return([]model.CategoryRow{{ID: gosick}}, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{victorique, kazuya}).Return([]model.CharacterRow{
		{ID: victorique, CategoryID: gosick},
		{ID: kazuya, CategoryID: gosick},
	}, nil)

	req := validCreate(gosick)
	req.Characters = []dto.FanficCharacterChoice{{ID: victorique, PairingGroup: new(0)}, {ID: kazuya, PairingGroup: new(1)}}

	// when
	_, err := svc.CreateFanfic(context.Background(), uuid.New(), req)

	// then
	assert.ErrorIs(t, err, ErrInvalidPairing)
}

func TestCreateFanfic_FilesAStoryInTheFandomADuplicateWasMergedInto(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	duplicate := uuid.New()
	survivor := uuid.New()
	author := uuid.New()
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{duplicate}).Return([]model.CategoryRow{{ID: duplicate, MergedInto: &survivor}}, nil)

	var created spec.NewFanfic
	m.fanfics.EXPECT().CreateWithDetails(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, s spec.NewFanfic, _ ...*sql.Tx) (uuid.UUID, error) {
		created = s
		return uuid.New(), nil
	})
	m.mention.EXPECT().NotifyAsync(mock.Anything, mock.Anything, author, mock.Anything).Return()
	m.subscribe.EXPECT().StoryPosted(mock.Anything, mock.MatchedBy(func(ref subscription.StoryRef) bool {
		return ref.AuthorID == author && ref.Title == "The Grey Wolf"
	}), mock.MatchedBy(func(places subscription.StoryPlaces) bool {
		return assert.ObjectsAreEqual([]uuid.UUID{survivor}, places.CategoryIDs)
	})).Return()
	m.inspire.EXPECT().Replace(mock.Anything, mock.Anything).Return(nil, nil)

	// when
	_, err := svc.CreateFanfic(context.Background(), author, validCreate(duplicate))

	// then
	require.NoError(t, err)
	assert.Equal(t, []uuid.UUID{survivor}, created.Relations.CategoryIDs)
	assert.Equal(t, []string{warningNotChosen}, created.Relations.Warnings)
	assert.Equal(t, statusInProgress, created.Status)
}

func TestCreateFanfic_NeedsAFandomOrUniverse(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()

	// when
	_, err := svc.CreateFanfic(context.Background(), uuid.New(), dto.CreateFanficRequest{Title: "Nowhere"})

	// then
	assert.ErrorIs(t, err, ErrCategoryRequired)
}

func TestUpdateFanfic_RefusesAnotherAuthorsStoryWithoutThePermission(t *testing.T) {
	// given
	svc, m := newTestService(t)
	editor := uuid.New()
	id := uuid.New()
	m.fanfics.EXPECT().GetAuthorID(mock.Anything, id).Return(uuid.New(), nil)
	m.authz.EXPECT().Can(mock.Anything, editor, authz.PermEditAnyFanfic).Return(false)

	// when
	err := svc.UpdateFanfic(context.Background(), id, editor, dto.UpdateFanficRequest{Title: "Edited"})

	// then
	assert.ErrorIs(t, err, ErrNotAuthor)
}

func TestUpdateFanfic_StaffCannotTurnOnDownloadsForTheAuthor(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	staff := uuid.New()
	author := uuid.New()
	category := uuid.New()
	before := storyRow(author, nil)
	m.fanfics.EXPECT().GetAuthorID(mock.Anything, before.ID).Return(author, nil)
	m.authz.EXPECT().Can(mock.Anything, staff, authz.PermEditAnyFanfic).Return(true)
	m.fanfics.EXPECT().GetByID(mock.Anything, before.ID).Return(before, nil)
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{category}).Return([]model.CategoryRow{{ID: category}}, nil)
	m.audit.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, []uuid.UUID{before.ID}).Return(model.FanficRelationsBatch{}, nil)
	m.inspire.EXPECT().Replace(mock.Anything, spec.FanficInspirations{FanficID: before.ID, InspiredByIDs: []uuid.UUID{}}).Return(nil, nil)
	m.subscribe.EXPECT().StoryChanged(mock.Anything, mock.Anything, mock.MatchedBy(func(places subscription.StoryPlaces) bool {
		return len(places.CategoryIDs) == 0
	}), mock.MatchedBy(func(places subscription.StoryPlaces) bool {
		return assert.ObjectsAreEqual([]uuid.UUID{category}, places.CategoryIDs)
	})).Return()

	var update spec.FanficUpdate
	m.fanfics.EXPECT().UpdateWithDetails(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, s spec.FanficUpdate, _ ...*sql.Tx) (bool, error) {
		update = s
		return false, nil
	})

	// when
	err := svc.UpdateFanfic(context.Background(), before.ID, staff, dto.UpdateFanficRequest{
		Title:         "Edited",
		Language:      "en",
		CategoryIDs:   []uuid.UUID{category},
		AllowDownload: true,
	})

	// then
	require.NoError(t, err)
	assert.True(t, update.AsAdmin)
	assert.False(t, update.AllowDownload)
}

func TestCreateComment_RefusesADraft(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	row := storyRow(author, func(r *model.FanficRow) { r.Status = statusDraft })
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	_, err := svc.CreateComment(context.Background(), row.ID, author, dto.CreateCommentRequest{Body: "hello"}, nil)

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestListReading_KeepsTheReadersOrderAndDropsStoriesTheyCanNoLongerSee(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	recent := storyRow(uuid.New(), func(r *model.FanficRow) { r.Title = "Recent" })
	older := storyRow(uuid.New(), func(r *model.FanficRow) { r.Title = "Older" })
	gone := uuid.New()
	m.fanfics.EXPECT().ListReadingProgress(mock.Anything, spec.ReadingProgressList{UserID: reader, Limit: readingListLimit}).Return([]model.ReadingProgressRow{
		{FanficID: recent.ID, ChapterNumber: 2, UpdatedAt: "2026-11-02T10:00:00Z"},
		{FanficID: gone, ChapterNumber: 5, UpdatedAt: "2026-11-01T10:00:00Z"},
		{FanficID: older.ID, ChapterNumber: 7, UpdatedAt: "2026-10-30T10:00:00Z"},
	}, nil)
	m.block.EXPECT().GetBlockedIDs(mock.Anything, reader).Return(nil, nil)
	m.fanfics.EXPECT().List(mock.Anything, mock.MatchedBy(func(f spec.FanficListFilter) bool {
		return f.SignedIn && f.ViewerID == reader && len(f.IDs) == 3
	})).Return([]model.FanficRow{*older, *recent}, 2, nil, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, mock.Anything).Return(model.FanficRelationsBatch{}, nil)

	// when
	got, err := svc.ListReading(context.Background(), reader)

	// then the card keeps the reading order and skips the story that was deleted or hidden
	require.NoError(t, err)
	require.Len(t, got.Items, 2)
	assert.Equal(t, "Recent", got.Items[0].Fanfic.Title)
	assert.Equal(t, 2, got.Items[0].ChapterNumber)
	assert.Equal(t, "Older", got.Items[1].Fanfic.Title)
	assert.Equal(t, 7, got.Items[1].ChapterNumber)
}

func TestListReading_NothingReadYetIsAnEmptyList(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	m.fanfics.EXPECT().ListReadingProgress(mock.Anything, mock.Anything).Return(nil, nil)

	// when
	got, err := svc.ListReading(context.Background(), reader)

	// then
	require.NoError(t, err)
	assert.Empty(t, got.Items)
	assert.NotNil(t, got.Items)
}

func TestUploadCoverImage_RemovesTheReplacedCover(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	id := uuid.New()
	m.fanfics.EXPECT().GetAuthorID(mock.Anything, id).Return(author, nil)
	m.fanfics.EXPECT().GetCoverImagePaths(mock.Anything, id).Return([]string{"/uploads/fanfics/old.webp"}, nil)
	m.settings.EXPECT().GetInt(mock.Anything, mock.Anything).Return(1 << 20)
	m.upload.EXPECT().SaveImage(mock.Anything, coverSubDir, mock.Anything, int64(3), int64(1<<20), mock.Anything).Return("/uploads/fanfics/new.webp", nil)
	m.fanfics.EXPECT().UpdateCoverImage(mock.Anything, spec.FanficCoverUpdate{ID: id, ImageURL: "/uploads/fanfics/new.webp"}).Return(nil)
	m.upload.EXPECT().Delete([]string{"/uploads/fanfics/old.webp"}).Return()

	// when
	url, err := svc.UploadCoverImage(context.Background(), id, author, 3, bytes.NewReader([]byte("png")))

	// then
	require.NoError(t, err)
	assert.Equal(t, "/uploads/fanfics/new.webp", url)
}

func TestListFanfics_TakesItsMatchesFromTheSearchSystemInRankOrder(t *testing.T) {
	// given search ranked the second story above the first
	svc, m := newTestService(t)
	first := uuid.New()
	second := uuid.New()
	m.block.EXPECT().GetBlockedIDs(mock.Anything, uuid.Nil).Return(nil, nil)
	m.search.EXPECT().QuickSearch(mock.Anything, spec.QuickSearchQuery{
		Language:     "es",
		Adult:        true,
		Query:        "biblioteca",
		Types:        []model.SearchEntityType{model.SearchEntityFanfic},
		PerTypeLimit: storySearchLimit + 1,
	}).Return([]model.SearchResult{{ID: second.String()}, {ID: first.String()}}, nil)
	m.fanfics.EXPECT().List(mock.Anything, mock.MatchedBy(func(filter spec.FanficListFilter) bool {
		return assert.ObjectsAreEqual([]uuid.UUID{second, first}, filter.IDs)
	})).Return(nil, 0, nil, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, mock.Anything).Return(model.FanficRelationsBatch{}, nil)

	// when
	_, err := svc.ListFanfics(context.Background(), uuid.Nil, fanficparams.ListParams{Query: " biblioteca ", Language: "es", Sort: "relevance", Limit: 20})

	// then
	require.NoError(t, err)
}

func TestListFanfics_MoreMatchesThanTheCapListTheBestAndSaySo(t *testing.T) {
	// given search found one story more than the cap
	svc, m := newTestService(t)
	matches := make([]model.SearchResult, storySearchLimit+1)
	for i := range matches {
		matches[i] = model.SearchResult{ID: uuid.NewString()}
	}
	m.block.EXPECT().GetBlockedIDs(mock.Anything, uuid.Nil).Return(nil, nil)
	m.search.EXPECT().QuickSearch(mock.Anything, mock.Anything).Return(matches, nil)
	m.fanfics.EXPECT().List(mock.Anything, mock.MatchedBy(func(filter spec.FanficListFilter) bool {
		return len(filter.IDs) == storySearchLimit && filter.IDs[0].String() == matches[0].ID
	})).Return(nil, storySearchLimit, nil, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, mock.Anything).Return(model.FanficRelationsBatch{}, nil)

	// when
	got, err := svc.ListFanfics(context.Background(), uuid.Nil, fanficparams.ListParams{Query: "lantern", Limit: 20})

	// then
	require.NoError(t, err)
	assert.Equal(t, storySearchLimit, got.Total)
	assert.True(t, got.TotalCapped)
}

func TestListFanfics_NoSearchMatchesMeansAnEmptyListWithoutListing(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.block.EXPECT().GetBlockedIDs(mock.Anything, uuid.Nil).Return(nil, nil)
	m.search.EXPECT().QuickSearch(mock.Anything, mock.Anything).Return(nil, nil)

	// when
	got, err := svc.ListFanfics(context.Background(), uuid.Nil, fanficparams.ListParams{Query: "nothing", WithFacets: true, Limit: 20})

	// then
	require.NoError(t, err)
	assert.Empty(t, got.Fanfics)
	assert.Equal(t, 0, got.Total)
	assert.NotNil(t, got.Facets)
}

func TestValidateGenres_AcceptsAnyNumberOfListedGenresOnceEach(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.fanfics.EXPECT().GetGenres(mock.Anything).Return([]string{"Angst", "Drama", "Horror", "Mystery", "Slice of Life"}, nil)

	// when
	got, err := svc.validateGenres(context.Background(), []string{"Angst", "Drama", "Horror", "Mystery", "Mystery", "Slice of Life"})

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"Angst", "Drama", "Horror", "Mystery", "Slice of Life"}, got)
}

func TestValidateGenres_RejectsAGenreNotOnTheList(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.fanfics.EXPECT().GetGenres(mock.Anything).Return([]string{"Mystery"}, nil)

	// when
	_, err := svc.validateGenres(context.Background(), []string{"Mystery", "Grimdark"})

	// then
	assert.ErrorIs(t, err, ErrUnknownGenre)
}

func TestValidateGenres_NoGenresNeedNoLookup(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	got, err := svc.validateGenres(context.Background(), nil)

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestAddGenre_TidiesTheNameAndAudits(t *testing.T) {
	// given
	svc, m := newTestService(t)
	admin := uuid.New()
	m.fanfics.EXPECT().CreateGenre(mock.Anything, "Slice of Life").Return(nil)
	m.audit.EXPECT().Create(mock.Anything, mock.MatchedBy(func(entry audit.NewEntry) bool {
		return entry.ActorID == admin && entry.Action == audit.ActionGenreCreate && entry.TargetType == audit.TargetGenre && entry.TargetID == "Slice of Life"
	})).Return(nil)

	// when
	err := svc.AddGenre(context.Background(), admin, dto.CreateGenreRequest{Name: "  Slice   of Life "})

	// then
	require.NoError(t, err)
}

func TestAddGenre_RefusesABadName(t *testing.T) {
	tests := []struct {
		name    string
		genre   string
		wantErr error
	}{
		{name: "blank", genre: "   ", wantErr: ErrEmptyGenre},
		{name: "longer than 30 characters", genre: "An Extremely Long Genre Name That Goes On", wantErr: ErrGenreTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, _ := newTestService(t)

			// when
			err := svc.AddGenre(context.Background(), uuid.New(), dto.CreateGenreRequest{Name: tt.genre})

			// then
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestAddGenre_AnExistingGenreIsAConflictAndIsNotAudited(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.fanfics.EXPECT().CreateGenre(mock.Anything, "mystery").Return(fmt.Errorf("create genre: %w", daoerr.ErrConflict))

	// when
	err := svc.AddGenre(context.Background(), uuid.New(), dto.CreateGenreRequest{Name: "mystery"})

	// then
	assert.ErrorIs(t, err, ErrGenreExists)
}

func TestListChapterComments_AnUnknownChapterIsNotFound(t *testing.T) {
	// given
	svc, m := newTestService(t)
	chapter := uuid.New()
	m.fanfics.EXPECT().GetChapterPlace(mock.Anything, chapter).Return(nil, fmt.Errorf("get chapter place: %w", daoerr.ErrNotFound))

	// when
	_, err := svc.ListChapterComments(context.Background(), chapter, uuid.Nil, bounds.NewPage(20, 0))

	// then
	assert.ErrorIs(t, err, ErrChapterNotFound)
}

func TestListChapterComments_HidesAMembersOnlyStorysChapterFromVisitors(t *testing.T) {
	// given
	svc, m := newTestService(t)
	chapter := uuid.New()
	story := storyRow(uuid.New(), func(r *model.FanficRow) { r.Visibility = "registered" })
	m.fanfics.EXPECT().GetChapterPlace(mock.Anything, chapter).Return(&model.ChapterPlace{FanficID: story.ID, ChapterNum: 2}, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)

	// when
	_, err := svc.ListChapterComments(context.Background(), chapter, uuid.Nil, bounds.NewPage(20, 0))

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestCreateChapterComment_RefusesAChapterOfADraft(t *testing.T) {
	// given the author looking at their own draft
	svc, m := newTestService(t)
	author := uuid.New()
	chapter := uuid.New()
	story := storyRow(author, func(r *model.FanficRow) { r.Status = statusDraft })
	m.fanfics.EXPECT().GetChapterPlace(mock.Anything, chapter).Return(&model.ChapterPlace{FanficID: story.ID, ChapterNum: 1}, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)

	// when
	_, err := svc.CreateChapterComment(context.Background(), chapter, author, dto.CreateCommentRequest{Body: "Hi"}, nil)

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestCreateChapterComment_FilesTheCommentUnderTheChapter(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	chapter := uuid.New()
	created := uuid.New()
	story := storyRow(uuid.New(), nil)
	req := dto.CreateCommentRequest{Body: "Loved this chapter"}
	m.fanfics.EXPECT().GetChapterPlace(mock.Anything, chapter).Return(&model.ChapterPlace{FanficID: story.ID, ChapterNum: 3}, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)
	m.comment.EXPECT().Create(mock.Anything, spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapter}, reader, req, []upload.FileUpload(nil)).Return(created, nil)

	// when
	got, err := svc.CreateChapterComment(context.Background(), chapter, reader, req, nil)

	// then
	require.NoError(t, err)
	assert.Equal(t, created, got)
}

func TestGetChapterPlace_GivesTheStoryAndChapterNumber(t *testing.T) {
	// given
	svc, m := newTestService(t)
	chapter := uuid.New()
	story := storyRow(uuid.New(), nil)
	m.fanfics.EXPECT().GetChapterPlace(mock.Anything, chapter).Return(&model.ChapterPlace{FanficID: story.ID, ChapterNum: 7}, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)

	// when
	got, err := svc.GetChapterPlace(context.Background(), chapter, uuid.Nil)

	// then
	require.NoError(t, err)
	assert.Equal(t, &dto.ChapterPlaceResponse{FanficID: story.ID, ChapterNum: 7}, got)
}
