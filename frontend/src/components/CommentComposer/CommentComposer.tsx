import { useId, useRef, useState } from "react";
import { fittingPictures, PICTURE_TYPES } from "../../domain/attachments";
import { mentionQuery } from "../../domain/commentBody";
import type { CommentTarget } from "../../domain/comments";
import { useCreateComment } from "../../hooks/mutations/works";
import { useQuickSearch } from "../../hooks/queries/search";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import { errorMessage } from "../../utils/errorMessage";
import { AttachmentStrip } from "../AttachmentStrip/AttachmentStrip";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { GifPicker } from "../GifPicker/GifPicker";
import { SimpleTextEditor, type SimpleTextEditorHandle } from "../SimpleTextEditor/SimpleTextEditor";
import styles from "./CommentComposer.module.css";

export type CommentComposerProps = {
    target: CommentTarget;
    parentId: string | null;
    label: string;
    onDone?: () => void;
};

const MENTION_SUGGESTIONS = 5;

export function CommentComposer({ target, parentId, label, onDone }: CommentComposerProps) {
    const { max_attachments: maxAttachments, max_image_size: maxImageSize } = useSiteInfo();
    const [body, setBody] = useState("");
    const [caretText, setCaretText] = useState("");
    const [files, setFiles] = useState<File[]>([]);
    const [refusal, setRefusal] = useState<string | null>(null);
    const [picking, setPicking] = useState(false);
    const fileInput = useRef<HTMLInputElement>(null);
    const editor = useRef<SimpleTextEditorHandle>(null);
    const fileInputId = useId();
    const create = useCreateComment();
    const mention = mentionQuery(caretText, caretText.length);
    const { results: people } = useQuickSearch(mention ?? "", "user", MENTION_SUGGESTIONS);
    const suggestions = mention === null ? [] : people;

    const attach = (picked: File[]) => {
        const { fitting, refusal: problem } = fittingPictures(picked, maxImageSize);
        setRefusal(problem);
        setFiles([...files, ...fitting].slice(0, maxAttachments));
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
            <SimpleTextEditor
                ref={editor}
                label={label}
                hint="Type @ and a name to mention someone."
                rows={parentId === null ? 4 : 3}
                value={body}
                onChange={setBody}
                onCaretText={setCaretText}
                onPastePictures={attach}
            />
            {suggestions.length > 0 && (
                <ul className={styles.suggestions} aria-label="People to mention">
                    {suggestions.map(person => (
                        <li key={person.id}>
                            <Button
                                size="small"
                                variant="ghost"
                                onClick={() => {
                                    editor.current?.replaceBeforeCaret(
                                        (mention ?? "").length + 1,
                                        `@${person.author.username} `,
                                    );
                                }}
                            >
                                <span dir="auto">{person.title}</span>
                                <span className={styles.handle}>@{person.author.username}</span>
                            </Button>
                        </li>
                    ))}
                </ul>
            )}
            <AttachmentStrip
                files={files}
                onRemove={file => {
                    setFiles(files.filter(other => other !== file));
                }}
            />
            {refusal !== null && <Banner tone="danger">{refusal}</Banner>}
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
                {onDone && (
                    <Button variant="ghost" onClick={onDone}>
                        Cancel
                    </Button>
                )}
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
