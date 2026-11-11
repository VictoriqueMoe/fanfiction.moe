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

func TestThread_ShowsWhoLikedEachCommentWithoutBlockedUsers(t *testing.T) {
	// given
	viewer := uuid.New()
	blocked := uuid.New()
	target := spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: uuid.New()}
	comment := model.Comment{ID: uuid.New(), Author: model.UserSummary{ID: uuid.New()}, LikeCount: 2}
	ange := model.UserSummary{ID: uuid.New(), Username: "ange", DisplayName: "Ange"}

	blocks := block.NewMockService(t)
	blocks.EXPECT().GetBlockedIDs(mock.Anything, viewer).Return([]uuid.UUID{blocked}, nil)

	repo := repository.NewMockCommentRepository(t)
	repo.EXPECT().GetTargetOwnerID(mock.Anything, target).Return(uuid.Nil, nil)
	repo.EXPECT().GetComments(mock.Anything, mock.Anything).Return([]model.Comment{comment}, 1, nil)
	repo.EXPECT().GetCommentMediaBatch(mock.Anything, mock.Anything).Return(nil, nil)
	repo.EXPECT().GetCommentLikedByBatch(mock.Anything, spec.CommentLikedByBatch{
		Kind:           target.Kind,
		CommentIDs:     []uuid.UUID{comment.ID},
		ExcludeUserIDs: []uuid.UUID{blocked},
	}).Return(map[uuid.UUID][]model.UserSummary{comment.ID: {ange}}, nil)

	svc := NewService(repo, nil, nil, blocks, nil, nil, nil, nil, contentfilter.New())

	// when
	thread, err := svc.Thread(context.Background(), target, viewer, bounds.NewPage(20, 0))

	// then
	require.NoError(t, err)
	require.Len(t, thread.Comments, 1)
	assert.Equal(t, 2, thread.Comments[0].LikeCount)
	assert.Equal(t, []dto.UserResponse{{ID: ange.ID, Username: "ange", DisplayName: "Ange"}}, thread.Comments[0].LikedBy)
}
