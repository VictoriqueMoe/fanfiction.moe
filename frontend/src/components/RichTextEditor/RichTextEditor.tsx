import Placeholder from "@tiptap/extension-placeholder";
import { EditorContent, useEditor } from "@tiptap/react";
import { useState } from "react";
import { richTextExtensions } from "./extensions";
import { RichTextToolbar } from "./RichTextToolbar";
import styles from "./RichTextEditor.module.css";

export type RichTextEditorProps = {
    label: string;
    content: string;
    onChange: (html: string) => void;
    placeholder?: string;
};

export function RichTextEditor({ label, content, onChange, placeholder = "Write your story…" }: RichTextEditorProps) {
    const [, forceRender] = useState(0);
    const editor = useEditor({
        immediatelyRender: false,
        extensions: [...richTextExtensions, Placeholder.configure({ placeholder })],
        editorProps: { attributes: { "aria-label": label, role: "textbox", "aria-multiline": "true" } },
        content,
        onUpdate: ({ editor: e }) => {
            onChange(e.getHTML());
        },
        onTransaction: () => {
            forceRender(n => n + 1);
        },
    });

    if (!editor) {
        return null;
    }

    return (
        <div className={styles.editor}>
            <RichTextToolbar editor={editor} label={label} />
            <div className={styles.content} data-measure="full">
                <EditorContent editor={editor} />
            </div>
        </div>
    );
}
