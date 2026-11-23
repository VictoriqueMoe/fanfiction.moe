package controllers

import (
	"net/http"
	"testing"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/category/wrangling"
	"fanfiction.moe/internal/controllers/utils/testutil"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	wranglerCookie = "wrangler-cookie"
)

func newWranglingHarness(t *testing.T) (*testutil.Harness, *wrangling.MockService) {
	h := testutil.NewHarness(t)
	ws := wrangling.NewMockService(t)

	s := &Service{
		WranglingService: ws,
		AuthService:      h.AuthService,
		AuthzService:     h.AuthzService,
	}
	for _, setup := range s.getAllWranglingRoutes() {
		setup(h.App)
	}

	return h, ws
}

func signedInWrangler(h *testutil.Harness) uuid.UUID {
	wrangler := uuid.New()
	h.ExpectValidSession(wranglerCookie, wrangler)
	h.ExpectHasPermission(wrangler, authz.PermWrangleCategories, true)

	return wrangler
}

func TestMoveStories_NeedsTheWranglingPermission(t *testing.T) {
	testutil.RunPermissionFailureSuite(t, newWranglingHarness, "POST", "/categories/"+uuid.NewString()+"/move-stories", dto.MoveStoriesRequest{TargetID: uuid.New()}, authz.PermWrangleCategories)
}

func TestListWranglingStories_NeedsTheWranglingPermission(t *testing.T) {
	testutil.RunPermissionFailureSuite(t, newWranglingHarness, "GET", "/wrangling/categories/"+uuid.NewString()+"/stories", nil, authz.PermWrangleCategories)
}

func TestListStoryCharacters_NeedsTheWranglingPermission(t *testing.T) {
	testutil.RunPermissionFailureSuite(t, newWranglingHarness, "POST", "/wrangling/categories/"+uuid.NewString()+"/story-characters", dto.StoryCharactersRequest{}, authz.PermWrangleCategories)
}

func TestListStoryCharacters_PassesTheSelectionAndDestinationOn(t *testing.T) {
	// given
	h, ws := newWranglingHarness(t)
	wrangler := signedInWrangler(h)
	source, target, story := uuid.New(), uuid.New(), uuid.New()
	ws.EXPECT().ListStoryCharacters(mock.Anything, wrangler, spec.StorySelection{CategoryID: source, FanficIDs: []uuid.UUID{story}}, target).
		Return(&dto.StoryCharacterListResponse{Stories: 1, Characters: []dto.StoryCharacterResponse{}}, nil)

	// when
	status, body := h.NewRequest("POST", "/wrangling/categories/"+source.String()+"/story-characters").WithJSONBody(dto.StoryCharactersRequest{
		Selection: dto.StorySelectionRequest{FanficIDs: []uuid.UUID{story}},
		TargetID:  target,
	}).WithCookie(wranglerCookie).Do()

	// then
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, 1, testutil.UnmarshalJSON[dto.StoryCharacterListResponse](t, body).Stories)
}

func TestMoveStories_PassesTheChosenStoriesAndMatchesOn(t *testing.T) {
	// given
	h, ws := newWranglingHarness(t)
	wrangler := signedInWrangler(h)
	source, target, story, hawkeye, klinger, official := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	ws.EXPECT().MoveStories(mock.Anything, wrangler, spec.StorySelection{CategoryID: source, FanficIDs: []uuid.UUID{story}}, target,
		[]spec.CharacterChoice{{SourceID: hawkeye, TargetID: official}, {SourceID: klinger}}).Return(1, nil)

	// when
	status, body := h.NewRequest("POST", "/categories/"+source.String()+"/move-stories").WithJSONBody(dto.MoveStoriesRequest{
		Selection:  dto.StorySelectionRequest{FanficIDs: []uuid.UUID{story}, Author: "ignored", Search: "ignored"},
		TargetID:   target,
		Characters: []dto.CharacterChoiceRequest{{ID: hawkeye, IntoID: &official}, {ID: klinger}},
	}).WithCookie(wranglerCookie).Do()

	// then
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, 1, testutil.UnmarshalJSON[dto.MoveStoriesResponse](t, body).Moved)
}

func TestMoveStories_ChoosingEverythingSendsTheFiltersInstead(t *testing.T) {
	// given
	h, ws := newWranglingHarness(t)
	wrangler := signedInWrangler(h)
	source, target := uuid.New(), uuid.New()
	ws.EXPECT().MoveStories(mock.Anything, wrangler, spec.StorySelection{CategoryID: source, Author: "NinthFeather", Search: "swamp"}, target, []spec.CharacterChoice{}).Return(4, nil)

	// when
	status, _ := h.NewRequest("POST", "/categories/"+source.String()+"/move-stories").WithJSONBody(dto.MoveStoriesRequest{
		Selection: dto.StorySelectionRequest{Everything: true, FanficIDs: []uuid.UUID{uuid.New()}, Author: "NinthFeather", Search: "swamp"},
		TargetID:  target,
	}).WithCookie(wranglerCookie).Do()

	// then
	assert.Equal(t, http.StatusOK, status)
}

func TestMoveStories_AnswersARefusalAsABadRequest(t *testing.T) {
	tests := []error{wrangling.ErrNoStories, wrangling.ErrBadCharacter, wrangling.ErrBadTarget}

	for _, refusal := range tests {
		t.Run(refusal.Error(), func(t *testing.T) {
			// given
			h, ws := newWranglingHarness(t)
			signedInWrangler(h)
			ws.EXPECT().MoveStories(mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(0, refusal)

			// when
			status, body := h.NewRequest("POST", "/categories/"+uuid.NewString()+"/move-stories").WithJSONBody(dto.MoveStoriesRequest{TargetID: uuid.New()}).WithCookie(wranglerCookie).Do()

			// then
			assert.Equal(t, http.StatusBadRequest, status)
			assert.Contains(t, string(body), refusal.Error())
		})
	}
}

func TestListWranglingStories_PassesTheWriterSearchAndPageOn(t *testing.T) {
	// given
	h, ws := newWranglingHarness(t)
	wrangler := signedInWrangler(h)
	fandom := uuid.New()
	ws.EXPECT().ListStories(mock.Anything, wrangler, spec.WranglingStoryQuery{CategoryID: fandom, Author: "NinthFeather", Search: "swamp", Limit: 10, Offset: 10}).
		Return(&dto.WranglingStoryListResponse{Stories: []dto.WranglingStoryResponse{{Title: "Swamp Tales"}}, Total: 11, Limit: 10, Offset: 10}, nil)

	// when
	status, body := h.NewRequest("GET", "/wrangling/categories/"+fandom.String()+"/stories?author=NinthFeather&search=swamp&limit=10&offset=10").WithCookie(wranglerCookie).Do()

	// then
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, 11, testutil.UnmarshalJSON[dto.WranglingStoryListResponse](t, body).Total)
}
