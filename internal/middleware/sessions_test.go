package middleware

import (
	"testing"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/model"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/mock"
)

const (
	testCookieName = "ffm_session"
)

func newTestAuthn(t *testing.T) *auth.MockService {
	t.Helper()

	authn := auth.NewMockService(t)
	expectAuthentication(authn, "", nil, auth.ErrNotSignedIn).Maybe()

	return authn
}

func expectAuthentication(authn *auth.MockService, token string, user *model.User, err error) *auth.MockService_Authenticate_Call {
	presenting := mock.MatchedBy(func(c fiber.Ctx) bool {
		return c.Cookies(testCookieName) == token
	})

	return authn.EXPECT().
		Authenticate(presenting).
		RunAndReturn(func(c fiber.Ctx) (*model.User, error) {
			auth.Remember(c, user, err)

			return user, err
		})
}
