package middleware

import (
	"bytes"
	"errors"
	"io"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/utils"

	"github.com/gofiber/fiber/v3"
)

const (
	chunkedBody = -1
)

func LimitBodies(settingsSvc settings.Service) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		if utils.IsMultipart(ctx) {
			return ctx.Next()
		}

		limit := settingsSvc.GetInt(ctx.Context(), config.SettingMaxBodySize)
		length := ctx.Request().Header.ContentLength()
		if length > limit {
			return fiber.ErrRequestEntityTooLarge
		}

		if length != chunkedBody {
			return ctx.Next()
		}

		stream := ctx.Request().BodyStream()
		if stream == nil {
			return ctx.Next()
		}

		var body bytes.Buffer
		read, err := io.CopyN(&body, stream, int64(limit)+1)
		if err != nil && !errors.Is(err, io.EOF) {
			return fiber.ErrBadRequest
		}
		if read > int64(limit) {
			return fiber.ErrRequestEntityTooLarge
		}

		ctx.Request().SetBodyRaw(body.Bytes())

		return ctx.Next()
	}
}
