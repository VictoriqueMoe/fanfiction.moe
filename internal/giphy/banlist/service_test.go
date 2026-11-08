package banlist

import (
	"context"
	"sync"
	"testing"

	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newTestService(t *testing.T, seed []model.BannedGiphy) (*service, *repository.MockBannedGiphyRepository) {
	repo := repository.NewMockBannedGiphyRepository(t)
	repo.EXPECT().List(mock.Anything).Return(seed, nil).Once()
	svc, err := NewService(context.Background(), repo)
	require.NoError(t, err)
	return svc.(*service), repo
}

func TestNewService_LoadsSeed(t *testing.T) {
	// given
	seed := []model.BannedGiphy{
		{Kind: "gif", Value: "abc123"},
		{Kind: "user", Value: "Larperine"},
	}

	// when
	svc, _ := newTestService(t, seed)

	// then
	assert.True(t, svc.ContainsGif("abc123"))
	assert.True(t, svc.ContainsUser("larperine"))
	assert.True(t, svc.ContainsUser("Larperine"))
	assert.False(t, svc.ContainsGif("other"))
}

func TestContainsGif_Empty(t *testing.T) {
	// given
	svc, _ := newTestService(t, nil)

	// when / then
	assert.False(t, svc.ContainsGif(""))
}

func TestContainsUser_CaseInsensitive(t *testing.T) {
	// given
	svc, _ := newTestService(t, []model.BannedGiphy{{Kind: "user", Value: "Larperine"}})

	// when / then
	assert.True(t, svc.ContainsUser("LARPERINE"))
	assert.True(t, svc.ContainsUser("larperine"))
}

func TestAdd_Gif_UpdatesDBAndCache(t *testing.T) {
	// given
	svc, repo := newTestService(t, nil)
	repo.EXPECT().Add(mock.Anything, spec.NewBannedGiphy{Kind: "gif", Value: "xyz", Reason: "spam"}).Return(nil)

	// when
	err := svc.Add(context.Background(), KindGif, "xyz", "spam", nil)

	// then
	require.NoError(t, err)
	assert.True(t, svc.ContainsGif("xyz"))
}

func TestAddFromInput_ParsesTheValueAndStoresIt(t *testing.T) {
	// given
	svc, repo := newTestService(t, nil)
	repo.EXPECT().Add(mock.Anything, spec.NewBannedGiphy{Kind: "gif", Value: "abc123", Reason: "spam"}).Return(nil)

	// when
	got, err := svc.AddFromInput(context.Background(), AddRequest{Input: "abc123", Reason: "spam"})

	// then
	require.NoError(t, err)
	assert.Equal(t, Entry{Kind: KindGif, Value: "abc123", Reason: "spam"}, got)
	assert.True(t, svc.ContainsGif("abc123"))
}

func TestAddFromInput_Refusals(t *testing.T) {
	tests := []struct {
		name    string
		request AddRequest
		want    error
	}{
		{name: "input that is not a Giphy URL or ID", request: AddRequest{Input: "not a url!"}, want: ErrInvalidInput},
		{name: "a kind that does not match the URL", request: AddRequest{Input: "abc123", Kind: "user"}, want: ErrKindMismatch},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, repo := newTestService(t, nil)

			// when
			_, err := svc.AddFromInput(context.Background(), tt.request)

			// then
			require.ErrorIs(t, err, tt.want)
			repo.AssertNotCalled(t, "Add", mock.Anything, mock.Anything)
		})
	}
}

func TestAdd_User_NormalisesCase(t *testing.T) {
	// given
	svc, repo := newTestService(t, nil)
	repo.EXPECT().Add(mock.Anything, spec.NewBannedGiphy{Kind: "user", Value: "Larperine"}).Return(nil)

	// when
	err := svc.Add(context.Background(), KindUser, "Larperine", "", nil)

	// then
	require.NoError(t, err)
	assert.True(t, svc.ContainsUser("larperine"))
}

func TestAdd_InvalidKind(t *testing.T) {
	// given
	svc, _ := newTestService(t, nil)

	// when
	err := svc.Add(context.Background(), "other", "val", "", nil)

	// then
	assert.ErrorIs(t, err, ErrInvalidKind)
}

func TestAdd_EmptyValue(t *testing.T) {
	// given
	svc, _ := newTestService(t, nil)

	// when
	err := svc.Add(context.Background(), KindGif, "   ", "", nil)

	// then
	assert.ErrorIs(t, err, ErrValueRequired)
}

func TestRemove_Gif(t *testing.T) {
	// given
	svc, repo := newTestService(t, []model.BannedGiphy{{Kind: "gif", Value: "abc"}})
	repo.EXPECT().Remove(mock.Anything, spec.BannedGiphyDeletion{Kind: "gif", Value: "abc"}).Return(nil)

	// when
	err := svc.Remove(context.Background(), KindGif, "abc")

	// then
	require.NoError(t, err)
	assert.False(t, svc.ContainsGif("abc"))
}

func TestConcurrentContainsDuringAdd(t *testing.T) {
	// given
	svc, repo := newTestService(t, nil)
	for i := range 10 {
		repo.EXPECT().Add(mock.Anything, spec.NewBannedGiphy{Kind: "gif", Value: string(rune('a' + i))}).Return(nil).Maybe()
	}

	// when: race the reader against writers
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_ = svc.Add(context.Background(), KindGif, string(rune('a'+i)), "", nil)
		}(i)
		wg.Go(func() {
			for range 50 {
				_ = svc.ContainsGif("a")
			}
		})
	}
	wg.Wait()

	// then :  no race (run under -race if enabled); sanity check we added something
	assert.True(t, svc.ContainsGif("a"))
}
