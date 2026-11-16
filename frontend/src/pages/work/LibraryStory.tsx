import { Fragment } from "react";
import { Link } from "react-router";
import { AuthorLink } from "../../components/AuthorLink/AuthorLink";
import { Banner } from "../../components/Banner/Banner";
import { CommentsSection } from "../../components/CommentsSection/CommentsSection";
import { ContentsList } from "../../components/library/ContentsList/ContentsList";
import { DueStamp } from "../../components/library/DueStamp/DueStamp";
import { Polaroid } from "../../components/library/Polaroid/Polaroid";
import { RatingStamp } from "../../components/library/RatingStamp/RatingStamp";
import { ReadingMark } from "../../components/library/ReadingMark/ReadingMark";
import { TapedNote } from "../../components/library/TapedNote/TapedNote";
import { TagList } from "../../components/TagList/TagList";
import {
    authorName,
    categoryHref,
    countFormat,
    formatDate,
    languageName,
    lengthLine,
    readingOf,
    storyHref,
    WARNING_LABELS,
} from "../../domain/works";
import { useMarkRead, useMarkUnread } from "../../hooks/mutations/works";
import { useLanguages } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import type { WorkDetail } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { CastSections } from "./CastSections";
import styles from "./LibraryStory.module.css";
import { StoryActions } from "./StoryActions";

export type LibraryStoryProps = {
    work: WorkDetail;
};

export function LibraryStory({ work }: LibraryStoryProps) {
    const { user } = useAuth();
    const { languages } = useLanguages();
    const markRead = useMarkRead();
    const markUnread = useMarkUnread();
    const author = authorName(work.author);
    const reading = readingOf(work);

    return (
        <div className={styles.page}>
            {work.status === "draft" && (
                <Banner tone="info">This story is a draft. Only you can see it until you publish it.</Banner>
            )}

            <nav aria-label="Breadcrumb" className={styles.crumbs}>
                <Link to="/browse">Card catalogue</Link>
                {work.categories.map(category => (
                    <Fragment key={category.id}>
                        {" / "}
                        <Link to={categoryHref(category)}>{category.name}</Link>
                    </Fragment>
                ))}
                {work.categories.length === 0 && (
                    <>
                        {" / "}
                        <Link to="/browse/no-fandom">No fandom</Link>
                    </>
                )}
            </nav>

            <article aria-labelledby="story-title" className={styles.card}>
                <span aria-hidden="true" className={styles.margin} />
                <div className={styles.details}>
                    {work.categories.length > 0 && (
                        <p className={styles.filed}>
                            Filed under {work.categories.map(category => category.name).join(" and ")}
                        </p>
                    )}
                    <h1 id="story-title" className={styles.title} dir="auto">
                        {work.title}
                    </h1>
                    <p className={styles.byline}>
                        by <AuthorLink author={work.author} />
                        {work.visibility === "registered" && ", for members only"}
                    </p>
                    {work.reading_progress > 0 && (
                        <p className={styles.yourReading}>
                            <ReadingMark reading={reading} chapterCount={work.chapters.length} />
                        </p>
                    )}
                    {work.summary !== "" && (
                        <p className={styles.summary} dir="auto">
                            {work.summary}
                        </p>
                    )}
                    {work.series.length > 0 && (
                        <ul aria-label="Series this story is in" className={styles.inSeries}>
                            {work.series.map(entry => (
                                <li key={entry.id}>
                                    This story is part {entry.position} of {entry.part_count} in the series{" "}
                                    <Link to={`/series/${entry.id}`} dir="auto">
                                        {entry.title}
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    )}
                    <dl className={styles.facts}>
                        <CastSections characters={work.characters} pairings={work.pairings} />
                        <dt>Warnings</dt>
                        <dd>{work.warnings.map(warning => WARNING_LABELS[warning]).join(", ")}</dd>
                        {work.genres.length > 0 && (
                            <>
                                <dt>Genres</dt>
                                <dd>{work.genres.join(", ")}</dd>
                            </>
                        )}
                        {work.tags.length > 0 && (
                            <>
                                <dt>Tags</dt>
                                <dd>
                                    <TagList compact groups={[{ kind: "freeform", label: "Tag", tags: work.tags }]} />
                                </dd>
                            </>
                        )}
                        <dt>Size</dt>
                        <dd>
                            {lengthLine(work)}, in {languageName(work.language, languages)}
                        </dd>
                        <dt>Dates</dt>
                        <dd>
                            posted {formatDate(work.published_at ?? work.created_at)},{" "}
                            <DueStamp>returned {formatDate(work.updated_at)}</DueStamp>
                        </dd>
                    </dl>
                    <div className={styles.actions}>
                        <StoryActions work={work} viewerId={user?.id ?? null} />
                    </div>
                </div>
                <div className={styles.cover}>
                    {work.cover_image_url !== undefined && (
                        <Polaroid
                            src={work.cover_image_url}
                            fastener="tape"
                            caption={`cover by ${author}`}
                            className={styles.polaroid}
                        />
                    )}
                    <RatingStamp
                        rating={work.rating}
                        size="large"
                        className={work.cover_image_url === undefined ? undefined : styles.stampOver}
                    />
                </div>
            </article>

            <div className={styles.lower}>
                <nav aria-labelledby="contents-title" className={styles.contents}>
                    <h2 id="contents-title" className={styles.heading}>
                        Contents
                    </h2>
                    {user !== null && <p className={styles.hint}>Ticked chapters are ones you have read.</p>}
                    {markRead.error !== null && (
                        <Banner tone="danger">
                            {errorMessage(markRead.error, "Those chapters could not be marked as read.")}
                        </Banner>
                    )}
                    {markUnread.error !== null && (
                        <Banner tone="danger">
                            {errorMessage(markUnread.error, "Those chapters could not be marked as unread.")}
                        </Banner>
                    )}
                    {work.chapters.length === 0 ? (
                        <p>This story has no chapters yet.</p>
                    ) : (
                        <ContentsList
                            workId={work.id}
                            chapters={work.chapters}
                            reading={reading}
                            editable={work.can_edit}
                            readUpTo={
                                user === null
                                    ? undefined
                                    : {
                                          mark: chapterNumber => {
                                              markRead.mutate({ workId: work.id, chapterNumber });
                                          },
                                          unmark: chapterNumber => {
                                              markUnread.mutate({ workId: work.id, chapterNumber });
                                          },
                                          pending: markRead.isPending || markUnread.isPending,
                                      }
                            }
                        />
                    )}
                </nav>
                <aside aria-label="About this story" className={styles.side}>
                    <section aria-labelledby="book-card-title" className={styles.bookCard}>
                        <h2 id="book-card-title" className={styles.heading}>
                            Book card
                        </h2>
                        <dl className={styles.cardFacts}>
                            <dt>Read</dt>
                            <dd>{work.view_count === 1 ? "once" : `${countFormat.format(work.view_count)} times`}</dd>
                            <dt>Comments</dt>
                            <dd>{countFormat.format(work.comment_count)}</dd>
                            {work.allow_kudos && (
                                <>
                                    <dt>Kudos</dt>
                                    <dd>{countFormat.format(work.kudos_count)}</dd>
                                </>
                            )}
                            <dt>Bookmarks</dt>
                            <dd>{countFormat.format(work.bookmark_count)}</dd>
                        </dl>
                    </section>
                    {(work.inspired_by.length > 0 || work.inspired.length > 0) && (
                        <section aria-labelledby="inspired-title" className={styles.bookCard}>
                            <h2 id="inspired-title" className={styles.heading}>
                                Related stories
                            </h2>
                            <ul className={styles.seriesList}>
                                {work.inspired_by.map(inspiration => (
                                    <li key={`by:${inspiration.id}`}>
                                        Inspired by{" "}
                                        <Link to={storyHref(inspiration.id)} dir="auto">
                                            {inspiration.title}
                                        </Link>{" "}
                                        by <AuthorLink author={inspiration.author} />
                                    </li>
                                ))}
                                {work.inspired.map(inspiration => (
                                    <li key={`to:${inspiration.id}`}>
                                        Inspired{" "}
                                        <Link to={storyHref(inspiration.id)} dir="auto">
                                            {inspiration.title}
                                        </Link>{" "}
                                        by <AuthorLink author={inspiration.author} />
                                    </li>
                                ))}
                            </ul>
                        </section>
                    )}
                    {work.notes !== "" && (
                        <TapedNote tone="butter">
                            <h2 className={styles.noteTitle}>A note from {author}</h2>
                            <p dir="auto">{work.notes}</p>
                        </TapedNote>
                    )}
                </aside>
            </div>

            {work.status !== "draft" && (
                <div id="comments">
                    <CommentsSection target={{ kind: "story", workId: work.id }} blocked={work.viewer_blocked} />
                </div>
            )}
        </div>
    );
}
