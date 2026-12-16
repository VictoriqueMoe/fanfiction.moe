package fanfic

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"time"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/character"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/dto"
	fanficparams "fanfiction.moe/internal/fanfic/params"
	"fanfiction.moe/internal/logger"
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
)

const (
	DefaultLanguage     = "en"
	DefaultRating       = "not_rated"
	DefaultVisibility   = "public"
	VisibilityUnlisted  = "unlisted"
	visibilityMembers   = "registered"
	MaxFanficTagRunes   = 120
	MaxTags             = 200
	maxGenreRunes       = 30
	maxCategories       = 2
	MaxCharacters       = 20
	MaxPairings         = MaxCharacters * (MaxCharacters - 1) / 2
	maxInspirations     = 5
	MaxTitleRunes       = 200
	MaxSummaryRunes     = 1250
	MaxNotesRunes       = 5000
	maxBodyBytes        = 2 << 20
	readingListLimit    = 12
	storySearchLimit    = 1000
	statusInProgress    = "in_progress"
	warningNoneApply    = "none_apply"
	warningNotChosen    = "choose_not_to_use"
	coverSubDir         = "fanfics"
	storyImageSubDir    = "story-images"
	unusedImageLifetime = 24 * time.Hour
)

var (
	ValidRatings = map[string]bool{
		"general": true, "teen": true, "mature": true, "explicit": true, "not_rated": true,
	}

	ValidWarnings = map[string]bool{
		warningNoneApply: true, warningNotChosen: true, "graphic_violence": true,
		"major_character_death": true, "non_con": true, "underage": true,
	}

	ValidVisibility = map[string]bool{
		DefaultVisibility: true, visibilityMembers: true, VisibilityUnlisted: true,
	}

	storyImageName = regexp.MustCompile(`^[A-Za-z0-9_-]+\.[A-Za-z0-9]+$`)
)

type (
	Viewer struct {
		ID       uuid.UUID
		Identity string
	}

	Service interface {
		CreateFanfic(ctx context.Context, userID uuid.UUID, req dto.CreateFanficRequest) (uuid.UUID, error)
		GetFanfic(ctx context.Context, id uuid.UUID, viewer Viewer) (*dto.FanficDetailResponse, error)
		UpdateFanfic(ctx context.Context, id, userID uuid.UUID, req dto.UpdateFanficRequest) error
		DeleteFanfic(ctx context.Context, id, userID uuid.UUID) error
		StoryForDownload(ctx context.Context, id, viewerID uuid.UUID) (*model.FanficWhole, error)
		CanSeeUpload(ctx context.Context, key string, viewerID uuid.UUID) (bool, error)
		ListFanfics(ctx context.Context, reader spec.Reader, params fanficparams.ListParams) (*dto.FanficListResponse, error)
		ListFanficsByAuthor(ctx context.Context, authorID uuid.UUID, reader spec.Reader, query dto.AuthorFanficsQuery, page bounds.Page) (*dto.FanficListResponse, error)
		MoveOnProfile(ctx context.Context, id, userID uuid.UUID, place int) error
		ListReading(ctx context.Context, reader spec.Reader) (*dto.ReadingListResponse, error)
		ListReadingShelf(ctx context.Context, reader spec.Reader, finished bool, search string, page bounds.Page) (*dto.FanficListResponse, error)
		RecordReading(ctx context.Context, fanficID, userID uuid.UUID, chapterNumber int) (*dto.ReadingStateResponse, error)
		MarkRead(ctx context.Context, fanficID, userID uuid.UUID, chapterNumber int) (*dto.ReadingStateResponse, error)
		MarkUnread(ctx context.Context, fanficID, userID uuid.UUID, chapterNumber int) (*dto.ReadingStateResponse, error)
		ForgetReading(ctx context.Context, fanficID, userID uuid.UUID) error
		ListFanficsByIDs(ctx context.Context, reader spec.Reader, ids []uuid.UUID) ([]dto.FanficResponse, error)
		CountHiddenByIDs(ctx context.Context, reader spec.Reader, ids []uuid.UUID) (int, error)
		GiveKudos(ctx context.Context, fanficID, userID uuid.UUID) error
		TakeBackKudos(ctx context.Context, fanficID, userID uuid.UUID) error
		UploadCoverImage(ctx context.Context, fanficID, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error)
		RemoveCoverImage(ctx context.Context, fanficID, userID uuid.UUID) error
		UploadStoryImage(ctx context.Context, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error)
		KeptStoryImages(ctx context.Context, userID uuid.UUID, urls []string) ([]string, error)
		ExpireUnusedImages(ctx context.Context) (int, error)

		CreateChapter(ctx context.Context, fanficID, userID uuid.UUID, req dto.CreateChapterRequest) (uuid.UUID, error)
		GetChapter(ctx context.Context, fanficID uuid.UUID, chapterNumber int, viewerID uuid.UUID) (*dto.FanficChapterResponse, error)
		UpdateChapter(ctx context.Context, chapterID, userID uuid.UUID, req dto.UpdateChapterRequest) error
		DeleteChapter(ctx context.Context, chapterID, userID uuid.UUID) error

		GetLanguages(ctx context.Context) ([]dto.LanguageResponse, error)
		GetGenres(ctx context.Context) (*dto.GenreListResponse, error)
		AddGenre(ctx context.Context, actorID uuid.UUID, req dto.CreateGenreRequest) error
		SuggestTags(ctx context.Context, reader spec.Reader, search string, page bounds.Page) (*dto.TagSuggestionListResponse, error)

		ListComments(ctx context.Context, fanficID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error)
		ListCommentLikers(ctx context.Context, fanficID, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error)
		ListInspired(ctx context.Context, id uuid.UUID, reader spec.Reader, page bounds.Page) (*dto.InspirationListResponse, error)
		CreateComment(ctx context.Context, fanficID, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error)
		ListChapterComments(ctx context.Context, chapterID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error)
		ListChapterCommentLikers(ctx context.Context, chapterID, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error)
		CreateChapterComment(ctx context.Context, chapterID, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error)
		GetChapterRef(ctx context.Context, chapterID, viewerID uuid.UUID) (*dto.ChapterRefResponse, error)
		PruneViews(ctx context.Context) (int64, error)
		CountViews(ctx context.Context)
	}

	service struct {
		fanficRepo      repository.FanficRepository
		searchRepo      repository.SearchRepository
		categoryRepo    repository.CategoryRepository
		characterRepo   repository.CharacterRepository
		categories      category.Service
		characters      character.Service
		userRepo        repository.UserRepository
		auditRepo       repository.AuditLogRepository
		authz           authz.Service
		blockSvc        block.Service
		mentionSvc      mention.Service
		commentSvc      comment.Service
		uploadSvc       upload.Service
		settingsSvc     settings.Service
		contentFilter   *contentfilter.Manager
		viewHasher      *viewhash.Hasher
		kudosRepo       repository.KudosRepository
		bookmarkRepo    repository.BookmarkRepository
		seriesRepo      repository.SeriesRepository
		subscriptions   subscription.Service
		inspirationRepo repository.InspirationRepository
		notification    notification.Service
		cache           *cache.Manager
		now             func() time.Time
	}
)

func NewService(
	fanficRepo repository.FanficRepository,
	searchRepo repository.SearchRepository,
	categoryRepo repository.CategoryRepository,
	characterRepo repository.CharacterRepository,
	categories category.Service,
	characters character.Service,
	userRepo repository.UserRepository,
	auditRepo repository.AuditLogRepository,
	authzSvc authz.Service,
	blockSvc block.Service,
	mentionSvc mention.Service,
	commentSvc comment.Service,
	uploadSvc upload.Service,
	settingsSvc settings.Service,
	contentFilter *contentfilter.Manager,
	viewHasher *viewhash.Hasher,
	kudosRepo repository.KudosRepository,
	bookmarkRepo repository.BookmarkRepository,
	seriesRepo repository.SeriesRepository,
	subscriptions subscription.Service,
	inspirationRepo repository.InspirationRepository,
	notificationSvc notification.Service,
	cacheManager *cache.Manager,
) Service {
	return &service{
		inspirationRepo: inspirationRepo,
		notification:    notificationSvc,
		cache:           cacheManager,
		kudosRepo:       kudosRepo,
		bookmarkRepo:    bookmarkRepo,
		seriesRepo:      seriesRepo,
		subscriptions:   subscriptions,
		fanficRepo:      fanficRepo,
		searchRepo:      searchRepo,
		categoryRepo:    categoryRepo,
		characterRepo:   characterRepo,
		categories:      categories,
		characters:      characters,
		userRepo:        userRepo,
		auditRepo:       auditRepo,
		authz:           authzSvc,
		blockSvc:        blockSvc,
		mentionSvc:      mentionSvc,
		commentSvc:      commentSvc,
		uploadSvc:       uploadSvc,
		settingsSvc:     settingsSvc,
		contentFilter:   contentFilter,
		viewHasher:      viewHasher,
		now:             time.Now,
	}
}

func (s *service) writeAudit(ctx context.Context, entry audit.NewEntry) {
	if err := s.auditRepo.Create(ctx, entry); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("action", string(entry.Action)).Msg("failed to write audit log")
	}
}

func (s *service) canEditAny(ctx context.Context, viewerID uuid.UUID) bool {
	return viewerID != uuid.Nil && s.authz.Can(ctx, viewerID, authz.PermEditAnyFanfic)
}

func (s *service) readable(ctx context.Context, authorID uuid.UUID, status, visibility string, viewerID uuid.UUID) (bool, error) {
	if authorID == viewerID {
		return true, nil
	}

	if status == model.FanficStatusDraft {
		return s.canEditAny(ctx, viewerID), nil
	}

	if visibility == visibilityMembers && viewerID == uuid.Nil {
		return false, nil
	}

	author, err := s.userRepo.GetByID(ctx, authorID)
	if err != nil {
		return false, fmt.Errorf("story author: %w", err)
	}
	if author != nil && author.BannedAt != nil {
		return s.canEditAny(ctx, viewerID), nil
	}

	return true, nil
}

func (s *service) seesAnonymousWriter(ctx context.Context, authorID, viewerID uuid.UUID) bool {
	return authorID == viewerID || s.canEditAny(ctx, viewerID)
}

func (s *service) loadReadable(ctx context.Context, id, viewerID uuid.UUID) (*model.Fanfic, error) {
	row, err := s.fanficRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ErrNotFound
	}

	readable, err := s.readable(ctx, row.Author.ID, row.Status, row.Visibility, viewerID)
	if err != nil {
		return nil, err
	}
	if !readable {
		return nil, ErrNotFound
	}

	return row, nil
}

func (s *service) authorise(ctx context.Context, id, userID uuid.UUID, perm authz.Permission) (*model.Fanfic, error) {
	story, err := s.fanficRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if story == nil {
		return nil, ErrNotFound
	}

	if story.Author.ID != userID && !s.authz.Can(ctx, userID, perm) {
		return nil, ErrNotAuthor
	}

	return story, nil
}
