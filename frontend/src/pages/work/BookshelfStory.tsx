import { Fragment } from "react";
import { Link } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { BookCover } from "../../components/bookshelf/BookCover/BookCover";
import { ChapterIndex } from "../../components/bookshelf/ChapterIndex/ChapterIndex";
import { CharacterLine } from "../../components/CharacterLine/CharacterLine";
import { CommentsSection } from "../../components/CommentsSection/CommentsSection";
import { TagList } from "../../components/TagList/TagList";
import {
    authorName,
    categoryHref,
    chapterProgress,
    countFormat,
    formatDate,
    languageName,
    RATING_LABELS,
    WARNING_LABELS,
} from "../../domain/works";
import { useLanguages } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import type { WorkDetail } from "../../types/api";
import styles from "./BookshelfStory.module.css";
import { StoryActions } from "./StoryActions";

export type BookshelfStoryProps = {
    work: WorkDetail;
};

export function BookshelfStory({ work }: BookshelfStoryProps) {
    const { user } = useAuth();
    const { languages } = useLanguages();
    const author = authorName(work.author);
    const facts: readonly [string, string][] = [
        ["Rating", RATING_LABELS[work.rating]],
        ["Warnings", work.warnings.map(warning => WARNING_LABELS[warning]).join(", ")],
        ["Words", countFormat.format(work.word_count)],
        ["Chapters", chapterProgress(work)],
        ["Language", languageName(work.language, languages)],
        ["Updated", formatDate(work.updated_at)],
        ["Hits", countFormat.format(work.view_count)],
    ];

    return (
        <div className={styles.page}>
            {work.status === "draft" && (
                <Banner tone="info">This story is a draft. Only you can see it until you publish it.</Banner>
            )}

            <section aria-labelledby="story-title" className={styles.top}>
                <BookCover work={work} size="large" />

                <div className={styles.info}>
                    <nav aria-label="Breadcrumb" className={styles.crumbs}>
                        <Link to="/browse">Shelves</Link>
                        {work.categories.map(category => (
                            <Fragment key={category.id}>
                                {" / "}
                                <Link to={categoryHref(category)}>{category.name}</Link>
                            </Fragment>
                        ))}
                    </nav>
                    <h1 id="story-title" className={styles.title} dir="auto">
                        {work.title}
                    </h1>
                    <p className={styles.byline}>
                        by <span dir="auto">{author}</span>
                        {work.visibility === "registered" && ", for members only"}
                    </p>
                    {work.summary !== "" && (
                        <p className={styles.summary} dir="auto">
                            {work.summary}
                        </p>
                    )}
                    <dl className={styles.facts}>
                        {facts.map(([label, value]) => (
                            <div key={label}>
                                <dt>{label}</dt>
                                <dd>{value}</dd>
                            </div>
                        ))}
                    </dl>
                    {work.characters.length > 0 && (
                        <div className={styles.line}>
                            <span className={styles.label}>Characters</span>
                            <CharacterLine characters={work.characters} />
                        </div>
                    )}
                    {work.genres.length > 0 && (
                        <div className={styles.line}>
                            <span className={styles.label}>Genres</span>
                            <span>{work.genres.join(", ")}</span>
                        </div>
                    )}
                    {work.tags.length > 0 && (
                        <div className={styles.line}>
                            <span className={styles.label}>Tags</span>
                            <TagList compact groups={[{ kind: "freeform", label: "Tag", tags: work.tags }]} />
                        </div>
                    )}
                    <div className={styles.actions}>
                        <StoryActions work={work} isAuthor={user !== null && user.id === work.author.id} />
                    </div>
                </div>

                <nav aria-labelledby="contents-title" className={styles.contents}>
                    <h2 id="contents-title" className={styles.heading}>
                        Contents
                    </h2>
                    {work.chapters.length === 0 ? (
                        <p>This story has no chapters yet.</p>
                    ) : (
                        <ChapterIndex workId={work.id} chapters={work.chapters} progress={work.reading_progress} />
                    )}
                </nav>
            </section>

            {work.notes !== "" && (
                <section aria-labelledby="notes-title" className={styles.notes}>
                    <h2 id="notes-title" className={styles.heading}>
                        Notes from {author}
                    </h2>
                    <p dir="auto">{work.notes}</p>
                </section>
            )}

            {work.status !== "draft" && (
                <div id="comments">
                    <CommentsSection workId={work.id} blocked={work.viewer_blocked} />
                </div>
            )}
        </div>
    );
}
