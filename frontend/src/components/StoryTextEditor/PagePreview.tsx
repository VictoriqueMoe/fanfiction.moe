import { type ReactNode, useId, useRef } from "react";
import { createPortal } from "react-dom";
import { useIsMobile } from "../../hooks/useIsMobile";
import { useReaderSettings } from "../../hooks/useReaderSettings";
import { BookSpread } from "../BookSpread/BookSpread";
import { MobileBookSpread } from "../BookSpread/MobileBookSpread";
import { Button } from "../Button/Button";
import { ChapterBody } from "../ChapterBody/ChapterBody";
import { useDialogFocus } from "../Modal/useDialogFocus";
import { ReaderText } from "../ReaderText/ReaderText";
import styles from "./PagePreview.module.css";

export type PreviewChapter = {
    title: string;
    notesBefore: string;
    notesAfter: string;
};

export type PagePreviewProps = {
    isOpen: boolean;
    onClose: () => void;
    chapter: PreviewChapter;
    html: string;
};

export function PagePreview({ isOpen, onClose, chapter, html }: PagePreviewProps) {
    const panelRef = useRef<HTMLDivElement>(null);
    const titleId = useId();
    const isMobile = useIsMobile();
    const { settings } = useReaderSettings();
    useDialogFocus(panelRef, isOpen, onClose);

    if (!isOpen) {
        return null;
    }

    const text = (
        <ReaderText settings={settings}>
            <h1 className={styles.chapterTitle} dir="auto">
                {chapter.title}
            </h1>
            {chapter.notesBefore.trim() !== "" && (
                <aside className={styles.notes} aria-label="Chapter notes">
                    <p className={styles.notesTitle}>Notes</p>
                    <p dir="auto">{chapter.notesBefore}</p>
                </aside>
            )}
            <ChapterBody html={html} />
            {chapter.notesAfter.trim() !== "" && (
                <aside className={styles.notes} aria-label="End notes">
                    <p className={styles.notesTitle}>End notes</p>
                    <p dir="auto">{chapter.notesAfter}</p>
                </aside>
            )}
        </ReaderText>
    );

    const footer = (_place: unknown, pageJump: ReactNode) => <div className={styles.where}>{pageJump}</div>;

    return createPortal(
        <div
            ref={panelRef}
            className={styles.preview}
            role="dialog"
            aria-modal="true"
            aria-labelledby={titleId}
            tabIndex={-1}
        >
            <div className={styles.bar}>
                <h2 id={titleId} className={styles.title}>
                    Preview as pages
                </h2>
                <p className={styles.help}>
                    How this chapter falls on pages on this screen with your reading settings. Readers with other
                    screens or settings see the page breaks in other places.
                </p>
                <Button size="small" onClick={onClose}>
                    Close
                </Button>
            </div>
            <div className={styles.book}>
                {isMobile ? (
                    <MobileBookSpread footer={footer}>{text}</MobileBookSpread>
                ) : (
                    <BookSpread ending={<p className={styles.ending}>End of chapter</p>} footer={footer}>
                        {text}
                    </BookSpread>
                )}
            </div>
        </div>,
        document.body,
    );
}
