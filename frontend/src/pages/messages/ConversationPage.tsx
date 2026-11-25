import { Fragment, useEffect, useRef, useState } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { AuthorLink } from "../../components/AuthorLink/AuthorLink";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { CommentBody } from "../../components/CommentBody/CommentBody";
import { LetterComposer } from "../../components/LetterComposer/LetterComposer";
import { ReportButton } from "../../components/ReportButton/ReportButton";
import { SimpleTextEditor } from "../../components/SimpleTextEditor/SimpleTextEditor";
import { otherMember, seenByOther } from "../../domain/chat";
import { formatDate } from "../../domain/works";
import {
    useDeleteChatMessage,
    useEditChatMessage,
    useLeaveChatRoom,
    useSendChatMessage,
} from "../../hooks/mutations/chat";
import { useChatMessages, useChatRoom } from "../../hooks/queries/chat";
import { useAuth } from "../../hooks/useAuth";
import { useConversationView } from "../../hooks/useConversationView";
import { useFollowLatest } from "../../hooks/useFollowLatest";
import { usePageTitle } from "../../hooks/usePageTitle";
import type { ChatMessage } from "../../types/api";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import styles from "./Messages.module.css";

const TIME = new Intl.DateTimeFormat(undefined, { hour: "2-digit", minute: "2-digit" });

type LetterProps = {
    message: ChatMessage;
    mine: boolean;
    seen: boolean;
    onReply: () => void;
    roomId: string;
};

function Letter({ message, mine, seen, onReply, roomId }: LetterProps) {
    const [editing, setEditing] = useState(false);
    const [draft, setDraft] = useState(message.body);
    const edit = useEditChatMessage();
    const remove = useDeleteChatMessage(roomId);
    const failure = edit.error ?? remove.error;

    return (
        <li
            id={`message-${message.id}`}
            className={[styles.letter, mine ? styles.mine : styles.theirs, editing ? styles.editing : ""].join(" ")}
        >
            {message.reply_to !== undefined && (
                <a href={`#message-${message.reply_to.id}`} className={styles.quote} dir="auto">
                    {message.reply_to.sender_name}: {message.reply_to.body}
                </a>
            )}
            {editing ? (
                <form
                    className={styles.editForm}
                    onSubmit={event => {
                        event.preventDefault();
                        edit.mutate(
                            { messageId: message.id, body: draft.trim() },
                            {
                                onSuccess: () => {
                                    setEditing(false);
                                },
                            },
                        );
                    }}
                >
                    <SimpleTextEditor label="Edit the letter" labelHidden rows={3} value={draft} onChange={setDraft} />
                    <div className={styles.letterTools}>
                        <Button
                            type="submit"
                            size="small"
                            variant="primary"
                            disabled={draft.trim() === "" || edit.isPending}
                        >
                            Save
                        </Button>
                        <Button
                            size="small"
                            variant="ghost"
                            onClick={() => {
                                setEditing(false);
                                setDraft(message.body);
                            }}
                        >
                            Cancel
                        </Button>
                    </div>
                </form>
            ) : (
                <CommentBody body={message.body} media={message.media} />
            )}
            <div className={styles.letterFoot}>
                <time dateTime={message.created_at}>{TIME.format(new Date(message.created_at))}</time>
                {message.edited_at !== undefined && <span>edited</span>}
                {mine && seen && <span className={styles.seen}>seen</span>}
                <span className={styles.letterTools}>
                    <Button size="small" variant="ghost" onClick={onReply}>
                        Reply
                    </Button>
                    {mine && !editing && (
                        <>
                            <Button
                                size="small"
                                variant="ghost"
                                onClick={() => {
                                    setEditing(true);
                                }}
                            >
                                Edit
                            </Button>
                            <Button
                                size="small"
                                variant="ghost"
                                disabled={remove.isPending}
                                onClick={() => {
                                    remove.mutate(message.id);
                                }}
                            >
                                Delete
                            </Button>
                        </>
                    )}
                    {!mine && <ReportButton target={{ type: "chat_message", id: message.id }} what="letter" />}
                </span>
            </div>
            {failure !== null && <Banner tone="danger">{errorMessage(failure, "That did not work.")}</Banner>}
        </li>
    );
}

function dayOf(iso: string): string {
    return iso.slice(0, 10);
}

export function ConversationPage() {
    const { roomId = "" } = useParams();
    const { user } = useAuth();
    const navigate = useNavigate();
    const { room, error: roomError } = useChatRoom(roomId);
    const { messages, loading, error, hasOlder, loadingOlder, loadOlder } = useChatMessages(
        room === null ? "" : roomId,
    );
    const send = useSendChatMessage();
    const leave = useLeaveChatRoom();
    const [replyTo, setReplyTo] = useState<ChatMessage | null>(null);
    const latest = messages.at(-1);
    const scroller = useFollowLatest<HTMLDivElement>(roomId, latest?.id);
    const sheet = useRef<HTMLElement>(null);
    const other = room === null || user === null ? null : otherMember(room, user.id);
    const name = other === null ? "A member who left" : other.display_name || other.username;
    usePageTitle(room === null ? "Letters" : `Letters with ${name}`);

    useConversationView(room === null ? "" : roomId, latest?.id, room?.unread ?? false);

    useEffect(() => {
        sheet.current?.scrollIntoView({ block: "nearest" });
    }, []);

    if (errorStatus(roomError) === 404 || errorStatus(roomError) === 400) {
        return (
            <p className={styles.pick}>
                This letter is not in your pigeonholes. <Link to="/messages">Back to your letters</Link>
            </p>
        );
    }

    if (room === null || user === null) {
        return (
            <section ref={sheet} className={`${styles.sheet} ${styles.conversation}`}>
                {roomError === null ? (
                    <p role="status">Loading…</p>
                ) : (
                    <Banner tone="danger">{errorMessage(roomError, "The letter could not be loaded.")}</Banner>
                )}
            </section>
        );
    }

    const lastMine = [...messages].reverse().find(message => message.sender.id === user.id);

    return (
        <section ref={sheet} aria-labelledby="thread-title" className={`${styles.sheet} ${styles.conversation}`}>
            <header className={styles.threadHead}>
                <Link to="/messages" className={styles.back}>
                    ← Letters
                </Link>
                <h2 id="thread-title" className={styles.threadTitle} dir="auto">
                    {other === null ? name : <AuthorLink author={other} />}
                </h2>
                <Button
                    size="small"
                    variant="ghost"
                    disabled={leave.isPending}
                    onClick={() => {
                        leave.mutate(roomId, {
                            onSuccess: () => {
                                navigate("/messages");
                            },
                        });
                    }}
                >
                    Remove from my letters
                </Button>
            </header>
            {error !== null && <Banner tone="danger">{errorMessage(error, "The letters could not be loaded.")}</Banner>}
            <div ref={scroller} className={styles.scroller}>
                {loading && <p role="status">Loading…</p>}
                {hasOlder && (
                    <div className={styles.older}>
                        <Button
                            size="small"
                            disabled={loadingOlder}
                            onClick={() => {
                                loadOlder().catch(() => undefined);
                            }}
                        >
                            Earlier letters
                        </Button>
                    </div>
                )}
                <ol className={styles.letters} aria-live="polite">
                    {messages.map((message, index) => {
                        const previous = messages[index - 1];
                        const newDay =
                            previous === undefined || dayOf(previous.created_at) !== dayOf(message.created_at);

                        return (
                            <Fragment key={message.id}>
                                {newDay && (
                                    <li className={styles.day} aria-hidden="true">
                                        {formatDate(message.created_at)}
                                    </li>
                                )}
                                <Letter
                                    message={message}
                                    mine={message.sender.id === user.id}
                                    seen={message.id === lastMine?.id && seenByOther(room, message)}
                                    roomId={roomId}
                                    onReply={() => {
                                        setReplyTo(message);
                                    }}
                                />
                            </Fragment>
                        );
                    })}
                </ol>
                {!loading && messages.length === 0 && <p className={styles.pick}>No letters here yet.</p>}
            </div>
            <div className={styles.composer}>
                <LetterComposer
                    label={`Write to ${name}`}
                    replyTo={replyTo}
                    onCancelReply={() => {
                        setReplyTo(null);
                    }}
                    onSend={draft =>
                        send.mutateAsync({
                            roomId,
                            body: draft.body,
                            files: draft.files,
                            replyToId: draft.replyToId,
                            clientNonce: crypto.randomUUID(),
                        })
                    }
                />
            </div>
        </section>
    );
}
