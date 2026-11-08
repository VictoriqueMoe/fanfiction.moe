package universe

import (
	"context"
	"testing"

	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/contentfilter"
	slursrule "fanfiction.moe/internal/contentfilter/rules/slurs"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/subscription"
	"fanfiction.moe/internal/upload"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	testMocks struct {
		repo       *repository.MockUniverseRepository
		categories *repository.MockCategoryRepository
		characters *repository.MockCharacterRepository
		comments   *comment.MockService
		upload     *upload.MockService
		settings   *settings.MockService
		subscribe  *subscription.MockService
	}
)

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		repo:       repository.NewMockUniverseRepository(t),
		categories: repository.NewMockCategoryRepository(t),
		characters: repository.NewMockCharacterRepository(t),
		comments:   comment.NewMockService(t),
		upload:     upload.NewMockService(t),
		settings:   settings.NewMockService(t),
		subscribe:  subscription.NewMockService(t),
	}

	return NewService(m.repo, m.categories, m.characters, m.comments, m.upload, m.settings, contentfilter.New(slursrule.New()), m.subscribe).(*service), m
}

func universeRow(owner uuid.UUID) *model.CategoryRow {
	return &model.CategoryRow{ID: uuid.New(), Kind: model.CategoryKindUniverse, UniverseOwnerID: &owner, Name: "Lantern Isles"}
}

func TestUpdateDetails_RefusesSomeoneOtherThanTheOwner(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := universeRow(uuid.New())
	m.categories.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	err := svc.UpdateDetails(context.Background(), row.ID, uuid.New(), dto.UniverseUpdateRequest{Name: "Mine now"})

	// then
	assert.ErrorIs(t, err, ErrNotOwner)
}

func TestUpdateDetails_SavesTidiedDetails(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	row := universeRow(owner)
	m.categories.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.categories.EXPECT().SaveUniverseDetails(mock.Anything, spec.UniverseDetails{
		CategoryID: row.ID,
		Name:       "Lantern Isles",
		Tagline:    "Islands lit from below.",
		Overview:   "A sea of lights.",
		IsOpen:     false,
	}).Return(nil)

	// when
	err := svc.UpdateDetails(context.Background(), row.ID, owner, dto.UniverseUpdateRequest{
		Name:     "  Lantern   Isles ",
		Tagline:  " Islands lit from below. ",
		Overview: "A sea of lights.\n",
	})

	// then
	require.NoError(t, err)
}

func TestCreateLorePage_StripsScriptsFromTheBody(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	row := universeRow(owner)
	m.categories.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.repo.EXPECT().ListLorePages(mock.Anything, row.ID).Return(nil, nil)
	pageID := uuid.New()
	m.repo.EXPECT().CreateLorePage(mock.Anything, spec.NewLorePage{CategoryID: row.ID, Title: "Tides", Body: "<p>Twice a day.</p>"}).Return(pageID, nil)
	m.subscribe.EXPECT().LorePageAdded(mock.Anything, subscription.UniverseRef{ID: row.ID, OwnerID: owner, Name: "Lantern Isles"}, pageID, "Tides").Return()

	// when
	_, err := svc.CreateLorePage(context.Background(), row.ID, owner, dto.LorePageRequest{
		Title: " Tides ",
		Body:  `<p>Twice a day.</p><script>alert(1)</script>`,
	})

	// then the page is saved clean and the universe's followers are told
	require.NoError(t, err)
}

func TestReorderLore_NeedsEveryPageOnce(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	row := universeRow(owner)
	first, second := uuid.New(), uuid.New()
	m.categories.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.repo.EXPECT().ListLorePages(mock.Anything, row.ID).Return([]model.LorePageSummaryRow{{ID: first}, {ID: second}}, nil)

	// when
	err := svc.ReorderLore(context.Background(), row.ID, owner, []uuid.UUID{second, second})

	// then
	assert.ErrorIs(t, err, ErrOrderMismatch)
}

func TestGetCharacterProfile_LetsTheUniverseOwnerEditItsCharacters(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	home := universeRow(owner)
	other := uuid.New()
	character := &model.CharacterRow{ID: uuid.New(), CategoryID: home.ID, Name: "Mira", IsOriginal: true}
	m.characters.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)
	m.categories.EXPECT().GetByID(mock.Anything, home.ID).Return(home, nil)
	m.characters.EXPECT().Aliases(mock.Anything, []uuid.UUID{character.ID}).Return(nil, nil)
	m.characters.EXPECT().GetBackstory(mock.Anything, character.ID).Return("<p>Born at low tide.</p>", nil)
	m.characters.EXPECT().ListRelationships(mock.Anything, character.ID).Return([]model.CharacterRelationshipRow{
		{CharacterID: character.ID, RelatedID: other, Label: "sister of", CharacterName: "Mira", RelatedName: "Juno"},
		{CharacterID: other, RelatedID: character.ID, Label: "rival of", CharacterName: "Juno", RelatedName: "Mira"},
	}, nil)

	// when
	got, err := svc.GetCharacterProfile(context.Background(), character.ID, owner)

	// then
	require.NoError(t, err)
	assert.True(t, got.CanEdit)
	assert.Equal(t, []dto.CharacterRelationshipResponse{
		{ID: other, Name: "Juno", Label: "sister of", Direction: "to"},
		{ID: other, Name: "Juno", Label: "rival of", Direction: "from"},
	}, got.Relationships)
}

func TestSetRelationships_RefusesACharacterFromElsewhere(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	home := universeRow(owner)
	character := &model.CharacterRow{ID: uuid.New(), CategoryID: home.ID, IsOriginal: true, OwnerID: &owner}
	stranger := model.CharacterRow{ID: uuid.New(), CategoryID: uuid.New()}
	m.characters.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)
	m.categories.EXPECT().GetByID(mock.Anything, home.ID).Return(home, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{stranger.ID}).Return([]model.CharacterRow{stranger}, nil)

	// when
	err := svc.SetRelationships(context.Background(), character.ID, owner, dto.CharacterRelationshipsRequest{
		Relationships: []dto.CharacterRelationshipRequest{{RelatedID: stranger.ID, Label: "friend of"}},
	})

	// then
	assert.ErrorIs(t, err, ErrBadRelationship)
}

func TestUpdateCharacterProfile_RefusesAWriterWhoDoesNotOwnTheCharacter(t *testing.T) {
	// given
	svc, m := newTestService(t)
	fandom := &model.CategoryRow{ID: uuid.New(), Kind: model.CategoryKindMedia}
	creator := uuid.New()
	character := &model.CharacterRow{ID: uuid.New(), CategoryID: fandom.ID, IsOriginal: true, OwnerID: &creator}
	m.characters.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)
	m.categories.EXPECT().GetByID(mock.Anything, fandom.ID).Return(fandom, nil)

	// when
	err := svc.UpdateCharacterProfile(context.Background(), character.ID, uuid.New(), dto.CharacterProfileRequest{Description: "Mine"})

	// then
	assert.ErrorIs(t, err, ErrNotCharacterOwner)
}

func TestCreateComment_RefusesAMissingLorePage(t *testing.T) {
	// given
	svc, m := newTestService(t)
	pageID := uuid.New()
	m.repo.EXPECT().GetLorePage(mock.Anything, pageID).Return(nil, ErrLorePageNotFound)

	// when
	_, err := svc.CreateComment(context.Background(), spec.CommentTarget{Kind: spec.CommentKindLorePage, ID: pageID}, uuid.New(), dto.CreateCommentRequest{Body: "Lovely"}, nil)

	// then
	assert.ErrorIs(t, err, ErrLorePageNotFound)
}
