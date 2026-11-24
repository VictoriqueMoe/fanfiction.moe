import CharacterCount from "@tiptap/extension-character-count";
import Placeholder from "@tiptap/extension-placeholder";
import { type Editor, EditorContent, useEditor } from "@tiptap/react";
import StarterKit from "@tiptap/starter-kit";
import { type CSSProperties, type ReactNode, type Ref, useEffect, useImperativeHandle, useRef, useState } from "react";
import { pastedPictures } from "../../domain/attachments";
import { type FieldControlProps, FormField } from "../FormField/FormField";
import { RichTextToolbar } from "../RichTextEditor/RichTextToolbar";
import styles from "./SimpleTextEditor.module.css";

export type SimpleTextEditorHandle = {
    replaceBeforeCaret: (length: number, text: string) => void;
    appendWord: (text: string) => void;
};

export type SimpleTextEditorProps = {
    label: string;
    labelHidden?: boolean;
    hint?: ReactNode;
    error?: string | null;
    value: string;
    onChange: (html: string) => void;
    placeholder?: string;
    maxLength?: number;
    rows?: number;
    onCaretText?: (text: string) => void;
    onPastePictures?: (files: File[]) => void;
    onSubmitShortcut?: () => void;
    ref?: Ref<SimpleTextEditorHandle>;
};

type SimpleTextBoxProps = Omit<SimpleTextEditorProps, "labelHidden" | "hint" | "error"> & {
    control: FieldControlProps;
};

function written(editor: Editor): string {
    return editor.getText().trim() === "" ? "" : editor.getHTML();
}

function textBeforeCaret(editor: Editor): string {
    const { $from } = editor.state.selection;

    return $from.parent.textBetween(0, $from.parentOffset, undefined, "￼");
}

function SimpleTextBox({
    label,
    value,
    onChange,
    placeholder,
    maxLength,
    rows = 4,
    onCaretText,
    onPastePictures,
    onSubmitShortcut,
    control,
    ref,
}: SimpleTextBoxProps) {
    const [, forceRender] = useState(0);
    const emitted = useRef(value);
    const editor = useEditor({
        immediatelyRender: false,
        extensions: [
            StarterKit.configure({
                heading: false,
                code: false,
                codeBlock: false,
                horizontalRule: false,
                underline: false,
                link: {
                    openOnClick: false,
                    autolink: false,
                    linkOnPaste: false,
                    shouldAutoLink: () => false,
                    HTMLAttributes: { rel: "noopener noreferrer nofollow", target: "_blank" },
                },
            }),
            Placeholder.configure({ placeholder: placeholder ?? "" }),
            CharacterCount.configure({ limit: maxLength ?? null }),
        ],
        editorProps: {
            attributes: {
                id: control.id,
                role: "textbox",
                "aria-label": label,
                "aria-multiline": "true",
                ...(control["aria-describedby"] === undefined
                    ? {}
                    : { "aria-describedby": control["aria-describedby"] }),
                ...(control["aria-invalid"] === undefined ? {} : { "aria-invalid": "true" }),
            },
            handlePaste: (_view, event) => {
                const pictures = pastedPictures(event.clipboardData?.files ?? []);
                if (pictures.length === 0 || onPastePictures === undefined) {
                    return false;
                }

                onPastePictures(pictures);

                return true;
            },
            handleKeyDown: (_view, event) => {
                if (event.key !== "Enter" || !(event.ctrlKey || event.metaKey) || onSubmitShortcut === undefined) {
                    return false;
                }

                onSubmitShortcut();

                return true;
            },
        },
        content: value,
        onUpdate: ({ editor: e }) => {
            const html = written(e);
            emitted.current = html;
            onChange(html);
            onCaretText?.(textBeforeCaret(e));
        },
        onSelectionUpdate: ({ editor: e }) => {
            onCaretText?.(textBeforeCaret(e));
        },
        onTransaction: () => {
            forceRender(n => n + 1);
        },
    });

    useEffect(() => {
        if (editor === null || value === emitted.current) {
            return;
        }

        emitted.current = value;
        editor.commands.setContent(value, { emitUpdate: false });
    }, [editor, value]);

    useImperativeHandle(
        ref,
        () => ({
            replaceBeforeCaret: (length, text) => {
                if (editor === null) {
                    return;
                }

                const { from } = editor.state.selection;
                editor
                    .chain()
                    .focus()
                    .insertContentAt({ from: from - length, to: from }, { type: "text", text })
                    .run();
            },
            appendWord: text => {
                if (editor === null) {
                    return;
                }

                const last = editor.getText().slice(-1);
                const spacer = last === "" || /\s/.test(last) ? "" : " ";
                editor
                    .chain()
                    .focus("end")
                    .insertContent({ type: "text", text: `${spacer}${text} ` })
                    .run();
            },
        }),
        [editor],
    );

    if (editor === null) {
        return null;
    }

    return (
        <div className={styles.editor} data-invalid={control["aria-invalid"]}>
            <RichTextToolbar editor={editor} label={label} simple />
            <div className={styles.content} style={{ "--rows": rows } as CSSProperties}>
                <EditorContent editor={editor} />
            </div>
        </div>
    );
}

export function SimpleTextEditor({ labelHidden, hint, error, ...box }: SimpleTextEditorProps) {
    return (
        <FormField label={box.label} labelHidden={labelHidden} hint={hint} error={error}>
            {control => <SimpleTextBox {...box} control={control} />}
        </FormField>
    );
}
