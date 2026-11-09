package listed

import (
	"context"
	"testing"
	"time"

	"fanfiction.moe/internal/config"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSettingsListener_ListsComicsAsSoonAsTheKeyIsSaved(t *testing.T) {
	// given
	listedSvc := NewMockService(t)
	synced := make(chan struct{})
	listedSvc.EXPECT().SyncTitleLists(mock.Anything).RunAndReturn(func(context.Context) (int, error) {
		close(synced)

		return 1, nil
	})

	// when
	NewSettingsListener(listedSvc).OnSettingChanged(config.SettingComicVineAPIKey.Key, "a-key")

	// then
	select {
	case <-synced:
	case <-time.After(time.Second):
		require.Fail(t, "the title lists were not synced")
	}
}

func TestSettingsListener_LeavesTheListsAloneOtherwise(t *testing.T) {
	tests := []struct {
		name  string
		key   config.SiteSettingKey
		value string
	}{
		{name: "another setting changed", key: config.SettingSiteName.Key, value: "a name"},
		{name: "the key was cleared", key: config.SettingComicVineAPIKey.Key, value: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given a mock that fails on any call
			listedSvc := NewMockService(t)

			// when
			NewSettingsListener(listedSvc).OnSettingChanged(tt.key, tt.value)

			// then
			listedSvc.AssertNotCalled(t, "SyncTitleLists", mock.Anything)
		})
	}
}
