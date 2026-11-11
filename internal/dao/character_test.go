package dao_test

import (
	"bytes"
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCharacterDAO_ListsEveryCharacterMergedIntoOne(t *testing.T) {
	// given Kazuya was merged into Kujou, and Kujou into Kazuya Kujou
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	gosick := daotest.CreateCategory(t, repos, user.ID, "GOSICK")
	full := daotest.CreateCharacter(t, repos, gosick, user.ID, "Kazuya Kujou")
	surname := daotest.CreateCharacter(t, repos, gosick, user.ID, "Kujou")
	first := daotest.CreateCharacter(t, repos, gosick, user.ID, "Kazuya")
	daotest.CreateCharacter(t, repos, gosick, user.ID, "Victorique de Blois")
	require.NoError(t, repos.Wrangling.MergeCharacter(ctx, spec.CharacterMerge{SourceID: first, TargetID: surname}))
	require.NoError(t, repos.Wrangling.MergeCharacter(ctx, spec.CharacterMerge{SourceID: surname, TargetID: full}))

	// when
	got, err := repos.Character.ListMergedInto(ctx, full)

	// then
	require.NoError(t, err)
	assert.ElementsMatch(t, []uuid.UUID{surname, first}, ids(got))
}

func TestCharacterDAO_ListsAUsersOriginalsAndEveryCharacterInTheirUniverses(t *testing.T) {
	// given the writer has an original in GOSICK and a universe holding another writer's character
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	writer := daotest.CreateUser(t, repos)
	other := daotest.CreateUser(t, repos)
	gosick := daotest.CreateCategory(t, repos, writer.ID, "GOSICK")
	universe, err := repos.Category.CreateUniverse(ctx, spec.NewUniverse{OwnerID: writer.ID, Name: "Saubure"})
	require.NoError(t, err)
	original, err := repos.Character.Create(ctx, spec.NewCharacter{CategoryID: &gosick, Name: "Rosalind", IsOriginal: true, OwnerID: &writer.ID, Status: "reviewed", CreatedBy: writer.ID})
	require.NoError(t, err)
	visitor, err := repos.Character.Create(ctx, spec.NewCharacter{CategoryID: &universe, Name: "Wanderer", IsOriginal: true, OwnerID: &other.ID, Status: "reviewed", CreatedBy: other.ID})
	require.NoError(t, err)
	_, err = repos.Character.Create(ctx, spec.NewCharacter{CategoryID: &gosick, Name: "Elsewhere", IsOriginal: true, OwnerID: &other.ID, Status: "reviewed", CreatedBy: other.ID})
	require.NoError(t, err)
	daotest.CreateCharacter(t, repos, gosick, writer.ID, "Victorique de Blois")

	// when
	got, err := repos.Character.ListOfUser(ctx, writer.ID)

	// then
	require.NoError(t, err)
	assert.ElementsMatch(t, []uuid.UUID{original, visitor}, ids(got))
}

func ids(characters []model.CharacterSummary) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(characters))
	for _, character := range characters {
		out = append(out, character.ID)
	}

	return out
}

func TestCharacterDAO_MakeCanonTurnsAnOCIntoAFandomCharacterWaitingForWrangling(t *testing.T) {
	// given an OC with a backstory and a picture in a fandom
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	writer := daotest.CreateUser(t, repos)
	alienStage := daotest.CreateCategory(t, repos, writer.ID, "Alien Stage")
	hyuna, err := repos.Character.Create(ctx, spec.NewCharacter{CategoryID: &alienStage, Name: "Hyuna", IsOriginal: true, OwnerID: &writer.ID, Status: model.ReviewStatusReviewed, CreatedBy: writer.ID})
	require.NoError(t, err)
	require.NoError(t, repos.Character.UpdateProfile(ctx, spec.CharacterProfile{ID: hyuna, Description: "A singer.", Backstory: "<p>Written by her creator.</p>", IsOpen: false}))
	require.NoError(t, repos.Character.SetImage(ctx, spec.CharacterImage{ID: hyuna, ImageURL: "/uploads/hyuna.webp", ThumbnailURL: "/uploads/hyuna-small.webp"}))

	// when
	made, err := repos.Character.MakeCanon(ctx, hyuna)

	// then she is part of the cast with no owner and no backstory, keeps her picture, and waits in the wrangling queue
	require.NoError(t, err)
	assert.True(t, made)
	got, err := repos.Character.GetByID(ctx, hyuna)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.False(t, got.IsOriginal)
	assert.Nil(t, got.Owner)
	assert.True(t, got.IsOpen)
	assert.EqualValues(t, model.ReviewStatusUnreviewed, got.Status)
	assert.Empty(t, got.Backstory)
	assert.Equal(t, "A singer.", got.Description)
	assert.Equal(t, "/uploads/hyuna.webp", got.Image.URL)
	queue, _, err := repos.Character.ListUnreviewed(ctx, spec.WranglingPage{Limit: 10})
	require.NoError(t, err)
	require.Len(t, queue, 1)
	assert.Equal(t, hyuna, queue[0].ID)
}

func TestCharacterDAO_MakeCanonRefusesANameTheCastAlreadyHas(t *testing.T) {
	// given the cast already has Luka, and a writer made their own Luka too
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	writer := daotest.CreateUser(t, repos)
	alienStage := daotest.CreateCategory(t, repos, writer.ID, "Alien Stage")
	daotest.CreateCharacter(t, repos, alienStage, writer.ID, "Luka")
	ownLuka, err := repos.Character.Create(ctx, spec.NewCharacter{CategoryID: &alienStage, Name: "Luka", IsOriginal: true, OwnerID: &writer.ID, Status: model.ReviewStatusReviewed, CreatedBy: writer.ID})
	require.NoError(t, err)

	// when
	_, err = repos.Character.MakeCanon(ctx, ownLuka)

	// then
	require.ErrorIs(t, err, daoerr.ErrConflict)
}

func TestCharacterDAO_NameTakenOnlyLooksInsideThatFandom(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	gosick := daotest.CreateCategory(t, repos, user.ID, "GOSICK")
	other := daotest.CreateCategory(t, repos, user.ID, "Victorian Romance Emma")
	daotest.CreateCharacter(t, repos, gosick, user.ID, "Victorique de Blois")

	// when
	inGosick, gosickErr := repos.Character.NameTaken(ctx, gosick, "victorique de blois")
	inOther, otherErr := repos.Character.NameTaken(ctx, other, "Victorique de Blois")

	// then
	require.NoError(t, gosickErr)
	require.NoError(t, otherErr)
	assert.True(t, inGosick)
	assert.False(t, inOther)
}

func TestCharacterDAO_ListsRelationshipsFromBothSides(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	require.NoError(t, w.repos.Character.ReplaceRelationships(ctx, spec.CharacterRelationships{
		CharacterID:   w.victorique,
		Relationships: []spec.CharacterRelationship{{RelatedID: w.grevil, Label: "sister of"}},
	}))

	// when
	victorique, err := w.repos.Character.GetByID(ctx, w.victorique)
	grevil, otherErr := w.repos.Character.GetByID(ctx, w.grevil)

	// then
	require.NoError(t, err)
	require.NoError(t, otherErr)
	require.Len(t, victorique.Relationships, 1)
	assert.Equal(t, "Grevil de Blois", victorique.Relationships[0].RelatedName)
	require.Len(t, grevil.Relationships, 1)
	assert.Equal(t, w.victorique, grevil.Relationships[0].CharacterID)
}

func TestCharacterDAO_GetByIDReturnsTheWholeCharacter(t *testing.T) {
	// given a universe character with a profile, aliases and an owner
	w := newStoryWorld(t)
	ctx := context.Background()
	universe, err := w.repos.Category.CreateUniverse(ctx, spec.NewUniverse{OwnerID: w.author, Name: "Saubure"})
	require.NoError(t, err)
	id, err := w.repos.Character.Create(ctx, spec.NewCharacter{CategoryID: &universe, Name: "Mira", IsOriginal: true, OwnerID: &w.author, Status: "reviewed", CreatedBy: w.author})
	require.NoError(t, err)
	require.NoError(t, w.repos.Character.UpdateProfile(ctx, spec.CharacterProfile{ID: id, Description: "A keeper.", Backstory: "<p>Born at low tide.</p>", IsOpen: true}))
	require.NoError(t, w.repos.Character.SetImage(ctx, spec.CharacterImage{ID: id, ImageURL: "/uploads/mira.webp", ThumbnailURL: "/uploads/mira-small.webp"}))
	require.NoError(t, w.repos.Character.AddAlias(ctx, id, "Mirabel"))

	// when
	got, err := w.repos.Character.GetByID(ctx, id)

	// then
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Mira", got.Name)
	assert.Equal(t, "<p>Born at low tide.</p>", got.Backstory)
	assert.Equal(t, []string{"Mirabel"}, got.Aliases)
	assert.Equal(t, model.Image{URL: "/uploads/mira.webp", ThumbnailURL: "/uploads/mira-small.webp"}, got.Image)
	require.NotNil(t, got.Owner)
	assert.Equal(t, w.author, got.Owner.ID)
	require.NotNil(t, got.UniverseOwnerID)
	assert.Equal(t, w.author, *got.UniverseOwnerID)
	assert.Empty(t, got.Relationships)
}

func TestCharacterDAO_AFandomCharacterHasNoUniverseOwner(t *testing.T) {
	// given
	w := newStoryWorld(t)

	// when
	got, err := w.repos.Character.GetByID(context.Background(), w.victorique)

	// then
	require.NoError(t, err)
	assert.Nil(t, got.UniverseOwnerID)
}

func TestCharacterDAO_KeepsOnePairingPerPairOfCharacters(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	pair := spec.Pairing{FirstCharacterID: w.victorique, SecondCharacterID: w.kazuya}
	if bytes.Compare(w.victorique[:], w.kazuya[:]) > 0 {
		pair = spec.Pairing{FirstCharacterID: w.kazuya, SecondCharacterID: w.victorique}
	}

	// when
	first, err := w.repos.Character.FindOrCreatePairing(ctx, pair)
	require.NoError(t, err)
	second, err := w.repos.Character.FindOrCreatePairing(ctx, pair)
	require.NoError(t, err)
	found, err := w.repos.Character.ListPairingsFor(ctx, []spec.Pairing{pair})

	// then
	require.NoError(t, err)
	assert.Equal(t, first, second)
	require.Len(t, found, 1)
	assert.Equal(t, first, found[0].ID)
	assert.ElementsMatch(t, []string{"Victorique de Blois", "Kazuya Kujou"}, []string{found[0].First.Name, found[0].Second.Name})
}

func TestCharacterDAO_ListsACharactersPairingsAcrossPublishedStories(t *testing.T) {
	// given Victorique is paired with Kazuya twice and with Avril once, plus a draft pairing her with Grevil
	w := newStoryWorld(t)
	ctx := context.Background()
	group := 0
	paired := func(partner uuid.UUID) func(*spec.NewFanfic) {
		return func(s *spec.NewFanfic) {
			s.Relations.Characters = []spec.FanficCharacterChoice{{CharacterID: w.victorique, PairingGroup: &group}, {CharacterID: partner, PairingGroup: &group}}
		}
	}
	w.story(t, "One", paired(w.kazuya))
	w.story(t, "Two", paired(w.kazuya))
	w.story(t, "Three", paired(w.avril))
	w.story(t, "Draft", func(s *spec.NewFanfic) {
		paired(w.grevil)(s)
		s.Status = "draft"
	})

	// when
	got, err := w.repos.Character.ListPairings(ctx, spec.CharacterPairingPage{CharacterID: w.victorique, Limit: 20})
	require.NoError(t, err)
	total, countErr := w.repos.Character.CountPairings(ctx, spec.CharacterPairingPage{CharacterID: w.victorique})

	// then
	require.NoError(t, countErr)
	assert.Equal(t, []model.CharacterPairing{
		{PartnerID: w.kazuya, PartnerName: "Kazuya Kujou", StoryCount: 2},
		{PartnerID: w.avril, PartnerName: "Avril Bradley", StoryCount: 1},
	}, got)
	assert.Equal(t, 2, total)
}
