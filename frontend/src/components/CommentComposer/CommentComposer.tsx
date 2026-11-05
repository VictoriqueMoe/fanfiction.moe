import { useId, useRef, useState } from "react";
import { insertMention, mentionQuery } from "../../domain/commentBody";
import type { CommentTarget } from "../../domain/comments";
import { useCreateComment } from "../../hooks/mutations/works";
import { useQuickSearch } from "../../hooks/queries/search";
import { errorMessage } from "../../utils/errorMessage";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { TextAreaField } from "../FormField/controls";
import { GifPicker } from "../GifPicker/GifPicker";
import styles from "./CommentComposer.module.css";

export type CommentComposerProps = {
    target: CommentTarget;
    parentId: string | null;
    label: string;
    onDone?: () => void;
};

const MAX_ATTACHMENTS = 4;
const MENTION_SUGGESTIONS = 5;

export function CommentComposer({ target, parentId, label, onDone }: CommentComposerProps) {
    const [body, setBody] = useState("");
    const [caret, setCaret] = useState(0);
    const [files, setFiles] = useState<File[]>([]);
    const [picking, setPicking] = useState(false);
    const fileInput = useRef<HTMLInputElement>(null);
    const textArea = useRef<HTMLTextAreaElement>(null);
    const fileInputId = useId();
    const create = useCreateComment();
    const mention = mentionQuery(body, caret);
    const { results: people } = useQuickSearch(mention ?? "", "user", MENTION_SUGGESTIONS);
    const suggestions = mention === null ? [] : people;

    const placeCaret = (position: number) => {
        setCaret(position);
        requestAnimationFrame(() => {
            textArea.current?.focus();
            textArea.current?.setSelectionRange(position, position);
        });
    };

    return (
        <form
            className={styles.form}
            onSubmit={event => {
                event.preventDefault();
                create.mutate(
                    { target, body, parentId, files },
                    {
                        onSuccess: () => {
                            setBody("");
                            setFiles([]);
                            onDone?.();
                        },
                    },
                );
            }}
        >
            <TextAreaField
                ref={textArea}
                label={label}
                hint="Type @ and a name to mention someone."
                rows={parentId === null ? 4 : 3}
                value={body}
                onChange={event => {
                    setBody(event.target.value);
                    setCaret(event.target.selectionStart);
                }}
                onSelect={event => {
                    setCaret(event.currentTarget.selectionStart);
                }}
            />
            {suggestions.length > 0 && (
                <ul className={styles.suggestions} aria-label="People to mention">
                    {suggestions.map(person => (
                        <li key={person.id}>
                            <Button
                                size="small"
                                variant="ghost"
                                onClick={() => {
                                    const next = insertMention(body, caret, person.author.username);
                                    setBody(next.text);
                                    placeCaret(next.caret);
                                }}
                            >
                                <span dir="auto">{person.title}</span>
                                <span className={styles.handle}>@{person.author.username}</span>
                            </Button>
                        </li>
                    ))}
                </ul>
            )}
            {files.length > 0 && (
                <ul className={styles.files} aria-label="Pictures to attach">
                    {files.map(file => (
                        <li key={`${file.name}-${file.lastModified}`} className={styles.file}>
                            <span className={styles.fileName}>{file.name}</span>
                            <Button
                                size="small"
                                variant="ghost"
                                aria-label={`Remove ${file.name}`}
                                onClick={() => {
                                    setFiles(files.filter(other => other !== file));
                                }}
                            >
                                Remove
                            </Button>
                        </li>
                    ))}
                </ul>
            )}
            {create.error !== null && (
                <Banner tone="danger">{errorMessage(create.error, "The comment could not be posted.")}</Banner>
            )}
            <div className={styles.actions}>
                <Button type="submit" variant="primary" disabled={body.trim() === "" || create.isPending}>
                    {parentId === null ? "Post comment" : "Post reply"}
                </Button>
                <Button
                    variant="ghost"
                    onClick={() => {
                        setPicking(true);
                    }}
                >
                    Add a GIF
                </Button>
                <Button
                    variant="ghost"
                    aria-controls={fileInputId}
                    disabled={files.length >= MAX_ATTACHMENTS}
                    onClick={() => {
                        fileInput.current?.click();
                    }}
                >
                    Attach pictures
                </Button>
                <input
                    ref={fileInput}
                    id={fileInputId}
                    type="file"
                    accept="image/*,video/*"
                    multiple
                    hidden
                    onChange={event => {
                        const picked = [...(event.target.files ?? [])];
                        setFiles([...files, ...picked].slice(0, MAX_ATTACHMENTS));
                        event.target.value = "";
                    }}
                />
                {onDone && (
                    <Button variant="ghost" onClick={onDone}>
                        Cancel
                    </Button>
                )}
            </div>
            {picking && (
                <GifPicker
                    onPick={url => {
                        const spacer = body === "" || body.endsWith(" ") || body.endsWith("\n") ? "" : " ";
                        const next = `${body}${spacer}${url} `;
                        setBody(next);
                        setPicking(false);
                        placeCaret(next.length);
                    }}
                    onClose={() => {
                        setPicking(false);
                    }}
                />
            )}
        </form>
    );
}
