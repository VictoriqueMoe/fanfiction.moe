import { type MouseEvent, useLayoutEffect, useRef, useState } from "react";
import { Link, useNavigate } from "react-router";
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
import { type PageSnapshot, playPageTurn, snapshotPage, type TurnDirection } from "../../components/PageTurn/pageTurn";
import { ReaderSettingsPanel } from "../../components/ReaderSettingsPanel/ReaderSettingsPanel";
import { ReaderText } from "../../components/ReaderText/ReaderText";
import { ReportButton } from "../../components/ReportButton/ReportButton";
import { type CommentTarget, commentScope } from "../../domain/comments";
import type { ReaderSettings } from "../../domain/readerSettings";
import {
    authorName,
    chapterHref,
    chapterLabel,
    chapterTitle,
    countFormat,
    isComplete,
    readingPlace,
    storyHref,
    timeLeftInChapter,
} from "../../domain/works";
import { useChapter } from "../../hooks/queries/works";
import type { WorkDetail } from "../../types/api";
import { AuthorTools } from "./AuthorTools";
import { ChapterText } from "./ChapterText";
import styles from "./StoryReader.module.css";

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

type Handoff = {
    chapter: number;
    from: PageSnapshot;
    direction: TurnDirection;
};

const WAVE = "M2 5 Q 27 1 52 5 T 102 5 T 152 5 T 202 5 T 252 5 T 302 5 T 352 5 T 398 5";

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
    const navigate = useNavigate();
    const [panel, setPanel] = useState<Panel>("none");
    const view = `${current}|${entire}|${settings.layout}`;
    const [shownView, setShownView] = useState(view);
    const [leaving, setLeaving] = useState<Handoff | null>(null);
    const [entrance, setEntrance] = useState<Handoff | null>(null);
    const articleRef = useRef<HTMLElement>(null);
    const author = authorName(work.author);
    const chapter = work.chapters.find(candidate => candidate.chapter_number === current);
    const previous = work.chapters.find(candidate => candidate.chapter_number === current - 1);
    const next = work.chapters.find(candidate => candidate.chapter_number === current + 1);
    useChapter(work.id, previous?.chapter_number ?? 0);
    useChapter(work.id, next?.chapter_number ?? 0);
    const shown = entire ? work.chapters : work.chapters.filter(candidate => candidate.chapter_number === current);
    const paged = settings.layout === "pages" && !entire && chapter !== undefined;
    const total = Math.max(work.chapter_count, current);
    const commentTarget: CommentTarget =
        entire || chapter === undefined
            ? { kind: "story", workId: work.id }
            : { kind: "chapter", workId: work.id, chapterId: chapter.id };
    const commentCount =
        entire || chapter === undefined
            ? work.comment_count - work.chapters.reduce((sum, item) => sum + item.comment_count, 0)
            : chapter.comment_count;

    if (view !== shownView) {
        setShownView(view);
        setEntrance(leaving !== null && leaving.chapter === current ? leaving : null);
        setLeaving(null);
    }

    useLayoutEffect(() => {
        window.scrollTo(0, 0);
    }, [current, entire]);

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
                                        progress={work.reading_progress}
                                        current={entire ? undefined : current}
                                    />
                                </nav>
                            )}
                            {panel === "text" && <ReaderSettingsPanel settings={settings} onChange={update} />}
                            {panel === "note" && (
                                <TapedNote tone="butter" className={styles.taped}>
                                    <h2 className={styles.noteTitle}>A note from {author}</h2>
                                    <p dir="auto">{work.notes}</p>
                                </TapedNote>
                            )}
                        </div>
                    )}
                </div>

                {work.status === "draft" && (
                    <Banner tone="info">This story is a draft. Only you can see it until you publish it.</Banner>
                )}

                {paged ? (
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
                            onBeforeFirst={
                                previous === undefined
                                    ? undefined
                                    : from => {
                                          setLeaving({ chapter: previous.chapter_number, from, direction: "back" });
                                          navigate(chapterHref(work.id, previous.chapter_number));
                                      }
                            }
                            onAfterLast={
                                next === undefined
                                    ? undefined
                                    : from => {
                                          setLeaving({ chapter: next.chapter_number, from, direction: "forward" });
                                          navigate(chapterHref(work.id, next.chapter_number));
                                      }
                            }
                            footer={(place, pageJump) => {
                                const percent = Math.round(((current - 1 + place.fraction) / total) * 100);

                                return (
                                    <div className={styles.footer}>
                                        <svg
                                            aria-hidden="true"
                                            className={styles.wave}
                                            viewBox="0 0 400 10"
                                            preserveAspectRatio="none"
                                        >
                                            <path className={styles.waveRest} d={WAVE} />
                                            <path
                                                className={styles.waveDone}
                                                d={WAVE}
                                                pathLength={100}
                                                strokeDasharray={`${percent} 100`}
                                            />
                                        </svg>
                                        <div className={styles.where}>
                                            {pageJump}
                                            <span>
                                                {readingPlace(current, work).label},{" "}
                                                {timeLeftInChapter(chapter.word_count, place.fraction)}
                                            </span>
                                        </div>
                                    </div>
                                );
                            }}
                        >
                            <ReaderText settings={settings}>
                                <h1 className={styles.title} dir="auto">
                                    {chapterTitle(chapter)}
                                </h1>
                                <ChapterText workId={work.id} chapter={chapter} titled={false} />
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
                                    <ChapterText key={item.id} workId={work.id} chapter={item} titled={entire} />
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
