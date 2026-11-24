import type { Editor } from "@tiptap/react";
import { type ReactNode, useState } from "react";
import { pickerColour } from "../../domain/colour";
import { Button } from "../Button/Button";
import { ColourField, TextField } from "../FormField/controls";
import { Modal } from "../Modal/Modal";
import styles from "./RichTextEditor.module.css";

export type RichTextToolbarProps = {
    editor: Editor;
    label: string;
    simple?: boolean;
    children?: ReactNode;
};

type ToolbarAction = {
    label: string;
    run: (editor: Editor) => void;
    active?: (editor: Editor) => boolean;
};

const FIRST_COLOUR = "#a3305a";

const MARKS: readonly ToolbarAction[] = [
    { label: "Bold", run: e => e.chain().focus().toggleBold().run(), active: e => e.isActive("bold") },
    { label: "Italic", run: e => e.chain().focus().toggleItalic().run(), active: e => e.isActive("italic") },
    { label: "Strike", run: e => e.chain().focus().toggleStrike().run(), active: e => e.isActive("strike") },
];

const HEADINGS: readonly ToolbarAction[] = [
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
];

const BLOCKS: readonly ToolbarAction[] = [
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
];

const ALIGNMENT: readonly ToolbarAction[] = [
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
];

const DIVIDER: readonly ToolbarAction[] = [{ label: "Divider", run: e => e.chain().focus().setHorizontalRule().run() }];

const GROUPS: readonly (readonly ToolbarAction[])[] = [MARKS, HEADINGS, BLOCKS, ALIGNMENT, DIVIDER];

const SIMPLE_GROUPS: readonly (readonly ToolbarAction[])[] = [MARKS, BLOCKS];

export function RichTextToolbar({ editor, label, simple = false, children }: RichTextToolbarProps) {
    const [linkDraft, setLinkDraft] = useState<string | null>(null);
    const [lastColour, setLastColour] = useState(FIRST_COLOUR);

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
        <>
            <div className={styles.toolbar} role="toolbar" aria-label={`${label} formatting`}>
                {(simple ? SIMPLE_GROUPS : GROUPS).map(group => (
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
                {children}
                {!simple && (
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
                )}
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
        </>
    );
}
