package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	aotManga  = model.ExternalRef{Kind: model.ExternalKindManga, ExternalID: "23390"}
	aotOne    = model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "16498"}
	aotTwo    = model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "25777"}
	aotThree  = model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "35760"}
	frierenTV = model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "52991"}
)

func listing(ref model.ExternalRef, title, english string, popularity int) spec.ExternalListing {
	return spec.ExternalListing{ExternalRef: ref, Title: title, TitleEn: english, Popularity: popularity, StartYear: 2013}
}

func entry(ref model.ExternalRef, title, english string, parent *spec.ExternalListing, characters ...spec.ExternalCharacter) spec.ExternalEntry {
	return spec.ExternalEntry{ExternalListing: listing(ref, title, english, 100), Parent: parent, Characters: characters}
}

func anilistCharacter(id, name string, aliases ...string) spec.ExternalCharacter {
	return spec.ExternalCharacter{Source: "anilist", SourceID: id, Name: name, Aliases: aliases}
}

func listAot(t *testing.T, repos *repository.Repositories) {
	t.Helper()

	_, err := repos.Listed.UpsertListings(context.Background(), spec.ExternalListings{MediaType: "anime", Listings: []spec.ExternalListing{
		listing(aotOne, "Shingeki no Kyojin", "Attack on Titan", 4000),
		listing(aotTwo, "Shingeki no Kyojin Season 2", "Attack on Titan Season 2", 3000),
		listing(aotThree, "Shingeki no Kyojin Season 3", "Attack on Titan Season 3", 2500),
		listing(frierenTV, "Sousou no Frieren", "Frieren: Beyond Journey's End", 3500),
	}})
	require.NoError(t, err)
}

func TestExternalDAO_ListsTitlesAndKeepsWhatWasFetched(t *testing.T) {
	// given a listed title that was later fetched with its details
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)
	parent := listing(aotManga, "Shingeki no Kyojin", "Attack on Titan", 0)
	require.NoError(t, repos.Listed.SaveBatch(ctx, spec.ExternalBatch{
		MediaType: "anime",
		Requested: []model.ExternalRef{aotTwo, frierenTV},
		Entries:   []spec.ExternalEntry{entry(aotTwo, "Shingeki no Kyojin Season 2", "Attack on Titan Season 2", &parent, anilistCharacter("40882", "Eren Yeager", "エレン・イェーガー"))},
	}))

	// when the nightly list runs again with new numbers
	changed, err := repos.Listed.UpsertListings(ctx, spec.ExternalListings{MediaType: "anime", Listings: []spec.ExternalListing{
		listing(aotTwo, "Renamed by the list", "", 9999),
	}})

	// then the fetched details survive and only the numbers change
	require.NoError(t, err)
	assert.Equal(t, 1, changed)
	two, err := repos.Listed.GetTitle(ctx, aotTwo)
	require.NoError(t, err)
	require.NotNil(t, two)
	assert.True(t, two.Fetched)
	assert.Equal(t, "Attack on Titan Season 2", two.TitleEn)
	assert.Equal(t, &aotManga, two.Parent)

	manga, err := repos.Listed.GetTitle(ctx, aotManga)
	require.NoError(t, err)
	require.NotNil(t, manga)
	assert.False(t, manga.Fetched)

	frieren, err := repos.Listed.GetTitle(ctx, frierenTV)
	require.NoError(t, err)
	assert.True(t, frieren.Fetched)
}

func TestExternalDAO_CountsOnlyNewAndChangedListings(t *testing.T) {
	// given the list already saved once
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)

	// when the same list arrives again with one new number and one new title
	changed, err := repos.Listed.UpsertListings(ctx, spec.ExternalListings{MediaType: "anime", Listings: []spec.ExternalListing{
		listing(aotOne, "Shingeki no Kyojin", "Attack on Titan", 4000),
		listing(aotTwo, "Shingeki no Kyojin Season 2", "Attack on Titan Season 2", 3001),
		listing(aotThree, "Shingeki no Kyojin Season 3", "Attack on Titan Season 3", 2500),
		listing(frierenTV, "Sousou no Frieren", "Frieren: Beyond Journey's End", 3500),
		listing(aotManga, "Shingeki no Kyojin", "Attack on Titan", 10),
	}})

	// then the three unchanged titles are not counted
	require.NoError(t, err)
	assert.Equal(t, 2, changed)
}

func TestListedDAO_QueuesOldestFirstWhateverTheKind(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)
	_, err := repos.Listed.UpsertListings(ctx, spec.ExternalListings{MediaType: "anime", Listings: []spec.ExternalListing{listing(aotManga, "Shingeki no Kyojin", "", 10)}})
	require.NoError(t, err)
	require.NoError(t, repos.Listed.Queue(ctx, aotThree))
	require.NoError(t, repos.Listed.Queue(ctx, aotManga))
	require.NoError(t, repos.Listed.Queue(ctx, aotOne))

	// when
	queued, err := repos.Listed.ListQueue(ctx, 50)
	require.NoError(t, err)

	// then
	assert.Equal(t, []model.ExternalRef{aotThree, aotManga, aotOne}, queued)
}

func TestListedDAO_CountTitlesSplitsEachKindByState(t *testing.T) {
	// given four listed anime, one queued and one fetched, and a manga
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)
	_, err := repos.Listed.UpsertListings(ctx, spec.ExternalListings{MediaType: "anime", Listings: []spec.ExternalListing{listing(aotManga, "Shingeki no Kyojin", "", 10)}})
	require.NoError(t, err)
	require.NoError(t, repos.Listed.Queue(ctx, aotOne))
	require.NoError(t, repos.Listed.SaveBatch(ctx, spec.ExternalBatch{MediaType: "anime", Requested: []model.ExternalRef{aotThree}}))

	// when
	counts, err := repos.Listed.CountTitles(ctx)

	// then
	require.NoError(t, err)
	assert.ElementsMatch(t, []model.ExternalTitleCounts{
		{Kind: model.ExternalKindAnime, Fetched: 1, Queued: 1, Unfetched: 2},
		{Kind: model.ExternalKindManga, Unfetched: 1},
	}, counts)
}

func TestListedDAO_AnyQueuedLooksOnlyAtItsMediaType(t *testing.T) {
	// given an anime is queued
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)
	require.NoError(t, repos.Listed.Queue(ctx, aotOne))

	// when
	anime, err := repos.Listed.AnyQueued(ctx, "anime")
	require.NoError(t, err)
	books, err := repos.Listed.AnyQueued(ctx, "books")
	require.NoError(t, err)

	// then
	assert.True(t, anime)
	assert.False(t, books)
}

func TestListedRepository_ClaimMakesOneFandomPerTitle(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)
	reader, other := daotest.CreateUser(t, repos), daotest.CreateUser(t, repos)
	claim := spec.ExternalClaim{Title: aotThree, MediaType: "anime", UserID: reader.ID, Names: []string{"Attack on Titan Season 3"}}

	// when two people pick the same title
	first, err := repos.Listed.Claim(ctx, claim)
	require.NoError(t, err)
	claim.UserID = other.ID
	second, err := repos.Listed.Claim(ctx, claim)
	require.NoError(t, err)

	// then they share one fandom, it is loading, and the title is queued
	assert.Equal(t, first, second)
	fandom, err := repos.Category.GetByID(ctx, first)
	require.NoError(t, err)
	assert.Equal(t, "Attack on Titan Season 3", fandom.Name)
	assert.True(t, fandom.FromExternal)
	assert.True(t, fandom.ExternalLoading)
	queued, err := repos.Listed.ListQueue(ctx, 50)
	require.NoError(t, err)
	assert.Equal(t, []model.ExternalRef{aotThree}, queued)
}

func TestListedRepository_ClaimAdoptsAFandomAnAuthorAlreadyAdded(t *testing.T) {
	// given an author added "Frieren: Beyond Journey's End" before the list knew it
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)
	author := daotest.CreateUser(t, repos)
	added := daotest.CreateCategory(t, repos, author.ID, "Frieren: Beyond Journey's End")

	// when
	claimed, err := repos.Listed.Claim(ctx, spec.ExternalClaim{Title: frierenTV, MediaType: "anime", UserID: author.ID, Names: []string{"Frieren: Beyond Journey's End"}})

	// then
	require.NoError(t, err)
	assert.Equal(t, added, claimed)
}

func TestListedRepository_ClaimSkipsANameAnotherListedFandomHolds(t *testing.T) {
	// given a listed fandom already called "Attack on Titan"
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)
	reader := daotest.CreateUser(t, repos)
	taken, err := repos.Listed.Claim(ctx, spec.ExternalClaim{Title: aotOne, MediaType: "anime", UserID: reader.ID, Names: []string{"Attack on Titan"}})
	require.NoError(t, err)

	// when another title asks for the same name first
	claimed, err := repos.Listed.Claim(ctx, spec.ExternalClaim{Title: frierenTV, MediaType: "anime", UserID: reader.ID, Names: []string{"Attack on Titan", "Attack on Titan (2013)"}})

	// then it takes the next name
	require.NoError(t, err)
	assert.NotEqual(t, taken, claimed)
	fandom, err := repos.Category.GetByID(ctx, claimed)
	require.NoError(t, err)
	assert.Equal(t, "Attack on Titan (2013)", fandom.Name)
}

func TestListedRepository_LinkFranchiseFoldsSeasonsIntoOneFandomWithItsCharacters(t *testing.T) {
	// given season 2 and season 3 were picked separately and every title is fetched
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)
	waiter := daotest.CreateUser(t, repos)
	manga := listing(aotManga, "Shingeki no Kyojin", "Attack on Titan", 0)
	one, two := listing(aotOne, "Shingeki no Kyojin", "Attack on Titan", 0), listing(aotTwo, "Shingeki no Kyojin Season 2", "Attack on Titan Season 2", 0)
	eren := anilistCharacter("40882", "Eren Yeager", "エレン・イェーガー", "Eren Jaeger")
	mikasa := anilistCharacter("40881", "Mikasa Ackerman", "ミカサ・アッカーマン")
	require.NoError(t, repos.Listed.SaveBatch(ctx, spec.ExternalBatch{MediaType: "anime", Entries: []spec.ExternalEntry{
		entry(aotManga, "Shingeki no Kyojin", "Attack on Titan", nil, eren),
		entry(aotOne, "Shingeki no Kyojin", "Attack on Titan", &manga, eren, mikasa),
		entry(aotTwo, "Shingeki no Kyojin Season 2", "Attack on Titan Season 2", &one, eren),
		entry(aotThree, "Shingeki no Kyojin Season 3", "Attack on Titan Season 3", &two, mikasa),
	}}))
	seasonTwo, err := repos.Listed.Claim(ctx, spec.ExternalClaim{Title: aotTwo, MediaType: "anime", UserID: waiter.ID, Names: []string{"Attack on Titan Season 2"}})
	require.NoError(t, err)
	seasonThree, err := repos.Listed.Claim(ctx, spec.ExternalClaim{Title: aotThree, MediaType: "anime", UserID: waiter.ID, Names: []string{"Attack on Titan Season 3"}})
	require.NoError(t, err)

	// when season 3 links up its chain, taking season 2's fandom with it
	waiters, err := repos.Listed.LinkFranchise(ctx, spec.FranchiseLink{
		Chain:     spec.ExternalChain{CategoryID: seasonThree, Titles: []model.ExternalRef{aotThree, aotTwo, aotOne, aotManga}},
		MediaType: "anime",
		MergeIDs:  []uuid.UUID{seasonTwo},
		Names:     []string{"Attack on Titan"},
		Aliases:   []string{"Shingeki no Kyojin", "Attack on Titan Season 2", "Attack on Titan Season 3"},
		Complete:  true,
	})
	require.NoError(t, err)

	// then
	assert.Equal(t, []uuid.UUID{waiter.ID}, waiters)

	fandom, err := repos.Category.GetByID(ctx, seasonThree)
	require.NoError(t, err)
	assert.Equal(t, "Attack on Titan", fandom.Name)
	assert.True(t, fandom.FromExternal)
	assert.False(t, fandom.ExternalLoading)

	merged, err := repos.Category.GetByID(ctx, seasonTwo)
	require.NoError(t, err)
	assert.Equal(t, &seasonThree, merged.MergedInto)

	for _, ref := range []model.ExternalRef{aotOne, aotTwo, aotThree, aotManga} {
		title, err := repos.Listed.GetTitle(ctx, ref)
		require.NoError(t, err)
		assert.Equal(t, &seasonThree, title.CategoryID, ref.ExternalID)
		assert.True(t, title.Linked, ref.ExternalID)
	}

	characters, err := repos.Character.ListByCategories(ctx, []uuid.UUID{seasonThree})
	require.NoError(t, err)
	names := make([]string, 0, len(characters))
	for _, character := range characters {
		names = append(names, character.Name)
	}
	assert.ElementsMatch(t, []string{"Eren Yeager", "Mikasa Ackerman"}, names)

	found, err := repos.Character.FindByName(ctx, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{seasonThree}, Name: "Eren Jaeger"})
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, found)

	aliases, err := repos.Category.Aliases(ctx, []uuid.UUID{seasonThree})
	require.NoError(t, err)
	assert.Contains(t, aliases[seasonThree], "Shingeki no Kyojin")
	assert.Contains(t, aliases[seasonThree], "Attack on Titan Season 2")
}

func TestListedRepository_LinkingAgainAddsNoSecondCharacter(t *testing.T) {
	// given a franchise already linked
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)
	reader := daotest.CreateUser(t, repos)
	eren := anilistCharacter("40882", "Eren Yeager")
	require.NoError(t, repos.Listed.SaveBatch(ctx, spec.ExternalBatch{MediaType: "anime", Entries: []spec.ExternalEntry{entry(aotOne, "Shingeki no Kyojin", "Attack on Titan", nil, eren)}}))
	fandom, err := repos.Listed.Claim(ctx, spec.ExternalClaim{Title: aotOne, MediaType: "anime", UserID: reader.ID, Names: []string{"Attack on Titan"}})
	require.NoError(t, err)
	link := spec.FranchiseLink{Chain: spec.ExternalChain{CategoryID: fandom, Titles: []model.ExternalRef{aotOne}}, MediaType: "anime", Names: []string{"Attack on Titan"}, Complete: true}
	_, err = repos.Listed.LinkFranchise(ctx, link)
	require.NoError(t, err)

	// when the same character arrives again under a new spelling
	require.NoError(t, repos.Listed.SaveBatch(ctx, spec.ExternalBatch{MediaType: "anime", Entries: []spec.ExternalEntry{entry(aotOne, "Shingeki no Kyojin", "Attack on Titan", nil, anilistCharacter("40882", "Eren Jaeger"))}}))
	_, err = repos.Listed.LinkFranchise(ctx, link)
	require.NoError(t, err)

	// then the fandom still has one Eren, and the new spelling finds him
	characters, err := repos.Character.ListByCategories(ctx, []uuid.UUID{fandom})
	require.NoError(t, err)
	require.Len(t, characters, 1)
	assert.Equal(t, "Eren Yeager", characters[0].Name)
	found, err := repos.Character.FindByName(ctx, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{fandom}, Name: "Eren Jaeger"})
	require.NoError(t, err)
	assert.Equal(t, characters[0].ID, found)
}

func TestListedRepository_LinksATitleWhoseListNamesTwoCharactersTheSame(t *testing.T) {
	// given a cast list with two different entries both called Jean Grey, as Wikidata gives for X-Men
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)
	reader := daotest.CreateUser(t, repos)
	require.NoError(t, repos.Listed.SaveBatch(ctx, spec.ExternalBatch{MediaType: "anime", Entries: []spec.ExternalEntry{
		entry(aotOne, "Shingeki no Kyojin", "Attack on Titan", nil, anilistCharacter("1", "Jean Grey"), anilistCharacter("2", "Jean Grey"), anilistCharacter("3", "Magneto")),
	}}))
	fandom, err := repos.Listed.Claim(ctx, spec.ExternalClaim{Title: aotOne, MediaType: "anime", UserID: reader.ID, Names: []string{"Attack on Titan"}})
	require.NoError(t, err)

	// when
	_, err = repos.Listed.LinkFranchise(ctx, spec.FranchiseLink{Chain: spec.ExternalChain{CategoryID: fandom, Titles: []model.ExternalRef{aotOne}}, MediaType: "anime", Names: []string{"Attack on Titan"}, Complete: true})

	// then the fandom gets one Jean Grey, which both entries point at
	require.NoError(t, err)
	characters, err := repos.Character.ListByCategories(ctx, []uuid.UUID{fandom})
	require.NoError(t, err)
	names := make([]string, 0, len(characters))
	for _, character := range characters {
		names = append(names, character.Name)
	}
	assert.ElementsMatch(t, []string{"Jean Grey", "Magneto"}, names)
}

func TestListedDAO_ListUnfetchedTakesTitlesOfOneKindByPopularityAndSkipsTheQueue(t *testing.T) {
	// given four listed anime, one queued by a writer and one already fetched, and a manga
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)
	_, err := repos.Listed.UpsertListings(ctx, spec.ExternalListings{MediaType: "anime", Listings: []spec.ExternalListing{listing(aotManga, "Shingeki no Kyojin", "", 9000000)}})
	require.NoError(t, err)
	require.NoError(t, repos.Listed.Queue(ctx, aotOne))
	require.NoError(t, repos.Listed.SaveBatch(ctx, spec.ExternalBatch{MediaType: "anime", Requested: []model.ExternalRef{aotThree}}))

	// when
	unfetched, err := repos.Listed.ListUnfetched(ctx, model.ExternalKindAnime, 50)

	// then the rest of the anime come most popular first, without the manga
	require.NoError(t, err)
	assert.Equal(t, []model.ExternalRef{frierenTV, aotTwo}, unfetched)
}

func TestListedDAO_ListFranchiseFollowsRelationsBothWays(t *testing.T) {
	// given the anime relates to its manga, and the manga to a later manga the anime never mentions
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)
	later := model.ExternalRef{Kind: model.ExternalKindManga, ExternalID: "99999"}
	anime := entry(aotOne, "Shingeki no Kyojin", "Attack on Titan", nil)
	anime.Related = []spec.ExternalListing{listing(aotManga, "Shingeki no Kyojin", "Attack on Titan", 0)}
	manga := entry(aotManga, "Shingeki no Kyojin", "Attack on Titan", nil)
	manga.Related = []spec.ExternalListing{listing(later, "Shingeki no Kyojin: Before the Fall", "", 0)}
	require.NoError(t, repos.Listed.SaveBatch(ctx, spec.ExternalBatch{MediaType: "anime", Entries: []spec.ExternalEntry{anime, manga}}))

	// when the franchise is asked for from the later manga, which relates to nothing itself
	franchise, err := repos.Listed.ListFranchise(ctx, later)

	// then the whole franchise comes back, the unrelated seasons do not
	require.NoError(t, err)
	refs := make([]model.ExternalRef, 0, len(franchise))
	for _, member := range franchise {
		refs = append(refs, member.ExternalRef)
	}
	assert.ElementsMatch(t, []model.ExternalRef{aotOne, aotManga, later}, refs)
}

func TestListedRepository_APartialLinkKeepsTheFandomLoading(t *testing.T) {
	// given a fandom whose first title is fetched but whose series is not finished
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)
	reader := daotest.CreateUser(t, repos)
	fandom, err := repos.Listed.Claim(ctx, spec.ExternalClaim{Title: aotOne, MediaType: "anime", UserID: reader.ID, Names: []string{"Attack on Titan"}})
	require.NoError(t, err)
	require.NoError(t, repos.Listed.SaveBatch(ctx, spec.ExternalBatch{MediaType: "anime", Entries: []spec.ExternalEntry{entry(aotOne, "Shingeki no Kyojin", "Attack on Titan", nil, anilistCharacter("40882", "Eren Yeager"))}}))
	link := spec.FranchiseLink{Chain: spec.ExternalChain{CategoryID: fandom, Titles: []model.ExternalRef{aotOne}}, MediaType: "anime", Names: []string{"Attack on Titan"}}

	// when it links what it has, then links again once the series is in
	_, err = repos.Listed.LinkFranchise(ctx, link)
	require.NoError(t, err)
	partial, err := repos.Category.GetByID(ctx, fandom)
	require.NoError(t, err)
	characters, err := repos.Character.ListByCategories(ctx, []uuid.UUID{fandom})
	require.NoError(t, err)
	link.Complete = true
	_, err = repos.Listed.LinkFranchise(ctx, link)
	require.NoError(t, err)
	finished, err := repos.Category.GetByID(ctx, fandom)
	require.NoError(t, err)

	// then the characters were there straight away, and loading ended only with the series
	assert.Len(t, characters, 1)
	assert.True(t, partial.ExternalLoading)
	assert.False(t, finished.ExternalLoading)
}

func TestListedRepository_JoinsACharacterTypedWhileTheListWasComing(t *testing.T) {
	// given a writer typed "Eren Jaeger" before AniList's list, which calls him "Eren Yeager", arrived
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)
	writer := daotest.CreateUser(t, repos)
	fandom, err := repos.Listed.Claim(ctx, spec.ExternalClaim{Title: aotOne, MediaType: "anime", UserID: writer.ID, Names: []string{"Attack on Titan"}})
	require.NoError(t, err)
	typed, err := repos.Character.Create(ctx, spec.NewCharacter{CategoryID: &fandom, Name: "Eren Jaeger", Status: model.ReviewStatusUnreviewed, CreatedBy: writer.ID})
	require.NoError(t, err)
	require.NoError(t, repos.Listed.SaveBatch(ctx, spec.ExternalBatch{MediaType: "anime", Entries: []spec.ExternalEntry{
		entry(aotOne, "Shingeki no Kyojin", "Attack on Titan", nil, anilistCharacter("40882", "Eren Yeager", "Eren Jaeger")),
	}}))

	// when the list arrives
	_, err = repos.Listed.LinkFranchise(ctx, spec.FranchiseLink{
		Chain:     spec.ExternalChain{CategoryID: fandom, Titles: []model.ExternalRef{aotOne}},
		MediaType: "anime",
		Names:     []string{"Attack on Titan"},
		Complete:  true,
	})
	require.NoError(t, err)

	// then there is one Eren, the typed one, now reviewed and found by AniList's spelling too
	characters, err := repos.Character.ListByCategories(ctx, []uuid.UUID{fandom})
	require.NoError(t, err)
	require.Len(t, characters, 1)
	assert.Equal(t, typed, characters[0].ID)
	assert.Equal(t, model.ReviewStatusReviewed, characters[0].Status)
	found, err := repos.Character.FindByName(ctx, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{fandom}, Name: "Eren Yeager"})
	require.NoError(t, err)
	assert.Equal(t, typed, found)
}

func TestListedRepository_AttachesPendingImportCharactersWhenTheListArrives(t *testing.T) {
	// given an imported draft waiting for "Louise" and an unknown name
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	listAot(t, repos)
	author := daotest.CreateUser(t, repos)
	fandom, err := repos.Listed.Claim(ctx, spec.ExternalClaim{Title: frierenTV, MediaType: "anime", UserID: author.ID, Names: []string{"Frieren: Beyond Journey's End"}})
	require.NoError(t, err)
	draft := daotest.PublishedFanfic(author.ID, "Imported", spec.FanficRelations{CategoryIDs: []uuid.UUID{fandom}})
	draft.Status = "draft"
	story := daotest.CreateFanfic(t, repos, draft)
	require.NoError(t, repos.PendingCharacter.Add(ctx, spec.PendingCharacter{FanficID: story, CategoryID: fandom, Name: "Frieren"}))
	require.NoError(t, repos.PendingCharacter.Add(ctx, spec.PendingCharacter{FanficID: story, CategoryID: fandom, Name: "Nobody Known"}))
	require.NoError(t, repos.Listed.SaveBatch(ctx, spec.ExternalBatch{MediaType: "anime", Entries: []spec.ExternalEntry{
		entry(frierenTV, "Sousou no Frieren", "Frieren: Beyond Journey's End", nil, anilistCharacter("176754", "Frieren", "フリーレン")),
	}}))

	// when the list arrives
	_, err = repos.Listed.LinkFranchise(ctx, spec.FranchiseLink{
		Chain:     spec.ExternalChain{CategoryID: fandom, Titles: []model.ExternalRef{frierenTV}},
		MediaType: "anime",
		Names:     []string{"Frieren: Beyond Journey's End"},
		Complete:  true,
	})
	require.NoError(t, err)

	// then the match is on the story and only the unknown name is left to pick
	pending, err := repos.PendingCharacter.ListOfFanfic(ctx, spec.PendingCharacterOwner{FanficID: story, OwnerID: author.ID})
	require.NoError(t, err)
	assert.Equal(t, []string{"Nobody Known"}, pending)

	stranger := daotest.CreateUser(t, repos)
	hidden, err := repos.PendingCharacter.ListOfFanfic(ctx, spec.PendingCharacterOwner{FanficID: story, OwnerID: stranger.ID})
	require.NoError(t, err)
	assert.Empty(t, hidden)

	relations, err := repos.Fanfic.GetRelationsBatch(ctx, []uuid.UUID{story})
	require.NoError(t, err)
	require.Len(t, relations.Characters[story], 1)
	assert.Equal(t, "Frieren", relations.Characters[story][0].Name)
}

func TestSearchDAO_FindsUnusedOutsideTitlesOnlyWhenAskedFor(t *testing.T) {
	// given one title already used by a fandom
	w := newStoryWorld(t)
	ctx := context.Background()
	listAot(t, w.repos)
	_, err := w.repos.Listed.Claim(ctx, spec.ExternalClaim{Title: aotOne, MediaType: "anime", UserID: w.author, Names: []string{"Attack on Titan"}})
	require.NoError(t, err)
	reader := spec.SearchScope{SignedIn: true, Adult: true}

	// when
	titles := searchFor(t, w, "attack on titan", reader, model.SearchEntityTitle)
	romaji := searchFor(t, w, "kyojin", reader, model.SearchEntityTitle)
	japanese := searchFor(t, w, "frieren", reader, model.SearchEntityTitle)

	// then
	assert.ElementsMatch(t, []string{"Attack on Titan Season 2", "Attack on Titan Season 3"}, titles)
	assert.ElementsMatch(t, []string{"Attack on Titan Season 2", "Attack on Titan Season 3"}, romaji)
	assert.Equal(t, []string{"Frieren: Beyond Journey's End"}, japanese)
}

func TestSearchDAO_OffersOnlyTitlesFromTheList(t *testing.T) {
	// given a manga saved only because the anime relates to it
	w := newStoryWorld(t)
	ctx := context.Background()
	listAot(t, w.repos)
	anime := entry(aotOne, "Shingeki no Kyojin", "Attack on Titan", nil)
	anime.Related = []spec.ExternalListing{listing(aotManga, "Shingeki no Kyojin: Before the Fall", "Attack on Titan: Before the Fall", 0)}
	require.NoError(t, w.repos.Listed.SaveBatch(ctx, spec.ExternalBatch{MediaType: "anime", Entries: []spec.ExternalEntry{anime}}))
	reader := spec.SearchScope{SignedIn: true, Adult: true}

	// when
	titles := searchFor(t, w, "before the fall", reader, model.SearchEntityTitle)

	// then it is reached through its show, not offered on its own
	assert.Empty(t, titles)
}

func TestSearchDAO_HidesATitleAFandomIsAlreadyNamedAfter(t *testing.T) {
	// given a hand-made fandom spelt differently from the listed title
	w := newStoryWorld(t)
	ctx := context.Background()
	listAot(t, w.repos)
	_, err := w.repos.Category.CreateMedia(ctx, spec.NewMediaCategory{MediaType: "anime", Name: "FRIEREN: BEYOND JOURNEY'S END", CreatedBy: w.author})
	require.NoError(t, err)
	reader := spec.SearchScope{SignedIn: true, Adult: true}

	// when
	titles := searchFor(t, w, "frieren", reader, model.SearchEntityTitle)

	// then the fandom is the only way to pick it
	assert.Empty(t, titles)
}

func TestListedDAO_KeepsAPictureCreditOnlyWithThePictureItCame(t *testing.T) {
	// given Victorique came from Wikidata with a Commons picture, and Kazuya already has a picture
	w := newStoryWorld(t)
	ctx := context.Background()
	_, err := w.repos.DB().ExecContext(ctx, `INSERT INTO external_characters (source, source_id, character_id) VALUES ('wikidata', 'Q1', $1), ('wikidata', 'Q2', $2)`, w.victorique, w.kazuya)
	require.NoError(t, err)
	_, err = w.repos.DB().ExecContext(ctx, `UPDATE characters SET image_url = '/uploads/kazuya.webp', image_thumbnail_url = '/uploads/kazuya-small.webp' WHERE id = $1`, w.kazuya)
	require.NoError(t, err)
	credit := func(id uuid.UUID) (string, string) {
		var text, source string
		require.NoError(t, w.repos.DB().QueryRowContext(ctx, `SELECT image_credit, image_source_url FROM characters WHERE id = $1`, id).Scan(&text, &source))

		return text, source
	}

	// when both are filled in from Wikidata
	for _, id := range []uuid.UUID{w.victorique, w.kazuya} {
		require.NoError(t, w.repos.Listed.StoreCharacterDetails(ctx, spec.ExternalCharacterDetailsSave{
			CharacterID:    id,
			ImageURL:       "https://upload.wikimedia.org/thumb/victorique.jpg",
			ImageCredit:    "Kazuki Takahashi, CC BY-SA 4.0",
			ImageSourceURL: "https://commons.wikimedia.org/wiki/File:Victorique.jpg",
		}))
	}

	// then only the one whose picture came from Commons carries the credit
	text, source := credit(w.victorique)
	assert.Equal(t, "Kazuki Takahashi, CC BY-SA 4.0", text)
	assert.Equal(t, "https://commons.wikimedia.org/wiki/File:Victorique.jpg", source)
	text, source = credit(w.kazuya)
	assert.Empty(t, text)
	assert.Empty(t, source)

	// when Victorique's picture is replaced with an upload
	require.NoError(t, w.repos.Character.SetImage(ctx, spec.CharacterImage{ID: w.victorique, ImageURL: "/uploads/victorique.webp", ThumbnailURL: "/uploads/victorique-small.webp"}))

	// then the Commons credit goes with the old picture
	text, source = credit(w.victorique)
	assert.Empty(t, text)
	assert.Empty(t, source)
}

func TestListedDAO_StoresACharactersDetailsWithoutOverwritingAnyAlreadyWritten(t *testing.T) {
	// given Victorique came from AniList, and staff already wrote her description
	w := newStoryWorld(t)
	ctx := context.Background()
	_, err := w.repos.DB().ExecContext(ctx, `INSERT INTO external_characters (source, source_id, character_id) VALUES ('anilist', '1', $1)`, w.victorique)
	require.NoError(t, err)
	_, err = w.repos.DB().ExecContext(ctx, `UPDATE characters SET description = 'Written by staff' WHERE id = $1`, w.victorique)
	require.NoError(t, err)
	before, err := w.repos.Listed.GetCharacterSource(ctx, w.victorique)
	require.NoError(t, err)

	// when
	err = w.repos.Listed.StoreCharacterDetails(ctx, spec.ExternalCharacterDetailsSave{
		CharacterID: w.victorique,
		Description: "From the source",
		Backstory:   "<p>A detective.</p>",
		ImageURL:    "https://s4.anilist.co/file/anilistcdn/character/large/b1.png",
	})

	// then the empty fields are filled, the written one is kept, and the character is marked as fetched
	require.NoError(t, err)
	var description, backstory, image, thumbnail string
	require.NoError(t, w.repos.DB().QueryRowContext(ctx, `SELECT description, backstory, image_url, image_thumbnail_url FROM characters WHERE id = $1`, w.victorique).Scan(&description, &backstory, &image, &thumbnail))
	assert.Equal(t, "Written by staff", description)
	assert.Equal(t, "<p>A detective.</p>", backstory)
	assert.Equal(t, "https://s4.anilist.co/file/anilistcdn/character/large/b1.png", image)
	assert.Equal(t, image, thumbnail)
	after, err := w.repos.Listed.GetCharacterSource(ctx, w.victorique)
	require.NoError(t, err)
	require.NotNil(t, before)
	assert.False(t, before.DetailsFetched)
	assert.Equal(t, "anime", after.MediaType)
	assert.True(t, after.DetailsFetched)
}
