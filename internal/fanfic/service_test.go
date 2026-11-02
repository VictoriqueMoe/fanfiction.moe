package fanfic

import (
	"bytes"
	"context"
	"database/sql"
	"testing"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/contentfilter"
	slursrule "fanfiction.moe/internal/contentfilter/rules/slurs"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/mention"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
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
		categories *repository.MockCategoryRepository
		users      *repository.MockUserRepository
		audit      *repository.MockAuditLogRepository
		authz      *authz.MockService
		block      *block.MockService
		mention    *mention.MockService
		comment    *comment.MockService
		upload     *upload.MockService
		settings   *settings.MockService
	}
)

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		fanfics:    repository.NewMockFanficRepository(t),
		categories: repository.NewMockCategoryRepository(t),
		users:      repository.NewMockUserRepository(t),
		audit:      repository.NewMockAuditLogRepository(t),
		authz:      authz.NewMockService(t),
		block:      block.NewMockService(t),
		mention:    mention.NewMockService(t),
		comment:    comment.NewMockService(t),
		upload:     upload.NewMockService(t),
		settings:   settings.NewMockService(t),
	}

	hasher := viewhash.New(cache.NewManager(engines.NewInMemory(1 << 20)))
	svc := NewService(m.fanfics, m.categories, m.users, m.audit, m.authz, m.block, m.mention, m.comment, m.upload, m.settings,
		contentfilter.New(slursrule.New()), hasher).(*service)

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
	m.categories.EXPECT().ListCharactersByIDs(mock.Anything, []uuid.UUID{stranger}).Return([]model.CharacterRow{{ID: stranger, CategoryID: uuid.New()}}, nil)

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
	m.categories.EXPECT().ListCharactersByIDs(mock.Anything, []uuid.UUID{victorique, kazuya}).Return([]model.CharacterRow{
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
