package fanfic

import (
	"testing"

	"fanfiction.moe/internal/model"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func wholeStory(edit func(*model.FanficSummary)) *model.FanficWhole {
	row := storyRow(uuid.New(), func(r *model.FanficSummary) {
		r.Status = model.FanficStatusComplete
		r.Visibility = DefaultVisibility
		r.AllowDownload = true
		r.Author.Username = "marginalia"
		if edit != nil {
			edit(r)
		}
	})

	return &model.FanficWhole{
		Fanfic:   *row,
		Chapters: []model.FanficChapter{{Title: "One", Body: "<p>a</p>"}, {Title: "Two", Body: "<p>b</p>"}},
	}
}

func TestStoryForDownload_HidesStoriesTheReaderMayNotDownload(t *testing.T) {
	// given
	tests := []struct {
		name   string
		edit   func(*model.FanficSummary)
		viewer uuid.UUID
	}{
		{name: "downloads turned off", edit: func(r *model.FanficSummary) { r.AllowDownload = false }},
		{name: "a draft", edit: func(r *model.FanficSummary) { r.Status = model.FanficStatusDraft }},
		{name: "members only, read anonymously", edit: func(r *model.FanficSummary) { r.Visibility = "registered" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, m := newTestService(t)
			whole := wholeStory(tt.edit)
			m.fanfics.EXPECT().LoadWhole(mock.Anything, whole.ID).Return(whole, nil)
			m.authz.EXPECT().Can(mock.Anything, mock.Anything, mock.Anything).Return(false).Maybe()

			// when
			_, err := svc.StoryForDownload(t.Context(), whole.ID, tt.viewer)

			// then
			assert.ErrorIs(t, err, ErrNotFound)
		})
	}
}

func TestStoryForDownload_HidesAStoryOnlyItsWriterMayDownloadFromOtherMembers(t *testing.T) {
	// given
	tests := []struct {
		name string
		edit func(*model.FanficSummary)
	}{
		{name: "downloads turned off", edit: func(r *model.FanficSummary) { r.AllowDownload = false }},
		{name: "a draft", edit: func(r *model.FanficSummary) { r.Status = model.FanficStatusDraft }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, m := newTestService(t)
			whole := wholeStory(tt.edit)
			m.fanfics.EXPECT().LoadWhole(mock.Anything, whole.ID).Return(whole, nil)

			// when
			_, err := svc.StoryForDownload(t.Context(), whole.ID, uuid.New())

			// then
			assert.ErrorIs(t, err, ErrNotFound)
		})
	}
}

func TestStoryForDownload_AlwaysHandsTheWriterTheirOwnStory(t *testing.T) {
	// given
	tests := []struct {
		name string
		edit func(*model.FanficSummary)
	}{
		{name: "downloads turned off", edit: func(r *model.FanficSummary) { r.AllowDownload = false }},
		{name: "a draft", edit: func(r *model.FanficSummary) { r.Status = model.FanficStatusDraft }},
		{name: "a draft with downloads turned off", edit: func(r *model.FanficSummary) {
			r.Status = model.FanficStatusDraft
			r.AllowDownload = false
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, m := newTestService(t)
			whole := wholeStory(tt.edit)
			m.fanfics.EXPECT().LoadWhole(mock.Anything, whole.ID).Return(whole, nil)

			// when
			got, err := svc.StoryForDownload(t.Context(), whole.ID, whole.Author.ID)

			// then
			require.NoError(t, err)
			assert.Same(t, whole, got)
		})
	}
}

func TestStoryForDownload_HandsBackTheWholeStory(t *testing.T) {
	// given
	svc, m := newTestService(t)
	whole := wholeStory(nil)
	m.fanfics.EXPECT().LoadWhole(mock.Anything, whole.ID).Return(whole, nil)

	// when
	got, err := svc.StoryForDownload(t.Context(), whole.ID, uuid.Nil)

	// then
	require.NoError(t, err)
	assert.Same(t, whole, got)
}
