import FileHandler from "@tiptap/extension-file-handler";
import Placeholder from "@tiptap/extension-placeholder";
import { type Editor, EditorContent, useEditor } from "@tiptap/react";
import { useEffect, useRef, useState } from "react";
import { PICTURE_TYPES, pastedPictures } from "../../domain/attachments";
import { Button } from "../Button/Button";
import { RichTextToolbar } from "../RichTextEditor/RichTextToolbar";
import { hasPastedText, insertUploadTokens } from "./pictureUploads";
import type { UploadPictures } from "./StoryTextEditor";
import { storyExtensions } from "./storyMarkdown";
import styles from "./StoryTextEditor.module.css";

export type StoryRichTextProps = {
    label: string;
    content: string;
    onChange: (html: string) => void;
    onPictures: UploadPictures;
    onEditor: (editor: Editor | null) => void;
};

export function StoryRichText({ label, content, onChange, onPictures, onEditor }: StoryRichTextProps) {
    const [, forceRender] = useState(0);
    const picker = useRef<HTMLInputElement>(null);
    const ready = useRef<Editor | null>(null);
    const editor = useEditor({
        immediatelyRender: false,
        extensions: [
            ...storyExtensions,
            Placeholder.configure({ placeholder: "Write your story…" }),
            FileHandler.configure({
                allowedMimeTypes: PICTURE_TYPES,
                onDrop: (current, files, position) => {
                    onPictures(files, tokens => {
                        insertUploadTokens(current, tokens, position);
                    });
                },
            }),
        ],
        editorProps: {
            attributes: { "aria-label": label, role: "textbox", "aria-multiline": "true" },
            handlePaste: (_view, event) => {
                const current = ready.current;
                const files = pastedPictures(event.clipboardData?.files ?? []);
                if (current === null || files.length === 0 || hasPastedText(event.clipboardData)) {
                    return false;
                }

                onPictures(files, tokens => {
                    insertUploadTokens(current, tokens);
                });

                return true;
            },
        },
        content,
        onUpdate: ({ editor: e }) => {
            onChange(e.getHTML());
        },
        onTransaction: () => {
            forceRender(n => n + 1);
        },
    });

    useEffect(() => {
        ready.current = editor;
        onEditor(editor);

        return () => {
            ready.current = null;
            onEditor(null);
        };
    }, [editor, onEditor]);

    if (!editor) {
        return null;
    }

    return (
        <div className={styles.editor}>
            <RichTextToolbar editor={editor} label={label}>
                <div className={styles.group}>
                    <Button
                        size="small"
                        variant="ghost"
                        onMouseDown={event => {
                            event.preventDefault();
                        }}
                        onClick={() => {
                            picker.current?.click();
                        }}
                    >
                        Image
                    </Button>
                    <input
                        ref={picker}
                        type="file"
                        accept={PICTURE_TYPES.join(",")}
                        multiple
                        hidden
                        onChange={event => {
                            const picked = [...(event.target.files ?? [])];
                            event.target.value = "";
                            onPictures(picked, tokens => {
                                insertUploadTokens(editor, tokens);
                            });
                        }}
                    />
                </div>
            </RichTextToolbar>
            <div className={styles.content} data-measure="full">
                <EditorContent editor={editor} />
            </div>
        </div>
    );
}
