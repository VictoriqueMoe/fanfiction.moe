package utils

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/upload"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func multipartBody(t *testing.T, values map[string]string, files map[string]string) (*bytes.Buffer, string) {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for key, value := range values {
		require.NoError(t, writer.WriteField(key, value))
	}
	for name, content := range files {
		part, err := writer.CreateFormFile("file", name)
		require.NoError(t, err)
		_, err = part.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())

	return &body, writer.FormDataContentType()
}

func stagingUploads(t *testing.T) upload.Service {
	t.Helper()

	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingUploadDir).Return(t.TempDir()).Maybe()

	return upload.NewService(settingsSvc, nil, nil, nil)
}

func TestReceiveUpload_StagesFilesAndKeepsValues(t *testing.T) {
	// given
	uploads := stagingUploads(t)
	body, contentType := multipartBody(t, map[string]string{"category_ids": "abc"}, map[string]string{"story.txt": "Once upon a time"})
	var gotValue, gotContent, gotName, gotPath string
	var gotSize int64
	app := fiber.New(fiber.Config{StreamRequestBody: true, DisablePreParseMultipartForm: true})
	app.Post("/upload", func(ctx fiber.Ctx) error {
		form, err := ReceiveUpload(ctx, uploads, 1<<20)
		require.NoError(t, err)

		gotValue = form.Value("category_ids")
		file, ok := form.File("file")
		require.True(t, ok)
		gotName, gotPath, gotSize = file.Filename, file.Path, file.Size
		content, err := os.ReadFile(file.Path)
		require.NoError(t, err)
		gotContent = string(content)

		form.Close()

		return ctx.SendStatus(fiber.StatusOK)
	})
	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", contentType)

	// when
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	// then the file was in staging while the handler ran, and is gone after Close
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, gotPath, ".staging")
	assert.Equal(t, "abc", gotValue)
	assert.Equal(t, "story.txt", gotName)
	assert.Equal(t, "Once upon a time", gotContent)
	assert.Equal(t, int64(len("Once upon a time")), gotSize)
	_, statErr := os.Stat(gotPath)
	assert.True(t, os.IsNotExist(statErr))
}

func TestReceiveUpload_RefusesAnUploadOverItsLimit(t *testing.T) {
	// given
	uploads := stagingUploads(t)
	body, contentType := multipartBody(t, nil, map[string]string{"big.txt": strings.Repeat("x", 4096)})
	app := fiber.New(fiber.Config{StreamRequestBody: true, DisablePreParseMultipartForm: true})
	app.Post("/upload", func(ctx fiber.Ctx) error {
		_, err := ReceiveUpload(ctx, uploads, 1024)

		return UploadFailed(ctx, err)
	})
	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", contentType)

	// when
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	// then
	assert.Equal(t, http.StatusRequestEntityTooLarge, resp.StatusCode)
}

func TestReceiveUpload_RefusesARequestThatIsNotAForm(t *testing.T) {
	// given
	app := fiber.New(fiber.Config{StreamRequestBody: true, DisablePreParseMultipartForm: true})
	app.Post("/upload", func(ctx fiber.Ctx) error {
		_, err := ReceiveUpload(ctx, upload.NewMockService(t), 1024)

		return UploadFailed(ctx, err)
	})
	req := httptest.NewRequest(http.MethodPost, "/upload", strings.NewReader(`{"a":1}`))
	req.Header.Set("Content-Type", "application/json")

	// when
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	message, _ := io.ReadAll(resp.Body)

	// then
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, string(message), "invalid form data")
}
