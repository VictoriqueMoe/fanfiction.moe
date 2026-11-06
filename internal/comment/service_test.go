package comment

import (
	"context"
	"testing"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreate_RefusesAReplyToACommentInAnotherThread(t *testing.T) {
	tests := []struct {
		name      string
		parentErr error
		parentOn  uuid.UUID
	}{
		{name: "the parent belongs to another story", parentOn: uuid.New()},
		{name: "the parent does not exist", parentErr: daoerr.ErrNotFound},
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
			repo.EXPECT().GetCommentTarget(mock.Anything, spec.CommentRef{Kind: target.Kind, CommentID: parent}).
				Return(spec.CommentTarget{Kind: target.Kind, ID: tt.parentOn}, tt.parentErr)

			blocks := block.NewMockService(t)
			blocks.EXPECT().IsBlockedEither(mock.Anything, actor, owner).Return(false, nil)

			svc := NewService(repo, nil, nil, blocks, nil, nil, nil, nil, nil, contentfilter.New())

			// when
			_, err := svc.Create(context.Background(), target, actor, dto.CreateCommentRequest{Body: "Hello", ParentID: &parent}, nil)

			// then nothing is stored, which the strict repository mock enforces
			assert.ErrorIs(t, err, ErrParentElsewhere)
		})
	}
}
