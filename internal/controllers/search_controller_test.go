package controllers

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	authsvc "fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/search"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchScope_SignedInOnlyWithARealAccount(t *testing.T) {
	tests := []struct {
		name   string
		userID uuid.UUID
		want   bool
	}{
		{name: "a signed-out visitor, whom optional auth stores as the nil id", userID: uuid.Nil, want: false},
		{name: "a signed-in member", userID: uuid.New(), want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			var got spec.SearchScope
			app := fiber.New()
			app.Get("/search", func(ctx fiber.Ctx) error {
				if tt.userID != uuid.Nil {
					authsvc.Remember(ctx, &model.User{ID: tt.userID}, nil)
				}
				got = searchScope(ctx)
				return ctx.SendStatus(fiber.StatusOK)
			})

			// when
			_, err := app.Test(httptest.NewRequest(http.MethodGet, "/search", nil))

			// then members-only and adult stories stay out of a visitor's results
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.SignedIn)
			assert.Equal(t, tt.want, got.Adult)
		})
	}
}

func TestPublicTypes(t *testing.T) {
	// given
	everythingButMembers := slices.DeleteFunc(search.AllEntityTypes(), func(t model.SearchEntityType) bool {
		return t == model.SearchEntityUser || t == model.SearchEntityTitle
	})

	tests := []struct {
		name   string
		raw    string
		parsed []model.SearchEntityType
		want   []model.SearchEntityType
	}{
		{name: "members only when asked for", raw: "user", parsed: []model.SearchEntityType{model.SearchEntityUser}, want: []model.SearchEntityType{model.SearchEntityUser}},
		{name: "the types asked for", raw: "fanfic,fandom", parsed: []model.SearchEntityType{model.SearchEntityFanfic, model.SearchEntityFandom}, want: []model.SearchEntityType{model.SearchEntityFanfic, model.SearchEntityFandom}},
		{name: "everything but members and outside titles when nothing is asked for", raw: "", parsed: nil, want: everythingButMembers},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			searchSvc := search.NewMockService(t)
			searchSvc.EXPECT().ParseTypes(tt.raw).Return(tt.parsed)
			s := &Service{SearchService: searchSvc}

			// when
			got := s.publicTypes(tt.raw)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}
