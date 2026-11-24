import { useId, useRef, useState } from "react";
import { fittingPictures, PICTURE_TYPES } from "../../domain/attachments";
import { simpleTextWords } from "../../domain/simpleText";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import type { ChatMessage } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { AttachmentStrip } from "../AttachmentStrip/AttachmentStrip";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { GifPicker } from "../GifPicker/GifPicker";
import { SimpleTextEditor, type SimpleTextEditorHandle } from "../SimpleTextEditor/SimpleTextEditor";
import styles from "./LetterComposer.module.css";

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
    const { max_attachments: maxAttachments, max_image_size: maxImageSize } = useSiteInfo();
    const [body, setBody] = useState("");
    const [files, setFiles] = useState<File[]>([]);
    const [refusal, setRefusal] = useState<string | null>(null);
    const [picking, setPicking] = useState(false);
    const [sending, setSending] = useState(false);
    const [failure, setFailure] = useState<unknown>(null);
    const fileInput = useRef<HTMLInputElement>(null);
    const editor = useRef<SimpleTextEditorHandle>(null);
    const fileInputId = useId();
    const empty = body.trim() === "" && files.length === 0;

    const attach = (picked: File[]) => {
        const { fitting, refusal: problem } = fittingPictures(picked, maxImageSize);
        setRefusal(problem);
        setFiles([...files, ...fitting].slice(0, maxAttachments));
    };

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
                        Replying to {replyTo.sender.display_name || replyTo.sender.username}:{" "}
                        {simpleTextWords(replyTo.body)}
                    </span>
                    <Button size="small" variant="ghost" onClick={onCancelReply}>
                        Cancel reply
                    </Button>
                </div>
            )}
            <SimpleTextEditor
                ref={editor}
                label={label}
                labelHidden
                placeholder="Write your letter…"
                rows={3}
                value={body}
                onChange={setBody}
                onSubmitShortcut={send}
                onPastePictures={attach}
            />
            <AttachmentStrip
                files={files}
                onRemove={file => {
                    setFiles(files.filter(other => other !== file));
                }}
            />
            {refusal !== null && <Banner tone="danger">{refusal}</Banner>}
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
                {maxAttachments > 0 && (
                    <Button
                        variant="ghost"
                        aria-controls={fileInputId}
                        disabled={files.length >= maxAttachments}
                        onClick={() => {
                            fileInput.current?.click();
                        }}
                    >
                        Attach pictures
                    </Button>
                )}
                <input
                    ref={fileInput}
                    id={fileInputId}
                    type="file"
                    accept={PICTURE_TYPES.join(",")}
                    multiple
                    hidden
                    onChange={event => {
                        attach([...(event.target.files ?? [])]);
                        event.target.value = "";
                    }}
                />
                <span className={styles.hint}>Ctrl and Enter sends</span>
            </div>
            {picking && (
                <GifPicker
                    onPick={url => {
                        setPicking(false);
                        editor.current?.appendWord(url);
                    }}
                    onClose={() => {
                        setPicking(false);
                    }}
                />
            )}
        </form>
    );
}
