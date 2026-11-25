package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/model"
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

	// when the first page holds one liker
	firstPage, total, err := w.repos.Comment.ListCommentLikers(ctx, spec.CommentLikerPage{
		Kind:           spec.CommentKindFanfic,
		CommentID:      liked.ID,
		ExcludeUserIDs: []uuid.UUID{blocked.ID},
		Limit:          1,
	})
	require.NoError(t, err)
	secondPage, _, err := w.repos.Comment.ListCommentLikers(ctx, spec.CommentLikerPage{
		Kind:           spec.CommentKindFanfic,
		CommentID:      liked.ID,
		ExcludeUserIDs: []uuid.UUID{blocked.ID},
		Limit:          1,
		Offset:         1,
	})
	require.NoError(t, err)
	nobody, nobodyTotal, err := w.repos.Comment.ListCommentLikers(ctx, spec.CommentLikerPage{Kind: spec.CommentKindFanfic, CommentID: unliked.ID, Limit: 10})

	// then
	require.NoError(t, err)
	require.Len(t, firstPage, 1)
	require.Len(t, secondPage, 1)
	assert.Equal(t, []string{"Ange", "Battler"}, []string{firstPage[0].DisplayName, secondPage[0].DisplayName})
	assert.Equal(t, 2, total)
	assert.Empty(t, nobody)
	assert.Zero(t, nobodyTotal)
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

func (w storyWorld) commentCountsAgreeWithARecount(t *testing.T) {
	t.Helper()

	var wrongThreads, wrongStories, wrongChapters int
	err := w.repos.DB().QueryRowContext(context.Background(), `
		WITH recount AS (
		    SELECT 'fanfic_comments' AS thread, fanfic_id AS target_id,
		           COUNT(*) FILTER (WHERE parent_id IS NULL)::int AS roots, COUNT(*)::int AS comments
		    FROM fanfic_comments GROUP BY fanfic_id
		    UNION ALL
		    SELECT 'fanfic_chapter_comments', chapter_id, COUNT(*) FILTER (WHERE parent_id IS NULL)::int, COUNT(*)::int
		    FROM fanfic_chapter_comments GROUP BY chapter_id
		)
		SELECT
		    (SELECT COUNT(*) FROM recount r FULL JOIN comment_thread_counts c USING (thread, target_id)
		     WHERE r.roots IS DISTINCT FROM c.root_count OR r.comments IS DISTINCT FROM c.comment_count),
		    (SELECT COUNT(*) FROM fanfics f
		     WHERE f.comment_count <> (SELECT COUNT(*) FROM fanfic_comments c WHERE c.fanfic_id = f.id)
		                              + (SELECT COUNT(*) FROM fanfic_chapter_comments c WHERE c.fanfic_id = f.id)),
		    (SELECT COUNT(*) FROM fanfic_chapters ch
		     WHERE ch.comment_count <> (SELECT COUNT(*) FROM fanfic_chapter_comments c WHERE c.chapter_id = ch.id))`).Scan(&wrongThreads, &wrongStories, &wrongChapters)
	require.NoError(t, err)
	assert.Zero(t, wrongThreads, "stored comment thread counts differ from a recount")
	assert.Zero(t, wrongStories, "stored story comment counts differ from a recount")
	assert.Zero(t, wrongChapters, "stored chapter comment counts differ from a recount")
}

func TestCommentDAO_TheThreadTotalFollowsEveryChangeAndLeavesOutBlockedPeople(t *testing.T) {
	// given two threads on the story, one by a reader the viewer blocked, and a thread with a reply on a chapter
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Commented", nil)
	chapter := chapterOf(t, w, story, 1)
	target := spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: story}
	blocked := daotest.CreateUser(t, w.repos)
	kept, err := w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, UserID: w.author, Body: "kept"})
	require.NoError(t, err)
	_, err = w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, ParentID: &kept.ID, UserID: blocked.ID, Body: "reply"})
	require.NoError(t, err)
	_, err = w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: target, UserID: blocked.ID, Body: "blocked"})
	require.NoError(t, err)
	onChapter, err := w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapter}, UserID: w.author, Body: "chapter"})
	require.NoError(t, err)
	_, err = w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapter}, ParentID: &onChapter.ID, UserID: w.author, Body: "chapter reply"})
	require.NoError(t, err)

	// when
	_, everyone, everyoneErr := w.repos.Comment.GetComments(ctx, spec.CommentQuery{Target: target, Limit: 10})
	_, notBlocked, blockedErr := w.repos.Comment.GetComments(ctx, spec.CommentQuery{Target: target, Limit: 10, ExcludeUserIDs: []uuid.UUID{blocked.ID}})

	// then
	require.NoError(t, everyoneErr)
	require.NoError(t, blockedErr)
	assert.Equal(t, 2, everyone)
	assert.Equal(t, 1, notBlocked)
	w.commentCountsAgreeWithARecount(t)

	err = w.repos.Comment.DeleteComment(ctx, spec.CommentDeletion{Kind: spec.CommentKindFanfic, CommentID: kept.ID, UserID: w.author})
	require.NoError(t, err)
	w.commentCountsAgreeWithARecount(t)

	_, err = w.repos.Fanfic.DeleteChapterWithCount(ctx, chapter)
	require.NoError(t, err)
	w.commentCountsAgreeWithARecount(t)

	w.exec(t, `DELETE FROM users WHERE id = $1`, blocked.ID)
	w.commentCountsAgreeWithARecount(t)

	_, total, err := w.repos.Comment.GetComments(ctx, spec.CommentQuery{Target: target, Limit: 10})
	require.NoError(t, err)
	assert.Zero(t, total)
}

func TestCommentDAO_GetTargetOwnerIsTheStorysAuthor(t *testing.T) {
	// given
	w := newStoryWorld(t)
	story := w.story(t, "Owned", nil)

	// when
	owner, err := w.repos.Comment.GetTargetOwner(context.Background(), spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: story})

	// then
	require.NoError(t, err)
	assert.Equal(t, model.CommentOwner{ID: w.author}, owner)
}

func TestCommentDAO_TheOwnerOfAnAnonymousStoryAndItsChaptersIsMarkedAnonymous(t *testing.T) {
	// given
	w := newStoryWorld(t)
	story := w.story(t, "Unsigned", func(s *spec.NewFanfic) { s.Anonymous = true })
	chapter := chapterOf(t, w, story, 1)

	// when
	ofStory, err := w.repos.Comment.GetTargetOwner(context.Background(), spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: story})
	require.NoError(t, err)
	ofChapter, err := w.repos.Comment.GetTargetOwner(context.Background(), spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapter})
	require.NoError(t, err)

	// then
	assert.Equal(t, model.CommentOwner{ID: w.author, Anonymous: true}, ofStory)
	assert.Equal(t, model.CommentOwner{ID: w.author, Anonymous: true}, ofChapter)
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
	owner, err := w.repos.Comment.GetTargetOwner(context.Background(), spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapter})

	// then
	require.NoError(t, err)
	assert.Equal(t, model.CommentOwner{ID: w.author}, owner)
}

func TestCommentDAO_RejectsAnUnknownKind(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)

	// when
	_, err := repos.Comment.GetTargetOwner(context.Background(), spec.CommentTarget{Kind: "post_comment", ID: uuid.New()})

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
