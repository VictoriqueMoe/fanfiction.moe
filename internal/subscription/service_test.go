package subscription

import (
	"context"
	"testing"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	testMocks struct {
		repo         *repository.MockSubscriptionRepository
		fanfics      *repository.MockFanficRepository
		series       *repository.MockSeriesRepository
		users        *repository.MockUserRepository
		categories   *repository.MockCategoryRepository
		characters   *repository.MockCharacterRepository
		block        *block.MockService
		notification *notification.MockService
	}
)

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		repo:         repository.NewMockSubscriptionRepository(t),
		fanfics:      repository.NewMockFanficRepository(t),
		series:       repository.NewMockSeriesRepository(t),
		users:        repository.NewMockUserRepository(t),
		categories:   repository.NewMockCategoryRepository(t),
		characters:   repository.NewMockCharacterRepository(t),
		block:        block.NewMockService(t),
		notification: notification.NewMockService(t),
	}

	return NewService(m.repo, m.fanfics, m.series, m.users, m.categories, m.characters, m.block, m.notification).(*service), m
}

func TestSubscribe_RefusesFollowingYourself(t *testing.T) {
	// given
	svc, _ := newTestService(t)
	me := uuid.New()

	// when
	err := svc.Subscribe(context.Background(), me, spec.SubscriptionTarget{TargetKind: spec.SubscriptionUser, TargetID: me})

	// then
	assert.ErrorIs(t, err, ErrCannotFollowSelf)
}

func TestSubscribe_TreatsSomeoneElsesDraftAsMissing(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	story := &model.Fanfic{ID: uuid.New(), Author: model.UserSummary{ID: uuid.New()}, Status: model.FanficStatusDraft}
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)

	// when
	err := svc.Subscribe(context.Background(), reader, spec.SubscriptionTarget{TargetKind: spec.SubscriptionFanfic, TargetID: story.ID})

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestSubscribe_RefusesWhenEitherSideBlocked(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	story := &model.Fanfic{ID: uuid.New(), Author: model.UserSummary{ID: uuid.New()}, Status: "in_progress", Title: "Lanterns"}
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, reader, story.Author.ID).Return(true, nil)

	// when
	err := svc.Subscribe(context.Background(), reader, spec.SubscriptionTarget{TargetKind: spec.SubscriptionFanfic, TargetID: story.ID})

	// then
	assert.ErrorIs(t, err, block.ErrUserBlocked)
}

func TestSubscribe_FollowsAnAuthor(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	author := &model.User{ID: uuid.New(), Username: "marginalia"}
	target := spec.SubscriptionTarget{TargetKind: spec.SubscriptionUser, TargetID: author.ID}
	m.users.EXPECT().GetByID(mock.Anything, author.ID).Return(author, nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, reader, author.ID).Return(false, nil)
	m.repo.EXPECT().Subscribe(mock.Anything, spec.SubscriptionRef{UserID: reader, TargetKind: spec.SubscriptionUser, TargetID: author.ID}).Return(nil)

	// when
	err := svc.Subscribe(context.Background(), reader, target)

	// then
	require.NoError(t, err)
}

func TestUnsubscribe_RefusesAnUnknownKind(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	err := svc.Unsubscribe(context.Background(), uuid.New(), spec.SubscriptionTarget{TargetKind: "tag", TargetID: uuid.New()})

	// then
	assert.ErrorIs(t, err, ErrUnknownKind)
}

func TestFanOut_TellsEverySubscriberOnceWithTheAuthorsName(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := &model.User{ID: uuid.New(), Username: "marginalia", DisplayName: "Marginalia"}
	first, second := uuid.New(), uuid.New()
	target := spec.SubscriptionTarget{TargetKind: spec.SubscriptionFanfic, TargetID: uuid.New()}
	m.repo.EXPECT().ListSubscriberIDs(mock.Anything, spec.SubscriberQuery{Target: target, StoryLanguage: "ja"}).Return([]uuid.UUID{first, second}, nil)
	m.users.EXPECT().GetByID(mock.Anything, author.ID).Return(author, nil)

	var sent []dto.NotifyParams
	m.notification.EXPECT().NotifyMany(mock.Anything, mock.Anything).Run(func(_ context.Context, params []dto.NotifyParams) {
		sent = params
	}).Return()

	// when
	svc.fanOut(context.Background(), target, "ja", dto.NotifyParams{Type: dto.NotifStoryUpdated, ActorID: author.ID, EmailAction: "posted chapter 2 of"})

	// then
	require.Len(t, sent, 2)
	assert.Equal(t, first, sent[0].RecipientID)
	assert.Equal(t, second, sent[1].RecipientID)
	assert.Equal(t, "Marginalia", sent[0].EmailActor)
	assert.Equal(t, dto.NotifStoryUpdated, sent[1].Type)
}

func TestFanOut_SendsNothingWithoutSubscribers(t *testing.T) {
	// given
	svc, m := newTestService(t)
	target := spec.SubscriptionTarget{TargetKind: spec.SubscriptionUser, TargetID: uuid.New()}
	m.repo.EXPECT().ListSubscriberIDs(mock.Anything, spec.SubscriberQuery{Target: target}).Return(nil, nil)

	// when
	svc.fanOut(context.Background(), target, "", dto.NotifyParams{Type: dto.NotifAuthorPosted, ActorID: target.TargetID})

	// then no author lookup or notification is expected
}

func TestChapterPosted_NamesTheStory(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := &model.User{ID: uuid.New(), Username: "marginalia"}
	story := StoryRef{ID: uuid.New(), AuthorID: author.ID, Title: "The Grey Wolf"}
	target := spec.SubscriptionTarget{TargetKind: spec.SubscriptionFanfic, TargetID: story.ID}
	m.repo.EXPECT().ListSubscriberIDs(mock.Anything, spec.SubscriberQuery{Target: target}).Return([]uuid.UUID{uuid.New()}, nil)
	m.users.EXPECT().GetByID(mock.Anything, author.ID).Return(author, nil)

	told := make(chan []dto.NotifyParams, 1)
	m.notification.EXPECT().NotifyMany(mock.Anything, mock.Anything).Run(func(_ context.Context, params []dto.NotifyParams) {
		told <- params
	}).Return()

	// when
	svc.ChapterPosted(context.Background(), story, uuid.New(), 2)

	// then
	sent := <-told
	require.Len(t, sent, 1)
	assert.Equal(t, dto.NotifStoryUpdated, sent[0].Type)
	assert.Equal(t, "The Grey Wolf", sent[0].Message)
}

func TestStoryReasons_NamesTheStoryForTheWritersFollowers(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.categories.EXPECT().ListByIDs(mock.Anything, mock.Anything).Return(nil, nil)
	m.characters.EXPECT().ListPairingsFor(mock.Anything, mock.Anything).Return(nil, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, mock.Anything).Return(nil, nil)

	// when
	reasons, err := svc.storyReasons(context.Background(), StoryRef{ID: uuid.New(), AuthorID: uuid.New(), Title: "The Grey Wolf"}, spec.FanficRelations{}, spec.FanficRelations{}, true)

	// then
	require.NoError(t, err)
	require.Len(t, reasons, 1)
	assert.Equal(t, dto.NotifAuthorPosted, reasons[0].params.Type)
	assert.Equal(t, "The Grey Wolf", reasons[0].params.Message)
}

func TestTellAboutStory_TellsEachFollowerOnceForTheirClosestReason(t *testing.T) {
	// given a new story in a universe, pairing Victorique with Kazuya
	svc, m := newTestService(t)
	author := &model.User{ID: uuid.New(), Username: "marginalia"}
	universe := model.Category{ID: uuid.New(), Kind: model.CategoryKindUniverse, Name: "Saubure"}
	victorique := model.CharacterSummary{ID: uuid.New(), Name: "Victorique de Blois"}
	kazuya := model.CharacterSummary{ID: uuid.New(), Name: "Kazuya Kujou"}
	pairing := model.Pairing{ID: uuid.New(), Kind: model.PairingRomantic, First: model.PairingMember{Name: "Victorique de Blois"}, Second: model.PairingMember{Name: "Kazuya Kujou"}}
	relations := spec.FanficRelations{
		CategoryIDs: []uuid.UUID{universe.ID},
		Characters:  []spec.FanficCharacterChoice{{CharacterID: victorique.ID}, {CharacterID: kazuya.ID}},
		Pairings:    []spec.FanficPairingChoice{{Kind: model.PairingRomantic, Members: []int{0, 1}}},
	}
	writerFan, universeFan, pairingFan, victoriqueFan := uuid.New(), uuid.New(), uuid.New(), uuid.New()

	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{universe.ID}).Return([]model.Category{universe}, nil)
	m.characters.EXPECT().ListPairingsFor(mock.Anything, []spec.Pairing{spec.NewPairing(victorique.ID, kazuya.ID, model.PairingRomantic)}).Return([]model.Pairing{pairing}, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{victorique.ID, kazuya.ID}).Return([]model.CharacterSummary{victorique, kazuya}, nil)
	audience := func(kind spec.SubscriptionKind, id uuid.UUID) spec.SubscriberQuery {
		return spec.SubscriberQuery{Target: spec.SubscriptionTarget{TargetKind: kind, TargetID: id}, StoryLanguage: "fr"}
	}
	m.repo.EXPECT().ListSubscriberIDs(mock.Anything, audience(spec.SubscriptionUser, author.ID)).Return([]uuid.UUID{writerFan}, nil)
	m.repo.EXPECT().ListSubscriberIDs(mock.Anything, audience(spec.SubscriptionUniverse, universe.ID)).Return([]uuid.UUID{universeFan, writerFan}, nil)
	m.repo.EXPECT().ListSubscriberIDs(mock.Anything, audience(spec.SubscriptionPairing, pairing.ID)).Return([]uuid.UUID{pairingFan, universeFan}, nil)
	m.repo.EXPECT().ListSubscriberIDs(mock.Anything, audience(spec.SubscriptionCharacter, victorique.ID)).Return([]uuid.UUID{victoriqueFan, pairingFan}, nil)
	m.repo.EXPECT().ListSubscriberIDs(mock.Anything, audience(spec.SubscriptionCharacter, kazuya.ID)).Return(nil, nil)
	m.users.EXPECT().GetByID(mock.Anything, author.ID).Return(author, nil)

	var sent []dto.NotifyParams
	m.notification.EXPECT().NotifyMany(mock.Anything, mock.Anything).Run(func(_ context.Context, params []dto.NotifyParams) {
		sent = params
	}).Return()

	// when
	svc.tellAboutStory(context.Background(), StoryRef{ID: uuid.New(), AuthorID: author.ID, Title: "The Grey Wolf", Language: "fr"}, spec.FanficRelations{}, relations, true)

	// then
	got := map[uuid.UUID]dto.NotificationType{}
	for _, params := range sent {
		got[params.RecipientID] = params.Type
	}
	assert.Len(t, sent, 4)
	assert.Equal(t, map[uuid.UUID]dto.NotificationType{
		writerFan:     dto.NotifAuthorPosted,
		universeFan:   dto.NotifUniverseStory,
		pairingFan:    dto.NotifPairingStory,
		victoriqueFan: dto.NotifCharacterStory,
	}, got)
	for _, params := range sent {
		if params.Type == dto.NotifPairingStory || params.Type == dto.NotifCharacterStory {
			assert.Empty(t, params.EmailAction, "character and pairing follows are told in the app only")
		}
	}
}

func TestSubscribe_FollowsOnlyALiveFandom(t *testing.T) {
	merged := uuid.New()

	tests := []struct {
		name    string
		fandom  *model.Category
		wantErr error
	}{
		{name: "a fandom", fandom: &model.Category{Kind: model.CategoryKindMedia, Name: "Gosick"}},
		{name: "a fandom that was merged away", fandom: &model.Category{Kind: model.CategoryKindMedia, MergedInto: &merged}, wantErr: ErrNotFound},
		{name: "a universe", fandom: &model.Category{Kind: model.CategoryKindUniverse}, wantErr: ErrNotFound},
		{name: "nothing at all", wantErr: ErrNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			reader, fandom := uuid.New(), uuid.New()
			m.categories.EXPECT().GetByID(mock.Anything, fandom).Return(tc.fandom, nil)
			if tc.wantErr == nil {
				m.repo.EXPECT().Subscribe(mock.Anything, spec.SubscriptionRef{UserID: reader, TargetKind: spec.SubscriptionFandom, TargetID: fandom}).Return(nil)
			}

			// when
			err := svc.Subscribe(context.Background(), reader, spec.SubscriptionTarget{TargetKind: spec.SubscriptionFandom, TargetID: fandom})

			// then
			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestTellAboutStory_TellsAFandomsFollowersInTheAppOnly(t *testing.T) {
	// given a story newly filed in a fandom
	svc, m := newTestService(t)
	author := &model.User{ID: uuid.New(), Username: "marginalia"}
	fandom := model.Category{ID: uuid.New(), Kind: model.CategoryKindMedia, Name: "Gosick"}
	fan := uuid.New()

	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{fandom.ID}).Return([]model.Category{fandom}, nil)
	m.characters.EXPECT().ListPairingsFor(mock.Anything, []spec.Pairing{}).Return(nil, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{}).Return(nil, nil)
	m.repo.EXPECT().ListSubscriberIDs(mock.Anything, spec.SubscriberQuery{Target: spec.SubscriptionTarget{TargetKind: spec.SubscriptionFandom, TargetID: fandom.ID}}).Return([]uuid.UUID{fan}, nil)
	m.users.EXPECT().GetByID(mock.Anything, author.ID).Return(author, nil)

	var sent []dto.NotifyParams
	m.notification.EXPECT().NotifyMany(mock.Anything, mock.Anything).Run(func(_ context.Context, params []dto.NotifyParams) {
		sent = params
	}).Return()

	// when
	svc.tellAboutStory(context.Background(), StoryRef{ID: uuid.New(), AuthorID: author.ID, Title: "The Grey Wolf"}, spec.FanficRelations{}, spec.FanficRelations{CategoryIDs: []uuid.UUID{fandom.ID}}, false)

	// then
	require.Len(t, sent, 1)
	assert.Equal(t, fan, sent[0].RecipientID)
	assert.Equal(t, dto.NotifFandomStory, sent[0].Type)
	assert.Equal(t, "Gosick", sent[0].Message)
	assert.Empty(t, sent[0].EmailAction, "fandom follows are told in the app only")
}

func TestTellAboutStory_TellsTheWritersFollowersNothingAboutAnAnonymousStory(t *testing.T) {
	// given a new anonymous story in a fandom
	svc, m := newTestService(t)
	author := &model.User{ID: uuid.New(), Username: "marginalia"}
	fandom := model.Category{ID: uuid.New(), Kind: model.CategoryKindMedia, Name: "Gosick"}
	fan := uuid.New()

	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{fandom.ID}).Return([]model.Category{fandom}, nil)
	m.characters.EXPECT().ListPairingsFor(mock.Anything, []spec.Pairing{}).Return(nil, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{}).Return(nil, nil)
	m.repo.EXPECT().ListSubscriberIDs(mock.Anything, spec.SubscriberQuery{Target: spec.SubscriptionTarget{TargetKind: spec.SubscriptionFandom, TargetID: fandom.ID}}).Return([]uuid.UUID{fan}, nil)
	m.users.EXPECT().GetByID(mock.Anything, author.ID).Return(author, nil)

	var sent []dto.NotifyParams
	m.notification.EXPECT().NotifyMany(mock.Anything, mock.Anything).Run(func(_ context.Context, params []dto.NotifyParams) {
		sent = params
	}).Return()

	// when
	svc.tellAboutStory(context.Background(), StoryRef{ID: uuid.New(), AuthorID: author.ID, Title: "Unsigned", Anonymous: true}, spec.FanficRelations{}, spec.FanficRelations{CategoryIDs: []uuid.UUID{fandom.ID}}, true)

	// then the writer's followers are never looked up, and the fandom's follower is not told who wrote it
	require.Len(t, sent, 1)
	assert.Equal(t, fan, sent[0].RecipientID)
	assert.True(t, sent[0].HideActor)
}

func TestTellAboutStory_TellsAnEditedStorysFollowersOnlyWhatIsNew(t *testing.T) {
	// given Victorique was already in the story, and Kazuya joins her pairing
	svc, m := newTestService(t)
	author := uuid.New()
	victorique, kazuya := uuid.New(), uuid.New()
	before := spec.FanficRelations{Characters: []spec.FanficCharacterChoice{{CharacterID: victorique}}}
	after := spec.FanficRelations{
		Characters: []spec.FanficCharacterChoice{{CharacterID: victorique}, {CharacterID: kazuya}},
		Pairings:   []spec.FanficPairingChoice{{Kind: model.PairingPlatonic, Members: []int{0, 1}}},
	}

	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{}).Return(nil, nil)
	m.characters.EXPECT().ListPairingsFor(mock.Anything, []spec.Pairing{spec.NewPairing(victorique, kazuya, model.PairingPlatonic)}).Return(nil, nil)
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{kazuya}).Return([]model.CharacterSummary{{ID: kazuya, Name: "Kazuya Kujou"}}, nil)
	m.repo.EXPECT().ListSubscriberIDs(mock.Anything, spec.SubscriberQuery{Target: spec.SubscriptionTarget{TargetKind: spec.SubscriptionCharacter, TargetID: kazuya}}).Return(nil, nil)

	// when
	svc.tellAboutStory(context.Background(), StoryRef{ID: uuid.New(), AuthorID: author, Title: "The Grey Wolf"}, before, after, false)

	// then nobody follows Kazuya, so nothing is sent, and the writer's followers and Victorique's are never asked
}

func TestFollowPairing_NeedsTwoDifferentCharacters(t *testing.T) {
	// given
	svc, _ := newTestService(t)
	victorique := uuid.New()

	// when
	_, err := svc.FollowPairing(context.Background(), uuid.New(), [2]uuid.UUID{victorique, victorique}, model.PairingRomantic)

	// then
	assert.ErrorIs(t, err, ErrPairingOfOne)
}

func TestFollowPairing_NeedsARomanticOrPlatonicPairing(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	_, err := svc.FollowPairing(context.Background(), uuid.New(), [2]uuid.UUID{uuid.New(), uuid.New()}, "")

	// then nothing is looked up or followed, which the strict mocks enforce
	assert.ErrorIs(t, err, ErrUnknownPairingKind)
}

func TestFollowPairing_FollowsThePairingOfThatTypeWhicheverWayRoundItIsAsked(t *testing.T) {
	// given
	svc, m := newTestService(t)
	me, victorique, kazuya, pairingID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	m.characters.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{kazuya, victorique}).Return([]model.CharacterSummary{{ID: kazuya}, {ID: victorique}}, nil)
	m.characters.EXPECT().FindOrCreatePairing(mock.Anything, spec.NewPairing(victorique, kazuya, model.PairingPlatonic)).Return(pairingID, nil)
	m.characters.EXPECT().GetPairing(mock.Anything, pairingID).Return(&model.Pairing{ID: pairingID, Kind: model.PairingPlatonic, First: model.PairingMember{Name: "Kazuya Kujou"}, Second: model.PairingMember{Name: "Victorique de Blois"}}, nil)
	m.repo.EXPECT().Subscribe(mock.Anything, spec.SubscriptionRef{UserID: me, TargetKind: spec.SubscriptionPairing, TargetID: pairingID}).Return(nil)

	// when
	got, err := svc.FollowPairing(context.Background(), me, [2]uuid.UUID{kazuya, victorique}, model.PairingPlatonic)

	// then
	require.NoError(t, err)
	assert.Equal(t, pairingID, got)
}

func TestList_PagesOneKindAndCountsEveryKind(t *testing.T) {
	// given
	svc, m := newTestService(t)
	me, writer := uuid.New(), uuid.New()
	reader := spec.Reader{ID: me}
	page := bounds.NewPage(20, 20)
	m.block.EXPECT().GetBlockedIDs(mock.Anything, me).Return(nil, nil)
	m.repo.EXPECT().ListOfKind(mock.Anything, spec.SubscriptionPage{Reader: reader, Kind: spec.SubscriptionUser, Limit: page.Limit(), Offset: page.Offset()}).Return([]model.Subscription{
		{TargetID: writer, Title: "Marginalia", Username: "marginalia"},
	}, nil)
	m.repo.EXPECT().CountByKind(mock.Anything, spec.SubscriptionCounts{Reader: reader}).Return(map[string]int{"user": 21, "character": 300}, nil)

	// when
	got, err := svc.List(context.Background(), reader, spec.SubscriptionUser, "", page)

	// then
	require.NoError(t, err)
	assert.Equal(t, 21, got.Total)
	assert.Equal(t, map[string]int{"user": 21, "character": 300}, got.Counts)
	require.Len(t, got.Subscriptions, 1)
	assert.Equal(t, dto.SubscriptionResponse{Kind: "user", ID: writer, Title: "Marginalia", Username: "marginalia", CreatedAt: "0001-01-01T00:00:00Z"}, got.Subscriptions[0])
}

func TestList_ASearchPagesOnlyWhatMatchesButKeepsTheCountOfEveryKind(t *testing.T) {
	// given
	svc, m := newTestService(t)
	me := uuid.New()
	reader := spec.Reader{ID: me}
	page := bounds.NewPage(20, 0)
	m.block.EXPECT().GetBlockedIDs(mock.Anything, me).Return(nil, nil)
	m.repo.EXPECT().ListOfKind(mock.Anything, spec.SubscriptionPage{Reader: reader, Kind: spec.SubscriptionUser, Search: "marg", Limit: page.Limit(), Offset: page.Offset()}).Return([]model.Subscription{
		{TargetID: uuid.New(), Title: "Marginalia", Username: "marginalia", Total: 3},
	}, nil)
	m.repo.EXPECT().CountByKind(mock.Anything, spec.SubscriptionCounts{Reader: reader}).Return(map[string]int{"user": 21}, nil)

	// when
	got, err := svc.List(context.Background(), reader, spec.SubscriptionUser, "marg", page)

	// then
	require.NoError(t, err)
	assert.Equal(t, 3, got.Total)
	assert.Equal(t, map[string]int{"user": 21}, got.Counts)
}

func TestList_ASearchThatFindsNothingTotalsNothing(t *testing.T) {
	// given
	svc, m := newTestService(t)
	me := uuid.New()
	reader := spec.Reader{ID: me}
	page := bounds.NewPage(20, 0)
	m.block.EXPECT().GetBlockedIDs(mock.Anything, me).Return(nil, nil)
	m.repo.EXPECT().ListOfKind(mock.Anything, spec.SubscriptionPage{Reader: reader, Kind: spec.SubscriptionUser, Search: "nobody", Limit: page.Limit(), Offset: page.Offset()}).Return(nil, nil)
	m.repo.EXPECT().CountByKind(mock.Anything, spec.SubscriptionCounts{Reader: reader}).Return(map[string]int{"user": 21}, nil)

	// when
	got, err := svc.List(context.Background(), reader, spec.SubscriptionUser, "nobody", page)

	// then
	require.NoError(t, err)
	assert.Equal(t, 0, got.Total)
}

func TestList_SaysHowManyFollowedStoriesTheReadersFiltersHide(t *testing.T) {
	// given a reader who reads German only and blocked one author
	svc, m := newTestService(t)
	reader := spec.Reader{ID: uuid.New(), Languages: []string{"de"}}
	blocked := []uuid.UUID{uuid.New()}
	page := bounds.NewPage(20, 0)
	listing := spec.SubscriptionPage{Reader: reader, ExcludeUserIDs: blocked, Kind: spec.SubscriptionFanfic, Search: "wolf", Limit: page.Limit(), Offset: page.Offset()}
	m.block.EXPECT().GetBlockedIDs(mock.Anything, reader.ID).Return(blocked, nil)
	m.repo.EXPECT().ListOfKind(mock.Anything, listing).Return([]model.Subscription{{TargetID: uuid.New(), Title: "The Grey Wolf", Total: 1}}, nil)
	m.repo.EXPECT().CountByKind(mock.Anything, spec.SubscriptionCounts{Reader: reader, ExcludeUserIDs: blocked}).Return(map[string]int{"fanfic": 4}, nil)
	m.repo.EXPECT().CountHiddenStories(mock.Anything, listing).Return(2, nil)

	// when
	got, err := svc.List(context.Background(), reader, spec.SubscriptionFanfic, "wolf", page)

	// then
	require.NoError(t, err)
	assert.Equal(t, 1, got.Total)
	assert.Equal(t, 2, got.HiddenCount)
}

func TestList_RefusesAnUnknownKind(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	_, err := svc.List(context.Background(), spec.Reader{ID: uuid.New()}, "everything", "", bounds.NewPage(0, 0))

	// then
	assert.ErrorIs(t, err, ErrUnknownKind)
}
