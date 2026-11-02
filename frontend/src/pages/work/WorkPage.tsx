import { useState } from "react";
import { Link, Navigate, useParams, useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { ChapterBody } from "../../components/ChapterBody/ChapterBody";
import { ChapterNav } from "../../components/ChapterNav/ChapterNav";
import { CommentsSection } from "../../components/CommentsSection/CommentsSection";
import { ReaderSettingsPanel } from "../../components/ReaderSettingsPanel/ReaderSettingsPanel";
import { ReadLimitNotice } from "../../components/ReadLimitNotice/ReadLimitNotice";
import { StatusPage } from "../../components/StatusPage/StatusPage";
import { ToggleGroup, type ToggleOption } from "../../components/ToggleGroup/ToggleGroup";
import { WorkMeta } from "../../components/WorkMeta/WorkMeta";
import { authorName, chapterHref, chapterLabel, RATING_LABELS } from "../../domain/works";
import { useChapter, useWork } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import { useReaderSettings } from "../../hooks/useReaderSettings";
import type { ChapterSummary, WorkDetail } from "../../types/api";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./WorkPage.module.css";

type ViewMode = "chapter" | "entire";

const VIEW_OPTIONS: readonly ToggleOption<ViewMode>[] = [
    { value: "chapter", label: "Chapter by chapter" },
    { value: "entire", label: "Entire story" },
];

type ChapterTextProps = {
    workId: string;
    chapter: ChapterSummary;
    titled: boolean;
};

function ChapterText({ workId, chapter, titled }: ChapterTextProps) {
    const loaded = useChapter(workId, chapter.chapter_number);

    return (
        <section aria-labelledby={`chapter-${chapter.chapter_number}`} className={styles.chapter}>
            <h2
                id={`chapter-${chapter.chapter_number}`}
                className={titled ? styles.chapterTitle : "visually-hidden"}
                dir="auto"
            >
                {chapterLabel(chapter)}
            </h2>
            {loaded.error !== null && (
                <ReadLimitNotice error={loaded.error}>
                    <Banner tone="danger">{errorMessage(loaded.error, "This chapter could not be loaded.")}</Banner>
                </ReadLimitNotice>
            )}
            {loaded.loading && <p role="status">Loading chapter…</p>}
            {loaded.chapter !== null && <ChapterBody html={loaded.chapter.body} />}
        </section>
    );
}

function needsAdultGate(work: WorkDetail, signedIn: boolean): boolean {
    return !signedIn && (work.rating === "mature" || work.rating === "explicit");
}

export function WorkPage() {
    const { workId = "", chapterNumber } = useParams();
    const [searchParams, setSearchParams] = useSearchParams();
    const { user } = useAuth();
    const { work, loading, error } = useWork(workId);
    const { settings, update } = useReaderSettings();
    const [settingsOpen, setSettingsOpen] = useState(false);
    const [adultConfirmed, setAdultConfirmed] = useState(false);

    if (errorStatus(error) === 404 || errorStatus(error) === 400) {
        return <NotFoundPage />;
    }

    if (work === null) {
        return (
            <div className={styles.page}>
                {error !== null && (
                    <ReadLimitNotice error={error}>
                        <Banner tone="danger">{errorMessage(error, "The story could not be loaded.")}</Banner>
                    </ReadLimitNotice>
                )}
                {loading && <p role="status">Loading story…</p>}
            </div>
        );
    }

    if (needsAdultGate(work, user !== null) && !adultConfirmed) {
        return (
            <StatusPage
                title={`This story is rated ${RATING_LABELS[work.rating]}`}
                actions={
                    <>
                        <Button
                            variant="primary"
                            onClick={() => {
                                setAdultConfirmed(true);
                            }}
                        >
                            I am an adult, show the story
                        </Button>
                        <ButtonLink to="/browse">Go back to browsing</ButtonLink>
                    </>
                }
            >
                <p>It may contain adult content. Only continue if you are old enough to read it where you live.</p>
            </StatusPage>
        );
    }

    const view: ViewMode = searchParams.get("view") === "entire" ? "entire" : "chapter";
    const current = Number(chapterNumber ?? "1");
    const isAuthor = user !== null && user.id === work.author.id;

    if (work.chapters.length > 0 && !work.chapters.some(chapter => chapter.chapter_number === current)) {
        return <Navigate to={chapterHref(work.id, 1)} replace />;
    }

    const shown =
        view === "entire" ? work.chapters : work.chapters.filter(chapter => chapter.chapter_number === current);
    const resume = work.reading_progress > 1 && current === 1 && view === "chapter" ? work.reading_progress : 0;

    return (
        <article className={styles.page} aria-labelledby="work-title">
            <div className={styles.toolbar}>
                {work.chapters.length > 1 && (
                    <ToggleGroup
                        label="How to read"
                        options={VIEW_OPTIONS}
                        value={view}
                        onChange={next => {
                            setSearchParams(next === "entire" ? { view: "entire" } : {});
                        }}
                    />
                )}
                <div className={styles.tools}>
                    <Button
                        size="small"
                        aria-expanded={settingsOpen}
                        aria-controls="reader-settings"
                        onClick={() => {
                            setSettingsOpen(!settingsOpen);
                        }}
                    >
                        Reader settings
                    </Button>
                    {isAuthor && (
                        <>
                            <ButtonLink to={`/stories/${work.id}/edit`} size="small">
                                Edit story
                            </ButtonLink>
                            {view === "chapter" && work.chapters.length > 0 && (
                                <ButtonLink to={`${chapterHref(work.id, current)}/edit`} size="small">
                                    Edit chapter
                                </ButtonLink>
                            )}
                            <ButtonLink to={`/stories/${work.id}/chapters/new`} size="small">
                                Add a chapter
                            </ButtonLink>
                        </>
                    )}
                </div>
            </div>

            {settingsOpen && (
                <div id="reader-settings">
                    <ReaderSettingsPanel settings={settings} onChange={update} />
                </div>
            )}

            {work.status === "draft" && (
                <Banner tone="info">This story is a draft. Only you can see it until you publish it.</Banner>
            )}

            <WorkMeta work={work} />

            <header className={styles.preface}>
                <h1 id="work-title" className={styles.title} dir="auto">
                    {work.title}
                </h1>
                <p className={styles.byline}>
                    by <span dir="auto">{authorName(work.author)}</span>
                    {work.visibility === "registered" && <> · Members only</>}
                </p>
                {work.summary !== "" && (
                    <section aria-labelledby="summary-title" className={styles.block}>
                        <h2 id="summary-title" className={styles.blockTitle}>
                            Summary
                        </h2>
                        <p dir="auto">{work.summary}</p>
                    </section>
                )}
                {work.notes !== "" && (
                    <section aria-labelledby="notes-title" className={styles.block}>
                        <h2 id="notes-title" className={styles.blockTitle}>
                            Notes
                        </h2>
                        <p dir="auto">{work.notes}</p>
                    </section>
                )}
            </header>

            {resume > 0 && (
                <p>
                    You were reading chapter {resume}.{" "}
                    <Link to={chapterHref(work.id, resume)}>Carry on from there</Link>
                </p>
            )}

            {view === "chapter" && <ChapterNav workId={work.id} chapters={work.chapters} current={current} />}

            <div
                className={styles.text}
                data-typeface={settings.typeface}
                data-size={settings.size}
                data-measure={settings.measure}
                data-leading={settings.leading}
            >
                {work.chapters.length === 0 && <p>This story has no chapters yet.</p>}
                {shown.map(chapter => (
                    <ChapterText
                        key={chapter.id}
                        workId={work.id}
                        chapter={chapter}
                        titled={work.chapters.length > 1 || chapter.title !== ""}
                    />
                ))}
            </div>

            {view === "chapter" && <ChapterNav workId={work.id} chapters={work.chapters} current={current} />}

            {work.status !== "draft" && <CommentsSection workId={work.id} blocked={work.viewer_blocked} />}
        </article>
    );
}
