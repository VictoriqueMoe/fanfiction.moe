package dao_test

import (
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
	require.NoError(t, repos.Character.UpdateProfile(ctx, spec.CharacterProfile{ID: hyuna, Name: "Hyuna", Description: "A singer.", Backstory: "<p>Written by her creator.</p>", IsOpen: false}))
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

func TestCharacterDAO_MarkFanMadeFilesItAsAFanMadeCastMember(t *testing.T) {
	// given a fan-made character added as if from the source
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	writer := daotest.CreateUser(t, repos)
	harryPotter := daotest.CreateCategory(t, repos, writer.ID, "Harry Potter")
	dracia := daotest.CreateCharacter(t, repos, harryPotter, writer.ID, "Dracia Malfoy")

	// when
	marked, err := repos.Character.MarkFanMade(ctx, dracia)

	// then she stays in the shared cast with no owner, is labelled fan-made and leaves the queue
	require.NoError(t, err)
	assert.True(t, marked)
	got, err := repos.Character.GetByID(ctx, dracia)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.True(t, got.FanMade)
	assert.False(t, got.IsOriginal)
	assert.Nil(t, got.Owner)
	assert.EqualValues(t, model.ReviewStatusReviewed, got.Status)
	cast, err := repos.Character.ListByCategories(ctx, []uuid.UUID{harryPotter})
	require.NoError(t, err)
	require.Len(t, cast, 1)
	assert.True(t, cast[0].FanMade)
	queue, _, err := repos.Character.ListUnreviewed(ctx, spec.WranglingPage{Limit: 10})
	require.NoError(t, err)
	assert.Empty(t, queue)
}

func TestCharacterDAO_StoriesSayWhichOfTheirCharactersAreFanMade(t *testing.T) {
	// given a story with Kazuya and Avril, and Avril is marked fan-made
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "The Grey Wolf", func(s *spec.NewFanfic) {
		s.Relations.Characters = []spec.FanficCharacterChoice{{CharacterID: w.kazuya}, {CharacterID: w.avril}}
	})
	_, err := w.repos.Character.MarkFanMade(ctx, w.avril)
	require.NoError(t, err)

	// when
	relations, err := w.repos.Fanfic.GetRelationsBatch(ctx, []uuid.UUID{story})
	require.NoError(t, err)
	single, err := w.repos.Fanfic.GetByID(ctx, story)
	require.NoError(t, err)
	whole, err := w.repos.Fanfic.LoadWhole(ctx, story)
	require.NoError(t, err)

	// then lists, the story page and the download all say so
	for _, characters := range [][]model.FanficCharacter{relations.Characters[story], single.Relations.Characters, whole.Relations.Characters} {
		require.Len(t, characters, 2)
		assert.False(t, characters[0].FanMade)
		assert.True(t, characters[1].FanMade)
	}
}

func TestCharacterDAO_MakeOriginalHandsTheCharacterToWhoeverAddedIt(t *testing.T) {
	// given a writer added their own character as if from the source, and it was marked fan-made by mistake
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	writer := daotest.CreateUser(t, repos)
	harryPotter := daotest.CreateCategory(t, repos, writer.ID, "Harry Potter")
	mira := daotest.CreateCharacter(t, repos, harryPotter, writer.ID, "Mira Vale")
	_, err := repos.Character.MarkFanMade(ctx, mira)
	require.NoError(t, err)

	// when
	owner, err := repos.Character.MakeOriginal(ctx, mira)

	// then she is the writer's own character and no longer fan-made
	require.NoError(t, err)
	require.NotNil(t, owner)
	assert.Equal(t, writer.ID, *owner)
	got, err := repos.Character.GetByID(ctx, mira)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.True(t, got.IsOriginal)
	assert.False(t, got.FanMade)
	require.NotNil(t, got.Owner)
	assert.Equal(t, writer.ID, got.Owner.ID)
	assert.EqualValues(t, model.ReviewStatusReviewed, got.Status)
}

func TestCharacterDAO_MakeOriginalLeavesACharacterWhoseCreatorLeftAlone(t *testing.T) {
	// given the writer who added the character has deleted their account
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	staff := daotest.CreateUser(t, repos)
	leaving := daotest.CreateUser(t, repos)
	harryPotter := daotest.CreateCategory(t, repos, staff.ID, "Harry Potter")
	orphan := daotest.CreateCharacter(t, repos, harryPotter, leaving.ID, "Dracia Malfoy")
	require.NoError(t, repos.User.DeleteAccount(ctx, leaving.ID))

	// when
	owner, err := repos.Character.MakeOriginal(ctx, orphan)

	// then
	require.NoError(t, err)
	assert.Nil(t, owner)
	got, err := repos.Character.GetByID(ctx, orphan)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.False(t, got.IsOriginal)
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
	require.NoError(t, w.repos.Character.UpdateProfile(ctx, spec.CharacterProfile{ID: id, Name: "Mira", Description: "A keeper.", Backstory: "<p>Born at low tide.</p>", IsOpen: true}))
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

func TestCharacterDAO_KeepsOnePairingPerPairOfCharactersAndType(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	romance := spec.NewPairing(w.victorique, w.kazuya, model.PairingRomantic)
	friendship := spec.NewPairing(w.kazuya, w.victorique, model.PairingPlatonic)
	rivalry := spec.NewPairing(w.kazuya, w.victorique, model.PairingOther)

	// when
	first, err := w.repos.Character.FindOrCreatePairing(ctx, romance)
	require.NoError(t, err)
	second, err := w.repos.Character.FindOrCreatePairing(ctx, romance)
	require.NoError(t, err)
	platonic, err := w.repos.Character.FindOrCreatePairing(ctx, friendship)
	require.NoError(t, err)
	other, err := w.repos.Character.FindOrCreatePairing(ctx, rivalry)
	require.NoError(t, err)
	found, err := w.repos.Character.ListPairingsFor(ctx, []spec.Pairing{romance})

	// then the friendship and the rivalry are pairings of their own
	require.NoError(t, err)
	assert.Equal(t, first, second)
	assert.NotEqual(t, first, platonic)
	assert.NotEqual(t, first, other)
	assert.NotEqual(t, platonic, other)
	require.Len(t, found, 1)
	assert.Equal(t, first, found[0].ID)
	assert.Equal(t, model.PairingRomantic, found[0].Kind)
	assert.ElementsMatch(t, []string{"Victorique de Blois", "Kazuya Kujou"}, []string{found[0].First.Name, found[0].Second.Name})
}

func (w storyWorld) pairingCountsAgreeWithARecount(t *testing.T) {
	t.Helper()

	var wrong int
	err := w.repos.DB().QueryRowContext(context.Background(), `
		WITH pairs AS (
		    SELECT DISTINCT me.fanfic_id, me.character_id, other.character_id AS partner_id, p.kind
		    FROM fanfic_pairing_characters me
		    JOIN fanfic_pairings p ON p.fanfic_id = me.fanfic_id AND p.position = me.position
		    JOIN fanfic_pairing_characters other
		      ON other.fanfic_id = me.fanfic_id AND other.position = me.position AND other.character_id <> me.character_id
		), recount AS (
		    SELECT pairs.character_id, pairs.partner_id, pairs.kind, f.language,
		           SUM(t.story_count)::int AS stories, SUM(t.public_story_count)::int AS public_stories,
		           SUM(t.mature_story_count)::int AS mature, SUM(t.mature_public_story_count)::int AS mature_public,
		           SUM(t.not_rated_story_count)::int AS not_rated, SUM(t.not_rated_public_story_count)::int AS not_rated_public
		    FROM pairs
		    JOIN fanfics f ON f.id = pairs.fanfic_id
		    CROSS JOIN LATERAL story_tally(f.status, f.author_hidden, f.rating, f.visibility, 1) t
		    GROUP BY pairs.character_id, pairs.partner_id, pairs.kind, f.language
		)
		SELECT COUNT(*) FROM recount r
		FULL JOIN character_pairing_language_counts c USING (character_id, partner_id, kind, language)
		WHERE COALESCE(r.stories, 0) <> COALESCE(c.story_count, 0)
		   OR COALESCE(r.public_stories, 0) <> COALESCE(c.public_story_count, 0)
		   OR COALESCE(r.mature, 0) <> COALESCE(c.mature_story_count, 0)
		   OR COALESCE(r.mature_public, 0) <> COALESCE(c.mature_public_story_count, 0)
		   OR COALESCE(r.not_rated, 0) <> COALESCE(c.not_rated_story_count, 0)
		   OR COALESCE(r.not_rated_public, 0) <> COALESCE(c.not_rated_public_story_count, 0)`).Scan(&wrong)
	require.NoError(t, err)
	assert.Zero(t, wrong, "stored pairing counts differ from a recount")
}

func TestCharacterPairingCounts_FollowEveryChangeToAStory(t *testing.T) {
	tests := []struct {
		name string
		when func(t *testing.T, w storyWorld, story uuid.UUID)
		want int
	}{
		{name: "a published story counts its pairing", want: 1},
		{
			name: "making it a draft takes the pairing off",
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfics SET status = 'draft' WHERE id = $1`, story)
			},
		},
		{
			name: "deleting the story takes the pairing off",
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `DELETE FROM fanfics WHERE id = $1`, story)
			},
		},
		{
			name: "taking a member out of the pairing takes it off",
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `DELETE FROM fanfic_pairing_characters WHERE fanfic_id = $1 AND character_id = $2`, story, w.kazuya)
			},
		},
		{
			name: "making the romance a friendship moves the count to the friendship",
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfic_pairings SET kind = 'platonic' WHERE fanfic_id = $1`, story)
			},
			want: 1,
		},
		{
			name: "saving the story with the same pairing leaves the count alone",
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				err := w.repos.Fanfic.ReplaceRelations(context.Background(), story, spec.FanficRelations{
					CategoryIDs: []uuid.UUID{w.category},
					Characters:  []spec.FanficCharacterChoice{{CharacterID: w.victorique}, {CharacterID: w.kazuya}},
					Pairings:    []spec.FanficPairingChoice{{Kind: model.PairingRomantic, Members: []int{0, 1}}},
				})
				require.NoError(t, err)
			},
			want: 1,
		},
		{
			name: "merging Kazuya into Avril moves the count to Avril",
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				require.NoError(t, w.repos.Wrangling.MergeCharacter(context.Background(), spec.CharacterMerge{SourceID: w.kazuya, TargetID: w.avril}))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given Victorique and Kazuya's romance in a published story
			w := newStoryWorld(t)
			story := w.story(t, "One", func(s *spec.NewFanfic) {
				s.Relations.Characters = []spec.FanficCharacterChoice{{CharacterID: w.victorique}, {CharacterID: w.kazuya}}
				s.Relations.Pairings = []spec.FanficPairingChoice{{Kind: model.PairingRomantic, Members: []int{0, 1}}}
			})

			// when
			if tt.when != nil {
				tt.when(t, w, story)
			}

			// then
			total, err := w.repos.Character.CountPairings(context.Background(), spec.CharacterPairingPage{CharacterID: w.kazuya})
			require.NoError(t, err)
			assert.Equal(t, tt.want, total)
			w.pairingCountsAgreeWithARecount(t)
		})
	}
}

func TestCharacterDAO_ListsACharactersPairingsAcrossPublishedStories(t *testing.T) {
	// given Victorique's romance with Kazuya in three stories, her friendship with Avril in two, one of them beside the romance, a romance with Avril once, and a draft with Grevil
	w := newStoryWorld(t)
	ctx := context.Background()
	cast := func(pairings ...spec.FanficPairingChoice) func(*spec.NewFanfic) {
		return func(s *spec.NewFanfic) {
			s.Relations.Characters = []spec.FanficCharacterChoice{{CharacterID: w.victorique}, {CharacterID: w.kazuya}, {CharacterID: w.avril}, {CharacterID: w.grevil}}
			s.Relations.Pairings = pairings
		}
	}
	romanceWithKazuya := spec.FanficPairingChoice{Kind: model.PairingRomantic, Members: []int{0, 1}}
	friendshipWithAvril := spec.FanficPairingChoice{Kind: model.PairingPlatonic, Side: true, Members: []int{2, 0}}
	w.story(t, "One", cast(romanceWithKazuya))
	w.story(t, "Two", cast(romanceWithKazuya))
	w.story(t, "Three", cast(friendshipWithAvril))
	w.story(t, "Four", cast(romanceWithKazuya, friendshipWithAvril))
	w.story(t, "Five", cast(spec.FanficPairingChoice{Kind: model.PairingRomantic, Members: []int{0, 2}}))
	w.story(t, "Draft", func(s *spec.NewFanfic) {
		cast(spec.FanficPairingChoice{Kind: model.PairingRomantic, Members: []int{0, 3}})(s)
		s.Status = "draft"
	})

	// when
	got, err := w.repos.Character.ListPairings(ctx, spec.CharacterPairingPage{CharacterID: w.victorique, Limit: 20})
	require.NoError(t, err)
	total, countErr := w.repos.Character.CountPairings(ctx, spec.CharacterPairingPage{CharacterID: w.victorique})

	// then
	require.NoError(t, countErr)
	assert.Equal(t, []model.CharacterPairing{
		{PartnerID: w.kazuya, PartnerName: "Kazuya Kujou", Kind: model.PairingRomantic, StoryCount: 3},
		{PartnerID: w.avril, PartnerName: "Avril Bradley", Kind: model.PairingPlatonic, StoryCount: 2},
		{PartnerID: w.avril, PartnerName: "Avril Bradley", Kind: model.PairingRomantic, StoryCount: 1},
	}, got)
	assert.Equal(t, 3, total)
}

func TestCharacterRepository_RemovesAnUnusedCharacterWithItsFollows(t *testing.T) {
	// given Cordelia, in no story, followed on her own and as part of a pairing, and Victorique, in a story
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos)
	cordelia := daotest.CreateCharacter(t, w.repos, w.category, w.author, "Cordelia Gallo")
	w.story(t, "Lamps", paired(w.victorique, w.kazuya))
	pairingID, err := w.repos.Character.FindOrCreatePairing(ctx, spec.NewPairing(cordelia, w.kazuya, model.PairingRomantic))
	require.NoError(t, err)
	followsHer := spec.SubscriptionRef{UserID: reader.ID, TargetKind: spec.SubscriptionCharacter, TargetID: cordelia}
	followsThePairing := spec.SubscriptionRef{UserID: reader.ID, TargetKind: spec.SubscriptionPairing, TargetID: pairingID}
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, followsHer))
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, followsThePairing))

	// when
	paths, removeErr := w.repos.Character.RemoveUnused(ctx, model.CharacterSummary{ID: cordelia, Image: model.Image{URL: "/uploads/characters/cordelia.webp"}})
	_, refuseErr := w.repos.Character.RemoveUnused(ctx, model.CharacterSummary{ID: w.victorique})

	// then Cordelia and every follow of her are gone, and Victorique stays
	require.NoError(t, removeErr)
	assert.Equal(t, []string{"/uploads/characters/cordelia.webp"}, paths)
	gone, err := w.repos.Character.GetByID(ctx, cordelia)
	require.NoError(t, err)
	assert.Nil(t, gone)
	stillFollowsHer, err := w.repos.Subscription.IsSubscribed(ctx, followsHer)
	require.NoError(t, err)
	assert.False(t, stillFollowsHer)
	stillFollowsThePairing, err := w.repos.Subscription.IsSubscribed(ctx, followsThePairing)
	require.NoError(t, err)
	assert.False(t, stillFollowsThePairing)

	assert.ErrorIs(t, refuseErr, daoerr.ErrConflict)
	kept, err := w.repos.Character.GetByID(ctx, w.victorique)
	require.NoError(t, err)
	assert.NotNil(t, kept)
}

func TestCharacterDAO_RenamesThroughTheProfile(t *testing.T) {
	// given an OC with only a first name
	w := newStoryWorld(t)
	ctx := context.Background()

	// when her surname is added
	err := w.repos.Character.UpdateProfile(ctx, spec.CharacterProfile{ID: w.avril, Name: "Avril Bradley-Smith", Description: "Exchange student"})
	got, getErr := w.repos.Character.GetByID(ctx, w.avril)
	inStories, inErr := w.repos.Character.InStories(ctx, w.avril)

	// then
	require.NoError(t, err)
	require.NoError(t, getErr)
	require.NoError(t, inErr)
	assert.Equal(t, "Avril Bradley-Smith", got.Name)
	assert.False(t, inStories)
}
