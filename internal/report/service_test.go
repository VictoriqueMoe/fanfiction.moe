package report

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/daoerr"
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
		reports    *repository.MockReportRepository
		roles      *repository.MockRoleRepository
		users      *repository.MockUserRepository
		audit      *repository.MockAuditLogRepository
		fanfics    *repository.MockFanficRepository
		comments   *repository.MockCommentRepository
		bookmarks  *repository.MockBookmarkRepository
		categories *repository.MockCategoryRepository
		characters *repository.MockCharacterRepository
		universes  *repository.MockUniverseRepository
		chat       *repository.MockChatRepository
		notify     *notification.MockService
		authz      *authz.MockService
	}
)

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		reports:    repository.NewMockReportRepository(t),
		roles:      repository.NewMockRoleRepository(t),
		users:      repository.NewMockUserRepository(t),
		audit:      repository.NewMockAuditLogRepository(t),
		fanfics:    repository.NewMockFanficRepository(t),
		comments:   repository.NewMockCommentRepository(t),
		bookmarks:  repository.NewMockBookmarkRepository(t),
		categories: repository.NewMockCategoryRepository(t),
		characters: repository.NewMockCharacterRepository(t),
		universes:  repository.NewMockUniverseRepository(t),
		chat:       repository.NewMockChatRepository(t),
		notify:     notification.NewMockService(t),
		authz:      authz.NewMockService(t),
	}
	svc := NewService(m.reports, m.roles, m.users, m.audit, m.fanfics, m.comments, m.bookmarks, m.categories, m.characters, m.universes, m.chat, m.notify, m.authz).(*service)

	return svc, m
}

func TestCreate_RefusesWhatCannotBeReported(t *testing.T) {
	tests := []struct {
		name string
		req  dto.CreateReportRequest
		want error
	}{
		{name: "no reason", req: dto.CreateReportRequest{TargetType: TargetFanfic, TargetID: uuid.NewString(), Reason: "  "}, want: ErrMissingFields},
		{name: "unknown kind", req: dto.CreateReportRequest{TargetType: "theory", TargetID: uuid.NewString(), Reason: "spam"}, want: ErrUnknownTarget},
		{name: "not an id", req: dto.CreateReportRequest{TargetType: TargetFanfic, TargetID: "42", Reason: "spam"}, want: ErrTargetNotFound},
		{name: "a long reason", req: dto.CreateReportRequest{TargetType: TargetFanfic, TargetID: uuid.NewString(), Reason: strings.Repeat("x", 2001)}, want: ErrReasonTooLong},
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

func TestCreate_RecordsAStoryWithItsWriterAndTitle(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reporter := uuid.New()
	writer := uuid.New()
	storyID := uuid.New()
	m.fanfics.EXPECT().GetByID(mock.Anything, storyID).Return(&model.Fanfic{ID: storyID, Author: model.UserSummary{ID: writer}, Title: "Lamps", Status: "complete"}, nil)
	m.reports.EXPECT().Create(mock.Anything, spec.NewReport{
		ReporterID: reporter,
		TargetType: TargetFanfic,
		TargetID:   storyID.String(),
		SubjectID:  &writer,
		Excerpt:    "Lamps",
		Reason:     "Copied from another site",
	}).Return(true, nil)
	told := make(chan []dto.NotifyParams, 1)
	moderator := uuid.New()
	withoutPermission := uuid.New()
	m.roles.EXPECT().GetUsersByRoles(mock.Anything, staffRoles).Return([]uuid.UUID{moderator, withoutPermission}, nil)
	m.authz.EXPECT().Can(mock.Anything, moderator, authz.PermManageReports).Return(true)
	m.authz.EXPECT().Can(mock.Anything, withoutPermission, authz.PermManageReports).Return(false)
	m.users.EXPECT().GetByID(mock.Anything, reporter).Return(&model.User{ID: reporter, Username: "reader"}, nil)
	m.notify.EXPECT().NotifyMany(mock.Anything, mock.Anything).Run(func(_ context.Context, params []dto.NotifyParams) {
		told <- params
	}).Return()

	// when
	created, err := svc.Create(context.Background(), reporter, dto.CreateReportRequest{TargetType: TargetFanfic, TargetID: storyID.String(), Reason: " Copied from another site "})

	// then
	require.NoError(t, err)
	assert.True(t, created)
	params := <-told
	require.Len(t, params, 1)
	assert.Equal(t, moderator, params[0].RecipientID)
	assert.Equal(t, dto.NotifReport, params[0].Type)
}

func TestCreate_AReportAlreadyOpenTellsNobodyAgain(t *testing.T) {
	// given
	svc, m := newTestService(t)
	storyID := uuid.New()
	m.fanfics.EXPECT().GetByID(mock.Anything, storyID).Return(&model.Fanfic{ID: storyID, Author: model.UserSummary{ID: uuid.New()}, Status: "complete"}, nil)
	m.reports.EXPECT().Create(mock.Anything, mock.Anything).Return(false, nil)

	// when
	created, err := svc.Create(context.Background(), uuid.New(), dto.CreateReportRequest{TargetType: TargetFanfic, TargetID: storyID.String(), Reason: "spam"})

	// then
	require.NoError(t, err)
	assert.False(t, created)
}

func TestCreate_RefusesYourOwnStoryAndOthersDrafts(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reporter := uuid.New()
	own := uuid.New()
	draft := uuid.New()
	m.fanfics.EXPECT().GetByID(mock.Anything, own).Return(&model.Fanfic{ID: own, Author: model.UserSummary{ID: reporter}, Status: "complete"}, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, draft).Return(&model.Fanfic{ID: draft, Author: model.UserSummary{ID: uuid.New()}, Status: "draft"}, nil)

	// when
	_, ownErr := svc.Create(context.Background(), reporter, dto.CreateReportRequest{TargetType: TargetFanfic, TargetID: own.String(), Reason: "x"})
	_, draftErr := svc.Create(context.Background(), reporter, dto.CreateReportRequest{TargetType: TargetFanfic, TargetID: draft.String(), Reason: "x"})

	// then
	assert.ErrorIs(t, ownErr, ErrOwnContent)
	assert.ErrorIs(t, draftErr, ErrTargetNotFound)
}

func TestCreate_ALetterOnlyBySomeoneInTheConversation(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reporter := uuid.New()
	messageID := uuid.New()
	room := uuid.New()
	m.chat.EXPECT().GetMessageByID(mock.Anything, messageID).Return(&model.ChatMessage{ID: messageID, RoomID: room, Sender: model.UserSummary{ID: uuid.New()}, Body: "go away"}, nil)
	m.chat.EXPECT().IsMember(mock.Anything, spec.ChatMemberRef{RoomID: room, UserID: reporter}).Return(false, nil)

	// when
	_, err := svc.Create(context.Background(), reporter, dto.CreateReportRequest{TargetType: TargetChatMessage, TargetID: messageID.String(), Reason: "rude"})

	// then
	assert.ErrorIs(t, err, ErrTargetNotFound)
}

func TestCreate_ACommentKeepsWhereItWasWritten(t *testing.T) {
	// given
	svc, m := newTestService(t)
	commentID := uuid.New()
	chapterID := uuid.New()
	author := uuid.New()
	ref := spec.CommentRef{Kind: spec.CommentKindChapter, CommentID: commentID}
	m.comments.EXPECT().GetCommentByID(mock.Anything, ref).Return(&model.Comment{ID: commentID, Author: model.UserSummary{ID: author}, Body: "nasty"}, nil)
	m.comments.EXPECT().GetCommentTarget(mock.Anything, ref).Return(spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapterID}, nil)
	m.reports.EXPECT().Create(mock.Anything, mock.MatchedBy(func(s spec.NewReport) bool {
		return s.ContextID == chapterID.String() && *s.SubjectID == author && s.Excerpt == "nasty"
	})).Return(false, nil)

	// when
	_, err := svc.Create(context.Background(), uuid.New(), dto.CreateReportRequest{TargetType: string(spec.CommentKindChapter), TargetID: commentID.String(), Reason: "slur"})

	// then
	require.NoError(t, err)
}

func TestCreate_APrivateBookmarkCannotBeReported(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	storyID := uuid.New()
	m.bookmarks.EXPECT().Get(mock.Anything, spec.FanficUserRef{UserID: owner, FanficID: storyID}).Return(&model.Bookmark{Notes: "hidden", IsPrivate: true}, nil)

	// when
	_, err := svc.Create(context.Background(), uuid.New(), dto.CreateReportRequest{TargetType: TargetBookmark, TargetID: storyID.String(), ContextID: owner.String(), Reason: "x"})

	// then
	assert.ErrorIs(t, err, ErrTargetNotFound)
}

func TestCreate_AMissingLorePageIsNotFound(t *testing.T) {
	// given
	svc, m := newTestService(t)
	pageID := uuid.New()
	m.universes.EXPECT().GetLorePage(mock.Anything, pageID).Return(nil, daoerr.ErrNotFound)

	// when
	_, err := svc.Create(context.Background(), uuid.New(), dto.CreateReportRequest{TargetType: TargetLorePage, TargetID: pageID.String(), Reason: "x"})

	// then
	assert.ErrorIs(t, err, ErrTargetNotFound)
}

func TestResolve_TellsTheReporterAndAudits(t *testing.T) {
	// given
	svc, m := newTestService(t)
	moderator := uuid.New()
	reporter := uuid.New()
	m.reports.EXPECT().GetByID(mock.Anything, int64(7)).Return(&model.ReportRef{ID: 7, ReporterID: reporter, TargetType: "fanfic_comment", Status: "open"}, nil)
	m.reports.EXPECT().Resolve(mock.Anything, spec.ReportResolution{ID: 7, ResolvedBy: moderator, Comment: "Removed it."}).Return(true, nil)
	m.audit.EXPECT().Create(mock.Anything, audit.NewEntry{
		ActorID:    moderator,
		Action:     audit.ActionReportResolve,
		TargetType: audit.TargetReport,
		TargetID:   "7",
		Details:    "Removed it.",
	}).Return(nil)
	told := make(chan dto.NotifyParams, 1)
	m.notify.EXPECT().Notify(mock.Anything, mock.Anything).Run(func(_ context.Context, params dto.NotifyParams) {
		told <- params
	}).Return(nil)

	// when
	err := svc.Resolve(context.Background(), 7, moderator, " Removed it. ")

	// then
	require.NoError(t, err)
	params := <-told
	assert.Equal(t, reporter, params.RecipientID)
	assert.Equal(t, uuid.Nil, params.ActorID, "the reporter is never told which moderator it was")
	assert.Equal(t, "Your report on a comment on a story has been dealt with. Removed it.", params.Message)
}

func TestResolve_RefusesTwiceAndMissing(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.reports.EXPECT().GetByID(mock.Anything, int64(1)).Return(nil, nil)
	m.reports.EXPECT().GetByID(mock.Anything, int64(2)).Return(&model.ReportRef{ID: 2, Status: "resolved"}, nil)
	m.reports.EXPECT().Resolve(mock.Anything, mock.Anything).Return(false, nil)

	// when
	missing := svc.Resolve(context.Background(), 1, uuid.New(), "")
	twice := svc.Resolve(context.Background(), 2, uuid.New(), "")

	// then
	assert.ErrorIs(t, missing, ErrNotFound)
	assert.ErrorIs(t, twice, ErrAlreadyResolved)
}

func TestList_PassesAFailureOn(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.reports.EXPECT().List(mock.Anything, spec.ReportFilter{Status: "open", Limit: 50, Offset: 0}).Return(nil, 0, errors.New("db down"))

	// when
	_, err := svc.List(context.Background(), "open", bounds.NewPage(50, 0))

	// then
	assert.Error(t, err)
}
