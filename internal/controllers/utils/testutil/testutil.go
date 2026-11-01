package testutil

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fanfiction.moe/internal/config"
	settingssvc "fanfiction.moe/internal/settings"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	Harness struct {
		T               *testing.T
		App             *fiber.App
		SettingsService *settingssvc.MockService
	}

	Request struct {
		h       *Harness
		method  string
		path    string
		body    io.Reader
		headers map[string]string
	}
)

const (
	testRequestTimeout = 30 * time.Second
)

func NewHarness(t *testing.T) *Harness {
	t.Helper()
	settingsService := settingssvc.NewMockService(t)

	settingsService.EXPECT().GetInt(mock.Anything, mock.Anything).Return(30).Maybe()
	settingsService.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return("").Maybe()

	return &Harness{
		T:               t,
		App:             fiber.New(),
		SettingsService: settingsService,
	}
}

func (h *Harness) NewRequest(method, path string) *Request {
	return &Request{h: h, method: method, path: path, headers: map[string]string{}}
}

func (r *Request) WithJSONBody(v any) *Request {
	data, err := json.Marshal(v)
	require.NoError(r.h.T, err)
	r.body = bytes.NewReader(data)
	r.headers["Content-Type"] = "application/json"
	return r
}

func (r *Request) WithRawBody(s string, contentType string) *Request {
	r.body = bytes.NewReader([]byte(s))
	if contentType != "" {
		r.headers["Content-Type"] = contentType
	}
	return r
}

func (r *Request) WithHeader(k, v string) *Request {
	r.headers[k] = v
	return r
}

func (r *Request) Do() (int, []byte) {
	r.h.T.Helper()
	resp := r.DoResponse()
	data, err := io.ReadAll(resp.Body)
	require.NoError(r.h.T, err)
	return resp.StatusCode, data
}

func (r *Request) DoResponse() *http.Response {
	r.h.T.Helper()
	req := httptest.NewRequest(r.method, r.path, r.body)
	for k, v := range r.headers {
		req.Header.Set(k, v)
	}
	resp, err := r.h.App.Test(req, fiber.TestConfig{Timeout: testRequestTimeout, FailOnTimeout: true})
	require.NoError(r.h.T, err)
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	require.NoError(r.h.T, err)
	resp.Body = io.NopCloser(bytes.NewReader(data))
	return resp
}

func UnmarshalJSON[T any](t *testing.T, body []byte) T {
	t.Helper()
	var v T
	require.NoError(t, json.Unmarshal(body, &v))
	return v
}
