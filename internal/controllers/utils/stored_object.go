package utils

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"

	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/storage"
	"fanfiction.moe/internal/storage/engine"

	"github.com/gofiber/fiber/v3"
)

func StoredObjectError(ctx fiber.Ctx, err error) error {
	if errors.Is(err, engine.ErrNotFound) || errors.Is(err, engine.ErrInvalidKey) {
		return fiber.ErrNotFound
	}

	if errors.Is(err, storage.ErrBackendUnavailable) || errors.Is(err, engine.ErrDisabled) {
		logger.Ctx(ctx.Context()).Error().Err(err).Str("path", ctx.Path()).Msg("upload is held by a storage backend that is not configured")

		return ServiceUnavailable(ctx, "file storage is unavailable")
	}

	return InternalError(ctx, "failed to read stored file", err)
}

func SendStoredObject(ctx fiber.Ctx, storageSvc storage.Service, info engine.ObjectInfo) error {
	lastModified := info.ModTime.UTC().Truncate(time.Second)
	lastModifiedHeader := lastModified.Format(http.TimeFormat)
	etag := fmt.Sprintf(`W/"%x-%x"`, info.Size, info.ModTime.UnixNano())

	contentType := mime.TypeByExtension(path.Ext(info.Key))
	if contentType == "" {
		contentType = fiber.MIMEOctetStream
	}

	ctx.Set(fiber.HeaderContentType, contentType)
	ctx.Set(fiber.HeaderLastModified, lastModifiedHeader)
	ctx.Set(fiber.HeaderETag, etag)

	if notModified(ctx, etag, lastModified) {
		return ctx.SendStatus(fiber.StatusNotModified)
	}

	if ctx.Method() == fiber.MethodHead {
		ctx.Response().Header.SetContentLength(int(info.Size))

		return nil
	}

	body, err := storageSvc.Open(context.WithoutCancel(ctx.Context()), info)
	if err != nil {
		return StoredObjectError(ctx, err)
	}

	return ctx.SendStream(body, int(info.Size))
}

func notModified(ctx fiber.Ctx, etag string, lastModified time.Time) bool {
	if ifNoneMatch := ctx.Get(fiber.HeaderIfNoneMatch); ifNoneMatch != "" {
		for candidate := range strings.SplitSeq(ifNoneMatch, ",") {
			candidate = strings.TrimSpace(candidate)
			if candidate == "*" || strings.TrimPrefix(candidate, "W/") == strings.TrimPrefix(etag, "W/") {
				return true
			}
		}

		return false
	}

	since, err := http.ParseTime(ctx.Get(fiber.HeaderIfModifiedSince))
	if err != nil {
		return false
	}

	return !lastModified.After(since)
}
