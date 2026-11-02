package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommentDAO_PagesRootCommentsAndBringsEveryReplyOfThem(t *testing.T) {
	// given three threads, the first with a nested reply chain
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Commented", nil)
	target := spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: story}
	reader := daotest.CreateUser(t, w.repos)

	first, err := w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, UserID: reader.ID, Body: "first"})
	require.NoError(t, err)
	reply, err := w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, ParentID: &first.ID, UserID: w.author, Body: "reply"})
	require.NoError(t, err)
	_, err = w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, ParentID: &reply.ID, UserID: reader.ID, Body: "nested"})
	require.NoError(t, err)
	_, err = w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, UserID: reader.ID, Body: "second"})
	require.NoError(t, err)
	_, err = w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, UserID: reader.ID, Body: "third"})
	require.NoError(t, err)

	// when
	rows, total, err := w.repos.Comment.GetComments(ctx, spec.CommentQuery{Target: target, Limit: 1})

	// then the page holds one thread, whole
	require.NoError(t, err)
	assert.Equal(t, 3, total)
	bodies := make([]string, 0, len(rows))
	for _, row := range rows {
		bodies = append(bodies, row.Body)
	}
	assert.Equal(t, []string{"first", "reply", "nested"}, bodies)
}

func TestCommentDAO_KeepsTheStorysCommentCount(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Commented", nil)
	target := spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: story}
	root, err := w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, UserID: w.author, Body: "root"})
	require.NoError(t, err)
	_, err = w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, ParentID: &root.ID, UserID: w.author, Body: "reply"})
	require.NoError(t, err)

	// when the root is deleted, its reply goes with it
	err = w.repos.Comment.DeleteComment(ctx, spec.CommentDeletion{CommentRef: spec.CommentRef{Kind: spec.CommentKindFanfic, CommentID: root.ID}, UserID: w.author})

	// then
	require.NoError(t, err)
	got, err := w.repos.Fanfic.GetByID(ctx, story)
	require.NoError(t, err)
	assert.Equal(t, 0, got.CommentCount)
}

func TestCommentDAO_GetTargetOwnerIsTheStorysAuthor(t *testing.T) {
	// given
	w := newStoryWorld(t)
	story := w.story(t, "Owned", nil)

	// when
	owner, err := w.repos.Comment.GetTargetOwnerID(context.Background(), spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: story})

	// then
	require.NoError(t, err)
	assert.Equal(t, w.author, owner)
}

func TestCommentDAO_RejectsAnUnknownKind(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)

	// when
	_, err := repos.Comment.GetTargetOwnerID(context.Background(), spec.CommentTarget{Kind: "post_comment", ID: uuid.New()})

	// then
	assert.Error(t, err)
}
