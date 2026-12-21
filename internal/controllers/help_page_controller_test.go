package controllers

import (
	"io"
	"net/http"
	"testing"
	"testing/fstest"

	"fanfiction.moe/internal/controllers/utils/testutil"
	"fanfiction.moe/internal/helppage"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHelpPageController_ServesAPageAsMarkdown(t *testing.T) {
	// given
	h := testutil.NewHarness(t)
	s := &Service{HelpPageService: helppage.NewService(fstest.MapFS{"terms.md": {Data: []byte("## Terms")}})}
	for _, setup := range s.getAllHelpPageRoutes() {
		setup(h.App)
	}

	// when
	page := h.NewRequest(http.MethodGet, "/help-pages/terms").DoResponse()
	body, err := io.ReadAll(page.Body)

	// then
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, page.StatusCode)
	assert.Equal(t, "text/markdown; charset=utf-8", page.Header.Get("Content-Type"))
	assert.Equal(t, "## Terms", string(body))
}

func TestHelpPageController_AnswersNotFoundForAnUnknownPage(t *testing.T) {
	// given
	h := testutil.NewHarness(t)
	s := &Service{HelpPageService: helppage.NewService(fstest.MapFS{})}
	for _, setup := range s.getAllHelpPageRoutes() {
		setup(h.App)
	}

	// when
	page := h.NewRequest(http.MethodGet, "/help-pages/nothing").DoResponse()

	// then
	assert.Equal(t, http.StatusNotFound, page.StatusCode)
}
