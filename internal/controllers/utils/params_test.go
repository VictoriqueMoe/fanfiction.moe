package utils

import (
	"net/http/httptest"
	"testing"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReader_TakesAMembersSettingsFromTheirAccountAndAVisitorsFromTheBrowser(t *testing.T) {
	userID := uuid.New()
	member := &model.User{ID: userID, HideMature: true, StoryLanguages: []string{"en"}}

	tests := []struct {
		name   string
		user   *model.User
		header string
		want   spec.Reader
	}{
		{name: "a member ignores the browser", user: member, header: "de", want: spec.Reader{ID: userID, HidesMature: true, Languages: []string{"en"}}},
		{name: "a visitor's languages keep each code once", header: " de, ja ,de,,", want: spec.Reader{Languages: []string{"de", "ja"}}},
		{name: "a visitor with no languages sees every language", want: spec.Reader{Languages: []string{}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			var got spec.Reader
			app := fiber.New()
			app.Get("/*", func(ctx fiber.Ctx) error {
				if tc.user != nil {
					auth.Remember(ctx, tc.user, nil)
				}
				got = Reader(ctx)

				return ctx.SendStatus(fiber.StatusOK)
			})
			req := httptest.NewRequest(fiber.MethodGet, "/api/v1/fanfics", nil)
			req.Header.Set(middleware.LanguagesHeader, tc.header)

			// when
			resp, err := app.Test(req)

			// then
			require.NoError(t, err)
			require.NoError(t, resp.Body.Close())
			assert.Equal(t, tc.want, got)
		})
	}
}
