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
	// given three threads, the newest with a nested reply chain
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Commented", nil)
	target := spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: story}
	reader := daotest.CreateUser(t, w.repos)

	_, err := w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, UserID: reader.ID, Body: "first"})
	require.NoError(t, err)
	_, err = w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, UserID: reader.ID, Body: "second"})
	require.NoError(t, err)
	third, err := w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, UserID: reader.ID, Body: "third"})
	require.NoError(t, err)
	reply, err := w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, ParentID: &third.ID, UserID: w.author, Body: "reply"})
	require.NoError(t, err)
	_, err = w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, ParentID: &reply.ID, UserID: reader.ID, Body: "nested"})
	require.NoError(t, err)

	// when
	rows, total, err := w.repos.Comment.GetComments(ctx, spec.CommentQuery{Target: target, Limit: 1})

	// then the page holds the newest thread, whole, newest first
	require.NoError(t, err)
	assert.Equal(t, 3, total)
	bodies := make([]string, 0, len(rows))
	for _, row := range rows {
		bodies = append(bodies, row.Body)
	}
	assert.Equal(t, []string{"third", "nested", "reply"}, bodies)
}

func TestCommentDAO_ListsWhoLikedEachCommentLeavingOutExcludedUsers(t *testing.T) {
	// given the author likes their own comment and two readers like it too, one of them excluded
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Commented", nil)
	target := spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: story}
	ange := daotest.CreateUser(t, w.repos, daotest.WithDisplayName("Ange"))
	battler := daotest.CreateUser(t, w.repos, daotest.WithDisplayName("Battler"))
	blocked := daotest.CreateUser(t, w.repos, daotest.WithDisplayName("Blocked"))

	liked, err := w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, UserID: battler.ID, Body: "liked"})
	require.NoError(t, err)
	unliked, err := w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, UserID: battler.ID, Body: "unliked"})
	require.NoError(t, err)

	for _, user := range []uuid.UUID{battler.ID, ange.ID, blocked.ID} {
		err := w.repos.Comment.LikeComment(ctx, spec.CommentLike{CommentRef: spec.CommentRef{Kind: spec.CommentKindFanfic, CommentID: liked.ID}, UserID: user})
		require.NoError(t, err)
	}

	// when
	likers, err := w.repos.Comment.GetCommentLikedByBatch(ctx, spec.CommentLikedByBatch{
		Kind:           spec.CommentKindFanfic,
		CommentIDs:     []uuid.UUID{liked.ID, unliked.ID},
		ExcludeUserIDs: []uuid.UUID{blocked.ID},
	})

	// then
	require.NoError(t, err)
	names := make([]string, 0, len(likers[liked.ID]))
	for _, liker := range likers[liked.ID] {
		names = append(names, liker.DisplayName)
	}
	assert.Equal(t, []string{"Ange", "Battler"}, names)
	assert.Empty(t, likers[unliked.ID])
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
	err = w.repos.Comment.DeleteComment(ctx, spec.CommentDeletion{Kind: spec.CommentKindFanfic, CommentID: root.ID, UserID: w.author})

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

func chapterOf(t *testing.T, w storyWorld, story uuid.UUID, number int) uuid.UUID {
	t.Helper()

	id, err := w.repos.Fanfic.CreateChapterWithCount(context.Background(), spec.NewChapter{FanficID: story, ChapterNum: number, Title: "Chapter", Body: "<p>Words</p>", WordCount: 1})
	require.NoError(t, err)

	return id
}

func TestCommentDAO_KeepsAChaptersCommentsApartFromTheStorys(t *testing.T) {
	// given a comment on the story and one on its chapter
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Commented", nil)
	chapter := chapterOf(t, w, story, 1)
	_, err := w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: story}, UserID: w.author, Body: "on the story"})
	require.NoError(t, err)
	_, err = w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapter}, UserID: w.author, Body: "on the chapter"})
	require.NoError(t, err)

	// when
	storyRows, _, storyErr := w.repos.Comment.GetComments(ctx, spec.CommentQuery{Target: spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: story}, Limit: 10})
	chapterRows, _, chapterErr := w.repos.Comment.GetComments(ctx, spec.CommentQuery{Target: spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapter}, Limit: 10})

	// then
	require.NoError(t, storyErr)
	require.NoError(t, chapterErr)
	require.Len(t, storyRows, 1)
	require.Len(t, chapterRows, 1)
	assert.Equal(t, "on the story", storyRows[0].Body)
	assert.Equal(t, "on the chapter", chapterRows[0].Body)
}

func TestCommentDAO_CountsChapterCommentsOnTheChapterAndInTheStorysTotal(t *testing.T) {
	// given a chapter with a comment and a reply, and a second chapter with none
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Commented", nil)
	commented := chapterOf(t, w, story, 1)
	quiet := chapterOf(t, w, story, 2)
	target := spec.CommentTarget{Kind: spec.CommentKindChapter, ID: commented}
	root, err := w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, UserID: w.author, Body: "root"})
	require.NoError(t, err)
	_, err = w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, ParentID: &root.ID, UserID: w.author, Body: "reply"})
	require.NoError(t, err)

	// when
	before, err := w.repos.Fanfic.GetByID(ctx, story)
	require.NoError(t, err)
	_, err = w.repos.Fanfic.DeleteChapterWithCount(ctx, commented)
	require.NoError(t, err)
	after, err := w.repos.Fanfic.GetByID(ctx, story)
	require.NoError(t, err)

	// then
	counts := map[uuid.UUID]int{}
	for _, chapter := range before.Chapters {
		counts[chapter.ID] = chapter.CommentCount
	}
	assert.Equal(t, 2, counts[commented])
	assert.Equal(t, 0, counts[quiet])
	assert.Equal(t, 2, before.CommentCount)
	assert.Equal(t, 0, after.CommentCount)
}

func TestCommentDAO_AChaptersOwnerIsTheStorysAuthor(t *testing.T) {
	// given
	w := newStoryWorld(t)
	story := w.story(t, "Owned", nil)
	chapter := chapterOf(t, w, story, 1)

	// when
	owner, err := w.repos.Comment.GetTargetOwnerID(context.Background(), spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapter})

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

func TestCommentDAO_TakesCommentsOnACanonCharacterWithNoOwner(t *testing.T) {
	// given a canon character, which has no owner to notify
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos).ID
	target := spec.CommentTarget{Kind: spec.CommentKindCharacter, ID: w.kazuya}

	// when
	_, err := w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, UserID: reader, Body: "Best boy"})
	rows, total, listErr := w.repos.Comment.GetComments(ctx, spec.CommentQuery{Target: target, Limit: 10})

	// then
	require.NoError(t, err)
	require.NoError(t, listErr)
	assert.Equal(t, 1, total)
	require.Len(t, rows, 1)
}
