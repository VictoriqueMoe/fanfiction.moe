package utils

import (
	"errors"

	"fanfiction.moe/internal/contentfilter"

	"github.com/gofiber/fiber/v3"
)

func MapFilterError(ctx fiber.Ctx, err error) bool {
	rej, ok := errors.AsType[*contentfilter.RejectedError](err)
	if !ok {
		return false
	}

	_ = ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
		"error":  rej.Rejection.Reason,
		"code":   "content_rejected",
		"rule":   string(rej.Rejection.Rule),
		"detail": rej.Rejection.Detail,
	})

	return true
}
