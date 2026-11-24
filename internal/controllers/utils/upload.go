package utils

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"os"

	"fanfiction.moe/internal/upload"

	"github.com/gofiber/fiber/v3"
)

type (
	Upload struct {
		uploads upload.Service
		values  map[string][]string
		files   map[string][]ReceivedFile
	}

	ReceivedFile struct {
		Filename    string
		ContentType string
		Path        string
		Size        int64
	}

	countedReader struct {
		reader io.Reader
		limit  int64
		read   int64
	}

	OpenedFile struct {
		*os.File
		ReceivedFile
		Form *Upload
	}
)

func (c *countedReader) Read(p []byte) (int, error) {
	n, err := c.reader.Read(p)
	c.read += int64(n)
	if c.read > c.limit {
		return n, ErrUploadTooLarge
	}

	return n, err
}

func ReceiveUpload(ctx fiber.Ctx, uploads upload.Service, maxBytes int64) (*Upload, error) {
	mediaType, params, err := mime.ParseMediaType(ctx.Get(fiber.HeaderContentType))
	if err != nil || mediaType != fiber.MIMEMultipartForm || params["boundary"] == "" {
		return nil, ErrNotMultipart
	}

	var body = ctx.Request().BodyStream()
	if body == nil {
		body = bytes.NewReader(ctx.Body())
	}

	received := &Upload{uploads: uploads, values: map[string][]string{}, files: map[string][]ReceivedFile{}}
	if err := received.read(multipart.NewReader(&countedReader{reader: body, limit: maxBytes}, params["boundary"])); err != nil {
		received.Close()

		return nil, err
	}

	return received, nil
}

func (u *Upload) read(parts *multipart.Reader) error {
	for {
		part, err := parts.NextPart()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return uploadError(err)
		}

		if part.FileName() == "" {
			err = u.readValue(part)
		} else {
			err = u.readFile(part)
		}
		_ = part.Close()

		if err != nil {
			return err
		}
	}
}

func (u *Upload) readValue(part *multipart.Part) error {
	value, err := io.ReadAll(part)
	if err != nil {
		return uploadError(err)
	}

	u.values[part.FormName()] = append(u.values[part.FormName()], string(value))

	return nil
}

func (u *Upload) readFile(part *multipart.Part) error {
	staged, err := u.uploads.Stage(part.FileName(), part)
	if err != nil {
		return uploadError(err)
	}

	info, err := os.Stat(staged)
	if err != nil {
		u.uploads.Discard(staged)

		return fmt.Errorf("stat staged upload: %w", err)
	}

	u.files[part.FormName()] = append(u.files[part.FormName()], ReceivedFile{
		Filename:    part.FileName(),
		ContentType: part.Header.Get(fiber.HeaderContentType),
		Path:        staged,
		Size:        info.Size(),
	})

	return nil
}

func uploadError(err error) error {
	if errors.Is(err, ErrUploadTooLarge) {
		return ErrUploadTooLarge
	}

	return fmt.Errorf("%w: %w", ErrNotMultipart, err)
}

func (u *Upload) Close() {
	for _, files := range u.files {
		for _, file := range files {
			u.uploads.Discard(file.Path)
		}
	}
}

func (u *Upload) Value(key string) string {
	values := u.values[key]
	if len(values) == 0 {
		return ""
	}

	return values[0]
}

func (u *Upload) File(field string) (ReceivedFile, bool) {
	files := u.files[field]
	if len(files) == 0 {
		return ReceivedFile{}, false
	}

	return files[0], true
}

func (u *Upload) FileUploads(field string, spoilers map[int]struct{}) []upload.FileUpload {
	files := u.files[field]
	if len(files) == 0 {
		return nil
	}

	uploads := make([]upload.FileUpload, 0, len(files))
	for i, file := range files {
		_, isSpoiler := spoilers[i]

		uploads = append(uploads, upload.FileUpload{
			ContentType: file.ContentType,
			Filename:    file.Filename,
			Size:        file.Size,
			IsSpoiler:   isSpoiler,
			Open: func() (io.ReadCloser, error) {
				return os.Open(file.Path)
			},
		})
	}

	return uploads
}

func ReceiveFile(ctx fiber.Ctx, uploads upload.Service, field string) (*OpenedFile, error) {
	form, err := ReceiveUpload(ctx, uploads, int64(ctx.App().Server().MaxRequestBodySize))
	if err != nil {
		return nil, err
	}

	received, ok := form.File(field)
	if !ok {
		form.Close()

		return nil, fmt.Errorf("%w: %s", ErrNoFile, field)
	}

	file, err := os.Open(received.Path)
	if err != nil {
		form.Close()

		return nil, fmt.Errorf("open upload: %w", err)
	}

	return &OpenedFile{File: file, ReceivedFile: received, Form: form}, nil
}

func (f *OpenedFile) Close() error {
	err := f.File.Close()
	f.Form.Close()

	return err
}

func UploadFailed(ctx fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrUploadTooLarge):
		return ctx.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, ErrNoFile):
		return BadRequest(ctx, "no file provided")
	case errors.Is(err, ErrNotMultipart):
		return BadRequest(ctx, "invalid form data")
	default:
		return InternalError(ctx, "failed to receive the upload", err)
	}
}
