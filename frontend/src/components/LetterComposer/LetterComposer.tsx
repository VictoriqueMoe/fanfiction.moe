import { useId, useRef, useState } from "react";
import type { ChatMessage } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { TextAreaField } from "../FormField/controls";
import { GifPicker } from "../GifPicker/GifPicker";
import styles from "./LetterComposer.module.css";

const MAX_ATTACHMENTS = 4;

export type LetterDraft = {
    body: string;
    files: readonly File[];
    replyToId: string | null;
};

export type LetterComposerProps = {
    label: string;
    replyTo: ChatMessage | null;
    onCancelReply: () => void;
    onSend: (draft: LetterDraft) => Promise<unknown>;
};

export function LetterComposer({ label, replyTo, onCancelReply, onSend }: LetterComposerProps) {
    const [body, setBody] = useState("");
    const [files, setFiles] = useState<File[]>([]);
    const [picking, setPicking] = useState(false);
    const [sending, setSending] = useState(false);
    const [failure, setFailure] = useState<unknown>(null);
    const fileInput = useRef<HTMLInputElement>(null);
    const fileInputId = useId();
    const empty = body.trim() === "" && files.length === 0;

    const send = () => {
        if (empty || sending) {
            return;
        }

        setSending(true);
        setFailure(null);
        onSend({ body: body.trim(), files, replyToId: replyTo?.id ?? null })
            .then(() => {
                setBody("");
                setFiles([]);
                onCancelReply();
            })
            .catch((error: unknown) => {
                setFailure(error);
            })
            .finally(() => {
                setSending(false);
            });
    };

    return (
        <form
            className={styles.form}
            onSubmit={event => {
                event.preventDefault();
                send();
            }}
        >
            {replyTo !== null && (
                <div className={styles.replying}>
                    <span className={styles.replyingText} dir="auto">
                        Replying to {replyTo.sender.display_name || replyTo.sender.username}: {replyTo.body}
                    </span>
                    <Button size="small" variant="ghost" onClick={onCancelReply}>
                        Cancel reply
                    </Button>
                </div>
            )}
            <TextAreaField
                label={label}
                labelHidden
                placeholder="Write your letter…"
                rows={3}
                value={body}
                onChange={event => {
                    setBody(event.target.value);
                }}
                onKeyDown={event => {
                    if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
                        event.preventDefault();
                        send();
                    }
                }}
            />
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
            {failure !== null && (
                <Banner tone="danger">{errorMessage(failure, "The letter could not be sent.")}</Banner>
            )}
            <div className={styles.actions}>
                <Button type="submit" variant="primary" disabled={empty || sending}>
                    Send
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
                <span className={styles.hint}>Ctrl and Enter sends</span>
            </div>
            {picking && (
                <GifPicker
                    onPick={url => {
                        const spacer = body === "" || body.endsWith(" ") || body.endsWith("\n") ? "" : " ";
                        setBody(`${body}${spacer}${url} `);
                        setPicking(false);
                    }}
                    onClose={() => {
                        setPicking(false);
                    }}
                />
            )}
        </form>
    );
}
