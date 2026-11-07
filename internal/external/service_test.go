package external

import (
	"context"
	"testing"

	"fanfiction.moe/internal/external/engine"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSyncTitleLists_SavesEachSourcesListAndCountsWhatChanged(t *testing.T) {
	// given
	repo := repository.NewMockExternalRepository(t)
	source := engine.NewMockEngine(t)
	source.EXPECT().MediaType().Return("anime")
	listings := []spec.ExternalListing{{ExternalRef: model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "16498"}, Title: "Shingeki no Kyojin"}}
	source.EXPECT().List(mock.Anything).Return(listings, nil)
	repo.EXPECT().UpsertListings(mock.Anything, spec.ExternalListings{MediaType: "anime", Listings: listings}).Return(1, nil)
	svc := NewService(repo, NewManager(NewFactory(source)))

	// when
	changed, err := svc.SyncTitleLists(context.Background())

	// then
	require.NoError(t, err)
	assert.Equal(t, 1, changed)
}
