import type { Editor } from "@tiptap/react";
import { useEffect, useMemo, useRef, useState } from "react";
import { fittingPictures, pastedPictures } from "../../domain/attachments";
import {
    escapeAttribute,
    type PictureReplacement,
    replaceWaitingPicture,
    waitingPictures,
} from "../../domain/storyPictures";
import { useSaveSettings } from "../../hooks/mutations/profile";
import { useUploadStoryImage } from "../../hooks/mutations/works";
import { useAuth } from "../../hooks/useAuth";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import { errorMessage } from "../../utils/errorMessage";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { ToggleGroup, type ToggleOption } from "../ToggleGroup/ToggleGroup";
import { type MarkdownView, MarkdownWriter } from "./MarkdownWriter";
import { PagePreview, type PreviewChapter } from "./PagePreview";
import { PicturesToUpload } from "./PicturesToUpload";
import { replaceUploadToken, uploadToken } from "./pictureUploads";
import { StoryRichText } from "./StoryRichText";
import { htmlToMarkdown, markdownToHtml } from "./storyMarkdown";
import styles from "./StoryTextEditor.module.css";

export type UploadPictures = (files: File[], insertTokens: (tokens: string[]) => void, alt?: string) => void;

export type StoryTextEditorProps = {
    label: string;
    content: string;
    chapter: PreviewChapter;
    onChange: (html: string) => void;
};

type Mode = "rich" | "markdown";

const MODES: readonly ToggleOption<Mode>[] = [
    { value: "rich", label: "Rich text" },
    { value: "markdown", label: "Markdown" },
];

const VIEWS: readonly ToggleOption<MarkdownView>[] = [
    { value: "write", label: "Write" },
    { value: "preview", label: "Preview" },
];

export function StoryTextEditor({ label, content, chapter, onChange }: StoryTextEditorProps) {
    const { user } = useAuth();
    const { mutate: saveSettings } = useSaveSettings();
    const [mode, setMode] = useState<Mode>(() =>
        user?.private.settings.editor_mode === "markdown" ? "markdown" : "rich",
    );
    const [view, setView] = useState<MarkdownView>("write");
    const [markdown, setMarkdown] = useState(() => (mode === "markdown" ? htmlToMarkdown(content) : ""));
    const [failure, setFailure] = useState<unknown>(null);
    const [revision, setRevision] = useState(0);
    const [previewHtml, setPreviewHtml] = useState<string | null>(null);
    const latest = useRef({ content, markdown, mode });
    const richEditor = useRef<Editor | null>(null);
    const upload = useUploadStoryImage();
    const maxImageSize = useSiteInfo().max_image_size;
    const waiting = useMemo(() => waitingPictures(content), [content]);

    useEffect(() => {
        latest.current = { content, markdown, mode };
    });

    const currentHtml = () =>
        latest.current.mode === "rich" ? latest.current.content : markdownToHtml(latest.current.markdown);

    const applyHtml = (html: string) => {
        onChange(html);
        if (latest.current.mode === "rich") {
            setRevision(previous => previous + 1);
        } else {
            setMarkdown(htmlToMarkdown(html));
        }
    };

    const placePicture = (token: string, picture: PictureReplacement | null) => {
        const editor = richEditor.current;
        if (
            latest.current.mode === "rich" &&
            editor !== null &&
            !editor.isDestroyed &&
            replaceUploadToken(editor, token, picture)
        ) {
            return;
        }

        const markdownPicture = picture === null ? "" : `![${picture.alt.replace(/[[\]]/g, "\\$&")}](${picture.src})`;
        if (latest.current.mode === "markdown" && latest.current.markdown.includes(token)) {
            setMarkdown(latest.current.markdown.replace(token, () => markdownPicture));
            return;
        }

        const html = currentHtml();
        if (html.includes(token)) {
            const htmlPicture =
                picture === null
                    ? ""
                    : `<img src="${escapeAttribute(picture.src)}" alt="${escapeAttribute(picture.alt)}">`;
            applyHtml(html.replace(token, () => htmlPicture));
        }
    };

    const uploadPictures: UploadPictures = (files, insertTokens, alt = "") => {
        const { fitting: pictures, refusal } = fittingPictures(pastedPictures(files), maxImageSize);
        setFailure(refusal);
        if (pictures.length === 0) {
            return;
        }

        const tokens = pictures.map(() => uploadToken());
        insertTokens(tokens);

        const run = async () => {
            for (const [index, picture] of pictures.entries()) {
                try {
                    const uploaded = await upload.mutateAsync(picture);
                    placePicture(tokens[index], { src: uploaded.image_url, alt });
                } catch (error) {
                    setFailure(error);
                    placePicture(tokens[index], null);
                }
            }
        };

        run().catch(setFailure);
    };

    const switchMode = (next: Mode) => {
        if (next === mode) {
            return;
        }

        if (next === "markdown") {
            setMarkdown(htmlToMarkdown(content));
            setView("write");
        } else {
            onChange(markdownToHtml(markdown));
        }

        setMode(next);
        if (user !== null) {
            saveSettings({ editor_mode: next });
        }
    };

    return (
        <div className={styles.frame}>
            <div className={styles.modes}>
                <ToggleGroup label="Writing mode" options={MODES} value={mode} onChange={switchMode} />
                {mode === "markdown" && (
                    <ToggleGroup label="Markdown view" options={VIEWS} value={view} onChange={setView} />
                )}
                <Button
                    size="small"
                    variant="ghost"
                    onClick={() => {
                        setPreviewHtml(currentHtml());
                    }}
                >
                    Preview as pages
                </Button>
                {upload.isPending && (
                    <span role="status" className={styles.status}>
                        Uploading the picture…
                    </span>
                )}
            </div>
            {mode === "markdown" && view === "write" && (
                <p className={styles.help}>
                    Write <code>**bold**</code>, <code>*italic*</code>, <code>## Heading</code>, <code>&gt; quote</code>{" "}
                    or <code>- list</code>. Coloured and aligned text is kept as HTML, which the Colour, Centre and
                    Right buttons write for you.
                </p>
            )}
            {failure !== null && (
                <Banner tone="danger">{errorMessage(failure, "The picture could not be uploaded.")}</Banner>
            )}
            {waiting.length > 0 && (
                <PicturesToUpload
                    pictures={waiting}
                    onUpload={(picture, file) => {
                        uploadPictures(
                            [file],
                            ([token]) => {
                                applyHtml(replaceWaitingPicture(currentHtml(), picture, token));
                            },
                            picture.alt,
                        );
                    }}
                    onLeaveOut={picture => {
                        applyHtml(replaceWaitingPicture(currentHtml(), picture, null));
                    }}
                />
            )}
            {mode === "rich" ? (
                <StoryRichText
                    key={revision}
                    label={label}
                    content={content}
                    onChange={onChange}
                    onPictures={uploadPictures}
                    onEditor={editor => {
                        richEditor.current = editor;
                    }}
                />
            ) : (
                <MarkdownWriter
                    label={label}
                    value={markdown}
                    view={view}
                    onChange={setMarkdown}
                    onHtml={onChange}
                    onPictures={uploadPictures}
                />
            )}
            <PagePreview
                isOpen={previewHtml !== null}
                onClose={() => {
                    setPreviewHtml(null);
                }}
                chapter={chapter}
                html={previewHtml ?? ""}
            />
        </div>
    );
}
