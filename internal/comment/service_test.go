package comment

import (
	"context"
	"testing"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/contentfilter"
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

func TestCreate_RefusesAReplyToACommentInAnotherThread(t *testing.T) {
	tests := []struct {
		name   string
		parent *model.Comment
	}{
		{name: "the parent belongs to another story", parent: &model.Comment{EntityID: uuid.NewString()}},
		{name: "the parent does not exist"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			actor := uuid.New()
			owner := uuid.New()
			parent := uuid.New()
			target := spec.CommentTarget{Kind: "fanfic", ID: uuid.New()}

			repo := repository.NewMockCommentRepository(t)
			repo.EXPECT().GetTargetOwner(mock.Anything, target).Return(model.CommentOwner{ID: owner}, nil)
			repo.EXPECT().GetCommentByID(mock.Anything, spec.CommentRef{Kind: target.Kind, CommentID: parent}).Return(tt.parent, nil)

			blocks := block.NewMockService(t)
			blocks.EXPECT().IsBlockedEither(mock.Anything, actor, owner).Return(false, nil)

			svc := NewService(repo, nil, nil, blocks, nil, nil, nil, nil, contentfilter.New())

			// when
			_, err := svc.Create(context.Background(), target, actor, dto.CreateCommentRequest{Body: "Hello", ParentID: &parent}, nil)

			// then nothing is stored, which the strict repository mock enforces
			assert.ErrorIs(t, err, ErrParentElsewhere)
		})
	}
}

func TestThread_SendsTheLikeCountWithoutWhoLiked(t *testing.T) {
	// given
	viewer := uuid.New()
	target := spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: uuid.New()}
	comment := model.Comment{ID: uuid.New(), Author: model.UserSummary{ID: uuid.New()}, LikeCount: 2}

	blocks := block.NewMockService(t)
	blocks.EXPECT().GetBlockedIDs(mock.Anything, viewer).Return(nil, nil)

	repo := repository.NewMockCommentRepository(t)
	repo.EXPECT().GetTargetOwner(mock.Anything, target).Return(model.CommentOwner{}, nil)
	repo.EXPECT().GetComments(mock.Anything, mock.Anything).Return([]model.Comment{comment}, 1, nil)
	repo.EXPECT().GetCommentMediaBatch(mock.Anything, mock.Anything).Return(nil, nil)

	svc := NewService(repo, nil, nil, blocks, nil, nil, nil, nil, contentfilter.New())

	// when
	thread, err := svc.Thread(context.Background(), target, viewer, bounds.NewPage(20, 0))

	// then the strict repository mock fails the test if likers are loaded
	require.NoError(t, err)
	require.Len(t, thread.Comments, 1)
	assert.Equal(t, 2, thread.Comments[0].LikeCount)
}

func TestLikers_PagesWhoLikedACommentWithoutBlockedUsers(t *testing.T) {
	// given
	viewer := uuid.New()
	blocked := uuid.New()
	target := spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: uuid.New()}
	ref := spec.CommentRef{Kind: spec.CommentKindFanfic, CommentID: uuid.New()}
	ange := model.UserSummary{ID: uuid.New(), Username: "ange", DisplayName: "Ange"}

	blocks := block.NewMockService(t)
	blocks.EXPECT().GetBlockedIDs(mock.Anything, viewer).Return([]uuid.UUID{blocked}, nil)

	repo := repository.NewMockCommentRepository(t)
	repo.EXPECT().GetCommentByID(mock.Anything, ref).Return(&model.Comment{ID: ref.CommentID, EntityID: target.ID.String()}, nil)
	repo.EXPECT().GetTargetOwner(mock.Anything, target).Return(model.CommentOwner{ID: uuid.New()}, nil)
	repo.EXPECT().ListCommentLikers(mock.Anything, spec.CommentLikerPage{
		Kind:           ref.Kind,
		CommentID:      ref.CommentID,
		ExcludeUserIDs: []uuid.UUID{blocked},
		Limit:          20,
		Offset:         20,
	}).Return([]model.UserSummary{ange}, 21, nil)

	svc := NewService(repo, nil, nil, blocks, nil, nil, nil, nil, contentfilter.New())

	// when
	got, err := svc.Likers(context.Background(), target, ref.CommentID, viewer, bounds.NewPage(20, 20))

	// then
	require.NoError(t, err)
	assert.Equal(t, []dto.UserResponse{{ID: ange.ID, Username: "ange", DisplayName: "Ange"}}, got.Likers)
	assert.Equal(t, 21, got.Total)
}

func TestThread_ShowsTheWriterOfAnAnonymousStoryOnlyAsItsWriter(t *testing.T) {
	// given a comment by the anonymous writer and one by a reader
	writer := uuid.New()
	target := spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: uuid.New()}
	byWriter := model.Comment{ID: uuid.New(), Author: model.UserSummary{ID: writer, Username: "featherine"}}
	byReader := model.Comment{ID: uuid.New(), Author: model.UserSummary{ID: uuid.New(), Username: "ange"}}

	tests := []struct {
		name       string
		viewer     uuid.UUID
		staff      bool
		seesWriter bool
	}{
		{name: "a visitor", viewer: uuid.Nil},
		{name: "a reader", viewer: uuid.New()},
		{name: "staff", viewer: uuid.New(), staff: true, seesWriter: true},
		{name: "the writer", viewer: writer, seesWriter: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			blocks := block.NewMockService(t)
			blocks.EXPECT().GetBlockedIDs(mock.Anything, tt.viewer).Return(nil, nil)

			repo := repository.NewMockCommentRepository(t)
			repo.EXPECT().GetTargetOwner(mock.Anything, target).Return(model.CommentOwner{ID: writer, Anonymous: true}, nil)
			repo.EXPECT().GetComments(mock.Anything, mock.Anything).Return([]model.Comment{byWriter, byReader}, 2, nil)
			repo.EXPECT().GetCommentMediaBatch(mock.Anything, mock.Anything).Return(nil, nil)

			permissions := authz.NewMockService(t)
			if tt.viewer != uuid.Nil && tt.viewer != writer {
				permissions.EXPECT().Can(mock.Anything, tt.viewer, authz.PermEditAnyFanfic).Return(tt.staff)
			}

			svc := NewService(repo, nil, permissions, blocks, nil, nil, nil, nil, contentfilter.New())

			// when
			thread, err := svc.Thread(context.Background(), target, tt.viewer, bounds.NewPage(20, 0))

			// then
			require.NoError(t, err)
			require.Len(t, thread.Comments, 2)
			assert.True(t, thread.Comments[0].IsAuthor)
			assert.Equal(t, tt.seesWriter, thread.Comments[0].Author != nil)
			require.NotNil(t, thread.Comments[1].Author)
			assert.Equal(t, "ange", thread.Comments[1].Author.Username)
		})
	}
}

func TestLikers_LeavesTheAnonymousWriterOutOfWhoLikedAComment(t *testing.T) {
	// given
	viewer := uuid.New()
	writer := uuid.New()
	target := spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: uuid.New()}
	ref := spec.CommentRef{Kind: spec.CommentKindFanfic, CommentID: uuid.New()}

	blocks := block.NewMockService(t)
	blocks.EXPECT().GetBlockedIDs(mock.Anything, viewer).Return(nil, nil)

	permissions := authz.NewMockService(t)
	permissions.EXPECT().Can(mock.Anything, viewer, authz.PermEditAnyFanfic).Return(false)

	repo := repository.NewMockCommentRepository(t)
	repo.EXPECT().GetCommentByID(mock.Anything, ref).Return(&model.Comment{ID: ref.CommentID, EntityID: target.ID.String()}, nil)
	repo.EXPECT().GetTargetOwner(mock.Anything, target).Return(model.CommentOwner{ID: writer, Anonymous: true}, nil)
	repo.EXPECT().ListCommentLikers(mock.Anything, spec.CommentLikerPage{
		Kind:           ref.Kind,
		CommentID:      ref.CommentID,
		ExcludeUserIDs: []uuid.UUID{writer},
		Limit:          20,
	}).Return(nil, 0, nil)

	svc := NewService(repo, nil, permissions, blocks, nil, nil, nil, nil, contentfilter.New())

	// when
	_, err := svc.Likers(context.Background(), target, ref.CommentID, viewer, bounds.NewPage(20, 0))

	// then the strict repository mock fails the test unless the writer is left out
	require.NoError(t, err)
}

func TestNotifyCreated_PutsTheCommentTextInTheEmailToTheWriterAndTheOneRepliedTo(t *testing.T) {
	// given a reply to a reader's comment on a story
	actor := uuid.New()
	owner := uuid.New()
	parent := &model.Comment{ID: uuid.New(), Author: model.UserSummary{ID: uuid.New()}}
	target := spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: uuid.New()}

	users := repository.NewMockUserRepository(t)
	users.EXPECT().GetByID(mock.Anything, actor).Return(&model.User{ID: actor, Username: "farla"}, nil)

	var sent []dto.NotifyParams
	notifications := notification.NewMockService(t)
	notifications.EXPECT().Notify(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, params dto.NotifyParams) error {
		sent = append(sent, params)
		return nil
	}).Times(2)

	svc := NewService(nil, users, nil, nil, notifications, nil, nil, nil, contentfilter.New()).(*service)

	// when
	svc.notifyCreated(context.Background(), toReference(target, uuid.New()), actor, owner, parent, "<p>I'd love the text</p><p>in the <strong>email</strong>.</p>")

	// then
	require.Len(t, sent, 2)
	for _, params := range sent {
		assert.Equal(t, []string{"I'd love the text", "in the email."}, params.EmailQuote)
	}
}

func TestLikers_RefusesACommentFromAnotherThread(t *testing.T) {
	// given a comment that belongs to a different story than the one asked about
	target := spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: uuid.New()}
	ref := spec.CommentRef{Kind: spec.CommentKindFanfic, CommentID: uuid.New()}
	repo := repository.NewMockCommentRepository(t)
	repo.EXPECT().GetCommentByID(mock.Anything, ref).Return(&model.Comment{ID: ref.CommentID, EntityID: uuid.NewString()}, nil)
	svc := NewService(repo, nil, nil, block.NewMockService(t), nil, nil, nil, nil, contentfilter.New())

	// when
	_, err := svc.Likers(context.Background(), target, ref.CommentID, uuid.New(), bounds.NewPage(20, 0))

	// then the story's own check is never bypassed by asking for another story's comment
	require.ErrorIs(t, err, ErrNotFound)
}

func TestUpdate_StoresOnlyTheSimpleFormattingOfAnEdit(t *testing.T) {
	// given
	author := uuid.New()
	ref := spec.CommentRef{Kind: spec.CommentKindFanfic, CommentID: uuid.New()}

	repo := repository.NewMockCommentRepository(t)
	repo.EXPECT().GetCommentByID(mock.Anything, ref).Return(&model.Comment{Author: model.UserSummary{ID: author}}, nil)
	repo.EXPECT().UpdateComment(mock.Anything, spec.CommentUpdate{
		CommentRef: ref,
		UserID:     author,
		Body:       `<blockquote><p>A line</p></blockquote><p><strong>Loved</strong> it <a href="https://example.com" rel="nofollow noreferrer noopener" target="_blank">here</a></p>`,
	}).Return(nil)

	svc := NewService(repo, nil, nil, nil, nil, nil, nil, nil, contentfilter.New())

	// when
	err := svc.Update(context.Background(), ref, author, `<blockquote><p onclick="steal()">A line</p></blockquote><p><strong>Loved</strong> it <a href="https://example.com">here</a><script>steal()</script><img src=x onerror="steal()"></p>`)

	// then
	require.NoError(t, err)
}

func TestUpdate_RefusesAnEditWithNoWords(t *testing.T) {
	// given
	svc := NewService(repository.NewMockCommentRepository(t), nil, nil, nil, nil, nil, nil, nil, contentfilter.New())

	// when
	err := svc.Update(context.Background(), spec.CommentRef{Kind: spec.CommentKindFanfic, CommentID: uuid.New()}, uuid.New(), "<p> </p><script>x()</script>")

	// then
	assert.ErrorIs(t, err, ErrEmptyBody)
}
