package listed

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/external"
	"fanfiction.moe/internal/external/engine"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/ws"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	testMocks struct {
		repo          *repository.MockListedRepository
		categoryRepo  *repository.MockCategoryRepository
		wranglingRepo *repository.MockWranglingRepository
		source        *engine.MockEngine
		categories    *category.MockService
		notifications *notification.MockService
	}
)

var (
	seasonThree = model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "35760"}
	seasonTwo   = model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "25777"}
	mangaRoot   = model.ExternalRef{Kind: model.ExternalKindManga, ExternalID: "23390"}
)

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		repo:          repository.NewMockListedRepository(t),
		categoryRepo:  repository.NewMockCategoryRepository(t),
		wranglingRepo: repository.NewMockWranglingRepository(t),
		source:        engine.NewMockEngine(t),
		categories:    category.NewMockService(t),
		notifications: notification.NewMockService(t),
	}
	m.source.EXPECT().MediaType().Return("anime").Maybe()

	svc := NewService(m.repo, m.categoryRepo, m.wranglingRepo, external.NewManager(external.NewFactory(m.source)), m.categories, m.notifications, ws.NewHub()).(*service)

	return svc, m
}

func title(ref model.ExternalRef, english string, fetched bool, parent *model.ExternalRef, categoryID *uuid.UUID) *model.ExternalTitle {
	return &model.ExternalTitle{
		ExternalRef: ref,
		MediaType:   "anime",
		Title:       english,
		TitleEn:     english,
		Fetched:     fetched,
		Parent:      parent,
		CategoryID:  categoryID,
	}
}

func TestSyncTitleLists_SavesEachSourcesListAndCountsWhatChanged(t *testing.T) {
	// given
	svc, m := newTestService(t)
	listings := []spec.ExternalListing{{ExternalRef: model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "16498"}, Title: "Shingeki no Kyojin"}}
	m.source.EXPECT().List(mock.Anything).Return(listings, nil)
	m.repo.EXPECT().UpsertListings(mock.Anything, spec.ExternalListings{MediaType: "anime", Listings: listings}).Return(1, nil)
	m.repo.EXPECT().RankListings(mock.Anything, "anime").Return(1, nil)

	// when
	changed, err := svc.SyncTitleLists(context.Background())

	// then
	require.NoError(t, err)
	assert.Equal(t, 1, changed)
}

func TestFandomForTitleName_ClaimsTheTitleItFoundWithoutReadingItAgainFirst(t *testing.T) {
	// given a title found by name, and a drain already running
	svc, m := newTestService(t)
	svc.fetching.Lock()
	reader, fandom := uuid.New(), uuid.New()
	found := title(seasonThree, "Attack on Titan Season 3", false, nil, nil)
	m.repo.EXPECT().FindTitleByName(mock.Anything, "Attack on Titan Season 3").Return(found, nil)
	m.repo.EXPECT().Claim(mock.Anything, mock.Anything).Return(fandom, nil)
	picked := title(seasonThree, "Attack on Titan Season 3", false, nil, &fandom)
	m.repo.EXPECT().GetTitle(mock.Anything, seasonThree).Return(picked, nil)
	m.repo.EXPECT().ListFranchise(mock.Anything, seasonThree).Return([]*model.ExternalTitle{picked}, nil)
	m.repo.EXPECT().Queue(mock.Anything, seasonThree).Return(nil)
	m.categories.EXPECT().Get(mock.Anything, fandom, reader).Return(&dto.CategoryResponse{ID: fandom}, nil)

	// when
	got, err := svc.FandomForTitleName(context.Background(), reader, []string{"Attack on Titan Season 3"})

	// then
	require.NoError(t, err)
	assert.Equal(t, fandom, got)
}

func TestFetchQueued_LeavesTheTitleQueuedWhenTheSourceSaysWait(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.source.EXPECT().Fetch(mock.Anything, model.ExternalKindAnime, []string{"35760"}).Return(nil, &engine.RateLimitedError{RetryAfter: 30 * time.Second})
	m.repo.EXPECT().ListQueue(mock.Anything, batchSize).Return([]model.ExternalRef{seasonThree}, nil)

	// when
	fetched, err := svc.FetchQueued(context.Background())

	// then nothing is saved, so the title is still queued for the next run
	assert.Error(t, err)
	assert.Zero(t, fetched)
}

func TestFetchQueued_LeavesTheWorkToADrainAlreadyRunning(t *testing.T) {
	// given another drain holds the queue
	svc, _ := newTestService(t)
	svc.fetching.Lock()

	// when
	fetched, err := svc.FetchQueued(context.Background())

	// then it does not fetch, and the running drain is told there is more
	require.NoError(t, err)
	assert.Zero(t, fetched)
	assert.True(t, svc.pending.Load())
}

func TestFetchTitles_AsksEachKindSeparately(t *testing.T) {
	// given an anime and a manga in one batch
	svc, m := newTestService(t)
	m.source.EXPECT().Fetch(mock.Anything, model.ExternalKindAnime, []string{"35760"}).Return(nil, nil)
	m.source.EXPECT().Fetch(mock.Anything, model.ExternalKindManga, []string{"23390"}).Return(nil, nil)
	m.repo.EXPECT().SaveBatch(mock.Anything, mock.MatchedBy(func(batch spec.ExternalBatch) bool {
		return assert.ObjectsAreEqual([]model.ExternalRef{seasonThree}, batch.Requested)
	})).Return(nil)
	m.repo.EXPECT().SaveBatch(mock.Anything, mock.MatchedBy(func(batch spec.ExternalBatch) bool {
		return assert.ObjectsAreEqual([]model.ExternalRef{mangaRoot}, batch.Requested)
	})).Return(nil)
	m.repo.EXPECT().ListUnlinked(mock.Anything).Return(nil, nil)

	// when
	err := svc.FetchTitles(context.Background(), []model.ExternalRef{seasonThree, mangaRoot})

	// then
	require.NoError(t, err)
}

func TestFetchTitles_CountsWhatWasFetchedAndWhatTheSourceDidNotReturn(t *testing.T) {
	// given two titles asked for, one returned
	svc, m := newTestService(t)
	other := model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "1"}
	m.source.EXPECT().Fetch(mock.Anything, model.ExternalKindAnime, []string{"35760", "1"}).Return([]spec.ExternalEntry{{ExternalListing: spec.ExternalListing{Kind: seasonThree.Kind, ExternalID: seasonThree.ExternalID}}}, nil)
	m.repo.EXPECT().SaveBatch(mock.Anything, mock.Anything).Return(nil)
	m.repo.EXPECT().ListUnlinked(mock.Anything).Return(nil, nil)
	fetched := testutil.ToFloat64(titlesFetched.WithLabelValues("anime", triggerBackground))
	missing := testutil.ToFloat64(titlesNotReturned.WithLabelValues("anime"))

	// when
	err := svc.FetchTitles(context.Background(), []model.ExternalRef{seasonThree, other})

	// then
	require.NoError(t, err)
	assert.Equal(t, fetched+2, testutil.ToFloat64(titlesFetched.WithLabelValues("anime", triggerBackground)))
	assert.Equal(t, missing+1, testutil.ToFloat64(titlesNotReturned.WithLabelValues("anime")))
}

func TestFetchTitles_CountsTheTitlesMissingWhenTheSourceReturnsOneSeveralTimes(t *testing.T) {
	// given two titles asked for, and the source answering with three copies of the first
	svc, m := newTestService(t)
	other := model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "1"}
	copied := spec.ExternalEntry{ExternalListing: spec.ExternalListing{ExternalRef: seasonThree}}
	m.source.EXPECT().Fetch(mock.Anything, model.ExternalKindAnime, []string{"35760", "1"}).Return([]spec.ExternalEntry{copied, copied, copied}, nil)
	m.repo.EXPECT().SaveBatch(mock.Anything, mock.Anything).Return(nil)
	m.repo.EXPECT().ListUnlinked(mock.Anything).Return(nil, nil)
	missing := testutil.ToFloat64(titlesNotReturned.WithLabelValues("anime"))

	// when
	err := svc.FetchTitles(context.Background(), []model.ExternalRef{seasonThree, other})

	// then
	require.NoError(t, err)
	assert.Equal(t, missing+1, testutil.ToFloat64(titlesNotReturned.WithLabelValues("anime")))
}

func TestFetchQueued_CountsARateLimitAsAFailureOfThatKind(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.source.EXPECT().Fetch(mock.Anything, model.ExternalKindAnime, []string{"35760"}).Return(nil, &engine.RateLimitedError{RetryAfter: time.Minute})
	m.repo.EXPECT().ListQueue(mock.Anything, batchSize).Return([]model.ExternalRef{seasonThree}, nil)
	failures := testutil.ToFloat64(fetchFailures.WithLabelValues("anime", triggerPick, failureRateLimited))

	// when
	_, err := svc.FetchQueued(context.Background())

	// then
	assert.Error(t, err)
	assert.Equal(t, failures+1, testutil.ToFloat64(fetchFailures.WithLabelValues("anime", triggerPick, failureRateLimited)))
}

func TestFetchQueued_SavesWhatTheSourceReturnsUntilTheQueueIsEmpty(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.source.EXPECT().Fetch(mock.Anything, model.ExternalKindAnime, []string{"35760"}).Return([]spec.ExternalEntry{{ExternalListing: spec.ExternalListing{Kind: seasonThree.Kind, ExternalID: seasonThree.ExternalID}}}, nil)
	m.repo.EXPECT().ListQueue(mock.Anything, batchSize).Return([]model.ExternalRef{seasonThree}, nil).Once()
	m.repo.EXPECT().ListQueue(mock.Anything, batchSize).Return(nil, nil).Once()
	m.repo.EXPECT().SaveBatch(mock.Anything, mock.MatchedBy(func(batch spec.ExternalBatch) bool {
		return batch.MediaType == "anime" &&
			assert.ObjectsAreEqual([]model.ExternalRef{seasonThree}, batch.Requested) &&
			len(batch.Entries) == 1 && batch.Entries[0].ExternalRef == seasonThree
	})).Return(nil)
	m.repo.EXPECT().ListUnlinked(mock.Anything).Return(nil, nil)

	// when
	fetched, err := svc.FetchQueued(context.Background())

	// then it stops once nothing is left
	require.NoError(t, err)
	assert.Equal(t, 1, fetched)
}

func TestFetchTitles_SavesWhatTheSourceReturnsAndLinksIt(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.source.EXPECT().Fetch(mock.Anything, model.ExternalKindAnime, []string{"35760"}).Return([]spec.ExternalEntry{{ExternalListing: spec.ExternalListing{Kind: seasonThree.Kind, ExternalID: seasonThree.ExternalID}}}, nil)
	m.repo.EXPECT().SaveBatch(mock.Anything, mock.MatchedBy(func(batch spec.ExternalBatch) bool {
		return assert.ObjectsAreEqual([]model.ExternalRef{seasonThree}, batch.Requested) && len(batch.Entries) == 1
	})).Return(nil)
	m.repo.EXPECT().ListUnlinked(mock.Anything).Return(nil, nil)

	// when
	err := svc.FetchTitles(context.Background(), []model.ExternalRef{seasonThree})

	// then
	require.NoError(t, err)
}

func TestFetchTitles_AsksTheSourceNothingForNoTitles(t *testing.T) {
	// given a source that fails the test if it is asked
	svc, _ := newTestService(t)

	// when
	err := svc.FetchTitles(context.Background(), nil)

	// then
	require.NoError(t, err)
}

func TestFetchQueued_AsksTheSourceNothingWhenTheQueueIsEmpty(t *testing.T) {
	// given a source that fails the test if it is asked
	svc, m := newTestService(t)
	m.repo.EXPECT().ListQueue(mock.Anything, batchSize).Return(nil, nil)
	m.repo.EXPECT().ListUnlinked(mock.Anything).Return(nil, nil)

	// when
	fetched, err := svc.FetchQueued(context.Background())

	// then
	require.NoError(t, err)
	assert.Zero(t, fetched)
}

func TestFandomForTitle_WakesTheFetcher(t *testing.T) {
	// given a title nobody has picked yet, and a drain already running
	svc, m := newTestService(t)
	svc.fetching.Lock()
	reader, fandom := uuid.New(), uuid.New()
	m.repo.EXPECT().GetTitle(mock.Anything, seasonThree).Return(title(seasonThree, "Attack on Titan Season 3", false, nil, nil), nil).Once()
	m.repo.EXPECT().Claim(mock.Anything, mock.Anything).Return(fandom, nil)
	picked := title(seasonThree, "Attack on Titan Season 3", false, nil, &fandom)
	m.repo.EXPECT().GetTitle(mock.Anything, seasonThree).Return(picked, nil)
	m.repo.EXPECT().ListFranchise(mock.Anything, seasonThree).Return([]*model.ExternalTitle{picked}, nil)
	m.repo.EXPECT().Queue(mock.Anything, seasonThree).Return(nil)
	m.categories.EXPECT().Get(mock.Anything, fandom, reader).Return(&dto.CategoryResponse{ID: fandom}, nil)

	// when
	_, err := svc.FandomForTitle(context.Background(), reader, seasonThree)

	// then the fetcher has been told there is work
	require.NoError(t, err)
	assert.Eventually(t, svc.pending.Load, time.Second, time.Millisecond)
}

func TestLinkFandom_LinksAHandMadeFandomToTheTitleNamedLikeIt(t *testing.T) {
	// given GOSICK was added by hand and the list has a title called Gosick, and a drain already running
	svc, m := newTestService(t)
	svc.fetching.Lock()
	reader, gosick := uuid.New(), uuid.New()
	anime := "anime"
	listedGosick := model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "8425"}
	m.categories.EXPECT().Get(mock.Anything, gosick, reader).Return(&dto.CategoryResponse{ID: gosick, Name: "GOSICK", MediaType: &anime}, nil)
	m.repo.EXPECT().FindUnclaimedTitleByName(mock.Anything, spec.ExternalName{MediaType: "anime", Name: "GOSICK"}).Return(&listedGosick, nil)
	m.repo.EXPECT().Claim(mock.Anything, spec.ExternalClaim{Title: listedGosick, MediaType: "anime", UserID: reader, Names: []string{"GOSICK"}}).Return(gosick, nil)
	gosickRow := title(listedGosick, "Gosick", false, nil, &gosick)
	m.repo.EXPECT().GetTitle(mock.Anything, listedGosick).Return(gosickRow, nil)
	m.repo.EXPECT().ListFranchise(mock.Anything, listedGosick).Return([]*model.ExternalTitle{gosickRow}, nil)
	m.repo.EXPECT().Queue(mock.Anything, listedGosick).Return(nil)

	// when
	_, err := svc.LinkFandom(context.Background(), reader, gosick)

	// then the title is claimed for the existing fandom and its characters are on the way
	require.NoError(t, err)
	assert.Eventually(t, svc.pending.Load, time.Second, time.Millisecond)
}

func TestLinkFandom_LeavesAListedFandomAlone(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader, frieren := uuid.New(), uuid.New()
	anime := "anime"
	m.categories.EXPECT().Get(mock.Anything, frieren, reader).Return(&dto.CategoryResponse{ID: frieren, Name: "Frieren", MediaType: &anime, External: dto.ExternalReady}, nil)

	// when
	_, err := svc.LinkFandom(context.Background(), reader, frieren)

	// then the list is not searched
	require.NoError(t, err)
	assert.False(t, svc.pending.Load())
}

func TestLink_ShowsWhatIsFetchedAndQueuesTheRestOfTheSeries(t *testing.T) {
	// given season 3 is fetched but season 2, its prequel, is not
	svc, m := newTestService(t)
	provisional := uuid.New()
	three := title(seasonThree, "Attack on Titan Season 3", true, &seasonTwo, &provisional)
	three.Related = []model.ExternalRef{seasonTwo}
	two := title(seasonTwo, "Attack on Titan Season 2", false, nil, nil)
	m.repo.EXPECT().GetTitle(mock.Anything, seasonThree).Return(three, nil)
	m.repo.EXPECT().ListFranchise(mock.Anything, seasonThree).Return([]*model.ExternalTitle{three, two}, nil)
	m.repo.EXPECT().Queue(mock.Anything, seasonTwo).Return(nil)
	m.categoryRepo.EXPECT().ListHandAddedFandoms(mock.Anything, mock.Anything).Return(nil, nil)
	m.repo.EXPECT().LinkFranchise(mock.Anything, mock.MatchedBy(func(link spec.FranchiseLink) bool {
		return !link.Complete && link.Chain.CategoryID == provisional &&
			assert.ObjectsAreEqual([]model.ExternalRef{seasonThree}, link.Chain.Titles)
	})).Return(nil, nil)

	// when
	_, err := svc.link(context.Background(), seasonThree, uuid.Nil)

	// then season 3's cast is in now, marked as still loading, and season 2 is on its way
	require.NoError(t, err)
}

func TestLink_NamesTheSeriesAfterItsMostPopularTitle(t *testing.T) {
	// given season 3 and season 2 were picked separately, and the manga, the series' most popular title, never was
	svc, m := newTestService(t)
	three, two := uuid.New(), uuid.New()
	picker, waiting := uuid.New(), uuid.New()
	root := title(mangaRoot, "Attack on Titan", true, nil, nil)
	root.Title = "Shingeki no Kyojin"
	root.Popularity = 900
	threeRow := title(seasonThree, "Attack on Titan Season 3", true, &seasonTwo, &three)
	threeRow.Popularity = 300
	threeRow.Related = []model.ExternalRef{seasonTwo}
	twoRow := title(seasonTwo, "Attack on Titan Season 2", true, &mangaRoot, &two)
	twoRow.Popularity = 400
	twoRow.Related = []model.ExternalRef{mangaRoot, seasonThree}
	m.repo.EXPECT().GetTitle(mock.Anything, seasonThree).Return(threeRow, nil)
	m.repo.EXPECT().ListFranchise(mock.Anything, seasonThree).Return([]*model.ExternalTitle{threeRow, twoRow, root}, nil)
	m.categoryRepo.EXPECT().ListHandAddedFandoms(mock.Anything, mock.Anything).Return(nil, nil)
	m.repo.EXPECT().LinkFranchise(mock.Anything, mock.MatchedBy(func(link spec.FranchiseLink) bool {
		return link.Complete && link.Chain.CategoryID == three &&
			assert.ObjectsAreEqual([]model.ExternalRef{seasonThree, seasonTwo, mangaRoot}, link.Chain.Titles) &&
			assert.ObjectsAreEqual([]uuid.UUID{two}, link.MergeIDs) &&
			link.Names[0] == "Attack on Titan" &&
			assert.ObjectsAreEqual([]string{"Attack on Titan Season 3", "Attack on Titan Season 2", "Shingeki no Kyojin", "Attack on Titan"}, link.Aliases)
	})).Return([]uuid.UUID{picker, waiting}, nil)
	m.notifications.EXPECT().NotifyMany(mock.Anything, []dto.NotifyParams{{
		RecipientID:   waiting,
		Type:          dto.NotifCharactersReady,
		ReferenceID:   three,
		ReferenceType: "category",
		Message:       "Attack on Titan",
	}}).Return()

	// when the person who just picked it links it
	_, err := svc.link(context.Background(), seasonThree, picker)

	// then everyone else waiting is told, but not the picker, who is looking at it
	require.NoError(t, err)
}

func TestMostPopular_PicksTheShowOverItsSpecialsWhicheverLinksLast(t *testing.T) {
	// given
	year := 2009
	anime := title(model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "4896"}, "Umineko: When They Cry", true, nil, nil)
	anime.Popularity = 60000
	anime.StartYear = &year
	specials := title(model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "7568"}, "When the Seagulls Cry Specials", true, nil, nil)
	specials.Popularity = 9000
	specials.StartYear = &year

	// when
	fromSpecials := mostPopular([]*model.ExternalTitle{specials, anime})
	fromAnime := mostPopular([]*model.ExternalTitle{anime, specials})

	// then the same title names the fandom either way
	assert.Equal(t, anime, fromSpecials)
	assert.Equal(t, anime, fromAnime)
}

func TestLink_TakesInAFandomAnAuthorAddedUnderAnyOfTheFranchisesNames(t *testing.T) {
	// given
	svc, m := newTestService(t)
	picked, added := uuid.New(), uuid.New()
	only := title(seasonThree, "Attack on Titan", true, nil, &picked)
	m.repo.EXPECT().GetTitle(mock.Anything, seasonThree).Return(only, nil)
	m.repo.EXPECT().ListFranchise(mock.Anything, seasonThree).Return([]*model.ExternalTitle{only}, nil)
	m.categoryRepo.EXPECT().ListHandAddedFandoms(mock.Anything, mock.MatchedBy(func(names []string) bool {
		return slices.Contains(names, "Attack on Titan")
	})).Return([]uuid.UUID{added, picked}, nil)
	m.repo.EXPECT().LinkFranchise(mock.Anything, mock.MatchedBy(func(link spec.FranchiseLink) bool {
		return assert.ObjectsAreEqual([]uuid.UUID{added}, link.MergeIDs)
	})).Return(nil, nil)

	// when
	_, err := svc.link(context.Background(), seasonThree, uuid.Nil)

	// then the fandom being linked is not folded into itself
	require.NoError(t, err)
}

func TestFoldDuplicateFandoms_FoldsEachOneAndCarriesOnPastAFailure(t *testing.T) {
	// given two duplicates, the first of which cannot be merged
	svc, m := newTestService(t)
	failing := spec.CategoryMerge{SourceID: uuid.New(), TargetID: uuid.New()}
	working := spec.CategoryMerge{SourceID: uuid.New(), TargetID: uuid.New()}
	m.categoryRepo.EXPECT().ListFoldableFandoms(mock.Anything).Return([]spec.CategoryMerge{failing, working}, nil)
	m.wranglingRepo.EXPECT().MergeCategory(mock.Anything, failing).Return(errors.New("locked"))
	m.wranglingRepo.EXPECT().MergeCategory(mock.Anything, working).Return(nil)

	// when
	folded, err := svc.FoldDuplicateFandoms(context.Background())

	// then
	assert.Equal(t, 1, folded)
	assert.ErrorContains(t, err, "locked")
}

func TestFandomForTitle_RefusesATitleThatIsNotListed(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.repo.EXPECT().GetTitle(mock.Anything, seasonThree).Return(nil, nil)

	// when
	_, err := svc.FandomForTitle(context.Background(), uuid.New(), seasonThree)

	// then
	assert.ErrorIs(t, err, ErrUnknownTitle)
}

func TestNamesFor_OffersTheYearThenTheIDWhenTheNameIsTaken(t *testing.T) {
	// given
	year := 2013
	row := title(seasonThree, "Attack on Titan", true, nil, nil)
	row.StartYear = &year

	// when
	got := namesFor(row)

	// then
	assert.Equal(t, []string{"Attack on Titan", "Attack on Titan (2013)", "Attack on Titan (anime 35760)"}, got)
}

func TestStoreCharacterDetails_StoresWhatTheSourceKnowsWithoutItsScripts(t *testing.T) {
	// given
	svc, m := newTestService(t)
	characterID := uuid.New()
	m.source.EXPECT().FetchCharacters(mock.Anything, []string{"1"}).Return([]spec.ExternalCharacterDetails{
		{SourceID: "1", About: `<p>A detective.</p><script>alert(1)</script>`, ImageURL: "https://s4.anilist.co/file/anilistcdn/character/large/b1.png"},
	}, nil)
	m.repo.EXPECT().StoreCharacterDetails(mock.Anything, spec.ExternalCharacterDetailsSave{
		CharacterID: characterID,
		Backstory:   "<p>A detective.</p>",
		ImageURL:    "https://s4.anilist.co/file/anilistcdn/character/large/b1.png",
	}).Return(nil)

	// when
	err := svc.storeCharacterDetails(context.Background(), characterID, &model.ExternalCharacterSource{Source: "anilist", SourceID: "1", MediaType: "anime"})

	// then
	require.NoError(t, err)
}

func TestFillCharacterDetails_SaysNothingIsComingOnceTheDetailsWereFetched(t *testing.T) {
	// given
	svc, m := newTestService(t)
	characterID := uuid.New()
	m.repo.EXPECT().GetCharacterSource(mock.Anything, characterID).Return(&model.ExternalCharacterSource{Source: "anilist", SourceID: "1", MediaType: "anime", DetailsFetched: true}, nil)

	// when
	loading := svc.FillCharacterDetails(context.Background(), characterID, uuid.New())

	// then nothing is fetched or stored
	assert.False(t, loading)
}

func TestFillCharacterDetails_AddsAReaderToAFetchAlreadyUnderWay(t *testing.T) {
	// given someone else's visit already started the fetch
	svc, _ := newTestService(t)
	characterID, first, second := uuid.New(), uuid.New(), uuid.New()
	svc.detailing[characterID] = []uuid.UUID{first}

	// when
	loading := svc.FillCharacterDetails(context.Background(), characterID, second)

	// then both are told when it lands, and the source is not asked twice
	assert.True(t, loading)
	assert.Equal(t, []uuid.UUID{first, second}, svc.detailing[characterID])
}
