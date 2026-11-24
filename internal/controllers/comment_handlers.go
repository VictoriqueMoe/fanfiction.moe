package controllers

import (
	"context"
	"errors"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/upload"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type (
	errorResponse struct {
		err     error
		respond func(fiber.Ctx, string) error
		message string
	}

	commentRoute struct {
		kind spec.CommentKind
		path string
	}
)

var (
	commentRoutes = []commentRoute{
		{kind: spec.CommentKindFanfic, path: "/fanfic-comments"},
		{kind: spec.CommentKindChapter, path: "/chapter-comments"},
		{kind: spec.CommentKindUniverse, path: "/universe-comments"},
		{kind: spec.CommentKindLorePage, path: "/lore-comments"},
		{kind: spec.CommentKindCharacter, path: "/character-comments"},
		{kind: spec.CommentKindAnnouncement, path: "/announcement-comments"},
		{kind: spec.CommentKindSuggestion, path: "/suggestion-comments"},
	}
)

func (s *Service) getAllCommentRoutes() []FSetupRoute {
	return []FSetupRoute{s.setupCommentRoutes}
}

func (s *Service) setupCommentRoutes(r fiber.Router) {
	for _, route := range commentRoutes {
		r.Put(route.path+"/:id", s.requireAuth(), s.updateComment(route.kind))
		r.Delete(route.path+"/:id", s.requireAuth(), s.deleteComment(route.kind))
		r.Post(route.path+"/:id/like", s.requireAuth(), s.likeComment(route.kind))
		r.Delete(route.path+"/:id/like", s.requireAuth(), s.unlikeComment(route.kind))
		r.Post(route.path+"/:id/media", s.requireAuth(), s.limitUploads(), s.uploadCommentMedia(route.kind))
	}
}

func (s *Service) updateComment(kind spec.CommentKind) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		commentID, ok := utils.ParseID(ctx)
		if !ok {
			return nil
		}

		req, ok := utils.BindJSON[dto.UpdateCommentRequest](ctx)
		if !ok {
			return nil
		}

		ref := spec.CommentRef{Kind: kind, CommentID: commentID}
		if err := s.CommentService.Update(ctx.Context(), ref, utils.UserID(ctx), req.Body); err != nil {
			return commentError(ctx, err, "failed to update comment")
		}

		return ctx.SendStatus(fiber.StatusNoContent)
	}
}

func (s *Service) deleteComment(kind spec.CommentKind) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		commentID, ok := utils.ParseID(ctx)
		if !ok {
			return nil
		}

		ref := spec.CommentRef{Kind: kind, CommentID: commentID}
		if err := s.CommentService.Delete(ctx.Context(), ref, utils.UserID(ctx)); err != nil {
			return commentError(ctx, err, "failed to delete comment")
		}

		return ctx.SendStatus(fiber.StatusNoContent)
	}
}

func (s *Service) likeComment(kind spec.CommentKind) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		commentID, ok := utils.ParseID(ctx)
		if !ok {
			return nil
		}

		ref := spec.CommentRef{Kind: kind, CommentID: commentID}
		if err := s.CommentService.Like(ctx.Context(), ref, utils.UserID(ctx)); err != nil {
			return commentError(ctx, err, "failed to like comment")
		}

		return ctx.SendStatus(fiber.StatusNoContent)
	}
}

func (s *Service) commentLikers(
	list func(ctx context.Context, targetID, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error),
	targetError func(fiber.Ctx, error, string) error,
) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		targetID, ok := utils.ParseID(ctx)
		if !ok {
			return nil
		}

		commentID, ok := utils.ParseIDParam(ctx, "commentId")
		if !ok {
			return nil
		}

		result, err := list(ctx.Context(), targetID, commentID, utils.UserID(ctx), utils.Page(ctx, bounds.DefaultLimit))
		if errors.Is(err, comment.ErrNotFound) {
			return utils.NotFound(ctx, "comment not found")
		}
		if err != nil {
			return targetError(ctx, err, "failed to list who liked the comment")
		}

		return ctx.JSON(result)
	}
}

func (s *Service) unlikeComment(kind spec.CommentKind) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		commentID, ok := utils.ParseID(ctx)
		if !ok {
			return nil
		}

		ref := spec.CommentRef{Kind: kind, CommentID: commentID}
		if err := s.CommentService.Unlike(ctx.Context(), ref, utils.UserID(ctx)); err != nil {
			return commentError(ctx, err, "failed to unlike comment")
		}

		return ctx.SendStatus(fiber.StatusNoContent)
	}
}

func (s *Service) uploadCommentMedia(kind spec.CommentKind) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		commentID, ok := utils.ParseID(ctx)
		if !ok {
			return nil
		}

		file, err := utils.ReceiveFile(ctx, s.UploadService, "media")
		if err != nil {
			return utils.UploadFailed(ctx, err)
		}
		defer file.Close()

		ref := spec.CommentRef{Kind: kind, CommentID: commentID}
		result, err := s.CommentService.UploadMedia(ctx.Context(), ref, utils.UserID(ctx), file.Filename, file.Size, file, file.Form.Value("is_spoiler") == "true")
		if err != nil {
			return commentError(ctx, err, "failed to upload media")
		}

		return ctx.Status(fiber.StatusCreated).JSON(result)
	}
}

func handleCreateComment[T any](
	ctx fiber.Ctx,
	uploads upload.Service,
	create func(context.Context, T, []upload.FileUpload) (uuid.UUID, error),
	familyErrors []errorResponse,
) error {
	req, ok := utils.BindWithMedia[T](ctx, uploads)
	if !ok {
		return nil
	}
	defer req.Close()

	id, err := create(ctx.Context(), req.Payload, req.Media)
	if err != nil {
		for _, fe := range familyErrors {
			if !errors.Is(err, fe.err) {
				continue
			}

			if fe.message == "" {
				return fe.respond(ctx, err.Error())
			}

			return fe.respond(ctx, fe.message)
		}

		return commentError(ctx, err, "failed to create comment")
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{"id": id})
}

func commentError(ctx fiber.Ctx, err error, failure string) error {
	if utils.MapFilterError(ctx, err) {
		return nil
	}
	if errors.Is(err, comment.ErrEmptyBody) || errors.Is(err, comment.ErrBodyTooLong) || errors.Is(err, comment.ErrParentElsewhere) {
		return utils.BadRequest(ctx, err.Error())
	}
	if errors.Is(err, comment.ErrTargetNotFound) {
		return utils.NotFound(ctx, err.Error())
	}
	if errors.Is(err, comment.ErrNotFound) || errors.Is(err, daoerr.ErrNotFound) {
		return utils.NotFound(ctx, "comment not found")
	}
	if errors.Is(err, comment.ErrForbidden) || errors.Is(err, comment.ErrNotCommentAuthor) {
		return utils.Forbidden(ctx, err.Error())
	}
	if errors.Is(err, block.ErrUserBlocked) {
		return utils.Forbidden(ctx, "user is blocked")
	}
	if utils.IsUploadRejection(err) {
		return utils.UploadRejected(ctx, err)
	}

	return utils.InternalError(ctx, failure, err)
}
