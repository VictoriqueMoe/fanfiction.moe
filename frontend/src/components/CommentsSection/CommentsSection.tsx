import { useEffect, useRef, useState } from "react";
import { Link, useLocation } from "react-router";
import { COMMENT_REPORT_TYPES, type CommentTarget, commentHeading } from "../../domain/comments";
import { authorName, counted, formatDate } from "../../domain/works";
import { useDeleteComment, useEditComment, useLikeComment, useUnlikeComment } from "../../hooks/mutations/works";
import { COMMENTS_PAGE_SIZE, useCommentLikers, useWorkComments } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import { type PagedList, usePagedList } from "../../hooks/usePagedList";
import type { UserResponse, WorkComment } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { AuthorLink } from "../AuthorLink/AuthorLink";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { CommentBody } from "../CommentBody/CommentBody";
import { ConfirmDialog } from "../ConfirmDialog/ConfirmDialog";
import { Modal } from "../Modal/Modal";
import { PaginatedTable } from "../PaginatedTable/PaginatedTable";
import { ReadLimitNotice } from "../ReadLimitNotice/ReadLimitNotice";
import { ReportButton } from "../ReportButton/ReportButton";
import { SimpleTextEditor } from "../SimpleTextEditor/SimpleTextEditor";
import { CommentComposer } from "../CommentComposer/CommentComposer";
import styles from "./CommentsSection.module.css";

export type CommentsSectionProps = {
    target: CommentTarget;
    blocked: boolean;
};

const ANONYMOUS_COMMENTER = "Anonymous (Author)";

type CommentItemProps = {
    target: CommentTarget;
    comment: WorkComment;
    canReply: boolean;
    canModerate: boolean;
    canEditAny: boolean;
    viewer: UserResponse | null;
};

type CommentLikersProps = {
    target: CommentTarget;
    comment: WorkComment;
};

type LikerListProps = CommentLikersProps & {
    table: PagedList;
};

function LikerList({ target, comment, table }: LikerListProps) {
    const { list, error } = useCommentLikers(target, comment.id, table.query, true);

    if (error !== null) {
        return (
            <ReadLimitNotice error={error}>
                <Banner tone="danger">{errorMessage(error, "Who liked this comment could not be loaded.")}</Banner>
            </ReadLimitNotice>
        );
    }

    if (list === null) {
        return <p role="status">Loading who liked this comment…</p>;
    }

    return (
        <PaginatedTable
            label="People who liked this comment"
            table={table}
            total={list.total}
            empty="No one you can see has liked this comment."
        >
            <ul className={styles.likers}>
                {list.likers.map(liker => (
                    <li key={liker.id}>
                        <AuthorLink author={liker} />
                    </li>
                ))}
            </ul>
        </PaginatedTable>
    );
}

function CommentLikers({ target, comment }: CommentLikersProps) {
    const [open, setOpen] = useState(false);
    const table = usePagedList("likes-");

    if (comment.like_count === 0) {
        return null;
    }

    return (
        <>
            <Button
                size="small"
                variant="ghost"
                aria-haspopup="dialog"
                onClick={() => {
                    table.setSearch("");
                    setOpen(true);
                }}
            >
                {counted(comment.like_count, "like", "likes")}
            </Button>
            <Modal
                isOpen={open}
                onClose={() => {
                    setOpen(false);
                    table.setSearch("");
                }}
                title="Liked by"
            >
                {open && <LikerList target={target} comment={comment} table={table} />}
            </Modal>
        </>
    );
}

function CommentItem({ target, comment, canReply, canModerate, canEditAny, viewer }: CommentItemProps) {
    const [replying, setReplying] = useState(false);
    const [editing, setEditing] = useState(false);
    const [draft, setDraft] = useState(comment.body);
    const [removing, setRemoving] = useState(false);
    const like = useLikeComment();
    const unlike = useUnlikeComment();
    const remove = useDeleteComment();
    const edit = useEditComment();
    const action = { target, commentId: comment.id };
    const own = viewer !== null && comment.author !== undefined && viewer.id === comment.author.id;

    return (
        <li id={`comment-${comment.id}`} className={styles.comment}>
            <p className={styles.meta}>
                <span className={styles.author}>
                    {comment.author === undefined ? ANONYMOUS_COMMENTER : <AuthorLink author={comment.author} />}
                </span>
                {comment.is_author && comment.author !== undefined && <span className={styles.badge}>Author</span>}{" "}
                <time dateTime={comment.created_at}>{formatDate(comment.created_at)}</time>
                {comment.updated_at !== undefined && <span className={styles.edited}>edited</span>}
            </p>
            {editing ? (
                <form
                    className={styles.editForm}
                    onSubmit={event => {
                        event.preventDefault();
                        edit.mutate(
                            { ...action, body: draft.trim() },
                            {
                                onSuccess: () => {
                                    setEditing(false);
                                },
                            },
                        );
                    }}
                >
                    <SimpleTextEditor label="Edit the comment" labelHidden rows={3} value={draft} onChange={setDraft} />
                    {edit.error !== null && (
                        <Banner tone="danger">{errorMessage(edit.error, "The comment could not be saved.")}</Banner>
                    )}
                    <div className={styles.actions}>
                        <Button
                            type="submit"
                            size="small"
                            variant="primary"
                            disabled={edit.isPending || (draft.trim() === "" && comment.media.length === 0)}
                        >
                            Save
                        </Button>
                        <Button
                            size="small"
                            variant="ghost"
                            onClick={() => {
                                setEditing(false);
                                setDraft(comment.body);
                            }}
                        >
                            Cancel
                        </Button>
                    </div>
                </form>
            ) : (
                <CommentBody body={comment.body} media={comment.media} />
            )}
            <div className={styles.actions}>
                {viewer !== null && (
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
                        {comment.user_liked ? "Liked" : "Like"}
                    </Button>
                )}
                <CommentLikers target={target} comment={comment} />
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
                {(own || canEditAny) && !editing && (
                    <Button
                        size="small"
                        variant="ghost"
                        onClick={() => {
                            setDraft(comment.body);
                            setEditing(true);
                        }}
                    >
                        Edit
                    </Button>
                )}
                {(own || canModerate) && (
                    <Button
                        size="small"
                        variant="ghost"
                        disabled={remove.isPending}
                        aria-haspopup="dialog"
                        onClick={() => {
                            setRemoving(true);
                        }}
                    >
                        {own ? "Delete" : "Remove"}
                    </Button>
                )}
                {viewer !== null && !own && (
                    <ReportButton target={{ type: COMMENT_REPORT_TYPES[target.kind], id: comment.id }} what="comment" />
                )}
            </div>
            {replying && (
                <CommentComposer
                    target={target}
                    parentId={comment.id}
                    label={`Reply to ${comment.author === undefined ? "the writer" : authorName(comment.author)}`}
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
                            canModerate={canModerate}
                            canEditAny={canEditAny}
                            viewer={viewer}
                        />
                    ))}
                </ol>
            )}
            <ConfirmDialog
                isOpen={removing}
                title={own ? "Delete this comment?" : "Remove this comment?"}
                confirm={own ? "Delete it" : "Remove it"}
                keep="Keep it"
                pending={remove.isPending}
                error={remove.error}
                fallback={own ? "The comment could not be deleted." : "The comment could not be removed."}
                onConfirm={() => {
                    remove.mutate(action);
                }}
                onClose={() => {
                    setRemoving(false);
                    remove.reset();
                }}
            >
                <p>
                    {comment.replies === undefined || comment.replies.length === 0
                        ? "The comment is removed for good."
                        : "The comment and every reply to it are removed for good."}
                </p>
            </ConfirmDialog>
        </li>
    );
}

export function CommentsSection({ target, blocked }: CommentsSectionProps) {
    const { user, permissions } = useAuth();
    const [offset, setOffset] = useState(0);
    const { comments, loading, error } = useWorkComments(target, offset);
    const canComment = user !== null && !blocked;
    const total = comments?.total ?? 0;
    const { hash } = useLocation();
    const scrolledTo = useRef("");

    useEffect(() => {
        if (comments === null || !hash.startsWith("#comment-") || scrolledTo.current === hash) {
            return;
        }

        const linked = document.getElementById(hash.slice(1));
        if (linked === null) {
            return;
        }

        linked.scrollIntoView({ block: "center" });
        scrolledTo.current = hash;
    }, [comments, hash]);

    return (
        <section aria-labelledby="comments-title" className={styles.section}>
            <h2 id="comments-title" className={styles.title}>
                {commentHeading(target)} {total > 0 && <span className={styles.count}>({total})</span>}
            </h2>
            {canComment && <CommentComposer target={target} parentId={null} label="Add a comment" />}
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
                            canModerate={permissions.includes("delete_any_comment")}
                            canEditAny={permissions.includes("edit_any_comment")}
                            viewer={user}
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
