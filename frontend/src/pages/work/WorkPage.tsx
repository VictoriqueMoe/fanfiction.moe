import { useState } from "react";
import { Link, useParams, useSearchParams } from "react-router";
import { Button } from "../../components/Button/Button";
import { ChapterNav } from "../../components/ChapterNav/ChapterNav";
import { TextAreaField } from "../../components/FormField/controls";
import { ReaderSettingsPanel } from "../../components/ReaderSettingsPanel/ReaderSettingsPanel";
import { ToggleGroup, type ToggleOption } from "../../components/ToggleGroup/ToggleGroup";
import { WorkMeta } from "../../components/WorkMeta/WorkMeta";
import { chapterLabel, countFormat, formatDate, storyHref } from "../../domain/works";
import { useReaderSettings } from "../../hooks/useReaderSettings";
import { useSampleWork } from "../../hooks/useSampleArchive";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./WorkPage.module.css";

type ViewMode = "chapter" | "entire";

const VIEW_OPTIONS: readonly ToggleOption<ViewMode>[] = [
    { value: "chapter", label: "Chapter by chapter" },
    { value: "entire", label: "Entire story" },
];

export function WorkPage() {
    const { workId, chapterNumber } = useParams();
    const [searchParams, setSearchParams] = useSearchParams();
    const sample = useSampleWork(workId);
    const { settings, update } = useReaderSettings();
    const [settingsOpen, setSettingsOpen] = useState(false);
    const [kudosLeft, setKudosLeft] = useState(false);
    const [bookmarked, setBookmarked] = useState(false);

    if (sample === null) {
        return <NotFoundPage />;
    }

    const { work, chapters, comments, inspired } = sample;
    const view: ViewMode = searchParams.get("view") === "entire" ? "entire" : "chapter";
    const current = Number(chapterNumber ?? "1");
    const shown = view === "entire" ? chapters : chapters.filter(chapter => chapter.number === current);
    const shownComments = view === "entire" ? comments : comments.filter(comment => comment.chapter === current);
    const kudos = work.kudos + (kudosLeft ? 1 : 0);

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
            </div>

            {settingsOpen && (
                <div id="reader-settings">
                    <ReaderSettingsPanel settings={settings} onChange={update} />
                </div>
            )}

            <WorkMeta work={work} />

            <header className={styles.preface}>
                <h1 id="work-title" className={styles.title} dir="auto">
                    {work.title}
                </h1>
                <p className={styles.byline}>
                    by <Link to={`/users/${work.author}`}>{work.author}</Link>
                </p>
                <section aria-labelledby="summary-title" className={styles.block}>
                    <h2 id="summary-title" className={styles.blockTitle}>
                        Summary
                    </h2>
                    <p dir="auto">{work.summary}</p>
                </section>
                {work.notes !== "" && (
                    <section aria-labelledby="notes-title" className={styles.block}>
                        <h2 id="notes-title" className={styles.blockTitle}>
                            Notes
                        </h2>
                        <p dir="auto">{work.notes}</p>
                    </section>
                )}
            </header>

            {view === "chapter" && <ChapterNav workId={work.id} chapters={work.chapters} current={current} />}

            <div
                className={styles.text}
                data-typeface={settings.typeface}
                data-size={settings.size}
                data-measure={settings.measure}
                data-leading={settings.leading}
            >
                {shown.map(chapter => (
                    <section
                        key={chapter.number}
                        aria-labelledby={`chapter-${chapter.number}`}
                        className={styles.chapter}
                    >
                        {work.chapters.length > 1 && (
                            <h2 id={`chapter-${chapter.number}`} className={styles.chapterTitle} dir="auto">
                                {chapterLabel(chapter)}
                            </h2>
                        )}
                        {chapter.paragraphs.map(paragraph => (
                            <p key={paragraph} dir="auto">
                                {paragraph}
                            </p>
                        ))}
                    </section>
                ))}
            </div>

            {view === "chapter" && <ChapterNav workId={work.id} chapters={work.chapters} current={current} />}

            <section aria-label="Respond to this story" className={styles.respond}>
                <div className={styles.actions}>
                    <Button
                        variant={kudosLeft ? "secondary" : "primary"}
                        aria-pressed={kudosLeft}
                        onClick={() => {
                            setKudosLeft(!kudosLeft);
                        }}
                    >
                        {kudosLeft ? "Kudos left" : "Leave kudos"}
                    </Button>
                    <Button
                        aria-pressed={bookmarked}
                        onClick={() => {
                            setBookmarked(!bookmarked);
                        }}
                    >
                        {bookmarked ? "Bookmarked" : "Bookmark"}
                    </Button>
                    <Button>Subscribe</Button>
                    {work.allow_download && <Button variant="ghost">Download EPUB or HTML</Button>}
                </div>
                <p className={styles.kudos}>{countFormat.format(kudos)} readers left kudos on this story.</p>
            </section>

            {inspired.length > 0 && (
                <section aria-labelledby="inspired-title" className={styles.inspired}>
                    <h2 id="inspired-title" className={styles.commentsTitle}>
                        Stories inspired by this one
                    </h2>
                    <ul className={styles.inspiredList}>
                        {inspired.map(other => (
                            <li key={other.id}>
                                <Link to={storyHref(other.id)}>{other.title}</Link> by {other.author}
                            </li>
                        ))}
                    </ul>
                </section>
            )}

            <section aria-labelledby="comments-title" className={styles.comments}>
                <h2 id="comments-title" className={styles.commentsTitle}>
                    Comments
                    {view === "chapter" && work.chapters.length > 1 ? ` on chapter ${current}` : ""}
                </h2>
                <form
                    className={styles.commentForm}
                    onSubmit={event => {
                        event.preventDefault();
                    }}
                >
                    <TextAreaField label="Add a comment" rows={4} />
                    <div>
                        <Button type="submit" variant="primary">
                            Post comment
                        </Button>
                    </div>
                </form>
                {shownComments.length === 0 ? (
                    <p className={styles.empty}>No comments yet. Tell the author what you thought.</p>
                ) : (
                    <ol className={styles.commentList}>
                        {shownComments.map(comment => (
                            <li key={comment.id} className={styles.comment}>
                                <p className={styles.commentMeta}>
                                    <Link to={`/users/${comment.author}`} className={styles.commentAuthor}>
                                        {comment.author}
                                    </Link>{" "}
                                    <time dateTime={comment.posted_at}>{formatDate(comment.posted_at)}</time>
                                </p>
                                <p dir="auto">{comment.body}</p>
                            </li>
                        ))}
                    </ol>
                )}
            </section>
        </article>
    );
}
