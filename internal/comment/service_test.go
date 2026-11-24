package comment

import (
	"context"
	"testing"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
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
			repo.EXPECT().GetTargetOwnerID(mock.Anything, target).Return(owner, nil)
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
	repo.EXPECT().GetTargetOwnerID(mock.Anything, target).Return(uuid.Nil, nil)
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
