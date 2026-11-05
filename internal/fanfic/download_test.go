package fanfic

import (
	"context"
	"testing"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/model"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func wholeStory(edit func(*model.FanficRow)) *model.FanficWhole {
	row := storyRow(uuid.New(), func(r *model.FanficRow) {
		r.Status = statusComplete
		r.Visibility = defaultVisibility
		r.AllowDownload = true
		r.AuthorUsername = "marginalia"
		if edit != nil {
			edit(r)
		}
	})

	return &model.FanficWhole{
		Row: row,
		Relations: model.FanficRelationsBatch{
			Categories: map[uuid.UUID][]model.FanficCategoryRow{row.ID: {{Name: "GOSICK", Kind: "media"}}},
		},
		Chapters: []model.FanficChapterRow{{Title: "One", Body: "<p>a</p>"}, {Title: "Two", Body: "<p>b</p>"}},
	}
}

func TestStoryForDownload_HidesStoriesTheReaderMayNotDownload(t *testing.T) {
	// given
	tests := []struct {
		name   string
		edit   func(*model.FanficRow)
		viewer uuid.UUID
	}{
		{name: "downloads turned off", edit: func(r *model.FanficRow) { r.AllowDownload = false }},
		{name: "a draft", edit: func(r *model.FanficRow) { r.Status = statusDraft }},
		{name: "members only, read anonymously", edit: func(r *model.FanficRow) { r.Visibility = "registered" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, m := newTestService(t)
			whole := wholeStory(tt.edit)
			m.fanfics.EXPECT().LoadWhole(mock.Anything, whole.Row.ID).Return(whole, nil)
			m.authz.EXPECT().Can(mock.Anything, mock.Anything, mock.Anything).Return(false).Maybe()

			// when
			_, err := svc.StoryForDownload(context.Background(), whole.Row.ID, tt.viewer)

			// then
			assert.ErrorIs(t, err, ErrNotFound)
		})
	}
}

func TestStoryForDownload_GathersTheWholeStory(t *testing.T) {
	// given
	svc, m := newTestService(t)
	whole := wholeStory(nil)
	m.fanfics.EXPECT().LoadWhole(mock.Anything, whole.Row.ID).Return(whole, nil)
	m.settings.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return("https://fanfiction.moe/")
	m.settings.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe")

	// when
	got, err := svc.StoryForDownload(context.Background(), whole.Row.ID, uuid.Nil)

	// then
	require.NoError(t, err)
	assert.Equal(t, "https://fanfiction.moe/stories/"+whole.Row.ID.String(), got.URL)
	assert.Equal(t, "marginalia", got.Author)
	assert.Equal(t, []string{"GOSICK"}, got.Fandoms)
	assert.Len(t, got.Chapters, 2)
	assert.True(t, got.Complete)
}
