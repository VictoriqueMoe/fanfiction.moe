import { useDeferredValue, useEffect, useRef, useState } from "react";
import { PICTURE_TYPES, pastedPictures } from "../../domain/attachments";
import {
    insertBlock,
    prefixLines,
    replaceParagraphs,
    replaceSelection,
    type TextEdit,
    wrapInline,
    wrapLink,
} from "../../domain/markdownShortcuts";
import { Button } from "../Button/Button";
import { ChapterBody } from "../ChapterBody/ChapterBody";
import { ColourField, TextAreaField } from "../FormField/controls";
import { HtmlImport } from "./HtmlImport";
import { hasPastedText } from "./pictureUploads";
import type { UploadPictures } from "./StoryTextEditor";
import { alignedHtml, colouredHtml, markdownToHtml } from "./storyMarkdown";
import styles from "./StoryTextEditor.module.css";

export type MarkdownView = "write" | "preview";

export type MarkdownWriterProps = {
    label: string;
    value: string;
    view: MarkdownView;
    onChange: (markdown: string) => void;
    onHtml: (html: string) => void;
    onPictures: UploadPictures;
};

type Shortcut = {
    label: string;
    edit: (edit: TextEdit) => TextEdit;
};

const FIRST_COLOUR = "#a3305a";
const HEADING_MARKS = /^#{1,6}\s+/;

const SHORTCUTS: readonly (readonly Shortcut[])[] = [
    [
        { label: "Bold", edit: e => wrapInline(e, "**", "bold words") },
        { label: "Italic", edit: e => wrapInline(e, "*", "italic words") },
        { label: "Strike", edit: e => wrapInline(e, "~~", "struck words") },
    ],
    [
        { label: "Heading", edit: e => prefixLines(e, () => "## ", HEADING_MARKS) },
        { label: "Subheading", edit: e => prefixLines(e, () => "### ", HEADING_MARKS) },
    ],
    [
        { label: "Quote", edit: e => prefixLines(e, () => "> ") },
        { label: "Bullets", edit: e => prefixLines(e, () => "- ") },
        { label: "Numbers", edit: e => prefixLines(e, index => `${index + 1}. `) },
    ],
    [
        { label: "Centre", edit: e => replaceParagraphs(e, paragraphs => alignedHtml(paragraphs, "center")) },
        { label: "Right", edit: e => replaceParagraphs(e, paragraphs => alignedHtml(paragraphs, "right")) },
    ],
    [
        { label: "Divider", edit: e => insertBlock(e, "---") },
        { label: "Link", edit: e => wrapLink(e, "link text") },
    ],
];

export function MarkdownWriter({ label, value, view, onChange, onHtml, onPictures }: MarkdownWriterProps) {
    const [colour, setColour] = useState(FIRST_COLOUR);
    const [importing, setImporting] = useState(false);
    const area = useRef<HTMLTextAreaElement>(null);
    const picker = useRef<HTMLInputElement>(null);
    const converted = useRef(value);
    const settled = useDeferredValue(value);

    useEffect(() => {
        if (settled === converted.current) {
            return;
        }

        converted.current = settled;
        onHtml(markdownToHtml(settled));
    }, [settled, onHtml]);

    const flush = () => {
        if (value === converted.current) {
            return;
        }

        converted.current = value;
        onHtml(markdownToHtml(value));
    };

    const apply = (change: (edit: TextEdit) => TextEdit) => {
        const textarea = area.current;
        const current =
            textarea === null
                ? { text: value, start: value.length, end: value.length }
                : { text: textarea.value, start: textarea.selectionStart, end: textarea.selectionEnd };
        const next = change(current);

        onChange(next.text);
        requestAnimationFrame(() => {
            area.current?.focus();
            area.current?.setSelectionRange(next.start, next.end);
        });
    };

    if (view === "preview") {
        return (
            <div className={styles.editor}>
                <div className={styles.content} data-measure="full">
                    <ChapterBody html={markdownToHtml(value)} />
                </div>
            </div>
        );
    }

    return (
        <div className={styles.editor}>
            <div className={styles.toolbar} role="toolbar" aria-label={`${label} formatting`}>
                {SHORTCUTS.map(group => (
                    <div key={group[0].label} className={styles.group}>
                        {group.map(shortcut => (
                            <Button
                                key={shortcut.label}
                                size="small"
                                variant="ghost"
                                onMouseDown={event => {
                                    event.preventDefault();
                                }}
                                onClick={() => {
                                    apply(shortcut.edit);
                                }}
                            >
                                {shortcut.label}
                            </Button>
                        ))}
                    </div>
                ))}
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
                                apply(e => insertBlock(e, tokens.join("\n\n")));
                            });
                        }}
                    />
                </div>
                <div className={styles.group}>
                    <ColourField
                        label="Text colour"
                        labelHidden
                        value={colour}
                        onChange={event => {
                            setColour(event.target.value);
                        }}
                    />
                    <Button
                        size="small"
                        variant="ghost"
                        onMouseDown={event => {
                            event.preventDefault();
                        }}
                        onClick={() => {
                            apply(e => replaceSelection(e, words => colouredHtml(words, colour), "coloured words"));
                        }}
                    >
                        Colour
                    </Button>
                </div>
                <div className={styles.group}>
                    <Button
                        size="small"
                        variant="ghost"
                        onClick={() => {
                            setImporting(true);
                        }}
                    >
                        Import HTML
                    </Button>
                </div>
            </div>
            <TextAreaField
                ref={area}
                label={`${label} in markdown`}
                labelHidden
                className={styles.source}
                placeholder="Write your story…"
                value={value}
                onChange={event => {
                    onChange(event.target.value);
                }}
                onBlur={flush}
                onPaste={event => {
                    const files = pastedPictures(event.clipboardData.files);
                    if (files.length === 0 || hasPastedText(event.clipboardData)) {
                        return;
                    }

                    event.preventDefault();
                    onPictures(files, tokens => {
                        apply(e => insertBlock(e, tokens.join("\n\n")));
                    });
                }}
            />
            <HtmlImport
                isOpen={importing}
                onClose={() => {
                    setImporting(false);
                }}
                onImport={markdown => {
                    setImporting(false);
                    apply(e => insertBlock(e, markdown));
                }}
            />
        </div>
    );
}
