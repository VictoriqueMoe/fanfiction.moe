package controllers

import (
	"errors"
	"strconv"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/report"

	"github.com/gofiber/fiber/v3"
)

const (
	reportLimit            = 20
	reportListDefaultLimit = 50
	reportStatusQuery      = "status"
	reportStatusOpen       = "open"
	reportStatusResolved   = "resolved"
	reportStatusAll        = "all"
)

func (s *Service) getAllReportRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupCreateReport,
		s.setupListReports,
		s.setupResolveReport,
	}
}

func (s *Service) setupCreateReport(r fiber.Router) {
	r.Post("/report", s.requireAuth(), s.RateLimiter.Limit(cache.RateLimitReport, reportLimit, middleware.ByUser), s.createReport)
}

func (s *Service) setupListReports(r fiber.Router) {
	r.Get("/admin/reports", s.requirePerm(authz.PermManageReports), s.listReports)
}

func (s *Service) setupResolveReport(r fiber.Router) {
	r.Post("/admin/reports/:id/resolve", s.requirePerm(authz.PermManageReports), s.resolveReport)
}

func (s *Service) createReport(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.CreateReportRequest](ctx)
	if !ok {
		return nil
	}

	created, err := s.ReportService.Create(ctx.Context(), utils.UserID(ctx), req)
	switch {
	case errors.Is(err, report.ErrTargetNotFound):
		return utils.NotFound(ctx, err.Error())
	case errors.Is(err, report.ErrMissingFields), errors.Is(err, report.ErrUnknownTarget),
		errors.Is(err, report.ErrReasonTooLong), errors.Is(err, report.ErrOwnContent):
		return utils.BadRequest(ctx, err.Error())
	case err != nil:
		return utils.InternalError(ctx, "failed to send the report", err)
	}

	return ctx.Status(fiber.StatusCreated).JSON(dto.CreateReportResponse{Reported: created})
}

func (s *Service) listReports(ctx fiber.Ctx) error {
	status := ctx.Query(reportStatusQuery, reportStatusOpen)
	switch status {
	case reportStatusOpen, reportStatusResolved:
	case reportStatusAll:
		status = ""
	default:
		return utils.BadRequest(ctx, "status must be open, resolved or all")
	}

	result, err := s.ReportService.List(ctx.Context(), status, utils.Page(ctx, reportListDefaultLimit))
	if err != nil {
		return utils.InternalError(ctx, "failed to list reports", err)
	}

	return ctx.JSON(result)
}

func (s *Service) resolveReport(ctx fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return utils.BadRequest(ctx, "invalid report ID")
	}

	req, ok := utils.BindJSON[dto.ResolveReportRequest](ctx)
	if !ok {
		return nil
	}

	err = s.ReportService.Resolve(ctx.Context(), id, utils.UserID(ctx), req.Comment)
	switch {
	case errors.Is(err, report.ErrNotFound):
		return utils.NotFound(ctx, err.Error())
	case errors.Is(err, report.ErrAlreadyResolved):
		return utils.Conflict(ctx, err.Error())
	case errors.Is(err, report.ErrCommentTooLong):
		return utils.BadRequest(ctx, err.Error())
	case err != nil:
		return utils.InternalError(ctx, "failed to resolve report", err)
	}

	return utils.OK(ctx)
}
