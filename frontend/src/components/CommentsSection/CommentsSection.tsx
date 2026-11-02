import { useEffect, useState } from "react";
import { Link, useLocation } from "react-router";
import type { CommentTarget } from "../../domain/comments";
import { authorName, formatDate } from "../../domain/works";
import { useCreateComment, useDeleteComment, useLikeComment, useUnlikeComment } from "../../hooks/mutations/works";
import { COMMENTS_PAGE_SIZE, useWorkComments } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import type { WorkComment } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { TextAreaField } from "../FormField/controls";
import styles from "./CommentsSection.module.css";

export type CommentsSectionProps = {
    target: CommentTarget;
    blocked: boolean;
};

type CommentFormProps = {
    target: CommentTarget;
    parentId: string | null;
    label: string;
    onDone?: () => void;
};

function CommentForm({ target, parentId, label, onDone }: CommentFormProps) {
    const [body, setBody] = useState("");
    const create = useCreateComment();

    return (
        <form
            className={styles.form}
            onSubmit={event => {
                event.preventDefault();
                create.mutate(
                    { target, body, parentId },
                    {
                        onSuccess: () => {
                            setBody("");
                            onDone?.();
                        },
                    },
                );
            }}
        >
            <TextAreaField
                label={label}
                rows={parentId === null ? 4 : 3}
                value={body}
                onChange={event => {
                    setBody(event.target.value);
                }}
            />
            {create.error !== null && (
                <Banner tone="danger">{errorMessage(create.error, "The comment could not be posted.")}</Banner>
            )}
            <div className={styles.formActions}>
                <Button type="submit" variant="primary" disabled={body.trim() === "" || create.isPending}>
                    {parentId === null ? "Post comment" : "Post reply"}
                </Button>
                {onDone && (
                    <Button variant="ghost" onClick={onDone}>
                        Cancel
                    </Button>
                )}
            </div>
        </form>
    );
}

type CommentItemProps = {
    target: CommentTarget;
    comment: WorkComment;
    canReply: boolean;
    viewerId: string | null;
};

function CommentItem({ target, comment, canReply, viewerId }: CommentItemProps) {
    const [replying, setReplying] = useState(false);
    const like = useLikeComment();
    const unlike = useUnlikeComment();
    const remove = useDeleteComment();
    const action = { target, commentId: comment.id };
    const own = viewerId === comment.author.id;

    return (
        <li id={`comment-${comment.id}`} className={styles.comment}>
            <p className={styles.meta}>
                <span className={styles.author} dir="auto">
                    {authorName(comment.author)}
                </span>
                {comment.is_author && <span className={styles.badge}>Author</span>}{" "}
                <time dateTime={comment.created_at}>{formatDate(comment.created_at)}</time>
                {comment.updated_at !== undefined && <span className={styles.edited}>edited</span>}
            </p>
            <p className={styles.body} dir="auto">
                {comment.body}
            </p>
            <div className={styles.actions}>
                {viewerId !== null && !own && (
                    <Button
                        size="small"
                        variant="ghost"
                        aria-pressed={comment.user_liked}
                        disabled={like.isPending || unlike.isPending}
                        onClick={() => {
                            if (comment.user_liked) {
                                unlike.mutate(action);
                                return;
                            }
                            like.mutate(action);
                        }}
                    >
                        {comment.user_liked ? "Liked" : "Like"} ({comment.like_count})
                    </Button>
                )}
                {canReply && (
                    <Button
                        size="small"
                        variant="ghost"
                        onClick={() => {
                            setReplying(!replying);
                        }}
                    >
                        Reply
                    </Button>
                )}
                {own && (
                    <Button
                        size="small"
                        variant="ghost"
                        disabled={remove.isPending}
                        onClick={() => {
                            remove.mutate(action);
                        }}
                    >
                        Delete
                    </Button>
                )}
            </div>
            {replying && (
                <CommentForm
                    target={target}
                    parentId={comment.id}
                    label={`Reply to ${authorName(comment.author)}`}
                    onDone={() => {
                        setReplying(false);
                    }}
                />
            )}
            {comment.replies !== undefined && comment.replies.length > 0 && (
                <ol className={styles.replies}>
                    {comment.replies.map(reply => (
                        <CommentItem
                            key={reply.id}
                            target={target}
                            comment={reply}
                            canReply={canReply}
                            viewerId={viewerId}
                        />
                    ))}
                </ol>
            )}
        </li>
    );
}

export function CommentsSection({ target, blocked }: CommentsSectionProps) {
    const { user } = useAuth();
    const [offset, setOffset] = useState(0);
    const { comments, loading, error } = useWorkComments(target, offset);
    const canComment = user !== null && !blocked;
    const total = comments?.total ?? 0;
    const { hash } = useLocation();

    useEffect(() => {
        if (comments === null || !hash.startsWith("#comment-")) {
            return;
        }

        document.getElementById(hash.slice(1))?.scrollIntoView({ block: "center" });
    }, [comments, hash]);

    return (
        <section aria-labelledby="comments-title" className={styles.section}>
            <h2 id="comments-title" className={styles.title}>
                {target.kind === "chapter" ? "Comments on this chapter" : "Comments"}{" "}
                {total > 0 && <span className={styles.count}>({total})</span>}
            </h2>
            {canComment && <CommentForm target={target} parentId={null} label="Add a comment" />}
            {user === null && (
                <p className={styles.note}>
                    <Link to="/login">Log in</Link> to leave a comment.
                </p>
            )}
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "The comments could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading comments…</p>}
            {comments !== null && comments.comments.length === 0 && (
                <p className={styles.note}>No comments yet. Tell the author what you thought.</p>
            )}
            {comments !== null && comments.comments.length > 0 && (
                <ol className={styles.list}>
                    {comments.comments.map(comment => (
                        <CommentItem
                            key={comment.id}
                            target={target}
                            comment={comment}
                            canReply={canComment}
                            viewerId={user?.id ?? null}
                        />
                    ))}
                </ol>
            )}
            {total > COMMENTS_PAGE_SIZE && (
                <div className={styles.pages}>
                    <Button
                        size="small"
                        disabled={offset === 0}
                        onClick={() => {
                            setOffset(Math.max(0, offset - COMMENTS_PAGE_SIZE));
                        }}
                    >
                        Newer threads
                    </Button>
                    <Button
                        size="small"
                        disabled={offset + COMMENTS_PAGE_SIZE >= total}
                        onClick={() => {
                            setOffset(offset + COMMENTS_PAGE_SIZE);
                        }}
                    >
                        More threads
                    </Button>
                </div>
            )}
        </section>
    );
}
