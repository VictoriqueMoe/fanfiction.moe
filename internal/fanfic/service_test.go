package fanfic

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/character"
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
		fandoms    *category.MockService
		cast       *character.MockService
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
		queue      *engines.InMemory
		authors    map[uuid.UUID]*model.User
	}
)

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		fanfics:    repository.NewMockFanficRepository(t),
		search:     repository.NewMockSearchRepository(t),
		categories: repository.NewMockCategoryRepository(t),
		characters: repository.NewMockCharacterRepository(t),
		fandoms:    category.NewMockService(t),
		cast:       character.NewMockService(t),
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
		queue:      engines.NewInMemory(1 << 20),
		authors:    map[uuid.UUID]*model.User{},
	}
	m.users.EXPECT().GetByID(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, id uuid.UUID, _ ...*sql.Tx) (*model.User, error) {
		return m.authors[id], nil
	}).Maybe()

	hasher := viewhash.New(cache.NewManager(engines.NewInMemory(1 << 20)))
	svc := NewService(m.fanfics, m.search, m.categories, m.characters, m.fandoms, m.cast, m.users, m.audit, m.authz, m.block, m.mention, m.comment, m.upload, m.settings,
		contentfilter.New(slursrule.New()), hasher, m.kudos, m.bookmarks, m.series, m.subscribe, m.inspire, m.notify, cache.NewManager(m.queue)).(*service)

	return svc, m
}

func storyRow(authorID uuid.UUID, edit func(*model.FanficSummary)) *model.Fanfic {
	row := &model.Fanfic{
		ID:         uuid.New(),
		Author:     model.UserSummary{ID: authorID},
		Title:      "The Grey Wolf",
		Rating:     "general",
		Language:   "en",
		Status:     statusInProgress,
		Visibility: DefaultVisibility,
		AllowKudos: true,
	}
	if edit != nil {
		edit(&row.FanficSummary)
	}

	return row
}

func chapterRefOf(story *model.Fanfic, number int) *model.ChapterRef {
	return &model.ChapterRef{
		FanficID:   story.ID,
		ChapterNum: number,
		Title:      story.Title,
		AuthorID:   story.Author.ID,
		Status:     story.Status,
		Visibility: story.Visibility,
	}
}

func (m *testMocks) knowsEnglish() {
	m.fanfics.EXPECT().GetLanguages(mock.Anything).Return([]model.Language{{Code: "en", Name: "English"}}, nil).Maybe()
}

func TestGetFanfic_HidesARegisteredOnlyStoryFromAnonymousReadersWithoutCountingAView(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := storyRow(uuid.New(), func(r *model.FanficSummary) { r.Visibility = "registered" })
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
	row := storyRow(uuid.New(), func(r *model.FanficSummary) { r.Status = model.FanficStatusDraft })
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.authz.EXPECT().Can(mock.Anything, reader, authz.PermEditAnyFanfic).Return(false)

	// when
	_, err := svc.GetFanfic(context.Background(), row.ID, Viewer{ID: reader, Identity: "user:" + reader.String()})

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestGetFanfic_HidesABannedAuthorsStoryFromEveryoneButStaff(t *testing.T) {
	tests := []struct {
		name  string
		staff bool
		want  error
	}{
		{name: "a reader", want: ErrNotFound},
		{name: "staff who may edit any story", staff: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			reader, author := uuid.New(), uuid.New()
			banned := "2026-11-01T00:00:00Z"
			m.authors[author] = &model.User{ID: author, BannedAt: &banned}
			row := storyRow(author, nil)
			m.fanfics.EXPECT().GetChapter(mock.Anything, spec.FanficChapterLookup{FanficID: row.ID, ChapterNum: 1}).Return(&model.StoryChapter{
				AuthorID: author, Status: row.Status, Visibility: row.Visibility,
			}, nil)
			m.authz.EXPECT().Can(mock.Anything, reader, authz.PermEditAnyFanfic).Return(tc.staff)

			// when
			err := svc.readableChapterNumber(context.Background(), row.ID, 1, reader)

			// then
			if tc.want != nil {
				assert.ErrorIs(t, err, tc.want)
				return
			}
			assert.ErrorIs(t, err, ErrChapterNotFound)
		})
	}
}

func TestGetFanfic_ABannedAuthorStillSeesTheirOwnStory(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	banned := "2026-11-01T00:00:00Z"
	m.authors[author] = &model.User{ID: author, BannedAt: &banned}

	// when
	readable, err := svc.readable(context.Background(), author, statusInProgress, DefaultVisibility, author)

	// then
	require.NoError(t, err)
	assert.True(t, readable)
}

func TestGetFanfic_CountsAReadersViewOncePerDay(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := storyRow(uuid.New(), nil)
	viewer := Viewer{Identity: "ip:203.0.113.9"}

	var hashes []string
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).RunAndReturn(func(context.Context, uuid.UUID, ...*sql.Tx) (*model.Fanfic, error) {
		copied := *row
		return &copied, nil
	}).Twice()
	m.fanfics.EXPECT().RecordView(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, v spec.ViewRecord, _ ...*sql.Tx) (bool, error) {
		hashes = append(hashes, v.ViewerHash)
		return len(hashes) == 1, nil
	}).Twice()
	m.block.EXPECT().GetBlockedIDs(mock.Anything, uuid.Nil).Return(nil, nil).Twice()
	m.series.EXPECT().ListForFanfic(mock.Anything, spec.FanficSeriesLookup{FanficID: row.ID}).Return(nil, nil).Twice()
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
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{gosick}).Return([]model.Category{{ID: gosick, Kind: model.CategoryKindMedia}}, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{stranger}).Return([]model.CharacterSummary{{ID: stranger, CategoryID: new(uuid.New())}}, nil)

	req := validCreate(gosick)
	req.Characters = []dto.FanficCharacterChoice{{ID: stranger}}

	// when
	_, err := svc.CreateFanfic(context.Background(), uuid.New(), req)

	// then
	assert.ErrorIs(t, err, ErrUnknownCharacter)
}

func TestCreateFanfic_LinksATypedCharacterTheFandomAlreadyHasUnderThatName(t *testing.T) {
	// given a character carried over from another fandom, already in this one under that name or another name
	svc, m := newTestService(t)
	m.knowsEnglish()
	author, xmen, charles := uuid.New(), uuid.New(), uuid.New()
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{xmen}).Return([]model.Category{{ID: xmen, Kind: model.CategoryKindMedia}}, nil)
	m.fandoms.EXPECT().CheckName(mock.Anything, " Charles  Xavier ").Return("Charles Xavier", nil)
	m.characters.EXPECT().FindByName(mock.Anything, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{xmen}, Name: "Charles Xavier"}).Return(charles, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{charles}).Return([]model.CharacterSummary{{ID: charles, CategoryID: &xmen}}, nil)

	var created spec.NewFanfic
	m.fanfics.EXPECT().CreateWithDetails(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, s spec.NewFanfic, _ ...*sql.Tx) (uuid.UUID, spec.FanficRelations, error) {
		created = s
		return uuid.New(), s.Relations, nil
	})
	m.inspire.EXPECT().Replace(mock.Anything, mock.Anything).Return(nil, nil)
	m.mention.EXPECT().NotifyAsync(mock.Anything, mock.Anything, author, mock.Anything).Return()
	m.subscribe.EXPECT().StoryPosted(mock.Anything, mock.Anything, mock.Anything).Return()

	req := validCreate(xmen)
	req.Characters = []dto.FanficCharacterChoice{
		{New: &dto.NewFanficCharacter{Name: " Charles  Xavier ", CategoryID: &xmen}},
	}

	// when
	_, err := svc.CreateFanfic(context.Background(), author, req)

	// then the story uses the character the fandom has, and no copy is made
	require.NoError(t, err)
	assert.Equal(t, []spec.FanficCharacterChoice{{CharacterID: charles}}, created.Relations.Characters)
}

func TestCreateFanfic_AddsATypedCharacterTheFandomDoesNotHave(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	author, xmen := uuid.New(), uuid.New()
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{xmen}).Return([]model.Category{{ID: xmen, Kind: model.CategoryKindMedia}}, nil)
	m.fandoms.EXPECT().CheckName(mock.Anything, "Bolivar Trask").Return("Bolivar Trask", nil)
	m.characters.EXPECT().FindByName(mock.Anything, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{xmen}, Name: "Bolivar Trask"}).Return(uuid.Nil, nil)
	trask := spec.NewCharacter{CategoryID: &xmen, Name: "Bolivar Trask", Status: model.ReviewStatusUnreviewed, CreatedBy: author}
	m.cast.EXPECT().CheckNew(mock.Anything, author, mock.Anything, dto.CreateCharacterRequest{Name: "Bolivar Trask"}).Return(trask, nil)

	var created spec.NewFanfic
	m.fanfics.EXPECT().CreateWithDetails(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, s spec.NewFanfic, _ ...*sql.Tx) (uuid.UUID, spec.FanficRelations, error) {
		created = s
		return uuid.New(), s.Relations, nil
	})
	m.inspire.EXPECT().Replace(mock.Anything, mock.Anything).Return(nil, nil)
	m.mention.EXPECT().NotifyAsync(mock.Anything, mock.Anything, author, mock.Anything).Return()
	m.subscribe.EXPECT().StoryPosted(mock.Anything, mock.Anything, mock.Anything).Return()

	req := validCreate(xmen)
	req.Characters = []dto.FanficCharacterChoice{
		{New: &dto.NewFanficCharacter{Name: "Bolivar Trask", CategoryID: &xmen}},
	}

	// when
	_, err := svc.CreateFanfic(context.Background(), author, req)

	// then it is added to the fandom, to be wrangled
	require.NoError(t, err)
	assert.Equal(t, []spec.FanficCharacterChoice{{New: &trask}}, created.Relations.Characters)
}

func TestCreateFanfic_RefusesAPairingOfOne(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	gosick := uuid.New()
	victorique := uuid.New()
	kazuya := uuid.New()
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{gosick}).Return([]model.Category{{ID: gosick}}, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{victorique, kazuya}).Return([]model.CharacterSummary{
		{ID: victorique, CategoryID: &gosick},
		{ID: kazuya, CategoryID: &gosick},
	}, nil)

	req := validCreate(gosick)
	req.Characters = []dto.FanficCharacterChoice{{ID: victorique}, {ID: kazuya}}
	req.Pairings = []dto.FanficPairingChoice{{Kind: "romantic", Members: []int{0, 0}}}

	// when
	_, err := svc.CreateFanfic(context.Background(), uuid.New(), req)

	// then
	assert.ErrorIs(t, err, ErrInvalidPairing)
}

func TestCreateFanfic_LetsACharacterBeInARomanceAndAFriendship(t *testing.T) {
	// given Kazuya is listed twice, once by the id of a duplicate that was merged into him
	svc, m := newTestService(t)
	m.knowsEnglish()
	gosick := uuid.New()
	victorique, kazuya, duplicate, avril := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{gosick}).Return([]model.Category{{ID: gosick}}, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{victorique, kazuya, duplicate, avril}).Return([]model.CharacterSummary{
		{ID: victorique, CategoryID: &gosick},
		{ID: kazuya, CategoryID: &gosick},
		{ID: duplicate, CategoryID: &gosick, MergedInto: &kazuya},
		{ID: avril, CategoryID: &gosick},
	}, nil)

	var created spec.NewFanfic
	m.fanfics.EXPECT().CreateWithDetails(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, s spec.NewFanfic, _ ...*sql.Tx) (uuid.UUID, spec.FanficRelations, error) {
		created = s
		return uuid.New(), s.Relations, nil
	})
	m.inspire.EXPECT().Replace(mock.Anything, mock.Anything).Return(nil, nil)

	req := validCreate(gosick)
	req.Status = model.FanficStatusDraft
	req.Characters = []dto.FanficCharacterChoice{{ID: victorique}, {ID: kazuya}, {ID: duplicate}, {ID: avril}}
	req.Pairings = []dto.FanficPairingChoice{
		{Kind: "romantic", Members: []int{1, 0}},
		{Kind: "platonic", Side: true, Members: []int{2, 3}},
		{Kind: "platonic", Members: []int{0, 1}},
	}

	// when
	_, err := svc.CreateFanfic(context.Background(), uuid.New(), req)

	// then the duplicate counts as Kazuya, who is in every pairing, and his romance and friendship with Victorique are both kept
	require.NoError(t, err)
	assert.Equal(t, []spec.FanficCharacterChoice{{CharacterID: victorique}, {CharacterID: kazuya}, {CharacterID: avril}}, created.Relations.Characters)
	assert.Equal(t, []spec.FanficPairingChoice{
		{Kind: model.PairingRomantic, Members: []int{1, 0}},
		{Kind: model.PairingPlatonic, Side: true, Members: []int{1, 2}},
		{Kind: model.PairingPlatonic, Members: []int{0, 1}},
	}, created.Relations.Pairings)
}

func TestCreateFanfic_RefusesTheSamePairingTwice(t *testing.T) {
	// given Victorique x Kazuya listed twice, the second time the other way round and as a side pairing
	svc, m := newTestService(t)
	m.knowsEnglish()
	gosick := uuid.New()
	victorique, kazuya := uuid.New(), uuid.New()
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{gosick}).Return([]model.Category{{ID: gosick}}, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{victorique, kazuya}).Return([]model.CharacterSummary{
		{ID: victorique, CategoryID: &gosick},
		{ID: kazuya, CategoryID: &gosick},
	}, nil)

	req := validCreate(gosick)
	req.Characters = []dto.FanficCharacterChoice{{ID: victorique}, {ID: kazuya}}
	req.Pairings = []dto.FanficPairingChoice{
		{Kind: "romantic", Members: []int{0, 1}},
		{Kind: "romantic", Side: true, Members: []int{1, 0}},
	}

	// when
	_, err := svc.CreateFanfic(context.Background(), uuid.New(), req)

	// then
	assert.ErrorIs(t, err, ErrDuplicatePairing)
}

func TestCreateFanfic_RefusesAPairingThatIsNeitherRomanticNorPlatonic(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	gosick := uuid.New()
	victorique, kazuya := uuid.New(), uuid.New()
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{gosick}).Return([]model.Category{{ID: gosick}}, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{victorique, kazuya}).Return([]model.CharacterSummary{
		{ID: victorique, CategoryID: &gosick},
		{ID: kazuya, CategoryID: &gosick},
	}, nil)

	req := validCreate(gosick)
	req.Characters = []dto.FanficCharacterChoice{{ID: victorique}, {ID: kazuya}}
	req.Pairings = []dto.FanficPairingChoice{{Kind: "rivals", Members: []int{0, 1}}}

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
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{duplicate}).Return([]model.Category{{ID: duplicate, MergedInto: &survivor}}, nil)

	var created spec.NewFanfic
	m.fanfics.EXPECT().CreateWithDetails(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, s spec.NewFanfic, _ ...*sql.Tx) (uuid.UUID, spec.FanficRelations, error) {
		created = s
		return uuid.New(), s.Relations, nil
	})
	m.mention.EXPECT().NotifyAsync(mock.Anything, mock.Anything, author, mock.Anything).Return()
	m.subscribe.EXPECT().StoryPosted(mock.Anything, mock.MatchedBy(func(ref subscription.StoryRef) bool {
		return ref.AuthorID == author && ref.Title == "The Grey Wolf"
	}), mock.MatchedBy(func(relations spec.FanficRelations) bool {
		return assert.ObjectsAreEqual([]uuid.UUID{survivor}, relations.CategoryIDs)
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

func TestCreateFanfic_MakesTheWritersOwnOCOnlyWithAStoryThatHasNoFandom(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	author := uuid.New()
	character := spec.NewCharacter{Name: "Avril", IsOriginal: true, OwnerID: &author, Status: model.ReviewStatusReviewed, CreatedBy: author}
	m.cast.EXPECT().CheckNew(mock.Anything, author, (*model.Category)(nil), dto.CreateCharacterRequest{Name: "Avril"}).Return(character, nil)

	var created spec.NewFanfic
	m.fanfics.EXPECT().CreateWithDetails(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, s spec.NewFanfic, _ ...*sql.Tx) (uuid.UUID, spec.FanficRelations, error) {
		created = s
		return uuid.New(), spec.FanficRelations{Characters: []spec.FanficCharacterChoice{{CharacterID: uuid.New()}}}, nil
	})
	m.inspire.EXPECT().Replace(mock.Anything, mock.Anything).Return(nil, nil)
	m.mention.EXPECT().NotifyAsync(mock.Anything, mock.Anything, author, mock.Anything).Return()
	m.subscribe.EXPECT().StoryPosted(mock.Anything, mock.Anything, mock.Anything).Return()

	req := dto.CreateFanficRequest{
		Title:      "The Grey Wolf",
		Rating:     "teen",
		Language:   "en",
		Characters: []dto.FanficCharacterChoice{{New: &dto.NewFanficCharacter{Name: "Avril"}}},
	}

	// when
	_, err := svc.CreateFanfic(context.Background(), author, req)

	// then it is handed to the save, which makes it in the story's transaction
	require.NoError(t, err)
	assert.Empty(t, created.Relations.CategoryIDs)
	require.Len(t, created.Relations.Characters, 1)
	assert.Equal(t, &character, created.Relations.Characters[0].New)
}

func TestCreateFanfic_MakesATypedFandomAndItsCharacterOnlyWithTheStory(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	author := uuid.New()
	fandom := spec.NewMediaCategory{MediaType: "other", Name: "Lanterns", CreatedBy: author}
	character := spec.NewCharacter{Name: "Avril", Status: model.ReviewStatusUnreviewed, CreatedBy: author}
	m.fandoms.EXPECT().CheckNewMedia(mock.Anything, author, dto.CreateCategoryRequest{Name: "Lanterns", MediaType: "other"}).Return(fandom, nil, nil)
	m.cast.EXPECT().CheckNew(mock.Anything, author, &model.Category{Kind: model.CategoryKindMedia}, dto.CreateCharacterRequest{Name: "Avril"}).Return(character, nil)

	var created spec.NewFanfic
	m.fanfics.EXPECT().CreateWithDetails(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, s spec.NewFanfic, _ ...*sql.Tx) (uuid.UUID, spec.FanficRelations, error) {
		created = s
		return uuid.New(), spec.FanficRelations{CategoryIDs: []uuid.UUID{uuid.New()}, Characters: []spec.FanficCharacterChoice{{CharacterID: uuid.New()}}}, nil
	})
	m.inspire.EXPECT().Replace(mock.Anything, mock.Anything).Return(nil, nil)
	m.mention.EXPECT().NotifyAsync(mock.Anything, mock.Anything, author, mock.Anything).Return()
	m.subscribe.EXPECT().StoryPosted(mock.Anything, mock.Anything, mock.Anything).Return()

	req := dto.CreateFanficRequest{
		Title:      "The Grey Wolf",
		Rating:     "teen",
		Language:   "en",
		NewFandoms: []dto.CreateCategoryRequest{{Name: "Lanterns", MediaType: "other"}},
		Characters: []dto.FanficCharacterChoice{{New: &dto.NewFanficCharacter{Name: "Avril", NewFandom: new(0)}}},
	}

	// when
	_, err := svc.CreateFanfic(context.Background(), author, req)

	// then they are handed to the save, which makes them in the story's transaction
	require.NoError(t, err)
	assert.Equal(t, []spec.NewMediaCategory{fandom}, created.Relations.NewFandoms)
	assert.Empty(t, created.Relations.CategoryIDs)
	require.Len(t, created.Relations.Characters, 1)
	assert.Equal(t, &character, created.Relations.Characters[0].New)
	assert.Equal(t, new(0), created.Relations.Characters[0].NewFandom)
}

func TestCreateFanfic_FilesATypedFandomThatAlreadyExistsUnderIt(t *testing.T) {
	// given someone added the fandom while the story was being written
	svc, m := newTestService(t)
	m.knowsEnglish()
	author, existing := uuid.New(), uuid.New()
	m.fandoms.EXPECT().CheckNewMedia(mock.Anything, author, mock.Anything).Return(spec.NewMediaCategory{}, &dto.CategoryResponse{ID: existing}, nil)
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{existing}).Return([]model.Category{{ID: existing, Kind: model.CategoryKindMedia}}, nil)

	var created spec.NewFanfic
	m.fanfics.EXPECT().CreateWithDetails(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, s spec.NewFanfic, _ ...*sql.Tx) (uuid.UUID, spec.FanficRelations, error) {
		created = s
		return uuid.New(), s.Relations, nil
	})
	m.inspire.EXPECT().Replace(mock.Anything, mock.Anything).Return(nil, nil)
	m.mention.EXPECT().NotifyAsync(mock.Anything, mock.Anything, author, mock.Anything).Return()
	m.subscribe.EXPECT().StoryPosted(mock.Anything, mock.Anything, mock.Anything).Return()

	req := dto.CreateFanficRequest{
		Title:      "The Grey Wolf",
		Rating:     "teen",
		Language:   "en",
		NewFandoms: []dto.CreateCategoryRequest{{Name: "Lanterns", MediaType: "other"}},
	}

	// when
	_, err := svc.CreateFanfic(context.Background(), author, req)

	// then
	require.NoError(t, err)
	assert.Equal(t, []uuid.UUID{existing}, created.Relations.CategoryIDs)
	assert.Empty(t, created.Relations.NewFandoms)
}

func TestCreateFanfic_RefusesAWritersOwnOCInAStoryWithATypedFandom(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	author := uuid.New()
	m.fandoms.EXPECT().CheckNewMedia(mock.Anything, author, mock.Anything).Return(spec.NewMediaCategory{MediaType: "other", Name: "Lanterns", CreatedBy: author}, nil, nil)
	req := dto.CreateFanficRequest{
		Title:      "The Grey Wolf",
		Language:   "en",
		NewFandoms: []dto.CreateCategoryRequest{{Name: "Lanterns", MediaType: "other"}},
		Characters: []dto.FanficCharacterChoice{{New: &dto.NewFanficCharacter{Name: "Avril"}}},
	}

	// when
	_, err := svc.CreateFanfic(context.Background(), author, req)

	// then
	assert.ErrorIs(t, err, ErrUnknownCategory)
}

func TestCreateFanfic_RefusesAWritersOwnOCInAStoryWithAFandom(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	fandom := uuid.New()
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{fandom}).Return([]model.Category{{ID: fandom, Kind: model.CategoryKindMedia}}, nil)
	req := validCreate(fandom)
	req.Characters = []dto.FanficCharacterChoice{{New: &dto.NewFanficCharacter{Name: "Avril"}}}

	// when
	_, err := svc.CreateFanfic(context.Background(), uuid.New(), req)

	// then
	assert.ErrorIs(t, err, ErrUnknownCategory)
}

func TestCreateFanfic_AllowsAStoryWithNoFandomOrUniverse(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	author := uuid.New()

	var created spec.NewFanfic
	m.fanfics.EXPECT().CreateWithDetails(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, s spec.NewFanfic, _ ...*sql.Tx) (uuid.UUID, spec.FanficRelations, error) {
		created = s
		return uuid.New(), s.Relations, nil
	})
	m.inspire.EXPECT().Replace(mock.Anything, mock.Anything).Return(nil, nil)
	m.mention.EXPECT().NotifyAsync(mock.Anything, mock.Anything, author, mock.Anything).Return()
	m.subscribe.EXPECT().StoryPosted(mock.Anything, mock.Anything, mock.Anything).Return()

	// when
	_, err := svc.CreateFanfic(context.Background(), author, dto.CreateFanficRequest{Title: "A Story of Its Own", Language: "en"})

	// then no fandom is looked up, so the mock fails the test if one is
	require.NoError(t, err)
	assert.Empty(t, created.Relations.CategoryIDs)
}

func TestUpdateFanfic_RefusesAnotherAuthorsStoryWithoutThePermission(t *testing.T) {
	// given
	svc, m := newTestService(t)
	editor := uuid.New()
	story := storyRow(uuid.New(), nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)
	m.authz.EXPECT().Can(mock.Anything, editor, authz.PermEditAnyFanfic).Return(false)

	// when
	err := svc.UpdateFanfic(context.Background(), story.ID, editor, dto.UpdateFanficRequest{Title: "Edited"})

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
	m.authz.EXPECT().Can(mock.Anything, staff, authz.PermEditAnyFanfic).Return(true)
	m.fanfics.EXPECT().GetByID(mock.Anything, before.ID).Return(before, nil)
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{category}).Return([]model.Category{{ID: category}}, nil)
	m.audit.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)
	m.inspire.EXPECT().Replace(mock.Anything, spec.FanficInspirations{FanficID: before.ID, InspiredByIDs: []uuid.UUID{}}).Return(nil, nil)
	m.subscribe.EXPECT().StoryChanged(mock.Anything, mock.Anything, mock.MatchedBy(func(relations spec.FanficRelations) bool {
		return len(relations.CategoryIDs) == 0
	}), mock.MatchedBy(func(relations spec.FanficRelations) bool {
		return assert.ObjectsAreEqual([]uuid.UUID{category}, relations.CategoryIDs)
	})).Return()

	var update spec.FanficUpdate
	m.fanfics.EXPECT().UpdateWithDetails(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, s spec.FanficUpdate, _ ...*sql.Tx) (bool, spec.FanficRelations, error) {
		update = s
		return false, s.Relations, nil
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

func TestReadable_LetsAVisitorReadAnUnlistedStoryByItsLink(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	m.authors[author] = &model.User{ID: author}

	// when
	readable, err := svc.readable(context.Background(), author, statusInProgress, VisibilityUnlisted, uuid.Nil)

	// then
	require.NoError(t, err)
	assert.True(t, readable)
}

func TestListFanficsByIDs_NamesTheWriterOfAnAnonymousStoryOnlyToThemAndStaff(t *testing.T) {
	writer := uuid.New()
	tests := []struct {
		name       string
		reader     uuid.UUID
		staff      bool
		seesWriter bool
	}{
		{name: "a reader", reader: uuid.New()},
		{name: "staff", reader: uuid.New(), staff: true, seesWriter: true},
		{name: "the writer", reader: writer, seesWriter: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			unsigned := storyRow(writer, func(r *model.FanficSummary) { r.Anonymous = true })
			signed := storyRow(writer, nil)
			m.block.EXPECT().GetBlockedIDs(mock.Anything, tt.reader).Return(nil, nil)
			m.fanfics.EXPECT().List(mock.Anything, mock.Anything).Return([]model.FanficSummary{unsigned.FanficSummary, signed.FanficSummary}, 2, nil, nil)
			m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, mock.Anything).Return(model.FanficRelationsBatch{}, nil)
			if tt.reader != writer {
				m.authz.EXPECT().Can(mock.Anything, tt.reader, authz.PermEditAnyFanfic).Return(tt.staff)
			}

			// when
			got, err := svc.ListFanficsByIDs(context.Background(), spec.Reader{ID: tt.reader}, []uuid.UUID{unsigned.ID, signed.ID})

			// then
			require.NoError(t, err)
			require.Len(t, got, 2)
			assert.True(t, got[0].Anonymous)
			assert.Equal(t, tt.seesWriter, got[0].Author != nil)
			require.NotNil(t, got[1].Author)
			assert.Equal(t, writer, got[1].Author.ID)
		})
	}
}

func TestGetFanfic_NamesNoWriterOfAnAnonymousStoryToAVisitor(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := storyRow(uuid.New(), func(r *model.FanficSummary) { r.Anonymous = true })
	m.authors[row.Author.ID] = &model.User{ID: row.Author.ID}
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.block.EXPECT().GetBlockedIDs(mock.Anything, uuid.Nil).Return(nil, nil)
	m.series.EXPECT().ListForFanfic(mock.Anything, spec.FanficSeriesLookup{FanficID: row.ID}).Return(nil, nil)
	m.inspire.EXPECT().ListLinks(mock.Anything, row.ID).Return(nil, nil)

	// when
	got, err := svc.GetFanfic(context.Background(), row.ID, Viewer{})

	// then
	require.NoError(t, err)
	assert.True(t, got.Anonymous)
	assert.Nil(t, got.Author)
}

func TestUpdateFanfic_MakingAStoryAnonymousTakesItOutOfItsSeriesAndTellsNoFollowerWhoWroteIt(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	author := uuid.New()
	series := uuid.New()
	before := storyRow(author, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, before.ID).Return(before, nil)
	m.series.EXPECT().ListForFanfic(mock.Anything, spec.FanficSeriesLookup{FanficID: before.ID, ViewerID: author}).Return([]model.FanficSeries{{SeriesID: series}}, nil)
	m.series.EXPECT().RemoveFanfic(mock.Anything, spec.SeriesFanficRef{SeriesID: series, FanficID: before.ID}).Return(true, nil)
	m.inspire.EXPECT().Replace(mock.Anything, mock.Anything).Return(nil, nil)
	m.subscribe.EXPECT().StoryChanged(mock.Anything, mock.MatchedBy(func(story subscription.StoryRef) bool { return story.Anonymous }), mock.Anything, mock.Anything).Return()

	var update spec.FanficUpdate
	m.fanfics.EXPECT().UpdateWithDetails(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, s spec.FanficUpdate, _ ...*sql.Tx) (bool, spec.FanficRelations, error) {
		update = s
		return false, s.Relations, nil
	})

	// when
	err := svc.UpdateFanfic(context.Background(), before.ID, author, dto.UpdateFanficRequest{Title: "Edited", Language: "en", Anonymous: true})

	// then
	require.NoError(t, err)
	assert.True(t, update.Anonymous)
}

func TestCreateFanfic_TellsNoFollowersAboutAnUnlistedStory(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.knowsEnglish()
	author := uuid.New()
	m.fanfics.EXPECT().CreateWithDetails(mock.Anything, mock.Anything).Return(uuid.New(), spec.FanficRelations{}, nil)
	m.inspire.EXPECT().Replace(mock.Anything, mock.Anything).Return(nil, nil)
	m.mention.EXPECT().NotifyAsync(mock.Anything, mock.Anything, author, mock.Anything).Return()

	// when
	_, err := svc.CreateFanfic(context.Background(), author, dto.CreateFanficRequest{Title: "Just for you", Language: "en", Visibility: VisibilityUnlisted})

	// then StoryPosted is never expected, so the mock fails the test if followers are told
	require.NoError(t, err)
}

func TestCreateComment_RefusesADraft(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	row := storyRow(author, func(r *model.FanficSummary) { r.Status = model.FanficStatusDraft })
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
	recent := storyRow(uuid.New(), func(r *model.FanficSummary) { r.Title = "Recent" })
	older := storyRow(uuid.New(), func(r *model.FanficSummary) { r.Title = "Older" })
	gone := uuid.New()
	m.fanfics.EXPECT().ListReadingProgress(mock.Anything, spec.ReadingProgressList{UserID: reader, Limit: readingListLimit}).Return([]model.ReadingProgress{
		{FanficID: recent.ID, ChapterNumber: 2, ReadThrough: 3, UpdatedAt: "2026-11-02T10:00:00Z"},
		{FanficID: gone, ChapterNumber: 5, UpdatedAt: "2026-11-01T10:00:00Z"},
		{FanficID: older.ID, ChapterNumber: 7, UpdatedAt: "2026-10-30T10:00:00Z"},
	}, nil)
	m.block.EXPECT().GetBlockedIDs(mock.Anything, reader).Return(nil, nil)
	m.fanfics.EXPECT().List(mock.Anything, mock.MatchedBy(func(f spec.FanficListFilter) bool {
		return f.Reader.SignedIn() && f.Reader.ID == reader && len(f.IDs) == 3
	})).Return([]model.FanficSummary{older.FanficSummary, recent.FanficSummary}, 2, nil, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, mock.Anything).Return(model.FanficRelationsBatch{}, nil)

	// when
	got, err := svc.ListReading(context.Background(), spec.Reader{ID: reader})

	// then the card keeps the reading order and skips the story that was deleted or hidden
	require.NoError(t, err)
	require.Len(t, got.Items, 2)
	assert.Equal(t, "Recent", got.Items[0].Fanfic.Title)
	assert.Equal(t, 2, got.Items[0].ChapterNumber)
	assert.Equal(t, 3, got.Items[0].ReadThrough)
	assert.Equal(t, "Older", got.Items[1].Fanfic.Title)
	assert.Equal(t, 7, got.Items[1].ChapterNumber)
}

func TestListReading_NothingReadYetIsAnEmptyList(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	m.fanfics.EXPECT().ListReadingProgress(mock.Anything, mock.Anything).Return(nil, nil)

	// when
	got, err := svc.ListReading(context.Background(), spec.Reader{ID: reader})

	// then
	require.NoError(t, err)
	assert.Empty(t, got.Items)
	assert.NotNil(t, got.Items)
}

func TestListReadingShelf_KeepsTheOrderTheReaderReadThemIn(t *testing.T) {
	// given a reader who reads only Japanese and blocked one author
	svc, m := newTestService(t)
	reader := spec.Reader{ID: uuid.New(), Languages: []string{"ja"}}
	blocked := []uuid.UUID{uuid.New()}
	recent := storyRow(uuid.New(), func(r *model.FanficSummary) { r.Title = "Recent" })
	older := storyRow(uuid.New(), func(r *model.FanficSummary) { r.Title = "Older" })
	m.block.EXPECT().GetBlockedIDs(mock.Anything, reader.ID).Return(blocked, nil)
	m.fanfics.EXPECT().ListReadingShelf(mock.Anything, spec.ReadingShelfPage{Reader: reader, ExcludeUserIDs: blocked, Finished: true, Search: "lantern", Limit: 20, Offset: 20}).Return([]model.ReadingProgress{
		{FanficID: recent.ID, ChapterNumber: 3, ReadThrough: 3},
		{FanficID: older.ID, ChapterNumber: 1, ReadThrough: 1},
	}, 22, 4, nil)
	m.fanfics.EXPECT().List(mock.Anything, mock.MatchedBy(func(f spec.FanficListFilter) bool {
		return f.Reader.ID == reader.ID && len(f.IDs) == 2
	})).Return([]model.FanficSummary{older.FanficSummary, recent.FanficSummary}, 2, nil, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, mock.Anything).Return(model.FanficRelationsBatch{}, nil)

	// when
	got, err := svc.ListReadingShelf(context.Background(), reader, true, "lantern", bounds.NewPage(20, 20))

	// then
	require.NoError(t, err)
	require.Len(t, got.Fanfics, 2)
	assert.Equal(t, "Recent", got.Fanfics[0].Title)
	assert.Equal(t, "Older", got.Fanfics[1].Title)
	assert.Equal(t, 22, got.Total)
	assert.Equal(t, 4, got.HiddenCount)
}

func TestGetChapter_LeavesTheReadersPlaceAlone(t *testing.T) {
	// given a chapter fetched ahead of time, as the reader does for the next one
	svc, m := newTestService(t)
	reader := uuid.New()
	story := storyRow(uuid.New(), nil)
	m.fanfics.EXPECT().GetChapter(mock.Anything, spec.FanficChapterLookup{FanficID: story.ID, ChapterNum: 2}).Return(&model.StoryChapter{
		AuthorID:     story.Author.ID,
		Status:       story.Status,
		Visibility:   story.Visibility,
		ChapterCount: 3,
		Chapter:      &model.FanficChapter{ID: uuid.New(), FanficID: story.ID, ChapterNum: 2},
	}, nil)

	// when
	got, err := svc.GetChapter(context.Background(), story.ID, 2, reader)

	// then nothing is saved about where the reader is
	require.NoError(t, err)
	assert.Equal(t, 2, got.ChapterNum)
}

func TestRecordReading_SavesTheChapterTheReaderIsOn(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	story := storyRow(uuid.New(), nil)
	m.fanfics.EXPECT().GetChapter(mock.Anything, spec.FanficChapterLookup{FanficID: story.ID, ChapterNum: 4}).Return(&model.StoryChapter{
		AuthorID:   story.Author.ID,
		Status:     story.Status,
		Visibility: story.Visibility,
		Chapter:    &model.FanficChapter{ID: uuid.New(), FanficID: story.ID, ChapterNum: 4},
	}, nil)
	m.fanfics.EXPECT().SetReadingProgress(mock.Anything, spec.FanficReadingProgress{UserID: reader, FanficID: story.ID, ChapterNum: 4}).Return(model.ReadingProgress{FanficID: story.ID, ChapterNumber: 4, ReadThrough: 6}, nil)

	// when
	got, err := svc.RecordReading(context.Background(), story.ID, reader, 4)

	// then
	require.NoError(t, err)
	assert.Equal(t, &dto.ReadingStateResponse{ChapterNumber: 4, ReadThrough: 6}, got)
}

func TestMarkRead_RefusesAChapterTheStoryDoesNotHave(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	story := storyRow(uuid.New(), nil)
	m.fanfics.EXPECT().GetChapter(mock.Anything, spec.FanficChapterLookup{FanficID: story.ID, ChapterNum: 9}).Return(&model.StoryChapter{
		AuthorID:     story.Author.ID,
		Status:       story.Status,
		Visibility:   story.Visibility,
		ChapterCount: 3,
	}, nil)

	// when
	got, err := svc.MarkRead(context.Background(), story.ID, reader, 9)

	// then
	require.ErrorIs(t, err, ErrChapterNotFound)
	assert.Nil(t, got)
}

func TestMarkRead_MarksEveryChapterUpToTheOneChosen(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	story := storyRow(uuid.New(), nil)
	m.fanfics.EXPECT().GetChapter(mock.Anything, spec.FanficChapterLookup{FanficID: story.ID, ChapterNum: 3}).Return(&model.StoryChapter{
		AuthorID:   story.Author.ID,
		Status:     story.Status,
		Visibility: story.Visibility,
		Chapter:    &model.FanficChapter{ID: uuid.New(), FanficID: story.ID, ChapterNum: 3},
	}, nil)
	m.fanfics.EXPECT().MarkReadThrough(mock.Anything, spec.FanficReadingProgress{UserID: reader, FanficID: story.ID, ChapterNum: 3}).Return(model.ReadingProgress{FanficID: story.ID, ChapterNumber: 1, ReadThrough: 3}, nil)

	// when
	got, err := svc.MarkRead(context.Background(), story.ID, reader, 3)

	// then
	require.NoError(t, err)
	assert.Equal(t, &dto.ReadingStateResponse{ChapterNumber: 1, ReadThrough: 3}, got)
}

func TestMarkUnread_UnticksFromTheChapterChosen(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	story := storyRow(uuid.New(), nil)
	m.fanfics.EXPECT().GetChapter(mock.Anything, spec.FanficChapterLookup{FanficID: story.ID, ChapterNum: 3}).Return(&model.StoryChapter{
		AuthorID:   story.Author.ID,
		Status:     story.Status,
		Visibility: story.Visibility,
		Chapter:    &model.FanficChapter{ID: uuid.New(), FanficID: story.ID, ChapterNum: 3},
	}, nil)
	m.fanfics.EXPECT().MarkUnreadFrom(mock.Anything, spec.FanficReadingProgress{UserID: reader, FanficID: story.ID, ChapterNum: 3}).Return(&model.ReadingProgress{FanficID: story.ID, ChapterNumber: 3, ReadThrough: 2}, nil)

	// when
	got, err := svc.MarkUnread(context.Background(), story.ID, reader, 3)

	// then
	require.NoError(t, err)
	assert.Equal(t, &dto.ReadingStateResponse{ChapterNumber: 3, ReadThrough: 2}, got)
}

func TestMarkUnread_ReportsNothingReadForAStoryNeverOpened(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	story := storyRow(uuid.New(), nil)
	m.fanfics.EXPECT().GetChapter(mock.Anything, spec.FanficChapterLookup{FanficID: story.ID, ChapterNum: 1}).Return(&model.StoryChapter{
		AuthorID:   story.Author.ID,
		Status:     story.Status,
		Visibility: story.Visibility,
		Chapter:    &model.FanficChapter{ID: uuid.New(), FanficID: story.ID, ChapterNum: 1},
	}, nil)
	m.fanfics.EXPECT().MarkUnreadFrom(mock.Anything, spec.FanficReadingProgress{UserID: reader, FanficID: story.ID, ChapterNum: 1}).Return(nil, nil)

	// when
	got, err := svc.MarkUnread(context.Background(), story.ID, reader, 1)

	// then
	require.NoError(t, err)
	assert.Equal(t, &dto.ReadingStateResponse{}, got)
}

func TestMarkUnread_RefusesAChapterTheStoryDoesNotHave(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	story := storyRow(uuid.New(), nil)
	m.fanfics.EXPECT().GetChapter(mock.Anything, spec.FanficChapterLookup{FanficID: story.ID, ChapterNum: 9}).Return(&model.StoryChapter{
		AuthorID:     story.Author.ID,
		Status:       story.Status,
		Visibility:   story.Visibility,
		ChapterCount: 3,
	}, nil)

	// when
	got, err := svc.MarkUnread(context.Background(), story.ID, reader, 9)

	// then
	require.ErrorIs(t, err, ErrChapterNotFound)
	assert.Nil(t, got)
}

func TestForgetReading_DeletesTheReadersProgress(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	story := uuid.New()
	m.fanfics.EXPECT().DeleteReadingProgress(mock.Anything, spec.FanficUserRef{UserID: reader, FanficID: story}).Return(nil)

	// when
	err := svc.ForgetReading(context.Background(), story, reader)

	// then
	require.NoError(t, err)
}

func TestUploadCoverImage_RemovesTheReplacedCover(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	story := storyRow(author, nil)
	id := story.ID
	m.fanfics.EXPECT().GetByID(mock.Anything, id).Return(story, nil)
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

func TestUploadStoryImage_KeepsThePictureForItsUploader(t *testing.T) {
	// given
	svc, m := newTestService(t)
	writer := uuid.New()
	m.settings.EXPECT().GetInt(mock.Anything, mock.Anything).Return(1 << 20)
	m.upload.EXPECT().SaveImage(mock.Anything, storyImageSubDir, mock.Anything, int64(3), int64(1<<20), mock.Anything).Return("/uploads/story-images/new.webp", nil)
	m.fanfics.EXPECT().AddUnusedImage(mock.Anything, spec.FanficImageUpload{URL: "/uploads/story-images/new.webp", UserID: writer}).Return(nil)

	// when
	url, err := svc.UploadStoryImage(context.Background(), writer, 3, bytes.NewReader([]byte("png")))

	// then
	require.NoError(t, err)
	assert.Equal(t, "/uploads/story-images/new.webp", url)
}

func TestUploadStoryImage_RemovesTheFileWhenItCannotBeKept(t *testing.T) {
	// given
	svc, m := newTestService(t)
	writer := uuid.New()
	failure := errors.New("database down")
	m.settings.EXPECT().GetInt(mock.Anything, mock.Anything).Return(1 << 20)
	m.upload.EXPECT().SaveImage(mock.Anything, storyImageSubDir, mock.Anything, int64(3), int64(1<<20), mock.Anything).Return("/uploads/story-images/new.webp", nil)
	m.fanfics.EXPECT().AddUnusedImage(mock.Anything, mock.Anything).Return(failure)
	m.upload.EXPECT().Delete([]string{"/uploads/story-images/new.webp"}).Return()

	// when
	_, err := svc.UploadStoryImage(context.Background(), writer, 3, bytes.NewReader([]byte("png")))

	// then
	require.ErrorIs(t, err, failure)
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
	_, err := svc.ListFanfics(context.Background(), spec.Reader{}, fanficparams.ListParams{Query: " biblioteca ", Language: "es", Sort: "relevance", Limit: 20})

	// then
	require.NoError(t, err)
}

func TestListFanfics_SearchesInsideTheListWithoutTheSiteSearch(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.block.EXPECT().GetBlockedIDs(mock.Anything, uuid.Nil).Return(nil, nil)
	m.fanfics.EXPECT().List(mock.Anything, mock.MatchedBy(func(filter spec.FanficListFilter) bool {
		return filter.Search == "lantern" && len(filter.IDs) == 0
	})).Return(nil, 0, nil, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, mock.Anything).Return(model.FanficRelationsBatch{}, nil)

	// when
	_, err := svc.ListFanfics(context.Background(), spec.Reader{}, fanficparams.ListParams{Search: "lantern", Limit: 20})

	// then no call to the site search is expected
	require.NoError(t, err)
}

func TestListFanfics_KeepsTheWholeSummary(t *testing.T) {
	// given a story whose summary is as long as a summary can be
	svc, m := newTestService(t)
	long := strings.Repeat("a", MaxSummaryRunes)
	m.block.EXPECT().GetBlockedIDs(mock.Anything, uuid.Nil).Return(nil, nil)
	m.fanfics.EXPECT().List(mock.Anything, mock.Anything).Return([]model.FanficSummary{{ID: uuid.New(), Summary: long}}, 1, nil, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, mock.Anything).Return(model.FanficRelationsBatch{}, nil)

	// when
	got, err := svc.ListFanfics(context.Background(), spec.Reader{}, fanficparams.ListParams{Limit: 20})

	// then
	require.NoError(t, err)
	require.Len(t, got.Fanfics, 1)
	assert.Equal(t, long, got.Fanfics[0].Summary)
}

func TestListFanfics_SaysSoWhenThereAreMoreStoriesThanItCounts(t *testing.T) {
	// given a list whose count ran past the cap
	svc, m := newTestService(t)
	m.block.EXPECT().GetBlockedIDs(mock.Anything, uuid.Nil).Return(nil, nil)
	m.fanfics.EXPECT().List(mock.Anything, mock.MatchedBy(func(filter spec.FanficListFilter) bool {
		return filter.CountCap == storySearchLimit
	})).Return(nil, storySearchLimit+1, nil, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, mock.Anything).Return(model.FanficRelationsBatch{}, nil)

	// when
	got, err := svc.ListFanfics(context.Background(), spec.Reader{}, fanficparams.ListParams{Limit: 20})

	// then
	require.NoError(t, err)
	assert.Equal(t, storySearchLimit, got.Total)
	assert.True(t, got.TotalCapped)
}

func viewsByStory(counts spec.ViewCounts) map[uuid.UUID]int32 {
	out := map[uuid.UUID]int32{}
	for i, id := range counts.FanficIDs {
		out[id] = counts.Views[i]
	}

	return out
}

func TestCountViews_SavesWhatIsQueuedUntilTheServerStops(t *testing.T) {
	// given one hit queued
	svc, m := newTestService(t)
	ctx, stop := context.WithCancel(context.Background())
	story := uuid.New()
	require.NoError(t, m.queue.Push(ctx, "views:queue", story.String()))
	m.fanfics.EXPECT().SaveViewCounts(mock.Anything, spec.ViewCounts{FanficIDs: []uuid.UUID{story}, Views: []int32{1}}).Run(func(context.Context, spec.ViewCounts, ...*sql.Tx) {
		stop()
	}).Return(nil).Once()

	// when
	svc.CountViews(ctx)

	// then the save ran, which the strict mock checks
}

func TestCountQueuedViews_AddsEachStorysHitsInOneSave(t *testing.T) {
	// given two hits on one story and one on another
	svc, m := newTestService(t)
	popular, quiet := uuid.New(), uuid.New()
	require.NoError(t, m.queue.Push(context.Background(), "views:queue", popular.String(), quiet.String(), popular.String()))
	m.fanfics.EXPECT().SaveViewCounts(mock.Anything, mock.MatchedBy(func(counts spec.ViewCounts) bool {
		return assert.ObjectsAreEqual(map[uuid.UUID]int32{popular: 2, quiet: 1}, viewsByStory(counts))
	})).Return(nil)

	// when
	counted, err := svc.countQueuedViews(context.Background())

	// then
	require.NoError(t, err)
	assert.Equal(t, 3, counted)
}

func TestCountQueuedViews_PutsTheHitsBackWhenTheSaveFails(t *testing.T) {
	// given
	svc, m := newTestService(t)
	first, second := uuid.NewString(), uuid.NewString()
	require.NoError(t, m.queue.Push(context.Background(), "views:queue", first, second))
	failed := errors.New("deadlock detected")
	m.fanfics.EXPECT().SaveViewCounts(mock.Anything, mock.Anything).Return(failed)

	// when
	counted, err := svc.countQueuedViews(context.Background())

	// then
	require.ErrorIs(t, err, failed)
	assert.Zero(t, counted)
	back, popErr := m.queue.PopAll(context.Background(), "views:queue")
	require.NoError(t, popErr)
	assert.Equal(t, []string{first, second}, back)
}

func TestCountQueuedViews_SavesTheRestWhenOneEntryCannotBeRead(t *testing.T) {
	// given a story ID and a broken entry on the queue
	svc, m := newTestService(t)
	story := uuid.New()
	require.NoError(t, m.queue.Push(context.Background(), "views:queue", "nonsense", story.String()))
	m.fanfics.EXPECT().SaveViewCounts(mock.Anything, spec.ViewCounts{FanficIDs: []uuid.UUID{story}, Views: []int32{1}}).Return(nil)

	// when
	counted, err := svc.countQueuedViews(context.Background())

	// then the readable hit is saved and the broken entry is reported
	require.ErrorContains(t, err, "nonsense")
	assert.Equal(t, 2, counted)
}

func TestCountQueuedViews_SavesNothingWhenNothingIsQueued(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	counted, err := svc.countQueuedViews(context.Background())

	// then SaveViewCounts is never expected, so the mock fails the test if it is called
	require.NoError(t, err)
	assert.Zero(t, counted)
}

func TestListFanfics_CountsTheHiddenStoriesWhenAsked(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.block.EXPECT().GetBlockedIDs(mock.Anything, uuid.Nil).Return(nil, nil)
	m.fanfics.EXPECT().List(mock.Anything, mock.Anything).Return(nil, 0, nil, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, mock.Anything).Return(model.FanficRelationsBatch{}, nil)
	m.fanfics.EXPECT().CountHidden(mock.Anything, mock.MatchedBy(func(filter spec.FanficListFilter) bool {
		return filter.CountCap == storySearchLimit && slices.Equal(filter.Ratings, []string{"general", "teen"})
	})).Return(12, nil)

	// when
	got, err := svc.ListFanfics(context.Background(), spec.Reader{}, fanficparams.NewListParams(fanficparams.ListParams{Rating: "general-teen", WithHidden: true}, bounds.NewPage(20, 0)))

	// then a list where nothing is shown still says what is hidden
	require.NoError(t, err)
	assert.Equal(t, 12, got.HiddenCount)
	assert.False(t, got.HiddenCapped)
}

func TestListFanfics_CountsStoriesInOtherLanguagesAsHiddenEvenWithEveryRating(t *testing.T) {
	// given a reader who only reads English and asked for every rating on a fandom's page
	svc, m := newTestService(t)
	fandom := uuid.New()
	reader := spec.Reader{ID: uuid.New(), Languages: []string{"en"}}
	m.block.EXPECT().GetBlockedIDs(mock.Anything, reader.ID).Return(nil, nil)
	m.fanfics.EXPECT().List(mock.Anything, mock.Anything).Return(nil, 0, nil, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, mock.Anything).Return(model.FanficRelationsBatch{}, nil)
	m.fanfics.EXPECT().CountHidden(mock.Anything, mock.MatchedBy(func(filter spec.FanficListFilter) bool {
		return slices.Equal(filter.Reader.Languages, []string{"en"})
	})).Return(4, nil)

	// when
	got, err := svc.ListFanfics(context.Background(), reader, fanficparams.NewListParams(fanficparams.ListParams{CategoryID: &fandom, Rating: fanficparams.RatingAll, WithHidden: true}, bounds.NewPage(20, 0)))

	// then the fandom's stored counts cannot tell languages apart, so the stories are counted
	require.NoError(t, err)
	assert.Equal(t, 4, got.HiddenCount)
	m.categories.AssertNotCalled(t, "GetStoryCounts", mock.Anything, mock.Anything)
}

func TestListFanfics_AReaderShownEveryRatingHasNothingHiddenWithoutCounting(t *testing.T) {
	// given a signed-in reader who shows Mature stories and asked for every rating
	svc, m := newTestService(t)
	reader := uuid.New()
	m.block.EXPECT().GetBlockedIDs(mock.Anything, reader).Return(nil, nil)
	m.fanfics.EXPECT().List(mock.Anything, mock.Anything).Return(nil, 0, nil, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, mock.Anything).Return(model.FanficRelationsBatch{}, nil)

	// when
	got, err := svc.ListFanfics(context.Background(), spec.Reader{ID: reader}, fanficparams.NewListParams(fanficparams.ListParams{Rating: fanficparams.RatingAll, WithHidden: true}, bounds.NewPage(20, 0)))

	// then
	require.NoError(t, err)
	assert.Zero(t, got.HiddenCount)
	m.fanfics.AssertNotCalled(t, "CountHidden", mock.Anything, mock.Anything)
}

func TestListFanfics_AnUnfilteredFandomPageTakesItsHiddenCountFromTheFandomsCounts(t *testing.T) {
	// given a visitor on a fandom's page with no filters
	svc, m := newTestService(t)
	fandom := uuid.New()
	m.block.EXPECT().GetBlockedIDs(mock.Anything, uuid.Nil).Return(nil, nil)
	m.fanfics.EXPECT().List(mock.Anything, mock.Anything).Return(nil, 0, nil, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, mock.Anything).Return(model.FanficRelationsBatch{}, nil)
	m.categories.EXPECT().GetStoryCounts(mock.Anything, fandom).Return(&model.CategoryStoryCounts{
		Stories: 40, PublicStories: 30, MatureStories: 9, MaturePublicStories: 7, NotRatedStories: 3, NotRatedPublicStories: 2,
	}, nil)

	// when
	got, err := svc.ListFanfics(context.Background(), spec.Reader{}, fanficparams.NewListParams(fanficparams.ListParams{CategoryID: &fandom, WithHidden: true}, bounds.NewPage(20, 0)))

	// then the public Mature and Not rated stories are what a visitor does not see
	require.NoError(t, err)
	assert.Equal(t, 9, got.HiddenCount)
	m.fanfics.AssertNotCalled(t, "CountHidden", mock.Anything, mock.Anything)
}

func TestListFanfics_SaysSoWhenMoreAreHiddenThanItCounts(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.block.EXPECT().GetBlockedIDs(mock.Anything, uuid.Nil).Return(nil, nil)
	m.fanfics.EXPECT().List(mock.Anything, mock.Anything).Return(nil, 0, nil, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, mock.Anything).Return(model.FanficRelationsBatch{}, nil)
	m.fanfics.EXPECT().CountHidden(mock.Anything, mock.Anything).Return(storySearchLimit+1, nil)

	// when
	got, err := svc.ListFanfics(context.Background(), spec.Reader{}, fanficparams.ListParams{WithHidden: true, Limit: 20})

	// then
	require.NoError(t, err)
	assert.Equal(t, storySearchLimit, got.HiddenCount)
	assert.True(t, got.HiddenCapped)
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
	got, err := svc.ListFanfics(context.Background(), spec.Reader{}, fanficparams.ListParams{Query: "lantern", Limit: 20})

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
	got, err := svc.ListFanfics(context.Background(), spec.Reader{}, fanficparams.ListParams{Query: "nothing", WithFacets: true, Limit: 20})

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

func TestSuggestTags_LooksUpWhatTheWriterTyped(t *testing.T) {
	// given
	svc, m := newTestService(t)
	writer := spec.Reader{ID: uuid.New(), Languages: []string{"en"}}
	blocked := []uuid.UUID{uuid.New()}
	m.block.EXPECT().GetBlockedIDs(mock.Anything, writer.ID).Return(blocked, nil)
	m.fanfics.EXPECT().SuggestTags(mock.Anything, spec.TagSuggestionQuery{Reader: writer, ExcludeUserIDs: blocked, Search: "slow b", Limit: 8}).
		Return([]model.TagUse{{Tag: "Slow burn", StoryCount: 12, HiddenCount: 3}}, nil)

	// when
	got, err := svc.SuggestTags(context.Background(), writer, "  slow b ", bounds.NewPage(8, 0))

	// then
	require.NoError(t, err)
	assert.Equal(t, []dto.TagSuggestionResponse{{Tag: "Slow burn", StoryCount: 12, HiddenCount: 3}}, got.Tags)
}

func TestSuggestTags_NothingTypedSuggestsNothing(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	got, err := svc.SuggestTags(context.Background(), spec.Reader{ID: uuid.New()}, "   ", bounds.NewPage(8, 0))

	// then
	require.NoError(t, err)
	assert.Empty(t, got.Tags)
}

func TestValidateTags_TakesUpTo200Tags(t *testing.T) {
	// given
	svc, _ := newTestService(t)
	tags := make([]string, 0, MaxTags+1)
	for i := range MaxTags + 1 {
		tags = append(tags, fmt.Sprintf("Tag %d", i))
	}

	// when
	kept, keptErr := svc.validateTags(context.Background(), tags[:MaxTags])
	_, tooManyErr := svc.validateTags(context.Background(), tags)

	// then
	require.NoError(t, keptErr)
	assert.Len(t, kept, 200)
	assert.ErrorIs(t, tooManyErr, ErrTooManyTags)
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
	m.fanfics.EXPECT().GetChapterRef(mock.Anything, chapter).Return(nil, fmt.Errorf("get chapter ref: %w", daoerr.ErrNotFound))

	// when
	_, err := svc.ListChapterComments(context.Background(), chapter, uuid.Nil, bounds.NewPage(20, 0))

	// then
	assert.ErrorIs(t, err, ErrChapterNotFound)
}

func TestListChapterComments_HidesAMembersOnlyStorysChapterFromVisitors(t *testing.T) {
	// given
	svc, m := newTestService(t)
	chapter := uuid.New()
	story := storyRow(uuid.New(), func(r *model.FanficSummary) { r.Visibility = "registered" })
	m.fanfics.EXPECT().GetChapterRef(mock.Anything, chapter).Return(chapterRefOf(story, 2), nil)

	// when
	_, err := svc.ListChapterComments(context.Background(), chapter, uuid.Nil, bounds.NewPage(20, 0))

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestListChapterCommentLikers_HidesWhoLikedOnAMembersOnlyStoryFromVisitors(t *testing.T) {
	// given
	svc, m := newTestService(t)
	chapter := uuid.New()
	story := storyRow(uuid.New(), func(r *model.FanficSummary) { r.Visibility = "registered" })
	m.fanfics.EXPECT().GetChapterRef(mock.Anything, chapter).Return(chapterRefOf(story, 2), nil)

	// when
	_, err := svc.ListChapterCommentLikers(context.Background(), chapter, uuid.New(), uuid.Nil, bounds.NewPage(20, 0))

	// then the comment service is never asked, which its strict mock enforces
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestCreateChapterComment_RefusesAChapterOfADraft(t *testing.T) {
	// given the author looking at their own draft
	svc, m := newTestService(t)
	author := uuid.New()
	chapter := uuid.New()
	story := storyRow(author, func(r *model.FanficSummary) { r.Status = model.FanficStatusDraft })
	m.fanfics.EXPECT().GetChapterRef(mock.Anything, chapter).Return(chapterRefOf(story, 1), nil)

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
	m.fanfics.EXPECT().GetChapterRef(mock.Anything, chapter).Return(chapterRefOf(story, 3), nil)
	m.comment.EXPECT().Create(mock.Anything, spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapter}, reader, req, []upload.FileUpload(nil)).Return(created, nil)

	// when
	got, err := svc.CreateChapterComment(context.Background(), chapter, reader, req, nil)

	// then
	require.NoError(t, err)
	assert.Equal(t, created, got)
}

func TestGetChapterRef_GivesTheStoryAndChapterNumber(t *testing.T) {
	// given
	svc, m := newTestService(t)
	chapter := uuid.New()
	story := storyRow(uuid.New(), nil)
	m.fanfics.EXPECT().GetChapterRef(mock.Anything, chapter).Return(chapterRefOf(story, 7), nil)

	// when
	got, err := svc.GetChapterRef(context.Background(), chapter, uuid.Nil)

	// then
	require.NoError(t, err)
	assert.Equal(t, &dto.ChapterRefResponse{FanficID: story.ID, ChapterNum: 7}, got)
}

func TestGiveKudos_RefusesTheAuthorsOwnStory(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	row := storyRow(author, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	err := svc.GiveKudos(context.Background(), row.ID, author)

	// then
	assert.ErrorIs(t, err, ErrOwnStoryKudos)
}

func TestGiveKudos_RefusesAReaderTheAuthorBlocked(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	row := storyRow(uuid.New(), nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, reader, row.Author.ID).Return(true, nil)

	// when
	err := svc.GiveKudos(context.Background(), row.ID, reader)

	// then
	assert.ErrorIs(t, err, block.ErrUserBlocked)
}

func TestGiveKudos_RefusesWhenTheWriterHasTurnedKudosOff(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	row := storyRow(uuid.New(), nil)
	row.AllowKudos = false
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	err := svc.GiveKudos(context.Background(), row.ID, reader)

	// then
	assert.ErrorIs(t, err, ErrKudosOff)
}

func TestGiveKudos_RecordsTheReadersKudos(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	row := storyRow(uuid.New(), nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, reader, row.Author.ID).Return(false, nil)
	m.kudos.EXPECT().Add(mock.Anything, spec.FanficUserRef{UserID: reader, FanficID: row.ID}).Return(true, nil)

	// when
	err := svc.GiveKudos(context.Background(), row.ID, reader)

	// then
	require.NoError(t, err)
}

func TestGetFanfic_TellsASignedInReaderTheirKudosSubscriptionAndBookmark(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	row := storyRow(uuid.New(), nil)
	seriesID := uuid.New()
	ref := spec.FanficUserRef{UserID: reader, FanficID: row.ID}
	saved := time.Date(2026, 11, 3, 9, 0, 0, 0, time.UTC)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.fanfics.EXPECT().GetReadingProgress(mock.Anything, ref).Return(&model.ReadingProgress{FanficID: row.ID, ChapterNumber: 2, ReadThrough: 3}, nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, reader, row.Author.ID).Return(false, nil)
	m.block.EXPECT().GetBlockedIDs(mock.Anything, reader).Return(nil, nil)
	m.series.EXPECT().ListForFanfic(mock.Anything, spec.FanficSeriesLookup{FanficID: row.ID, ViewerID: reader}).Return([]model.FanficSeries{{SeriesID: seriesID, Title: "Lanterns", Position: 2, PartCount: 3}}, nil)
	m.inspire.EXPECT().ListLinks(mock.Anything, row.ID).Return(nil, nil)
	m.kudos.EXPECT().Has(mock.Anything, ref).Return(true, nil)
	m.subscribe.EXPECT().IsSubscribed(mock.Anything, reader, spec.SubscriptionTarget{TargetKind: spec.SubscriptionFanfic, TargetID: row.ID}).Return(true, nil)
	m.bookmarks.EXPECT().Get(mock.Anything, ref).Return(&model.Bookmark{Notes: "reread", IsPrivate: true, CreatedAt: saved, UpdatedAt: saved}, nil)
	m.authz.EXPECT().Can(mock.Anything, reader, authz.PermEditAnyFanfic).Return(true)

	// when
	detail, err := svc.GetFanfic(context.Background(), row.ID, Viewer{ID: reader})

	// then staff who may edit any story are told they can edit this one, but not add chapters to it
	require.NoError(t, err)
	assert.True(t, detail.CanEdit)
	assert.False(t, detail.CanAddChapter)
	assert.True(t, detail.AllowKudos)
	assert.True(t, detail.ViewerKudos)
	assert.True(t, detail.ViewerSubscribed)
	require.NotNil(t, detail.ViewerBookmark)
	assert.Equal(t, "reread", detail.ViewerBookmark.Notes)
	assert.Equal(t, []dto.FanficSeriesResponse{{ID: seriesID, Title: "Lanterns", Position: 2, PartCount: 3}}, detail.Series)
	assert.Equal(t, 2, detail.ReadingProgress)
	assert.Equal(t, 3, detail.ReadThrough)
}

func TestGetFanfic_ShowsNoBookmarkWhenTheReaderHasNone(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	row := storyRow(uuid.New(), nil)
	ref := spec.FanficUserRef{UserID: reader, FanficID: row.ID}
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.fanfics.EXPECT().GetReadingProgress(mock.Anything, ref).Return(nil, nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, reader, row.Author.ID).Return(false, nil)
	m.block.EXPECT().GetBlockedIDs(mock.Anything, reader).Return(nil, nil)
	m.series.EXPECT().ListForFanfic(mock.Anything, spec.FanficSeriesLookup{FanficID: row.ID, ViewerID: reader}).Return(nil, nil)
	m.inspire.EXPECT().ListLinks(mock.Anything, row.ID).Return(nil, nil)
	m.kudos.EXPECT().Has(mock.Anything, ref).Return(false, nil)
	m.subscribe.EXPECT().IsSubscribed(mock.Anything, reader, mock.Anything).Return(false, nil)
	m.bookmarks.EXPECT().Get(mock.Anything, ref).Return(nil, daoerr.ErrNotFound)
	m.authz.EXPECT().Can(mock.Anything, reader, authz.PermEditAnyFanfic).Return(false)

	// when
	detail, err := svc.GetFanfic(context.Background(), row.ID, Viewer{ID: reader})

	// then a reader who is not the author cannot edit it
	require.NoError(t, err)
	assert.False(t, detail.CanEdit)
	assert.Nil(t, detail.ViewerBookmark)
	assert.Empty(t, detail.Series)
}

func TestCanSeeUpload_FollowsWhoMayReadTheStory(t *testing.T) {
	author, reader := uuid.New(), uuid.New()

	tests := []struct {
		name   string
		key    string
		viewer uuid.UUID
		row    *model.Fanfic
		owner  error
		want   bool
	}{
		{name: "a cover of a published story", key: "fanfics/cover.webp", viewer: uuid.Nil, row: storyRow(author, nil), want: true},
		{name: "a picture on a members-only story, signed out", key: "fanfics/pic.webp", viewer: uuid.Nil, row: storyRow(author, func(r *model.FanficSummary) { r.Visibility = "registered" }), want: false},
		{name: "a picture on a members-only story, signed in", key: "fanfics/pic.webp", viewer: reader, row: storyRow(author, func(r *model.FanficSummary) { r.Visibility = "registered" }), want: true},
		{name: "a cover of a draft, by its author", key: "fanfics/cover.webp", viewer: author, row: storyRow(author, func(r *model.FanficSummary) { r.Status = model.FanficStatusDraft }), want: true},
		{name: "a file on no story", key: "fanfics/orphan.webp", viewer: reader, owner: daoerr.ErrNotFound, want: false},
		{name: "a file that is not a story's", key: "avatars/me.webp", viewer: uuid.Nil, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			if tt.row != nil {
				found := &model.UploadFanfic{ID: tt.row.ID, AuthorID: tt.row.Author.ID, Status: tt.row.Status, Visibility: tt.row.Visibility}
				m.fanfics.EXPECT().GetUploadFanficID(mock.Anything, "/uploads/"+tt.key).Return(found, nil)
			}
			if tt.owner != nil {
				m.fanfics.EXPECT().GetUploadFanficID(mock.Anything, "/uploads/"+tt.key).Return(nil, tt.owner)
			}

			// when
			got, err := svc.CanSeeUpload(context.Background(), tt.key, tt.viewer)

			// then
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCanSeeUpload_StoryPicturesFollowTheirStoriesOrTheirUploader(t *testing.T) {
	author, reader := uuid.New(), uuid.New()
	key := "story-images/pic.webp"

	tests := []struct {
		name   string
		viewer uuid.UUID
		uses   []model.FanficImageUse
		want   bool
	}{
		{name: "in a published story, signed out", viewer: uuid.Nil, uses: []model.FanficImageUse{{AuthorID: author, Status: statusInProgress, Visibility: DefaultVisibility}}, want: true},
		{name: "in a members-only story, signed out", viewer: uuid.Nil, uses: []model.FanficImageUse{{AuthorID: author, Status: statusInProgress, Visibility: "registered"}}, want: false},
		{name: "in a draft, by someone else", viewer: reader, uses: []model.FanficImageUse{{AuthorID: author, Status: model.FanficStatusDraft, Visibility: DefaultVisibility}}, want: false},
		{name: "in a draft and a published story", viewer: reader, uses: []model.FanficImageUse{{AuthorID: author, Status: model.FanficStatusDraft, Visibility: DefaultVisibility}, {AuthorID: author, Status: statusInProgress, Visibility: DefaultVisibility}}, want: true},
		{name: "not in any chapter, by its uploader", viewer: author, uses: []model.FanficImageUse{{AuthorID: author, Unused: true}}, want: true},
		{name: "not in any chapter, by someone else", viewer: reader, uses: []model.FanficImageUse{{AuthorID: author, Unused: true}}, want: false},
		{name: "gone from every chapter and from its uploader", viewer: author, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			m.fanfics.EXPECT().ListImageUses(mock.Anything, "/uploads/"+key).Return(tt.uses, nil)
			m.authz.EXPECT().Can(mock.Anything, tt.viewer, authz.PermEditAnyFanfic).Return(false).Maybe()

			// when
			got, err := svc.CanSeeUpload(context.Background(), key, tt.viewer)

			// then
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCreateChapter_TurnsPicturesFromElsewhereIntoPicturesToUpload(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	row := storyRow(author, func(r *model.FanficSummary) { r.Status = model.FanficStatusDraft })
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.fanfics.EXPECT().ListOwnedImages(mock.Anything, spec.ImageOwnership{OwnerIDs: []uuid.UUID{author}, URLs: []string{"/uploads/story-images/a_1.webp"}}).Return([]string{"/uploads/story-images/a_1.webp"}, nil)
	m.fanfics.EXPECT().CreateChapterWithCount(mock.Anything, mock.MatchedBy(func(s spec.NewChapter) bool {
		return s.AuthorID == author &&
			assert.ObjectsAreEqual([]string{"/uploads/story-images/a_1.webp"}, s.Images) &&
			s.WaitingPictures == 3 &&
			s.Body == `<p>One</p><img src="/uploads/story-images/a_1.webp" alt="A"><img data-picture-waiting="https://example.com/hotlinked.png" alt=""><img data-picture-waiting="" alt=""><img data-picture-waiting="" alt=""><p>Two</p>`
	})).Return(uuid.New(), nil)

	// when
	_, err := svc.CreateChapter(context.Background(), row.ID, author, dto.CreateChapterRequest{
		Body: `<p>One</p><img src="/uploads/story-images/a_1.webp" alt="A"><img src="https://example.com/hotlinked.png"><img src="/uploads/avatars/someone.webp"><img src="/uploads/story-images/../avatars/x.webp"><p>Two</p>`,
	})

	// then
	require.NoError(t, err)
}

func TestCreateChapter_TurnsSomeoneElsesPictureIntoAPictureToUpload(t *testing.T) {
	// given a chapter using one picture of the writer's and one copied from another writer's story
	svc, m := newTestService(t)
	author := uuid.New()
	row := storyRow(author, func(r *model.FanficSummary) { r.Status = model.FanficStatusDraft })
	mine, theirs := "/uploads/story-images/mine_1.webp", "/uploads/story-images/theirs_1.webp"
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.fanfics.EXPECT().ListOwnedImages(mock.Anything, spec.ImageOwnership{OwnerIDs: []uuid.UUID{author}, URLs: []string{mine, theirs}}).Return([]string{mine}, nil)
	m.fanfics.EXPECT().CreateChapterWithCount(mock.Anything, mock.MatchedBy(func(s spec.NewChapter) bool {
		return assert.ObjectsAreEqual([]string{mine}, s.Images) &&
			s.WaitingPictures == 1 &&
			s.Body == `<img src="`+mine+`" alt="Mine"><img data-picture-waiting="" alt="Theirs">`
	})).Return(uuid.New(), nil)

	// when
	_, err := svc.CreateChapter(context.Background(), row.ID, author, dto.CreateChapterRequest{
		Body: `<img src="` + mine + `" alt="Mine"><img src="` + theirs + `" alt="Theirs">`,
	})

	// then
	require.NoError(t, err)
}

func TestUpdateChapter_LetsStaffPlaceTheirOwnPictureInSomeonesChapter(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author, staff, chapterID := uuid.New(), uuid.New(), uuid.New()
	row := storyRow(author, nil)
	picture := "/uploads/story-images/staff_1.webp"
	m.fanfics.EXPECT().GetChapterRef(mock.Anything, chapterID).Return(chapterRefOf(row, 1), nil)
	m.authz.EXPECT().Can(mock.Anything, staff, authz.PermEditAnyFanfic).Return(true)
	m.fanfics.EXPECT().ListOwnedImages(mock.Anything, spec.ImageOwnership{OwnerIDs: []uuid.UUID{author, staff}, URLs: []string{picture}}).Return([]string{picture}, nil)
	m.fanfics.EXPECT().UpdateChapterWithCount(mock.Anything, mock.MatchedBy(func(s spec.ChapterUpdate) bool {
		return s.AuthorID == author && s.EditorID == staff && assert.ObjectsAreEqual([]string{picture}, s.Images)
	})).Return(nil, nil)
	m.upload.EXPECT().Delete(mock.Anything).Return()
	m.audit.EXPECT().Create(mock.Anything, mock.Anything).Return(nil).Maybe()

	// when
	err := svc.UpdateChapter(context.Background(), chapterID, staff, dto.UpdateChapterRequest{Body: `<img src="` + picture + `" alt="">`})

	// then
	require.NoError(t, err)
}

func TestUpdateChapter_DeletesThePicturesTakenOut(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author, chapterID := uuid.New(), uuid.New()
	row := storyRow(author, nil)
	m.fanfics.EXPECT().GetChapterRef(mock.Anything, chapterID).Return(chapterRefOf(row, 1), nil)
	m.fanfics.EXPECT().UpdateChapterWithCount(mock.Anything, mock.Anything).Return([]string{"/uploads/story-images/old_1.webp"}, nil)
	m.upload.EXPECT().Delete([]string{"/uploads/story-images/old_1.webp"}).Return()

	// when
	err := svc.UpdateChapter(context.Background(), chapterID, author, dto.UpdateChapterRequest{Body: "<p>No picture now.</p>"})

	// then
	require.NoError(t, err)
}

func TestUpdateChapter_PassesOnWhetherTheWriterShowsItAsAnUpdate(t *testing.T) {
	tests := []struct {
		name  string
		shown bool
	}{
		{name: "left unticked", shown: false},
		{name: "ticked", shown: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			author, chapterID := uuid.New(), uuid.New()
			row := storyRow(author, nil)
			m.fanfics.EXPECT().GetChapterRef(mock.Anything, chapterID).Return(chapterRefOf(row, 1), nil)
			m.fanfics.EXPECT().UpdateChapterWithCount(mock.Anything, mock.MatchedBy(func(s spec.ChapterUpdate) bool {
				return s.ShowAsUpdate == tt.shown
			})).Return(nil, nil)
			m.upload.EXPECT().Delete(mock.Anything).Return()

			// when
			err := svc.UpdateChapter(context.Background(), chapterID, author, dto.UpdateChapterRequest{Body: "<p>Rewritten.</p>", ShowAsUpdate: tt.shown})

			// then
			require.NoError(t, err)
		})
	}
}

func TestMoveOnProfile_MovesTheWritersStoryToThePlaceTheyChose(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	row := storyRow(author, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.fanfics.EXPECT().ReorderProfile(mock.Anything, spec.FanficProfileMove{ID: row.ID, AuthorID: author, Place: 2}).Return(nil)

	// when
	err := svc.MoveOnProfile(context.Background(), row.ID, author, 2)

	// then
	require.NoError(t, err)
}

func TestMoveOnProfile_SaysAStoryDeletedMeanwhileIsNotFound(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	row := storyRow(author, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.fanfics.EXPECT().ReorderProfile(mock.Anything, mock.Anything).Return(fmt.Errorf("place story on profile: %w", daoerr.ErrNotFound))

	// when
	err := svc.MoveOnProfile(context.Background(), row.ID, author, 1)

	// then
	require.ErrorIs(t, err, ErrNotFound)
}

func TestMoveOnProfile_OnlyTheWriterMovesTheirStory(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := storyRow(uuid.New(), nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	err := svc.MoveOnProfile(context.Background(), row.ID, uuid.New(), 1)

	// then
	require.ErrorIs(t, err, ErrNotAuthor)
}

func TestMoveOnProfile_RefusesAPlaceBeforeTheTop(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	err := svc.MoveOnProfile(context.Background(), uuid.New(), uuid.New(), 0)

	// then
	require.ErrorIs(t, err, ErrInvalidProfilePlace)
}

func TestAuthorSort_UsesTheWritersOrderUnlessLastUpdatedIsAsked(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "nothing asked", raw: "", want: fanficparams.SortProfile},
		{name: "last updated", raw: fanficparams.SortUpdated, want: fanficparams.SortUpdated},
		{name: "a sort profiles do not offer", raw: fanficparams.SortHits, want: fanficparams.SortProfile},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := authorSort(tt.raw)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDeleteChapter_DeletesItsPictures(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author, chapterID := uuid.New(), uuid.New()
	row := storyRow(author, nil)
	m.fanfics.EXPECT().GetChapterRef(mock.Anything, chapterID).Return(chapterRefOf(row, 1), nil)
	m.fanfics.EXPECT().DeleteChapterWithCount(mock.Anything, chapterID).Return([]string{"/uploads/story-images/a_1.webp"}, nil)
	m.upload.EXPECT().Delete([]string{"/uploads/story-images/a_1.webp"}).Return()
	m.audit.EXPECT().Create(mock.Anything, mock.Anything).Return(nil).Maybe()

	// when
	err := svc.DeleteChapter(context.Background(), chapterID, author)

	// then
	require.NoError(t, err)
}

func TestExpireUnusedImages_DeletesPicturesLeftUnsavedForADay(t *testing.T) {
	// given
	svc, m := newTestService(t)
	before := time.Now().Add(-unusedImageLifetime)
	m.fanfics.EXPECT().ExpireUnusedImages(mock.Anything, mock.MatchedBy(func(cutoff time.Time) bool {
		return !cutoff.Before(before) && cutoff.Before(time.Now().Add(-unusedImageLifetime+time.Minute))
	})).Return([]string{"/uploads/story-images/a_1.webp", "/uploads/story-images/b_1.webp"}, nil)
	m.upload.EXPECT().Delete([]string{"/uploads/story-images/a_1.webp", "/uploads/story-images/b_1.webp"}).Return()

	// when
	deleted, err := svc.ExpireUnusedImages(context.Background())

	// then
	require.NoError(t, err)
	assert.Equal(t, 2, deleted)
}

func TestKeptStoryImages_AnswersOnlyForTheWritersOwnPictures(t *testing.T) {
	// given
	svc, m := newTestService(t)
	writer := uuid.New()
	urls := []string{"/uploads/story-images/kept_1.webp", "/uploads/story-images/gone_1.webp"}
	m.fanfics.EXPECT().ListOwnedImages(mock.Anything, spec.ImageOwnership{OwnerIDs: []uuid.UUID{writer}, URLs: urls}).Return([]string{urls[0]}, nil)

	// when
	kept, err := svc.KeptStoryImages(context.Background(), writer, urls)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{urls[0]}, kept)
}

func TestCreateChapter_TellsSubscribersAboutAChapterOfAPostedStory(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	row := storyRow(author, nil)
	chapterID := uuid.New()
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.fanfics.EXPECT().CreateChapterWithCount(mock.Anything, mock.Anything).Return(chapterID, nil)
	m.fanfics.EXPECT().GetChapterRef(mock.Anything, chapterID).Return(chapterRefOf(row, 4), nil)
	m.subscribe.EXPECT().ChapterPosted(mock.Anything, subscription.StoryRef{ID: row.ID, AuthorID: author, Title: row.Title, Language: row.Language}, chapterID, 4).Return()

	// when
	id, err := svc.CreateChapter(context.Background(), row.ID, author, dto.CreateChapterRequest{Body: "<p>More.</p>"})

	// then
	require.NoError(t, err)
	assert.Equal(t, chapterID, id)
}

func TestCreateChapter_SavesTrimmedNotesAroundTheChapter(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	row := storyRow(author, func(r *model.FanficSummary) { r.Status = model.FanficStatusDraft })
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.fanfics.EXPECT().CreateChapterWithCount(mock.Anything, mock.MatchedBy(func(s spec.NewChapter) bool {
		return s.NotesBefore == "Written for a prompt." && s.NotesAfter == "Thanks for reading."
	})).Return(uuid.New(), nil)

	// when
	_, err := svc.CreateChapter(context.Background(), row.ID, author, dto.CreateChapterRequest{
		Body:        "<p>More.</p>",
		NotesBefore: "  Written for a prompt.\n",
		NotesAfter:  "Thanks for reading.  ",
	})

	// then
	require.NoError(t, err)
}

func TestCreateChapter_RefusesNotesOverTheLimit(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	row := storyRow(author, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	_, err := svc.CreateChapter(context.Background(), row.ID, author, dto.CreateChapterRequest{
		Body:       "<p>More.</p>",
		NotesAfter: strings.Repeat("あ", MaxNotesRunes+1),
	})

	// then
	require.ErrorIs(t, err, ErrChapterNotesTooLong)
}

func TestCreateChapter_KeepsQuietAboutADraft(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	row := storyRow(author, func(r *model.FanficSummary) { r.Status = model.FanficStatusDraft })
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.fanfics.EXPECT().CreateChapterWithCount(mock.Anything, mock.Anything).Return(uuid.New(), nil)

	// when
	_, err := svc.CreateChapter(context.Background(), row.ID, author, dto.CreateChapterRequest{Body: "<p>More.</p>"})

	// then no subscriber call is expected
	require.NoError(t, err)
}
