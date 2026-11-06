package fanfic

import (
	"context"
	"testing"
	"time"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/subscription"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGiveKudos_RefusesTheAuthorsOwnStory(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	row := storyRow(author, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	err := svc.GiveKudos(context.Background(), row.ID, author)

	// then
	assert.ErrorIs(t, err, ErrOwnStoryKudos)
}

func TestGiveKudos_RefusesAReaderTheAuthorBlocked(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	row := storyRow(uuid.New(), nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, reader, row.UserID).Return(true, nil)

	// when
	err := svc.GiveKudos(context.Background(), row.ID, reader)

	// then
	assert.ErrorIs(t, err, block.ErrUserBlocked)
}

func TestGiveKudos_RecordsTheReadersKudos(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	row := storyRow(uuid.New(), nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, reader, row.UserID).Return(false, nil)
	m.kudos.EXPECT().Add(mock.Anything, spec.FanficUserRef{UserID: reader, FanficID: row.ID}).Return(true, nil)

	// when
	err := svc.GiveKudos(context.Background(), row.ID, reader)

	// then
	require.NoError(t, err)
}

func TestGetFanfic_TellsASignedInReaderWhatTheyHaveShelved(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	row := storyRow(uuid.New(), nil)
	seriesID := uuid.New()
	ref := spec.FanficUserRef{UserID: reader, FanficID: row.ID}
	saved := time.Date(2026, 11, 3, 9, 0, 0, 0, time.UTC)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, []uuid.UUID{row.ID}).Return(model.FanficRelationsBatch{}, nil)
	m.fanfics.EXPECT().ListChapters(mock.Anything, row.ID).Return(nil, nil)
	m.fanfics.EXPECT().GetReadingProgress(mock.Anything, ref).Return(2, nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, reader, row.UserID).Return(false, nil)
	m.series.EXPECT().ListPlaces(mock.Anything, spec.SeriesPlacesLookup{FanficID: row.ID, ViewerID: reader, SignedIn: true}).Return([]model.SeriesPlace{{SeriesID: seriesID, Title: "Lanterns", Position: 2, PartCount: 3}}, nil)
	m.inspire.EXPECT().ListLinks(mock.Anything, row.ID).Return(nil, nil)
	m.kudos.EXPECT().Has(mock.Anything, ref).Return(true, nil)
	m.subscribe.EXPECT().IsSubscribed(mock.Anything, reader, spec.SubscriptionTarget{TargetKind: spec.SubscriptionFanfic, TargetID: row.ID}).Return(true, nil)
	m.bookmarks.EXPECT().Get(mock.Anything, ref).Return(&model.Bookmark{Notes: "reread", IsPrivate: true, CreatedAt: saved, UpdatedAt: saved}, nil)
	m.authz.EXPECT().Can(mock.Anything, reader, authz.PermEditAnyFanfic).Return(true)

	// when
	detail, err := svc.GetFanfic(context.Background(), row.ID, Viewer{ID: reader})

	// then staff who may edit any story are told they can edit this one, but not add chapters to it
	require.NoError(t, err)
	assert.True(t, detail.CanEdit)
	assert.False(t, detail.CanAddChapter)
	assert.True(t, detail.ViewerKudos)
	assert.True(t, detail.ViewerSubscribed)
	require.NotNil(t, detail.ViewerBookmark)
	assert.Equal(t, "reread", detail.ViewerBookmark.Notes)
	assert.Equal(t, []dto.SeriesPlaceResponse{{ID: seriesID, Title: "Lanterns", Position: 2, PartCount: 3}}, detail.Series)
}

func TestGetFanfic_ShowsNoBookmarkWhenTheReaderHasNone(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	row := storyRow(uuid.New(), nil)
	ref := spec.FanficUserRef{UserID: reader, FanficID: row.ID}
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, []uuid.UUID{row.ID}).Return(model.FanficRelationsBatch{}, nil)
	m.fanfics.EXPECT().ListChapters(mock.Anything, row.ID).Return(nil, nil)
	m.fanfics.EXPECT().GetReadingProgress(mock.Anything, ref).Return(0, nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, reader, row.UserID).Return(false, nil)
	m.series.EXPECT().ListPlaces(mock.Anything, spec.SeriesPlacesLookup{FanficID: row.ID, ViewerID: reader, SignedIn: true}).Return(nil, nil)
	m.inspire.EXPECT().ListLinks(mock.Anything, row.ID).Return(nil, nil)
	m.kudos.EXPECT().Has(mock.Anything, ref).Return(false, nil)
	m.subscribe.EXPECT().IsSubscribed(mock.Anything, reader, mock.Anything).Return(false, nil)
	m.bookmarks.EXPECT().Get(mock.Anything, ref).Return(nil, daoerr.ErrNotFound)
	m.authz.EXPECT().Can(mock.Anything, reader, authz.PermEditAnyFanfic).Return(false)

	// when
	detail, err := svc.GetFanfic(context.Background(), row.ID, Viewer{ID: reader})

	// then a reader who is not the author cannot edit it
	require.NoError(t, err)
	assert.False(t, detail.CanEdit)
	assert.Nil(t, detail.ViewerBookmark)
	assert.Empty(t, detail.Series)
}

func TestCanSeeUpload_FollowsWhoMayReadTheStory(t *testing.T) {
	author, reader := uuid.New(), uuid.New()

	tests := []struct {
		name   string
		key    string
		viewer uuid.UUID
		row    *model.FanficRow
		owner  error
		want   bool
	}{
		{name: "a cover of a published story", key: "fanfics/cover.webp", viewer: uuid.Nil, row: storyRow(author, nil), want: true},
		{name: "a picture on a members-only story, signed out", key: "fanfics/pic.webp", viewer: uuid.Nil, row: storyRow(author, func(r *model.FanficRow) { r.Visibility = "registered" }), want: false},
		{name: "a picture on a members-only story, signed in", key: "fanfics/pic.webp", viewer: reader, row: storyRow(author, func(r *model.FanficRow) { r.Visibility = "registered" }), want: true},
		{name: "a cover of a draft, by its author", key: "fanfics/cover.webp", viewer: author, row: storyRow(author, func(r *model.FanficRow) { r.Status = statusDraft }), want: true},
		{name: "a file on no story", key: "fanfics/orphan.webp", viewer: reader, owner: daoerr.ErrNotFound, want: false},
		{name: "a file that is not a story's", key: "avatars/me.webp", viewer: uuid.Nil, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			if tt.row != nil {
				m.fanfics.EXPECT().GetUploadFanficID(mock.Anything, "/uploads/"+tt.key).Return(tt.row.ID, nil)
				m.fanfics.EXPECT().GetByID(mock.Anything, tt.row.ID).Return(tt.row, nil)
			}
			if tt.owner != nil {
				m.fanfics.EXPECT().GetUploadFanficID(mock.Anything, "/uploads/"+tt.key).Return(uuid.Nil, tt.owner)
			}

			// when
			got, err := svc.CanSeeUpload(context.Background(), tt.key, tt.viewer)

			// then
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCreateChapter_TellsSubscribersAboutAChapterOfAPostedStory(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	row := storyRow(author, nil)
	chapterID := uuid.New()
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.fanfics.EXPECT().CreateChapterWithCount(mock.Anything, mock.Anything).Return(chapterID, nil)
	m.fanfics.EXPECT().GetChapterPlace(mock.Anything, chapterID).Return(&model.ChapterPlace{FanficID: row.ID, ChapterNum: 4}, nil)
	m.subscribe.EXPECT().ChapterPosted(mock.Anything, subscription.StoryRef{ID: row.ID, AuthorID: author, Title: row.Title}, chapterID, 4).Return()

	// when
	id, err := svc.CreateChapter(context.Background(), row.ID, author, dto.CreateChapterRequest{Body: "<p>More.</p>"})

	// then
	require.NoError(t, err)
	assert.Equal(t, chapterID, id)
}

func TestCreateChapter_KeepsQuietAboutADraft(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := uuid.New()
	row := storyRow(author, func(r *model.FanficRow) { r.Status = statusDraft })
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.fanfics.EXPECT().CreateChapterWithCount(mock.Anything, mock.Anything).Return(uuid.New(), nil)

	// when
	_, err := svc.CreateChapter(context.Background(), row.ID, author, dto.CreateChapterRequest{Body: "<p>More.</p>"})

	// then no subscriber call is expected
	require.NoError(t, err)
}
