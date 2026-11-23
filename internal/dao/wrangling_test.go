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

func TestWranglingDAO_ListsUnreviewedFandomsWithSimilarNames(t *testing.T) {
	// given a typo of an existing fandom
	w := newStoryWorld(t)
	ctx := context.Background()
	typo := daotest.CreateCategory(t, w.repos, w.author, "GOSIK")

	// when
	rows, total, err := w.repos.Category.ListUnreviewedMedia(ctx, spec.WranglingPage{Limit: 20})
	similar, similarErr := w.repos.Category.ListSimilarMedia(ctx, []uuid.UUID{typo})

	// then
	require.NoError(t, err)
	require.NoError(t, similarErr)
	assert.Equal(t, 2, total)
	require.Len(t, rows, 2)
	require.NotEmpty(t, similar[typo])
	assert.Equal(t, w.category, similar[typo][0].ID)
}

func TestWranglingDAO_MergeMovesStoriesAndCharactersAndKeepsTheOldNameAsAnAlias(t *testing.T) {
	// given a duplicate fandom with its own story and two characters, one of which the target already has
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	target := daotest.CreateCategory(t, repos, user.ID, "Fullmetal Alchemist")
	source := daotest.CreateCategory(t, repos, user.ID, "FMA")
	targetEd := daotest.CreateCharacter(t, repos, target, user.ID, "Edward Elric")
	sourceEd := daotest.CreateCharacter(t, repos, source, user.ID, "Edward Elric")
	sourceAl := daotest.CreateCharacter(t, repos, source, user.ID, "Alphonse Elric")
	story := daotest.CreateFanfic(t, repos, daotest.PublishedFanfic(user.ID, "Equivalent Exchange", spec.FanficRelations{
		CategoryIDs: []uuid.UUID{source},
		Characters:  []spec.FanficCharacterChoice{{CharacterID: sourceEd}, {CharacterID: sourceAl}},
	}))

	bothFollow, onlySourceFollower := daotest.CreateUser(t, repos).ID, daotest.CreateUser(t, repos).ID
	for _, ref := range []spec.SubscriptionRef{
		{UserID: bothFollow, TargetKind: spec.SubscriptionFandom, TargetID: source},
		{UserID: bothFollow, TargetKind: spec.SubscriptionFandom, TargetID: target},
		{UserID: onlySourceFollower, TargetKind: spec.SubscriptionFandom, TargetID: source},
	} {
		require.NoError(t, repos.Subscription.Subscribe(ctx, ref))
	}

	// when
	err := repos.Wrangling.MergeCategory(ctx, spec.CategoryMerge{SourceID: source, TargetID: target})

	// then
	require.NoError(t, err)

	followers, err := repos.Subscription.ListSubscriberIDs(ctx, spec.SubscriberQuery{Target: spec.SubscriptionTarget{TargetKind: spec.SubscriptionFandom, TargetID: target}})
	require.NoError(t, err)
	assert.ElementsMatch(t, []uuid.UUID{bothFollow, onlySourceFollower}, followers)

	leftBehind, err := repos.Subscription.ListSubscriberIDs(ctx, spec.SubscriberQuery{Target: spec.SubscriptionTarget{TargetKind: spec.SubscriptionFandom, TargetID: source}})
	require.NoError(t, err)
	assert.Empty(t, leftBehind)

	var targetFollowers, sourceFollowers int
	require.NoError(t, repos.DB().QueryRowContext(ctx, "SELECT follower_count FROM categories WHERE id = $1", target).Scan(&targetFollowers))
	require.NoError(t, repos.DB().QueryRowContext(ctx, "SELECT follower_count FROM categories WHERE id = $1", source).Scan(&sourceFollowers))
	assert.Equal(t, 2, targetFollowers)
	assert.Equal(t, 0, sourceFollowers)

	merged, err := repos.Category.GetByID(ctx, source)
	require.NoError(t, err)
	require.NotNil(t, merged.MergedInto)
	assert.Equal(t, target, *merged.MergedInto)

	aliases, err := repos.Category.Aliases(ctx, []uuid.UUID{target})
	require.NoError(t, err)
	assert.Equal(t, []string{"FMA"}, aliases[target])

	relations, err := repos.Fanfic.GetRelationsBatch(ctx, []uuid.UUID{story})
	require.NoError(t, err)
	require.Len(t, relations.Categories[story], 1)
	assert.Equal(t, target, relations.Categories[story][0].ID)
	characterIDs := []uuid.UUID{relations.Characters[story][0].ID, relations.Characters[story][1].ID}
	assert.ElementsMatch(t, []uuid.UUID{targetEd, sourceAl}, characterIDs)

	al, err := repos.Character.GetByID(ctx, sourceAl)
	require.NoError(t, err)
	assert.Equal(t, &target, al.CategoryID)
}

func TestWranglingDAO_RejectRefilesStoriesAndCharactersThenForgetsTheName(t *testing.T) {
	// given a story filed in a typo fandom, with a character from it
	w := newStoryWorld(t)
	ctx := context.Background()
	typo := daotest.CreateCategory(t, w.repos, w.author, "GOSIK")
	stray := daotest.CreateCharacter(t, w.repos, typo, w.author, "Cecile Lafitte")
	story := w.story(t, "Misfiled", func(s *spec.NewFanfic) {
		s.Relations.CategoryIDs = []uuid.UUID{typo}
		s.Relations.Characters = []spec.FanficCharacterChoice{{CharacterID: stray}}
	})

	// when
	affected, err := w.repos.Wrangling.RejectCategory(ctx, spec.CategoryReject{SourceID: typo, TargetID: w.category})
	relations, relErr := w.repos.Fanfic.GetRelationsBatch(ctx, []uuid.UUID{story})
	gone, goneErr := w.repos.Category.GetByID(ctx, typo)
	moved, movedErr := w.repos.Character.GetByID(ctx, stray)
	taken, takenErr := w.repos.Category.MediaNameTaken(ctx, "anime", "GOSIK")

	// then
	require.NoError(t, err)
	require.NoError(t, relErr)
	require.NoError(t, movedErr)
	require.NoError(t, takenErr)
	require.Len(t, affected, 1)
	assert.Equal(t, story, affected[0].FanficID)
	require.Len(t, relations.Categories[story], 1)
	assert.Equal(t, w.category, relations.Categories[story][0].ID)
	require.NoError(t, goneErr)
	assert.Nil(t, gone)
	assert.Equal(t, &w.category, moved.CategoryID)
	assert.False(t, taken, "a rejected name is not kept as an alias")
}

func TestWranglingDAO_RenameKeepsTheOldNameAsAnAlias(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	typo := daotest.CreateCategory(t, w.repos, w.author, "Umineko no Naku Koro")

	// when
	err := w.repos.Category.Rename(ctx, spec.CategoryRename{ID: typo, Name: "Umineko no Naku Koro ni"})
	aliases, aliasErr := w.repos.Category.Aliases(ctx, []uuid.UUID{typo})
	clash := w.repos.Category.Rename(ctx, spec.CategoryRename{ID: typo, Name: "GOSICK"})

	// then
	require.NoError(t, err)
	require.NoError(t, aliasErr)
	assert.Equal(t, []string{"Umineko no Naku Koro"}, aliases[typo])
	assert.ErrorIs(t, clash, daoerr.ErrConflict)
}

func TestWranglingDAO_RejectCharacterTakesItOffItsStories(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Tagged", func(s *spec.NewFanfic) {
		s.Relations.Characters = []spec.FanficCharacterChoice{{CharacterID: w.avril}, {CharacterID: w.kazuya}}
	})

	// when
	affected, err := w.repos.Wrangling.RejectCharacter(ctx, w.avril)
	relations, relErr := w.repos.Fanfic.GetRelationsBatch(ctx, []uuid.UUID{story})
	gone, goneErr := w.repos.Character.GetByID(ctx, w.avril)

	// then
	require.NoError(t, err)
	require.NoError(t, relErr)
	require.Len(t, affected, 1)
	require.Len(t, relations.Characters[story], 1)
	assert.Equal(t, w.kazuya, relations.Characters[story][0].ID)
	require.NoError(t, goneErr)
	assert.Nil(t, gone)
}

func TestWranglingDAO_FindsFandomsAndCharactersByNameOrAlias(t *testing.T) {
	// given a fandom renamed so its first name became an alias
	w := newStoryWorld(t)
	ctx := context.Background()
	require.NoError(t, w.repos.Category.Rename(ctx, spec.CategoryRename{ID: w.category, Name: "Gosick"}))
	require.NoError(t, w.repos.Character.Rename(ctx, spec.CharacterRename{ID: w.kazuya, Name: "Kazuya Kujo"}))

	// when
	byAlias, aliasErr := w.repos.Category.FindMediaByName(ctx, spec.CategoryNameLookup{Name: "gosick"})
	wrongType, typeErr := w.repos.Category.FindMediaByName(ctx, spec.CategoryNameLookup{Name: "GOSICK", MediaType: "books"})
	character, charErr := w.repos.Character.FindByName(ctx, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{w.category}, Name: "kazuya kujou"})

	// then
	require.NoError(t, aliasErr)
	require.NoError(t, typeErr)
	require.NoError(t, charErr)
	assert.Equal(t, w.category, byAlias)
	assert.Equal(t, uuid.Nil, wrongType)
	assert.Equal(t, w.kazuya, character)
}

func TestWranglingDAO_ListsUnreviewedCharactersWithTheirFandomAndStoryCount(t *testing.T) {
	// given a typed character on one story
	w := newStoryWorld(t)
	ctx := context.Background()
	typed, err := w.repos.Character.Create(ctx, spec.NewCharacter{CategoryID: &w.category, Name: "Avril Bradley II", Status: model.ReviewStatusUnreviewed, CreatedBy: w.author})
	require.NoError(t, err)
	w.story(t, "Lanterns", func(s *spec.NewFanfic) { s.Relations.Characters = single(typed) })

	// when
	rows, total, listErr := w.repos.Character.ListUnreviewed(ctx, spec.WranglingPage{Limit: 20})

	// then the world's four characters and the typed one are all waiting
	require.NoError(t, listErr)
	assert.Equal(t, 5, total)
	require.Len(t, rows, 5)
	last := rows[len(rows)-1]
	assert.Equal(t, typed, last.ID)
	assert.Equal(t, w.category, last.CategoryID)
	assert.Equal(t, "GOSICK", last.CategoryName)
	assert.Equal(t, 1, last.StoryCount)
}

func TestWranglingDAO_MoveCharacterKeepsItOnItsStories(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	other := daotest.CreateCategory(t, w.repos, w.author, "Umineko no Naku Koro ni")
	story := w.story(t, "Crossed", func(s *spec.NewFanfic) {
		s.Relations.Characters = []spec.FanficCharacterChoice{{CharacterID: w.grevil}}
	})

	// when
	moved, err := w.repos.Character.Move(ctx, spec.CharacterMove{ID: w.grevil, CategoryID: other})
	relations, relErr := w.repos.Fanfic.GetRelationsBatch(ctx, []uuid.UUID{story})
	row, rowErr := w.repos.Character.GetByID(ctx, w.grevil)

	// then
	require.NoError(t, err)
	require.NoError(t, relErr)
	require.NoError(t, rowErr)
	assert.True(t, moved)
	assert.Equal(t, &other, row.CategoryID)
	require.Len(t, relations.Characters[story], 1)
	assert.Equal(t, w.grevil, relations.Characters[story][0].ID)
}

func TestWranglingDAO_MergingACharacterMovesItsFollowersAndPairings(t *testing.T) {
	// given a duplicate Victorique, followed on her own, in a romance and a friendship with Kazuya, and paired with herself
	w := newStoryWorld(t)
	ctx := context.Background()
	duplicate := daotest.CreateCharacter(t, w.repos, w.category, w.author, "Victorique")
	romance, err := w.repos.Character.FindOrCreatePairing(ctx, spec.NewPairing(duplicate, w.kazuya, model.PairingRomantic))
	require.NoError(t, err)
	friendship, err := w.repos.Character.FindOrCreatePairing(ctx, spec.NewPairing(duplicate, w.kazuya, model.PairingPlatonic))
	require.NoError(t, err)
	withHerself, err := w.repos.Character.FindOrCreatePairing(ctx, spec.NewPairing(duplicate, w.victorique, model.PairingRomantic))
	require.NoError(t, err)
	fan, shipper, friend, oddity := daotest.CreateUser(t, w.repos).ID, daotest.CreateUser(t, w.repos).ID, daotest.CreateUser(t, w.repos).ID, daotest.CreateUser(t, w.repos).ID
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: fan, TargetKind: spec.SubscriptionCharacter, TargetID: duplicate}))
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: shipper, TargetKind: spec.SubscriptionPairing, TargetID: romance}))
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: friend, TargetKind: spec.SubscriptionPairing, TargetID: friendship}))
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: oddity, TargetKind: spec.SubscriptionPairing, TargetID: withHerself}))

	// when
	err = w.repos.Wrangling.MergeCharacter(ctx, spec.CharacterMerge{SourceID: duplicate, TargetID: w.victorique})

	// then the fan follows the real Victorique, the shipper her romance with Kazuya, the friend their friendship, and a pairing with herself is gone
	require.NoError(t, err)
	victoriqueFans, _ := w.repos.Subscription.ListSubscriberIDs(ctx, spec.SubscriberQuery{Target: spec.SubscriptionTarget{TargetKind: spec.SubscriptionCharacter, TargetID: w.victorique}})
	assert.Equal(t, []uuid.UUID{fan}, victoriqueFans)
	moved, err := w.repos.Character.ListPairingsFor(ctx, []spec.Pairing{
		spec.NewPairing(w.victorique, w.kazuya, model.PairingRomantic),
		spec.NewPairing(w.victorique, w.kazuya, model.PairingPlatonic),
	})
	require.NoError(t, err)
	require.Len(t, moved, 2)
	for _, pairing := range moved {
		followers, _ := w.repos.Subscription.ListSubscriberIDs(ctx, spec.SubscriberQuery{Target: spec.SubscriptionTarget{TargetKind: spec.SubscriptionPairing, TargetID: pairing.ID}})
		if pairing.Kind == model.PairingRomantic {
			assert.Equal(t, []uuid.UUID{shipper}, followers)
			continue
		}
		assert.Equal(t, []uuid.UUID{friend}, followers)
	}
	odditySubs, _ := w.repos.Subscription.ListByUser(ctx, oddity)
	assert.Empty(t, odditySubs)
}

func TestWranglingDAO_MergingACharacterKeepsThemInTheirStorysPairings(t *testing.T) {
	// given a duplicate Victorique paired with Kazuya in one story, and in another story beside the real Victorique
	w := newStoryWorld(t)
	ctx := context.Background()
	duplicate := daotest.CreateCharacter(t, w.repos, w.category, w.author, "Victorique")
	alone := w.story(t, "Alone", paired(duplicate, w.kazuya))
	both := w.story(t, "Both", func(s *spec.NewFanfic) {
		pair(s, spec.FanficPairingChoice{Kind: model.PairingPlatonic}, duplicate, w.avril)
		s.Relations.Characters = append(s.Relations.Characters, single(w.victorique)...)
	})

	// when
	err := w.repos.Wrangling.MergeCharacter(ctx, spec.CharacterMerge{SourceID: duplicate, TargetID: w.victorique})

	// then the real Victorique takes her place in both pairings
	require.NoError(t, err)
	aloneStory, err := w.repos.Fanfic.GetByID(ctx, alone)
	require.NoError(t, err)
	bothStory, err := w.repos.Fanfic.GetByID(ctx, both)
	require.NoError(t, err)
	assert.Equal(t, []model.FanficPairing{{Kind: model.PairingRomantic, CharacterIDs: []uuid.UUID{w.victorique, w.kazuya}}}, aloneStory.Relations.Pairings)
	require.Len(t, bothStory.Relations.Pairings, 1)
	assert.ElementsMatch(t, []uuid.UUID{w.avril, w.victorique}, bothStory.Relations.Pairings[0].CharacterIDs)
}

func TestWranglingDAO_MergeKeepsAnOtherNameButNotTheSameNameAgain(t *testing.T) {
	// given a writer's own Victorique de Blois and a misspelt "Victorika", both to fold into the real one
	w := newStoryWorld(t)
	ctx := context.Background()
	sameName, err := w.repos.Character.Create(ctx, spec.NewCharacter{CategoryID: &w.category, Name: "victorique de blois", IsOriginal: true, OwnerID: &w.author, Status: model.ReviewStatusReviewed, CreatedBy: w.author})
	require.NoError(t, err)
	otherName := daotest.CreateCharacter(t, w.repos, w.category, w.author, "Victorika")

	// when
	require.NoError(t, w.repos.Wrangling.MergeCharacter(ctx, spec.CharacterMerge{SourceID: sameName, TargetID: w.victorique}))
	require.NoError(t, w.repos.Wrangling.MergeCharacter(ctx, spec.CharacterMerge{SourceID: otherName, TargetID: w.victorique}))

	// then only the other name becomes an alias
	aliases, err := w.repos.Character.Aliases(ctx, []uuid.UUID{w.victorique})
	require.NoError(t, err)
	assert.Equal(t, []string{"Victorika"}, aliases[w.victorique])
}

func TestCategoryDAO_WranglingFindsAReviewedFandomWithStoriesOnlyWhenSearchedFor(t *testing.T) {
	// given a filed fandom with a story, a filed fandom with none, and one a writer added
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)
	writer := daotest.CreateUser(t, repos)
	reviewed, err := repos.Listed.Claim(ctx, spec.ExternalClaim{Title: frierenTV, MediaType: "anime", UserID: writer.ID, Names: []string{"Frieren: Beyond Journey's End"}})
	require.NoError(t, err)
	daotest.CreateFanfic(t, repos, daotest.PublishedFanfic(writer.ID, "Journey's End", spec.FanficRelations{CategoryIDs: []uuid.UUID{reviewed}}))
	empty := daotest.CreateCategory(t, repos, writer.ID, "Frieren fan art")
	_, err = repos.Category.ApproveMedia(ctx, empty)
	require.NoError(t, err)
	waiting := daotest.CreateCategory(t, repos, writer.ID, "Frieren fan theories")

	// when
	queue, _, queueErr := repos.Category.ListUnreviewedMedia(ctx, spec.WranglingPage{Limit: 50})
	searched, total, searchErr := repos.Category.ListUnreviewedMedia(ctx, spec.WranglingPage{Search: "Frieren", Limit: 50})

	// then the queue holds only the waiting fandom, and a search reaches the filed one with a story but not the empty one
	require.NoError(t, queueErr)
	require.NoError(t, searchErr)
	queued := map[uuid.UUID]string{}
	for _, fandom := range queue {
		queued[fandom.ID] = fandom.Status
	}
	assert.Equal(t, "unreviewed", queued[waiting])
	assert.NotContains(t, queued, reviewed)
	found := map[uuid.UUID]string{}
	for _, fandom := range searched {
		found[fandom.ID] = fandom.Status
	}
	assert.Equal(t, 2, total)
	assert.Equal(t, "reviewed", found[reviewed])
	assert.Equal(t, "unreviewed", found[waiting])
	assert.NotContains(t, found, empty)
}

func TestCharacterDAO_WranglingFindsEveryWaitingCharacterOfAFandomByItsName(t *testing.T) {
	// given two waiting characters in one fandom and one elsewhere
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	writer := daotest.CreateUser(t, repos)
	gunvolt := daotest.CreateCategory(t, repos, writer.ID, "Azure Striker Gunvolt")
	other := daotest.CreateCategory(t, repos, writer.ID, "Dead Space")
	copen := daotest.CreateCharacter(t, repos, gunvolt, writer.ID, "Copen")
	joule := daotest.CreateCharacter(t, repos, gunvolt, writer.ID, "Joule")
	isaac := daotest.CreateCharacter(t, repos, other, writer.ID, "Isaac Clarke")

	// when
	got, total, err := repos.Character.ListUnreviewed(ctx, spec.WranglingPage{Search: "Gunvolt", Limit: 50})

	// then
	require.NoError(t, err)
	ids := make([]uuid.UUID, 0, len(got))
	for _, character := range got {
		ids = append(ids, character.ID)
	}
	assert.Equal(t, 2, total)
	assert.ElementsMatch(t, []uuid.UUID{copen, joule}, ids)
	assert.NotContains(t, ids, isaac)
}
