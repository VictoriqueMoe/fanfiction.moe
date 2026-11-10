package suggestion

import (
	"context"
	"testing"
	"time"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/contentfilter"
	slursrule "fanfiction.moe/internal/contentfilter/rules/slurs"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/upload"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	testMocks struct {
		repo     *repository.MockSuggestionRepository
		audit    *repository.MockAuditLogRepository
		authz    *authz.MockService
		notify   *notification.MockService
		comments *comment.MockService
	}
)

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		repo:     repository.NewMockSuggestionRepository(t),
		audit:    repository.NewMockAuditLogRepository(t),
		authz:    authz.NewMockService(t),
		notify:   notification.NewMockService(t),
		comments: comment.NewMockService(t),
	}

	return NewService(m.repo, m.audit, m.authz, m.notify, m.comments, contentfilter.New(slursrule.New())).(*service), m
}

func suggestionRow(status string) *model.Suggestion {
	return &model.Suggestion{
		ID:        uuid.New(),
		Author:    model.UserSummary{ID: uuid.New(), Username: "kazuya", DisplayName: "Kazuya"},
		Body:      "A dark theme for the reader, please.",
		Status:    status,
		CreatedAt: time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC),
	}
}

func TestCreate_SavesTheTidiedSuggestionAndTellsTheAdminsWhereItIs(t *testing.T) {
	// given an admin, and an author who is an admin too
	svc, m := newTestService(t)
	made := suggestionRow(model.SuggestionOpen)
	admin := uuid.New()
	m.repo.EXPECT().Create(mock.Anything, spec.NewSuggestion{AuthorID: made.Author.ID, Body: made.Body}).Return(made.ID, nil)
	m.repo.EXPECT().Get(mock.Anything, made.ID).Return(made, nil)
	m.authz.EXPECT().UsersWithPermission(mock.Anything, authz.PermManageSettings).Return([]uuid.UUID{admin, made.Author.ID}, nil)
	told := make(chan []dto.NotifyParams, 1)
	m.notify.EXPECT().NotifyMany(mock.Anything, mock.Anything).Run(func(_ context.Context, params []dto.NotifyParams) {
		told <- params
	}).Return()

	// when
	got, err := svc.Create(context.Background(), made.Author.ID, dto.SuggestionRequest{Body: "\n  " + made.Body + "  \n"})

	// then only the other admin is told, with a link to the suggestion
	require.NoError(t, err)
	assert.Equal(t, made.ID, got)

	params := <-told
	require.Len(t, params, 1)
	assert.Equal(t, admin, params[0].RecipientID)
	assert.Equal(t, dto.NotifSuggestionMade, params[0].Type)
	assert.Equal(t, made.ID, params[0].ReferenceID)
	assert.Equal(t, "suggestion", params[0].ReferenceType)
	assert.Equal(t, made.Author.ID, params[0].ActorID)
	assert.Equal(t, made.Body, params[0].Message)
	assert.Equal(t, "Kazuya", params[0].EmailActor)
	assert.Equal(t, "/suggestions/"+made.ID.String(), params[0].EmailLink)
}

func TestCreate_RefusesABlankSuggestion(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	_, err := svc.Create(context.Background(), uuid.New(), dto.SuggestionRequest{Body: " \n\t "})

	// then
	assert.ErrorIs(t, err, ErrEmptyBody)
}

func TestSetStatus_MarkingDoneSavesItAuditsItAndTellsTheAuthorWhereItIs(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := suggestionRow(model.SuggestionOpen)
	admin := uuid.New()
	m.repo.EXPECT().Get(mock.Anything, row.ID).Return(row, nil)
	m.repo.EXPECT().SetStatus(mock.Anything, spec.SuggestionStatusChange{ID: row.ID, Status: model.SuggestionDone, ResolvedBy: admin}).Return(nil)
	m.audit.EXPECT().Create(mock.Anything, mock.MatchedBy(func(entry audit.NewEntry) bool {
		return entry.Action == audit.ActionSuggestionStatus && entry.TargetType == audit.TargetSuggestion && entry.TargetID == row.ID.String() && entry.Details == "status=open -> done"
	})).Return(nil)
	told := make(chan dto.NotifyParams, 1)
	m.notify.EXPECT().Notify(mock.Anything, mock.Anything).Run(func(_ context.Context, params dto.NotifyParams) {
		told <- params
	}).Return(nil)

	// when
	err := svc.SetStatus(context.Background(), admin, row.ID, model.SuggestionDone)

	// then
	require.NoError(t, err)

	params := <-told
	assert.Equal(t, row.Author.ID, params.RecipientID)
	assert.Equal(t, dto.NotifSuggestionDone, params.Type)
	assert.Equal(t, row.ID, params.ReferenceID)
	assert.Equal(t, "suggestion", params.ReferenceType)
	assert.Equal(t, admin, params.ActorID)
	assert.Equal(t, "/suggestions/"+row.ID.String(), params.EmailLink)
}

func TestSetStatus_ArchivingSavesItButTellsNobody(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := suggestionRow(model.SuggestionDone)
	admin := uuid.New()
	m.repo.EXPECT().Get(mock.Anything, row.ID).Return(row, nil)
	m.repo.EXPECT().SetStatus(mock.Anything, spec.SuggestionStatusChange{ID: row.ID, Status: model.SuggestionArchived, ResolvedBy: admin}).Return(nil)
	m.audit.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)

	// when
	err := svc.SetStatus(context.Background(), admin, row.ID, model.SuggestionArchived)

	// then
	require.NoError(t, err)
}

func TestSetStatus_LeavesASuggestionAlreadyMarkedThatWay(t *testing.T) {
	// given a suggestion already done, so its author is not told twice
	svc, m := newTestService(t)
	row := suggestionRow(model.SuggestionDone)
	m.repo.EXPECT().Get(mock.Anything, row.ID).Return(row, nil)

	// when
	err := svc.SetStatus(context.Background(), uuid.New(), row.ID, model.SuggestionDone)

	// then
	require.NoError(t, err)
}

func TestSetStatus_RefusesAnythingButDoneOrArchived(t *testing.T) {
	for _, status := range []string{model.SuggestionOpen, "", "rejected"} {
		t.Run(status, func(t *testing.T) {
			// given
			svc, _ := newTestService(t)

			// when
			err := svc.SetStatus(context.Background(), uuid.New(), uuid.New(), status)

			// then
			assert.ErrorIs(t, err, ErrUnknownStatus)
		})
	}
}

func TestSetStatus_TellsAMissingSuggestion(t *testing.T) {
	// given
	svc, m := newTestService(t)
	id := uuid.New()
	m.repo.EXPECT().Get(mock.Anything, id).Return(nil, daoerr.ErrNotFound)

	// when
	err := svc.SetStatus(context.Background(), uuid.New(), id, model.SuggestionDone)

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestUpdate_SavesTheAuthorsTidiedEdit(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := suggestionRow(model.SuggestionOpen)
	m.repo.EXPECT().Get(mock.Anything, row.ID).Return(row, nil)
	m.repo.EXPECT().Update(mock.Anything, spec.SuggestionEdit{ID: row.ID, Body: "A dark theme, and a sepia one."}).Return(nil)

	// when
	err := svc.Update(context.Background(), row.Author.ID, row.ID, dto.SuggestionRequest{Body: "  A dark theme, and a sepia one.\n"})

	// then
	require.NoError(t, err)
}

func TestUpdate_RefusesAnyoneButTheAuthor(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := suggestionRow(model.SuggestionOpen)
	m.repo.EXPECT().Get(mock.Anything, row.ID).Return(row, nil)

	// when
	err := svc.Update(context.Background(), uuid.New(), row.ID, dto.SuggestionRequest{Body: "Rewritten"})

	// then
	assert.ErrorIs(t, err, ErrNotAuthor)
}

func TestUpdate_RefusesABlankEdit(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	err := svc.Update(context.Background(), uuid.New(), uuid.New(), dto.SuggestionRequest{Body: " \n "})

	// then
	assert.ErrorIs(t, err, ErrEmptyBody)
}

func TestCreateComment_LeavesItOnTheSuggestionThroughTheCommentService(t *testing.T) {
	// given
	svc, m := newTestService(t)
	row := suggestionRow(model.SuggestionOpen)
	reader, created := uuid.New(), uuid.New()
	req := dto.CreateCommentRequest{Body: "Seconded!"}
	m.repo.EXPECT().Get(mock.Anything, row.ID).Return(row, nil)
	m.comments.EXPECT().Create(mock.Anything, spec.CommentTarget{Kind: spec.CommentKindSuggestion, ID: row.ID}, reader, req, []upload.FileUpload(nil)).Return(created, nil)

	// when
	got, err := svc.CreateComment(context.Background(), row.ID, reader, req, nil)

	// then
	require.NoError(t, err)
	assert.Equal(t, created, got)
}

func TestListComments_TellsAMissingSuggestion(t *testing.T) {
	// given
	svc, m := newTestService(t)
	id := uuid.New()
	m.repo.EXPECT().Get(mock.Anything, id).Return(nil, daoerr.ErrNotFound)

	// when
	_, err := svc.ListComments(context.Background(), id, uuid.New(), bounds.NewPage(20, 0))

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestList_KeepsOnlyAStatusASuggestionCanHave(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{raw: "open", want: model.SuggestionOpen},
		{raw: "done", want: model.SuggestionDone},
		{raw: "archived", want: model.SuggestionArchived},
		{raw: "", want: ""},
		{raw: "rejected", want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.raw, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			m.repo.EXPECT().List(mock.Anything, spec.SuggestionPage{Status: tc.want, Limit: 20, Offset: 40}).Return([]model.Suggestion{*suggestionRow(model.SuggestionOpen)}, 41, nil)

			// when
			got, err := svc.List(context.Background(), tc.raw, bounds.NewPage(20, 40))

			// then
			require.NoError(t, err)
			assert.Len(t, got.Suggestions, 1)
			assert.Equal(t, 41, got.Total)
		})
	}
}
