import Color from "@tiptap/extension-color";
import Placeholder from "@tiptap/extension-placeholder";
import TextAlign from "@tiptap/extension-text-align";
import { TextStyle } from "@tiptap/extension-text-style";
import { type Editor, EditorContent, useEditor } from "@tiptap/react";
import StarterKit from "@tiptap/starter-kit";
import { useState } from "react";
import { Button } from "../Button/Button";
import { pickerColour } from "../../domain/colour";
import { ColourField, TextField } from "../FormField/controls";
import { Modal } from "../Modal/Modal";
import styles from "./RichTextEditor.module.css";

export type RichTextEditorProps = {
    label: string;
    content: string;
    onChange: (html: string) => void;
    placeholder?: string;
};

type ToolbarAction = {
    label: string;
    run: (editor: Editor) => void;
    active?: (editor: Editor) => boolean;
};

const FIRST_COLOUR = "#a3305a";

const GROUPS: readonly (readonly ToolbarAction[])[] = [
    [
        { label: "Bold", run: e => e.chain().focus().toggleBold().run(), active: e => e.isActive("bold") },
        { label: "Italic", run: e => e.chain().focus().toggleItalic().run(), active: e => e.isActive("italic") },
        { label: "Strike", run: e => e.chain().focus().toggleStrike().run(), active: e => e.isActive("strike") },
    ],
    [
        {
            label: "Heading",
            run: e => e.chain().focus().toggleHeading({ level: 2 }).run(),
            active: e => e.isActive("heading", { level: 2 }),
        },
        {
            label: "Subheading",
            run: e => e.chain().focus().toggleHeading({ level: 3 }).run(),
            active: e => e.isActive("heading", { level: 3 }),
        },
    ],
    [
        { label: "Quote", run: e => e.chain().focus().toggleBlockquote().run(), active: e => e.isActive("blockquote") },
        {
            label: "Bullets",
            run: e => e.chain().focus().toggleBulletList().run(),
            active: e => e.isActive("bulletList"),
        },
        {
            label: "Numbers",
            run: e => e.chain().focus().toggleOrderedList().run(),
            active: e => e.isActive("orderedList"),
        },
    ],
    [
        {
            label: "Left",
            run: e => e.chain().focus().setTextAlign("left").run(),
            active: e => e.isActive({ textAlign: "left" }),
        },
        {
            label: "Centre",
            run: e => e.chain().focus().setTextAlign("center").run(),
            active: e => e.isActive({ textAlign: "center" }),
        },
        {
            label: "Right",
            run: e => e.chain().focus().setTextAlign("right").run(),
            active: e => e.isActive({ textAlign: "right" }),
        },
    ],
    [{ label: "Divider", run: e => e.chain().focus().setHorizontalRule().run() }],
];

export function RichTextEditor({ label, content, onChange, placeholder = "Write your story…" }: RichTextEditorProps) {
    const [, forceRender] = useState(0);
    const [linkDraft, setLinkDraft] = useState<string | null>(null);
    const [lastColour, setLastColour] = useState(FIRST_COLOUR);
    const editor = useEditor({
        immediatelyRender: false,
        extensions: [
            StarterKit.configure({
                heading: { levels: [2, 3] },
                link: {
                    openOnClick: false,
                    HTMLAttributes: { rel: "noopener noreferrer nofollow", target: "_blank" },
                },
            }),
            Placeholder.configure({ placeholder }),
            TextAlign.configure({ types: ["heading", "paragraph"] }),
            TextStyle,
            Color,
        ],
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

    const saveLink = () => {
        const url = (linkDraft ?? "").trim();
        const chain = editor.chain().focus().extendMarkRange("link");
        if (url === "") {
            chain.unsetLink().run();
        } else {
            chain.setLink({ href: url }).run();
        }
        setLinkDraft(null);
    };

    const appliedColour: unknown = editor.getAttributes("textStyle").color;
    const uncoloured = appliedColour === undefined || appliedColour === null || appliedColour === "";

    return (
        <div className={styles.editor}>
            <div className={styles.toolbar} role="toolbar" aria-label={`${label} formatting`}>
                {GROUPS.map(group => (
                    <div key={group[0].label} className={styles.group}>
                        {group.map(action => (
                            <Button
                                key={action.label}
                                size="small"
                                variant="ghost"
                                aria-pressed={action.active?.(editor) ?? undefined}
                                onMouseDown={event => {
                                    event.preventDefault();
                                }}
                                onClick={() => {
                                    action.run(editor);
                                }}
                            >
                                {action.label}
                            </Button>
                        ))}
                    </div>
                ))}
                <div className={styles.group}>
                    <Button
                        size="small"
                        variant="ghost"
                        aria-pressed={editor.isActive("link")}
                        onMouseDown={event => {
                            event.preventDefault();
                        }}
                        onClick={() => {
                            setLinkDraft((editor.getAttributes("link").href as string | undefined) ?? "https://");
                        }}
                    >
                        Link
                    </Button>
                </div>
                <div className={styles.group}>
                    <ColourField
                        label="Text colour"
                        labelHidden
                        value={pickerColour(appliedColour) ?? lastColour}
                        onChange={event => {
                            setLastColour(event.target.value);
                            editor.chain().setColor(event.target.value).run();
                        }}
                    />
                    <Button
                        size="small"
                        variant="ghost"
                        aria-pressed={uncoloured}
                        onMouseDown={event => {
                            event.preventDefault();
                        }}
                        onClick={() => {
                            editor.chain().focus().unsetColor().run();
                        }}
                    >
                        No colour
                    </Button>
                </div>
            </div>
            <div className={styles.content} data-measure="full">
                <EditorContent editor={editor} />
            </div>
            <Modal
                isOpen={linkDraft !== null}
                title="Link"
                onClose={() => {
                    setLinkDraft(null);
                }}
                footer={
                    <Button variant="primary" onClick={saveLink}>
                        {(linkDraft ?? "").trim() === "" ? "Remove link" : "Save link"}
                    </Button>
                }
            >
                <TextField
                    label="Address"
                    type="url"
                    hint="Leave it empty to remove the link."
                    value={linkDraft ?? ""}
                    onChange={event => {
                        setLinkDraft(event.target.value);
                    }}
                />
            </Modal>
        </div>
    );
}
