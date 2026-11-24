import { type MouseEvent, useLayoutEffect, useRef, useState } from "react";
import { Link } from "react-router";
import { AuthorLink } from "../../components/AuthorLink/AuthorLink";
import { Banner } from "../../components/Banner/Banner";
import { BookSpread } from "../../components/BookSpread/BookSpread";
import { Button } from "../../components/Button/Button";
import { buttonClassName } from "../../components/Button/buttonClassName";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { ChapterNav } from "../../components/ChapterNav/ChapterNav";
import { CommentsSection } from "../../components/CommentsSection/CommentsSection";
import { ContentsList } from "../../components/library/ContentsList/ContentsList";
import { LibraryLogo } from "../../components/library/LibraryLogo/LibraryLogo";
import { TapedNote } from "../../components/library/TapedNote/TapedNote";
import { playPageTurn, snapshotPage } from "../../components/PageTurn/pageTurn";
import { ReaderSettingsPanel } from "../../components/ReaderSettingsPanel/ReaderSettingsPanel";
import { ReaderText } from "../../components/ReaderText/ReaderText";
import { ReportButton } from "../../components/ReportButton/ReportButton";
import { SimpleText } from "../../components/SimpleText/SimpleText";
import { commentScope } from "../../domain/comments";
import type { ReaderSettings } from "../../domain/readerSettings";
import {
    authorName,
    chapterHref,
    chapterLabel,
    chapterTitle,
    countFormat,
    isComplete,
    readingOf,
    readingPlace,
    storyHref,
    timeLeftInChapter,
} from "../../domain/works";
import type { WorkDetail } from "../../types/api";
import { AuthorTools } from "./AuthorTools";
import { ChapterText } from "./ChapterText";
import { ReadingWave } from "./ReadingWave";
import styles from "./StoryReader.module.css";
import { useStoryReader } from "./useStoryReader";

export type StoryReaderProps = {
    work: WorkDetail;
    current: number;
    entire: boolean;
    isAuthor: boolean;
    canEdit: boolean;
    signedIn: boolean;
    settings: ReaderSettings;
    update: (change: Partial<ReaderSettings>) => void;
};

type Panel = "none" | "contents" | "text" | "note";

export function StoryReader({
    work,
    current,
    entire,
    isAuthor,
    canEdit,
    signedIn,
    settings,
    update,
}: StoryReaderProps) {
    const [panel, setPanel] = useState<Panel>("none");
    const articleRef = useRef<HTMLElement>(null);
    const author = authorName(work.author);
    const {
        chapter,
        next,
        shown,
        pagedChapter,
        total,
        commentTarget,
        commentCount,
        entrance,
        setLeaving,
        onBeforeFirst,
        onAfterLast,
        onReachEnd,
    } = useStoryReader({ work, current, entire, settings, signedIn });
    const paged = pagedChapter !== undefined;

    useLayoutEffect(() => {
        const article = articleRef.current;
        if (paged || entrance === null || article === null) {
            return;
        }

        const stop = playPageTurn(article, article, entrance.from, entrance.direction, "single");

        return () => {
            stop?.();
        };
    }, [entrance, paged]);

    const toggle = (wanted: Panel) => {
        setPanel(panel === wanted ? "none" : wanted);
    };

    const leaveByLink = (event: MouseEvent<HTMLDivElement>) => {
        const article = articleRef.current;
        const anchor = event.target instanceof Element ? event.target.closest("a") : null;
        if (
            article === null ||
            anchor === null ||
            event.button !== 0 ||
            event.metaKey ||
            event.ctrlKey ||
            event.shiftKey ||
            event.altKey
        ) {
            return;
        }

        const target = work.chapters.find(
            candidate => anchor.getAttribute("href") === chapterHref(work.id, candidate.chapter_number),
        );
        if (target === undefined || target.chapter_number === current) {
            return;
        }

        setLeaving({
            chapter: target.chapter_number,
            from: snapshotPage(article, article),
            direction: target.chapter_number > current ? "forward" : "back",
        });
    };

    return (
        <div className={styles.reader}>
            <div className={styles.frame}>
                <div className={styles.top}>
                    <header className={styles.bar}>
                        <Link to="/" className={styles.home} aria-label="Home">
                            <LibraryLogo />
                        </Link>
                        <Link to={storyHref(work.id)} className={styles.story} dir="auto">
                            {work.title}
                        </Link>
                        <span className={styles.chapter} dir="auto">
                            {entire ? "The whole story" : chapter !== undefined && chapterLabel(chapter)}
                        </span>
                        <span className={styles.by}>
                            by <AuthorLink author={work.author} />
                        </span>
                        <div className={styles.tools}>
                            <Button
                                size="small"
                                aria-expanded={panel === "contents"}
                                aria-controls="reader-panel"
                                onClick={() => {
                                    toggle("contents");
                                }}
                            >
                                Contents
                            </Button>
                            <Button
                                size="small"
                                aria-expanded={panel === "text"}
                                aria-controls="reader-panel"
                                onClick={() => {
                                    toggle("text");
                                }}
                            >
                                How it reads
                            </Button>
                            {work.notes !== "" && (
                                <Button
                                    size="small"
                                    aria-expanded={panel === "note"}
                                    aria-controls="reader-panel"
                                    onClick={() => {
                                        toggle("note");
                                    }}
                                >
                                    Author’s note
                                </Button>
                            )}
                            {!entire && (
                                <Button
                                    size="small"
                                    onClick={() => {
                                        update({ layout: settings.layout === "pages" ? "scroll" : "pages" });
                                    }}
                                >
                                    {settings.layout === "pages" ? "Scroll instead" : "Turn pages instead"}
                                </Button>
                            )}
                            {work.status !== "draft" && (
                                <a href="#comments" className={buttonClassName("secondary", "small")}>
                                    Comments {countFormat.format(commentCount)}
                                </a>
                            )}
                            {canEdit && (
                                <AuthorTools
                                    workId={work.id}
                                    canAddChapter={work.can_add_chapter}
                                    chapter={entire ? undefined : chapter?.chapter_number}
                                />
                            )}
                            {signedIn && !isAuthor && chapter !== undefined && !entire && (
                                <ReportButton target={{ type: "chapter", id: chapter.id }} what="chapter" />
                            )}
                        </div>
                    </header>

                    {panel !== "none" && (
                        <div id="reader-panel" className={styles.panel}>
                            {panel === "contents" && (
                                <nav aria-label="Contents" className={styles.index}>
                                    <ContentsList
                                        compact
                                        workId={work.id}
                                        chapters={work.chapters}
                                        reading={readingOf(work)}
                                        current={entire ? undefined : current}
                                    />
                                </nav>
                            )}
                            {panel === "text" && <ReaderSettingsPanel settings={settings} onChange={update} />}
                            {panel === "note" && (
                                <TapedNote tone="butter" className={styles.taped}>
                                    <h2 className={styles.noteTitle}>A note from {author}</h2>
                                    <SimpleText html={work.notes} />
                                </TapedNote>
                            )}
                        </div>
                    )}
                </div>

                {work.status === "draft" && (
                    <Banner tone="info">This story is a draft. Only you can see it until you publish it.</Banner>
                )}

                {pagedChapter !== undefined ? (
                    <div className={styles.bookArea}>
                        <BookSpread
                            key={current}
                            entrance={entrance ?? undefined}
                            ending={
                                <div className={styles.ending}>
                                    <p className={styles.endingTitle}>End of chapter</p>
                                    {next === undefined ? (
                                        <p>{isComplete(work) ? "The end of the story." : "No more chapters yet."}</p>
                                    ) : (
                                        <ButtonLink to={chapterHref(work.id, next.chapter_number)}>
                                            Next: {chapterLabel(next)}
                                        </ButtonLink>
                                    )}
                                </div>
                            }
                            onBeforeFirst={onBeforeFirst}
                            onAfterLast={onAfterLast}
                            onReachEnd={onReachEnd}
                            footer={(place, pageJump) => (
                                <div className={styles.footer}>
                                    <ReadingWave current={current} total={total} fraction={place.fraction} />
                                    <div className={styles.where}>
                                        {pageJump}
                                        <span>
                                            {readingPlace(current, work).label},{" "}
                                            {timeLeftInChapter(pagedChapter.word_count, place.fraction)}
                                        </span>
                                    </div>
                                </div>
                            )}
                        >
                            <ReaderText settings={settings}>
                                <h1 className={styles.title} dir="auto">
                                    {chapterTitle(pagedChapter)}
                                </h1>
                                <ChapterText workId={work.id} chapter={pagedChapter} titled={false} />
                            </ReaderText>
                        </BookSpread>
                    </div>
                ) : (
                    <div className={styles.scrollArea} onClickCapture={leaveByLink}>
                        <article
                            key={entire ? "entire" : current}
                            ref={articleRef}
                            aria-labelledby="reader-title"
                            className={styles.page}
                        >
                            <ReaderText settings={settings}>
                                <h1 id="reader-title" className={styles.title} dir="auto">
                                    {entire || chapter === undefined ? work.title : chapterTitle(chapter)}
                                </h1>
                                {shown.length === 0 && <p>This story has no chapters yet.</p>}
                                {shown.map(item => (
                                    <ChapterText
                                        key={item.id}
                                        workId={work.id}
                                        chapter={item}
                                        titled={entire}
                                        onEnd={onReachEnd}
                                    />
                                ))}
                            </ReaderText>
                        </article>
                        {!entire && <ChapterNav workId={work.id} chapters={work.chapters} current={current} />}
                    </div>
                )}
            </div>

            {work.status !== "draft" && (
                <div id="comments" className={styles.comments}>
                    <CommentsSection
                        key={commentScope(commentTarget)}
                        target={commentTarget}
                        blocked={work.viewer_blocked}
                    />
                </div>
            )}
        </div>
    );
}
