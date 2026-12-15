package controllers

import (
	"context"
	"errors"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	fanficsvc "fanfiction.moe/internal/fanfic"
	fanficparams "fanfiction.moe/internal/fanfic/params"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/upload"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	fanficListDefaultLimit = 20
)

var (
	fanficBadRequests = []error{
		fanficsvc.ErrEmptyTitle,
		fanficsvc.ErrTitleTooLong,
		fanficsvc.ErrSummaryTooLong,
		fanficsvc.ErrNotesTooLong,
		fanficsvc.ErrChapterNotesTooLong,
		fanficsvc.ErrEmptyBody,
		fanficsvc.ErrBodyTooLong,
		fanficsvc.ErrUnknownGenre,
		fanficsvc.ErrEmptyGenre,
		fanficsvc.ErrGenreTooLong,
		fanficsvc.ErrTooManyTags,
		fanficsvc.ErrTagTooLong,
		fanficsvc.ErrInvalidRating,
		fanficsvc.ErrInvalidWarning,
		fanficsvc.ErrWarningConflict,
		fanficsvc.ErrInvalidStatus,
		fanficsvc.ErrInvalidVisibility,
		fanficsvc.ErrInvalidLanguage,
		fanficsvc.ErrTooManyCategories,
		fanficsvc.ErrUnknownCategory,
		fanficsvc.ErrTooManyCharacters,
		fanficsvc.ErrUnknownCharacter,
		fanficsvc.ErrInvalidPairing,
		fanficsvc.ErrTooManyPairings,
		fanficsvc.ErrDuplicatePairing,
		fanficsvc.ErrInvalidChapterPage,
		fanficsvc.ErrInvalidProfilePlace,
		fanficsvc.ErrClosedUniverse,
		fanficsvc.ErrDeletedUniverse,
		fanficsvc.ErrClosedCharacter,
		fanficsvc.ErrTooManyInspirations,
		fanficsvc.ErrUnknownInspiration,
		fanficsvc.ErrOwnStoryKudos,
		fanficsvc.ErrKudosOff,
	}

	readingShelves = map[string]bool{"in-progress": false, "finished": true}
)

func (s *Service) getAllFanficRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupListFanfics,
		s.setupGetFanfic,
		s.setupCreateFanfic,
		s.setupUpdateFanfic,
		s.setupDeleteFanfic,
		s.setupUploadFanficCover,
		s.setupDeleteFanficCover,
		s.setupUploadStoryImage,
		s.setupKeptStoryImages,
		s.setupGetFanficChapter,
		s.setupCreateFanficChapter,
		s.setupUpdateFanficChapter,
		s.setupDeleteFanficChapter,
		s.setupListFanficComments,
		s.setupListInspiredFanfics,
		s.setupCreateFanficComment,
		s.setupGetChapterRef,
		s.setupListChapterComments,
		s.setupCreateChapterComment,
		s.setupGetFanficLanguages,
		s.setupGetFanficGenres,
		s.setupCreateFanficGenre,
		s.setupSuggestFanficTags,
		s.setupListUserFanfics,
		s.setupMoveFanficOnProfile,
		s.setupListReading,
		s.setupListReadingShelf,
		s.setupRecordReading,
		s.setupMarkRead,
		s.setupMarkUnread,
		s.setupForgetReading,
		s.setupPassReadCheck,
		s.setupGiveKudos,
		s.setupTakeBackKudos,
	}
}

func (s *Service) setupListFanfics(r fiber.Router) {
	r.Get("/fanfics", s.optionalAuth(), s.RateLimiter.LimitReads(s.CrawlerChecker), s.listFanfics)
}

func (s *Service) setupGetFanfic(r fiber.Router) {
	r.Get("/fanfics/:id", s.optionalAuth(), s.RateLimiter.LimitReads(s.CrawlerChecker), s.getFanfic)
}

func (s *Service) setupCreateFanfic(r fiber.Router) {
	r.Post("/fanfics", s.requireAuth(), s.createFanfic)
}

func (s *Service) setupUpdateFanfic(r fiber.Router) {
	r.Put("/fanfics/:id", s.requireAuth(), s.updateFanfic)
}

func (s *Service) setupDeleteFanfic(r fiber.Router) {
	r.Delete("/fanfics/:id", s.requireAuth(), s.deleteFanfic)
}

func (s *Service) setupUploadFanficCover(r fiber.Router) {
	r.Post("/fanfics/:id/cover", s.requireAuth(), s.limitUploads(), s.uploadFanficCover)
}

func (s *Service) setupDeleteFanficCover(r fiber.Router) {
	r.Delete("/fanfics/:id/cover", s.requireAuth(), s.deleteFanficCover)
}

func (s *Service) setupUploadStoryImage(r fiber.Router) {
	r.Post("/fanfics/images", s.requireAuth(), s.limitUploads(), s.uploadStoryImage)
}

func (s *Service) setupKeptStoryImages(r fiber.Router) {
	r.Post("/fanfics/images/kept", s.requireAuth(), s.keptStoryImages)
}

func (s *Service) setupGetFanficChapter(r fiber.Router) {
	r.Get("/fanfics/:id/chapters/:number", s.optionalAuth(), s.RateLimiter.LimitReads(s.CrawlerChecker), s.getFanficChapter)
}

func (s *Service) setupCreateFanficChapter(r fiber.Router) {
	r.Post("/fanfics/:id/chapters", s.requireAuth(), s.createFanficChapter)
}

func (s *Service) setupUpdateFanficChapter(r fiber.Router) {
	r.Put("/fanfic-chapters/:id", s.requireAuth(), s.updateFanficChapter)
}

func (s *Service) setupDeleteFanficChapter(r fiber.Router) {
	r.Delete("/fanfic-chapters/:id", s.requireAuth(), s.deleteFanficChapter)
}

func (s *Service) setupListFanficComments(r fiber.Router) {
	r.Get("/fanfics/:id/comments", s.optionalAuth(), s.RateLimiter.LimitComments(s.CrawlerChecker), s.listFanficComments)
	r.Get("/fanfics/:id/comments/:commentId/likes", s.optionalAuth(), s.RateLimiter.LimitReads(s.CrawlerChecker), s.commentLikers(s.FanficService.ListCommentLikers, fanficError))
}

func (s *Service) setupListInspiredFanfics(r fiber.Router) {
	r.Get("/fanfics/:id/inspired", s.optionalAuth(), s.listInspiredFanfics)
}

func (s *Service) setupCreateFanficComment(r fiber.Router) {
	r.Post("/fanfics/:id/comments", s.requireAuth(), s.limitUploads(), s.createFanficComment)
}

func (s *Service) setupGetChapterRef(r fiber.Router) {
	r.Get("/fanfic-chapters/:id", s.optionalAuth(), s.getChapterRef)
}

func (s *Service) setupListChapterComments(r fiber.Router) {
	r.Get("/fanfic-chapters/:id/comments", s.optionalAuth(), s.RateLimiter.LimitComments(s.CrawlerChecker), s.listChapterComments)
	r.Get("/fanfic-chapters/:id/comments/:commentId/likes", s.optionalAuth(), s.RateLimiter.LimitReads(s.CrawlerChecker), s.commentLikers(s.FanficService.ListChapterCommentLikers, fanficError))
}

func (s *Service) setupCreateChapterComment(r fiber.Router) {
	r.Post("/fanfic-chapters/:id/comments", s.requireAuth(), s.limitUploads(), s.createChapterComment)
}

func (s *Service) setupGetFanficLanguages(r fiber.Router) {
	r.Get("/fanfic-languages", s.getFanficLanguages)
}

func (s *Service) setupGetFanficGenres(r fiber.Router) {
	r.Get("/fanfic-genres", s.getFanficGenres)
}

func (s *Service) setupCreateFanficGenre(r fiber.Router) {
	r.Post("/fanfic-genres", s.requirePerm(authz.PermManageSettings), s.createFanficGenre)
}

func (s *Service) setupSuggestFanficTags(r fiber.Router) {
	r.Get("/fanfic-tags", s.requireAuth(), s.suggestFanficTags)
}

func (s *Service) setupListUserFanfics(r fiber.Router) {
	r.Get("/users/:username/fanfics", s.optionalAuth(), s.RateLimiter.LimitReads(s.CrawlerChecker), s.listUserFanfics)
}

func (s *Service) setupMoveFanficOnProfile(r fiber.Router) {
	r.Put("/fanfics/:id/profile-position", s.requireAuth(), s.moveFanficOnProfile)
}

func (s *Service) setupListReading(r fiber.Router) {
	r.Get("/me/reading", s.requireAuth(), s.listReading)
}

func (s *Service) setupListReadingShelf(r fiber.Router) {
	r.Get("/me/reading/:shelf", s.requireAuth(), s.listReadingShelf)
}

func (s *Service) setupRecordReading(r fiber.Router) {
	r.Put("/fanfics/:id/reading", s.requireAuth(), s.recordReading)
}

func (s *Service) setupMarkRead(r fiber.Router) {
	r.Put("/fanfics/:id/read-through", s.requireAuth(), s.markRead)
}

func (s *Service) setupMarkUnread(r fiber.Router) {
	r.Put("/fanfics/:id/unread-from", s.requireAuth(), s.markUnread)
}

func (s *Service) setupForgetReading(r fiber.Router) {
	r.Delete("/fanfics/:id/reading", s.requireAuth(), s.forgetReading)
}

func (s *Service) setupPassReadCheck(r fiber.Router) {
	r.Post("/reads/challenge", s.optionalAuth(), middleware.RequireTurnstile(s.SettingsService), s.RateLimiter.PassReadCheck())
}

func (s *Service) setupGiveKudos(r fiber.Router) {
	r.Post("/fanfics/:id/kudos", s.requireAuth(), s.giveKudos)
}

func (s *Service) setupTakeBackKudos(r fiber.Router) {
	r.Delete("/fanfics/:id/kudos", s.requireAuth(), s.takeBackKudos)
}

func (s *Service) listReading(ctx fiber.Ctx) error {
	result, err := s.FanficService.ListReading(ctx.Context(), utils.Reader(ctx))
	if err != nil {
		return fanficError(ctx, err, "failed to list your reading")
	}

	return ctx.JSON(result)
}

func (s *Service) listReadingShelf(ctx fiber.Ctx) error {
	finished, ok := readingShelves[ctx.Params("shelf")]
	if !ok {
		return utils.NotFound(ctx, "shelf not found")
	}

	result, err := s.FanficService.ListReadingShelf(ctx.Context(), utils.Reader(ctx), finished, utils.SearchTerm(ctx), utils.Page(ctx, bounds.DefaultLimit))
	if err != nil {
		return fanficError(ctx, err, "failed to list your reading")
	}

	return ctx.JSON(result)
}

func (s *Service) recordReading(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.ReadingProgressRequest](ctx)
	if !ok {
		return nil
	}

	result, err := s.FanficService.RecordReading(ctx.Context(), id, utils.UserID(ctx), req.ChapterNumber)
	if err != nil {
		return fanficError(ctx, err, "failed to save your place")
	}

	return ctx.JSON(result)
}

func (s *Service) markRead(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.ReadingProgressRequest](ctx)
	if !ok {
		return nil
	}

	result, err := s.FanficService.MarkRead(ctx.Context(), id, utils.UserID(ctx), req.ChapterNumber)
	if err != nil {
		return fanficError(ctx, err, "failed to mark the story read")
	}

	return ctx.JSON(result)
}

func (s *Service) markUnread(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.ReadingProgressRequest](ctx)
	if !ok {
		return nil
	}

	result, err := s.FanficService.MarkUnread(ctx.Context(), id, utils.UserID(ctx), req.ChapterNumber)
	if err != nil {
		return fanficError(ctx, err, "failed to mark the chapters unread")
	}

	return ctx.JSON(result)
}

func (s *Service) forgetReading(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.FanficService.ForgetReading(ctx.Context(), id, utils.UserID(ctx)); err != nil {
		return fanficError(ctx, err, "failed to mark the story unread")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func fanficError(ctx fiber.Ctx, err error, failure string) error {
	if utils.MapFilterError(ctx, err) {
		return nil
	}

	for _, bad := range fanficBadRequests {
		if errors.Is(err, bad) {
			return utils.BadRequest(ctx, err.Error())
		}
	}

	if errors.Is(err, fanficsvc.ErrNotAuthor) {
		return utils.Forbidden(ctx, err.Error())
	}
	if errors.Is(err, fanficsvc.ErrGenreExists) {
		return utils.Conflict(ctx, err.Error())
	}
	if errors.Is(err, block.ErrUserBlocked) {
		return utils.Forbidden(ctx, "user is blocked")
	}
	if errors.Is(err, fanficsvc.ErrChapterNotFound) {
		return utils.NotFound(ctx, "chapter not found")
	}
	if errors.Is(err, fanficsvc.ErrNotFound) {
		return utils.NotFound(ctx, "story not found")
	}
	if utils.IsUploadRejection(err) {
		return utils.UploadRejected(ctx, err)
	}

	return characterError(ctx, err, failure)
}

func listParamsFrom(ctx fiber.Ctx) (fanficparams.ListParams, bool) {
	categoryID, ok := utils.OptionalUUIDQuery(ctx, "category")
	if !ok {
		return fanficparams.ListParams{}, false
	}

	var characters [4]*uuid.UUID
	for i, key := range []string{"char_a", "char_b", "char_c", "char_d"} {
		characters[i], ok = utils.OptionalUUIDQuery(ctx, key)
		if !ok {
			return fanficparams.ListParams{}, false
		}
	}

	var without [2]*uuid.UUID
	for i, key := range []string{"without_a", "without_b"} {
		without[i], ok = utils.OptionalUUIDQuery(ctx, key)
		if !ok {
			return fanficparams.ListParams{}, false
		}
	}

	return fanficparams.NewListParams(fanficparams.ListParams{
		Sort:              ctx.Query("sort"),
		Ascending:         ctx.Query("dir") == "asc",
		Rating:            ctx.Query("rating"),
		Time:              ctx.Query("time"),
		Length:            ctx.Query("length"),
		Status:            ctx.Query("status"),
		Language:          ctx.Query("language"),
		GenreA:            ctx.Query("genre_a"),
		GenreB:            ctx.Query("genre_b"),
		WithoutGenre:      ctx.Query("without_genre"),
		Tag:               ctx.Query("tag"),
		Query:             ctx.Query("q"),
		Search:            utils.SearchTerm(ctx),
		CategoryID:        categoryID,
		NoFandom:          ctx.Query("no_fandom") == "1",
		Characters:        characters,
		Pairing:           ctx.Query("pairing") == "1",
		PairingKind:       ctx.Query("pairing_kind"),
		MainPairing:       ctx.Query("main_pairing") == "1",
		WithoutCharacters: without,
		WithoutPairing:    ctx.Query("without_pairing") == "1",
		WithFacets:        ctx.Query("facets") == "1",
		WithHidden:        ctx.Query("hidden") == "1",
	}, utils.Page(ctx, fanficListDefaultLimit)), true
}

func (s *Service) listFanfics(ctx fiber.Ctx) error {
	params, ok := listParamsFrom(ctx)
	if !ok {
		return nil
	}

	result, err := s.FanficService.ListFanfics(ctx.Context(), utils.Reader(ctx), params)
	if err != nil {
		return fanficError(ctx, err, "failed to list stories")
	}

	return ctx.JSON(result)
}

func (s *Service) getFanfic(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	viewer := fanficsvc.Viewer{ID: utils.UserID(ctx), Identity: utils.ViewerIdentity(ctx)}
	result, err := s.FanficService.GetFanfic(ctx.Context(), id, viewer)
	if err != nil {
		return fanficError(ctx, err, "failed to get story")
	}

	return ctx.JSON(result)
}

func (s *Service) createFanfic(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.CreateFanficRequest](ctx)
	if !ok {
		return nil
	}

	id, err := s.FanficService.CreateFanfic(ctx.Context(), utils.UserID(ctx), req)
	if err != nil {
		return fanficError(ctx, err, "failed to create story")
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{"id": id})
}

func (s *Service) updateFanfic(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.UpdateFanficRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.FanficService.UpdateFanfic(ctx.Context(), id, utils.UserID(ctx), req); err != nil {
		return fanficError(ctx, err, "failed to update story")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) deleteFanfic(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.FanficService.DeleteFanfic(ctx.Context(), id, utils.UserID(ctx)); err != nil {
		return fanficError(ctx, err, "failed to delete story")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) uploadFanficCover(ctx fiber.Ctx) error {
	fanficID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	file, err := utils.ReceiveFile(ctx, s.UploadService, "image")
	if err != nil {
		return utils.UploadFailed(ctx, err)
	}
	defer file.Close()

	url, err := s.FanficService.UploadCoverImage(ctx.Context(), fanficID, utils.UserID(ctx), file.Size, file)
	if err != nil {
		return fanficError(ctx, err, "failed to upload the cover")
	}

	return ctx.JSON(fiber.Map{"image_url": url})
}

func (s *Service) uploadStoryImage(ctx fiber.Ctx) error {
	file, err := utils.ReceiveFile(ctx, s.UploadService, "image")
	if err != nil {
		return utils.UploadFailed(ctx, err)
	}
	defer file.Close()

	url, err := s.FanficService.UploadStoryImage(ctx.Context(), utils.UserID(ctx), file.Size, file)
	if err != nil {
		return fanficError(ctx, err, "failed to upload the picture")
	}

	return ctx.JSON(fiber.Map{"image_url": url})
}

func (s *Service) keptStoryImages(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.StoryImagesRequest](ctx)
	if !ok {
		return nil
	}

	kept, err := s.FanficService.KeptStoryImages(ctx.Context(), utils.UserID(ctx), req.URLs)
	if err != nil {
		return fanficError(ctx, err, "failed to check the pictures")
	}

	return ctx.JSON(dto.StoryImagesResponse{URLs: kept})
}

func (s *Service) deleteFanficCover(ctx fiber.Ctx) error {
	fanficID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.FanficService.RemoveCoverImage(ctx.Context(), fanficID, utils.UserID(ctx)); err != nil {
		return fanficError(ctx, err, "failed to remove the cover")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) getFanficChapter(ctx fiber.Ctx) error {
	fanficID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	number := fiber.Params[int](ctx, "number", 0)
	result, err := s.FanficService.GetChapter(ctx.Context(), fanficID, number, utils.UserID(ctx))
	if err != nil {
		return fanficError(ctx, err, "failed to get chapter")
	}

	return ctx.JSON(result)
}

func (s *Service) createFanficChapter(ctx fiber.Ctx) error {
	fanficID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.CreateChapterRequest](ctx)
	if !ok {
		return nil
	}

	id, err := s.FanficService.CreateChapter(ctx.Context(), fanficID, utils.UserID(ctx), req)
	if err != nil {
		return fanficError(ctx, err, "failed to create chapter")
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{"id": id})
}

func (s *Service) updateFanficChapter(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.UpdateChapterRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.FanficService.UpdateChapter(ctx.Context(), id, utils.UserID(ctx), req); err != nil {
		return fanficError(ctx, err, "failed to update chapter")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) deleteFanficChapter(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.FanficService.DeleteChapter(ctx.Context(), id, utils.UserID(ctx)); err != nil {
		return fanficError(ctx, err, "failed to delete chapter")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) listFanficComments(ctx fiber.Ctx) error {
	fanficID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.FanficService.ListComments(ctx.Context(), fanficID, utils.UserID(ctx), utils.Page(ctx, fanficListDefaultLimit))
	if err != nil {
		return fanficError(ctx, err, "failed to list comments")
	}

	return ctx.JSON(result)
}

func (s *Service) listInspiredFanfics(ctx fiber.Ctx) error {
	fanficID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.FanficService.ListInspired(ctx.Context(), fanficID, utils.Reader(ctx), utils.Page(ctx, bounds.DefaultLimit))
	if err != nil {
		return fanficError(ctx, err, "failed to list the stories inspired by this one")
	}

	return ctx.JSON(result)
}

func (s *Service) createFanficComment(ctx fiber.Ctx) error {
	fanficID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	userID := utils.UserID(ctx)

	return handleCreateComment(ctx, s.UploadService, func(c context.Context, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
		return s.FanficService.CreateComment(c, fanficID, userID, req, files)
	}, []errorResponse{
		{err: fanficsvc.ErrNotFound, respond: utils.NotFound, message: "story not found"},
	})
}

func (s *Service) getChapterRef(ctx fiber.Ctx) error {
	chapterID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	ref, err := s.FanficService.GetChapterRef(ctx.Context(), chapterID, utils.UserID(ctx))
	if err != nil {
		return fanficError(ctx, err, "failed to find the chapter")
	}

	return ctx.JSON(ref)
}

func (s *Service) listChapterComments(ctx fiber.Ctx) error {
	chapterID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.FanficService.ListChapterComments(ctx.Context(), chapterID, utils.UserID(ctx), utils.Page(ctx, fanficListDefaultLimit))
	if err != nil {
		return fanficError(ctx, err, "failed to list comments")
	}

	return ctx.JSON(result)
}

func (s *Service) createChapterComment(ctx fiber.Ctx) error {
	chapterID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	userID := utils.UserID(ctx)

	return handleCreateComment(ctx, s.UploadService, func(c context.Context, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
		return s.FanficService.CreateChapterComment(c, chapterID, userID, req, files)
	}, []errorResponse{
		{err: fanficsvc.ErrNotFound, respond: utils.NotFound, message: "story not found"},
		{err: fanficsvc.ErrChapterNotFound, respond: utils.NotFound, message: "chapter not found"},
	})
}

func (s *Service) getFanficLanguages(ctx fiber.Ctx) error {
	languages, err := s.FanficService.GetLanguages(ctx.Context())
	if err != nil {
		return utils.InternalError(ctx, "failed to list languages", err)
	}

	return ctx.JSON(fiber.Map{"languages": languages})
}

func (s *Service) getFanficGenres(ctx fiber.Ctx) error {
	genres, err := s.FanficService.GetGenres(ctx.Context())
	if err != nil {
		return utils.InternalError(ctx, "failed to list genres", err)
	}

	return ctx.JSON(genres)
}

func (s *Service) createFanficGenre(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.CreateGenreRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.FanficService.AddGenre(ctx.Context(), utils.UserID(ctx), req); err != nil {
		return fanficError(ctx, err, "failed to add the genre")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) suggestFanficTags(ctx fiber.Ctx) error {
	tags, err := s.FanficService.SuggestTags(ctx.Context(), utils.Reader(ctx), ctx.Query("q"), utils.Page(ctx, bounds.DefaultLimit))
	if err != nil {
		return utils.InternalError(ctx, "failed to suggest tags", err)
	}

	return ctx.JSON(tags)
}

func (s *Service) giveKudos(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.FanficService.GiveKudos(ctx.Context(), id, utils.UserID(ctx)); err != nil {
		return fanficError(ctx, err, "failed to leave kudos")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) takeBackKudos(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.FanficService.TakeBackKudos(ctx.Context(), id, utils.UserID(ctx)); err != nil {
		return fanficError(ctx, err, "failed to take back kudos")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) listUserFanfics(ctx fiber.Ctx) error {
	authorID, ok, err := s.memberID(ctx)
	if !ok {
		return err
	}

	query := dto.AuthorFanficsQuery{Search: utils.SearchTerm(ctx), Sort: ctx.Query("sort"), Ascending: ctx.Query("dir") == "asc"}

	result, err := s.FanficService.ListFanficsByAuthor(ctx.Context(), authorID, utils.Reader(ctx), query, utils.Page(ctx, fanficListDefaultLimit))
	if err != nil {
		return fanficError(ctx, err, "failed to list stories")
	}

	return ctx.JSON(result)
}

func (s *Service) moveFanficOnProfile(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.ProfilePositionRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.FanficService.MoveOnProfile(ctx.Context(), id, utils.UserID(ctx), req.Position); err != nil {
		return fanficError(ctx, err, "failed to move the story")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}
