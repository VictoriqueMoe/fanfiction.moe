package announcement

import (
	"context"
	"strings"
	"testing"
	"time"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/mention"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/upload"
	"fanfiction.moe/internal/ws"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	testMocks struct {
		repo     *repository.MockAnnouncementRepository
		audit    *repository.MockAuditLogRepository
		comments *comment.MockService
		mentions *mention.MockService
	}
)

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		repo:     repository.NewMockAnnouncementRepository(t),
		audit:    repository.NewMockAuditLogRepository(t),
		comments: comment.NewMockService(t),
		mentions: mention.NewMockService(t),
	}

	return NewService(m.repo, m.audit, m.comments, m.mentions, ws.NewHub()).(*service), m
}

func announcementRow(title string) *model.Announcement {
	posted := time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)

	return &model.Announcement{
		ID:        uuid.New(),
		Author:    &model.UserSummary{ID: uuid.New(), Username: "victorica", DisplayName: "Victorica"},
		Title:     title,
		Body:      "The library opens at **nine**.",
		CreatedAt: posted,
		UpdatedAt: posted,
	}
}

func auditOf(action audit.Action, id uuid.UUID, details string) any {
	return mock.MatchedBy(func(entry audit.NewEntry) bool {
		return entry.Action == action && entry.TargetType == audit.TargetAnnouncement && entry.TargetID == id.String() && entry.Details == details
	})
}

func TestCreate_PublishesATidiedAnnouncementAuditsItAndTellsAnyoneMentioned(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor, id := uuid.New(), uuid.New()
	m.repo.EXPECT().Create(mock.Anything, spec.NewAnnouncement{AuthorID: actor, Title: "Doors open", Body: "Hello **@kazuya**"}).Return(id, nil)
	m.audit.EXPECT().Create(mock.Anything, auditOf(audit.ActionAnnouncementCreate, id, "title=Doors open")).Return(nil)
	m.mentions.EXPECT().NotifyAsync(mock.Anything, notification.Reference{Kind: notification.KindAnnouncement, EntityID: id}, actor, "Hello **@kazuya**").Return()

	// when
	got, err := svc.Create(context.Background(), actor, dto.AnnouncementRequest{Title: "  Doors open ", Body: "\n Hello **@kazuya**\n"})

	// then
	require.NoError(t, err)
	assert.Equal(t, id, got)
}

func TestCreate_RefusesWhatCannotBePublished(t *testing.T) {
	tests := []struct {
		name string
		req  dto.AnnouncementRequest
		want error
	}{
		{name: "a blank title", req: dto.AnnouncementRequest{Title: "  ", Body: "Hi"}, want: ErrEmptyTitle},
		{name: "a title that is too long", req: dto.AnnouncementRequest{Title: strings.Repeat("a", maxTitleRunes+1), Body: "Hi"}, want: ErrTitleTooLong},
		{name: "a blank body", req: dto.AnnouncementRequest{Title: "Doors open", Body: " \n\t "}, want: ErrEmptyBody},
		{name: "a body over the size cap", req: dto.AnnouncementRequest{Title: "Doors open", Body: strings.Repeat("a", maxBodyBytes+1)}, want: ErrBodyTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, _ := newTestService(t)

			// when
			_, err := svc.Create(context.Background(), uuid.New(), tt.req)

			// then
			assert.ErrorIs(t, err, tt.want)
		})
	}
}

func TestUpdate_SavesTheChangeAndAuditsTheOldAndNewTitle(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	row := announcementRow("Doors open")
	m.repo.EXPECT().Get(mock.Anything, row.ID).Return(row, nil)
	m.repo.EXPECT().Update(mock.Anything, spec.AnnouncementUpdate{ID: row.ID, Title: "Doors open late", Body: "At *ten*."}).Return(nil)
	m.audit.EXPECT().Create(mock.Anything, auditOf(audit.ActionAnnouncementUpdate, row.ID, "title=Doors open -> Doors open late")).Return(nil)

	// when
	err := svc.Update(context.Background(), actor, row.ID, dto.AnnouncementRequest{Title: "Doors open late", Body: "At *ten*."})

	// then
	require.NoError(t, err)
}

func TestUpdate_TellsAMissingAnnouncement(t *testing.T) {
	// given
	svc, m := newTestService(t)
	id := uuid.New()
	m.repo.EXPECT().Get(mock.Anything, id).Return(nil, daoerr.ErrNotFound)

	// when
	err := svc.Update(context.Background(), uuid.New(), id, dto.AnnouncementRequest{Title: "Doors open", Body: "Hi"})

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestDelete_RemovesTheAnnouncementAndAuditsItsTitle(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	row := announcementRow("Doors open")
	m.repo.EXPECT().Get(mock.Anything, row.ID).Return(row, nil)
	m.repo.EXPECT().Delete(mock.Anything, row.ID).Return(nil)
	m.audit.EXPECT().Create(mock.Anything, auditOf(audit.ActionAnnouncementDelete, row.ID, "title=Doors open")).Return(nil)

	// when
	err := svc.Delete(context.Background(), actor, row.ID)

	// then
	require.NoError(t, err)
}

func TestSetPinned_PinsAndAuditsIt(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	row := announcementRow("Doors open")
	m.repo.EXPECT().Get(mock.Anything, row.ID).Return(row, nil)
	m.repo.EXPECT().SetPinned(mock.Anything, spec.AnnouncementPin{ID: row.ID, Pinned: true}).Return(nil)
	m.audit.EXPECT().Create(mock.Anything, auditOf(audit.ActionAnnouncementPin, row.ID, "title=Doors open pinned=true")).Return(nil)

	// when
	err := svc.SetPinned(context.Background(), actor, row.ID, true)

	// then
	require.NoError(t, err)
}

func TestLatest_IsEmptyWhenNothingHasBeenAnnounced(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.repo.EXPECT().Latest(mock.Anything).Return(nil, daoerr.ErrNotFound)

	// when
	got, err := svc.Latest(context.Background())

	// then
	require.NoError(t, err)
	assert.Nil(t, got.Announcement)
}

func TestGet_GivesAPlainExcerptAndNoAuthorOnceTheAuthorIsGone(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := announcementRow("Doors open")
	row.Author = nil
	m.repo.EXPECT().Get(mock.Anything, row.ID).Return(row, nil)

	// when
	got, err := svc.Get(context.Background(), row.ID)

	// then
	require.NoError(t, err)
	assert.Nil(t, got.Author)
	assert.Equal(t, "The library opens at nine .", got.Excerpt)
	assert.Equal(t, "2026-11-10T09:00:00Z", got.CreatedAt)
}

func TestList_HandsBackThePageAndTheTotal(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := announcementRow("Doors open")
	m.repo.EXPECT().List(mock.Anything, spec.AnnouncementPage{Limit: 20, Offset: 20}).Return([]model.Announcement{*row}, 21, nil)

	// when
	got, err := svc.List(context.Background(), bounds.NewPage(20, 20))

	// then
	require.NoError(t, err)
	assert.Equal(t, 21, got.Total)
	require.Len(t, got.Announcements, 1)
	assert.Equal(t, "Doors open", got.Announcements[0].Title)
	assert.Equal(t, "victorica", got.Announcements[0].Author.Username)
}

func TestCreateComment_RefusesAMissingAnnouncement(t *testing.T) {
	// given
	svc, m := newTestService(t)
	id := uuid.New()
	m.repo.EXPECT().Get(mock.Anything, id).Return(nil, daoerr.ErrNotFound)

	// when
	_, err := svc.CreateComment(context.Background(), id, uuid.New(), dto.CreateCommentRequest{Body: "Hi"}, nil)

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestCreateComment_PostsOnTheAnnouncement(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader, commentID := uuid.New(), uuid.New()
	row := announcementRow("Doors open")
	req := dto.CreateCommentRequest{Body: "Hi"}
	m.repo.EXPECT().Get(mock.Anything, row.ID).Return(row, nil)
	m.comments.EXPECT().Create(mock.Anything, spec.CommentTarget{Kind: spec.CommentKindAnnouncement, ID: row.ID}, reader, req, []upload.FileUpload(nil)).Return(commentID, nil)

	// when
	got, err := svc.CreateComment(context.Background(), row.ID, reader, req, nil)

	// then
	require.NoError(t, err)
	assert.Equal(t, commentID, got)
}
