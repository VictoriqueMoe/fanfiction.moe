package listed

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/httpclient"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/ws"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	testMocks struct {
		repo          *repository.MockListedRepository
		categories    *category.MockService
		notifications *notification.MockService
	}

	roundTripFunc func(req *http.Request) (*http.Response, error)
)

var (
	seasonThree = model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "35760"}
	seasonTwo   = model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "25777"}
	mangaRoot   = model.ExternalRef{Kind: model.ExternalKindManga, ExternalID: "23390"}
)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func anilistAnswering(status int, header http.Header, body string) *anilist {
	return &anilist{client: httpclient.New(time.Second, httpclient.WithTransport(roundTripFunc(func(*http.Request) (*http.Response, error) {
		if header == nil {
			header = make(http.Header)
		}

		return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(body))}, nil
	})))}
}

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		repo:          repository.NewMockListedRepository(t),
		categories:    category.NewMockService(t),
		notifications: notification.NewMockService(t),
	}

	svc := NewService(m.repo, m.categories, m.notifications, ws.NewHub()).(*service)

	return svc, m
}

func title(ref model.ExternalRef, english string, fetched bool, parent *model.ExternalRef, categoryID *uuid.UUID) *model.ExternalTitleRow {
	return &model.ExternalTitleRow{
		ExternalRef: ref,
		MediaType:   "anime",
		Title:       english,
		TitleEn:     english,
		Fetched:     fetched,
		Parent:      parent,
		CategoryID:  categoryID,
	}
}

func TestFetchQueue_WaitsAsLongAsAnilistAsks(t *testing.T) {
	// given
	svc, m := newTestService(t)
	svc.anilist = anilistAnswering(http.StatusTooManyRequests, http.Header{"Retry-After": []string{"29"}}, "")
	m.repo.EXPECT().ListQueue(mock.Anything, batchSize).Return([]model.ExternalRef{seasonThree}, nil)

	// when
	wait := svc.fetchQueue(context.Background())

	// then nothing is lost: the title stays queued for after the wait
	assert.Equal(t, 30*time.Second, wait)
}

func TestFetchQueue_SavesWhatAnilistReturnsUntilTheQueueIsEmpty(t *testing.T) {
	// given
	svc, m := newTestService(t)
	svc.anilist = anilistAnswering(http.StatusOK, nil, `{"data":{"Page":{"media":[{"idMal":35760,"type":"ANIME","title":{"romaji":"Shingeki no Kyojin Season 3"}}]}}}`)
	m.repo.EXPECT().ListQueue(mock.Anything, batchSize).Return([]model.ExternalRef{seasonThree}, nil).Once()
	m.repo.EXPECT().ListQueue(mock.Anything, batchSize).Return(nil, nil).Once()
	m.repo.EXPECT().SaveBatch(mock.Anything, mock.MatchedBy(func(batch spec.ExternalBatch) bool {
		return batch.MediaType == "anime" &&
			assert.ObjectsAreEqual([]model.ExternalRef{seasonThree}, batch.Requested) &&
			len(batch.Entries) == 1 && batch.Entries[0].ExternalRef == seasonThree
	})).Return(nil)
	m.repo.EXPECT().ListUnlinked(mock.Anything).Return(nil, nil)

	// when
	wait := svc.fetchQueue(context.Background())

	// then it stops once nothing is left, with nothing to wait for
	assert.Zero(t, wait)
}

func TestFetchQueue_AsksAnilistNothingWhenTheQueueIsEmpty(t *testing.T) {
	// given an anilist that would fail if it were asked
	svc, m := newTestService(t)
	svc.anilist = anilistAnswering(http.StatusInternalServerError, nil, "")
	m.repo.EXPECT().ListQueue(mock.Anything, batchSize).Return(nil, nil)
	m.repo.EXPECT().ListUnlinked(mock.Anything).Return(nil, nil)

	// when
	wait := svc.fetchQueue(context.Background())

	// then
	assert.Zero(t, wait)
}

func TestFandomForTitle_WakesTheFetcher(t *testing.T) {
	// given a title nobody has picked yet
	svc, m := newTestService(t)
	reader, fandom := uuid.New(), uuid.New()
	m.repo.EXPECT().GetTitle(mock.Anything, seasonThree).Return(title(seasonThree, "Attack on Titan Season 3", false, nil, nil), nil).Once()
	m.repo.EXPECT().Claim(mock.Anything, mock.Anything).Return(fandom, nil)
	picked := title(seasonThree, "Attack on Titan Season 3", false, nil, &fandom)
	m.repo.EXPECT().GetTitle(mock.Anything, seasonThree).Return(picked, nil)
	m.repo.EXPECT().ListFranchise(mock.Anything, seasonThree).Return([]*model.ExternalTitleRow{picked}, nil)
	m.repo.EXPECT().Queue(mock.Anything, seasonThree).Return(nil)
	m.categories.EXPECT().Get(mock.Anything, fandom, reader).Return(&dto.CategoryResponse{ID: fandom}, nil)

	// when
	_, err := svc.FandomForTitle(context.Background(), reader, seasonThree)

	// then the fetcher has been told there is work
	require.NoError(t, err)
	assert.Len(t, svc.wake, 1)
}

func TestLinkFandom_LinksAHandMadeFandomToTheTitleNamedLikeIt(t *testing.T) {
	// given GOSICK was added by hand and the list has a title called Gosick
	svc, m := newTestService(t)
	reader, gosick := uuid.New(), uuid.New()
	anime := "anime"
	listedGosick := model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "8425"}
	m.categories.EXPECT().Get(mock.Anything, gosick, reader).Return(&dto.CategoryResponse{ID: gosick, Name: "GOSICK", MediaType: &anime}, nil)
	m.repo.EXPECT().FindUnlinkedTitleByName(mock.Anything, spec.ExternalName{MediaType: "anime", Name: "GOSICK"}).Return(&listedGosick, nil)
	m.repo.EXPECT().Claim(mock.Anything, spec.ExternalClaim{Title: listedGosick, MediaType: "anime", UserID: reader, Names: []string{"GOSICK"}}).Return(gosick, nil)
	gosickRow := title(listedGosick, "Gosick", false, nil, &gosick)
	m.repo.EXPECT().GetTitle(mock.Anything, listedGosick).Return(gosickRow, nil)
	m.repo.EXPECT().ListFranchise(mock.Anything, listedGosick).Return([]*model.ExternalTitleRow{gosickRow}, nil)
	m.repo.EXPECT().Queue(mock.Anything, listedGosick).Return(nil)

	// when
	_, err := svc.LinkFandom(context.Background(), reader, gosick)

	// then the title is claimed for the existing fandom and its characters are on the way
	require.NoError(t, err)
	assert.Len(t, svc.wake, 1)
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
	assert.Empty(t, svc.wake)
}

func TestAnilist_LeavesAGapBetweenRequests(t *testing.T) {
	// given a request was just made
	client := anilistAnswering(http.StatusOK, nil, `{"data":{"Page":{"media":[]}}}`)
	client.gap = 50 * time.Millisecond
	_, err := client.fetch(context.Background(), model.ExternalKindAnime, []string{"1"})
	require.NoError(t, err)

	// when another one follows straight away
	started := time.Now()
	_, err = client.fetch(context.Background(), model.ExternalKindAnime, []string{"2"})

	// then it waited for the gap
	require.NoError(t, err)
	assert.GreaterOrEqual(t, time.Since(started), 50*time.Millisecond)
}

func TestLink_ShowsWhatIsFetchedAndQueuesTheRestOfTheSeries(t *testing.T) {
	// given season 3 is fetched but season 2, its prequel, is not
	svc, m := newTestService(t)
	provisional := uuid.New()
	three := title(seasonThree, "Attack on Titan Season 3", true, &seasonTwo, &provisional)
	two := title(seasonTwo, "Attack on Titan Season 2", false, nil, nil)
	m.repo.EXPECT().GetTitle(mock.Anything, seasonThree).Return(three, nil)
	m.repo.EXPECT().ListFranchise(mock.Anything, seasonThree).Return([]*model.ExternalTitleRow{three, two}, nil)
	m.repo.EXPECT().Queue(mock.Anything, seasonTwo).Return(nil)
	m.repo.EXPECT().FindFandom(mock.Anything, spec.ExternalName{MediaType: "anime", Name: "Attack on Titan Season 3"}).Return(nil, nil)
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
	twoRow := title(seasonTwo, "Attack on Titan Season 2", true, &mangaRoot, &two)
	twoRow.Popularity = 400
	m.repo.EXPECT().GetTitle(mock.Anything, seasonThree).Return(threeRow, nil)
	m.repo.EXPECT().ListFranchise(mock.Anything, seasonThree).Return([]*model.ExternalTitleRow{threeRow, twoRow, root}, nil)
	m.repo.EXPECT().FindFandom(mock.Anything, spec.ExternalName{MediaType: "anime", Name: "Attack on Titan"}).Return(nil, nil)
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
	fromSpecials := mostPopular([]*model.ExternalTitleRow{specials, anime})
	fromAnime := mostPopular([]*model.ExternalTitleRow{anime, specials})

	// then the same title names the fandom either way
	assert.Equal(t, anime, fromSpecials)
	assert.Equal(t, anime, fromAnime)
}

func TestLink_TakesInAFandomAnAuthorAddedUnderTheFranchiseName(t *testing.T) {
	// given
	svc, m := newTestService(t)
	picked, added := uuid.New(), uuid.New()
	only := title(seasonThree, "Attack on Titan", true, nil, &picked)
	m.repo.EXPECT().GetTitle(mock.Anything, seasonThree).Return(only, nil)
	m.repo.EXPECT().ListFranchise(mock.Anything, seasonThree).Return([]*model.ExternalTitleRow{only}, nil)
	m.repo.EXPECT().FindFandom(mock.Anything, spec.ExternalName{MediaType: "anime", Name: "Attack on Titan"}).Return(&model.ExternalFandomRow{ID: added}, nil)
	m.repo.EXPECT().LinkFranchise(mock.Anything, mock.MatchedBy(func(link spec.FranchiseLink) bool {
		return assert.ObjectsAreEqual([]uuid.UUID{added}, link.MergeIDs)
	})).Return(nil, nil)

	// when
	_, err := svc.link(context.Background(), seasonThree, uuid.Nil)

	// then
	require.NoError(t, err)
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
