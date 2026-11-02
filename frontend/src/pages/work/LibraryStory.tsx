import { Fragment } from "react";
import { Link } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { CharacterLine } from "../../components/CharacterLine/CharacterLine";
import { CommentsSection } from "../../components/CommentsSection/CommentsSection";
import { ContentsList } from "../../components/library/ContentsList/ContentsList";
import { DueStamp } from "../../components/library/DueStamp/DueStamp";
import { Polaroid } from "../../components/library/Polaroid/Polaroid";
import { RatingStamp } from "../../components/library/RatingStamp/RatingStamp";
import { TapedNote } from "../../components/library/TapedNote/TapedNote";
import { TagList } from "../../components/TagList/TagList";
import {
    authorName,
    categoryHref,
    countFormat,
    formatDate,
    languageName,
    lengthLine,
    WARNING_LABELS,
} from "../../domain/works";
import { useLanguages } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import type { WorkDetail } from "../../types/api";
import styles from "./LibraryStory.module.css";
import { StoryActions } from "./StoryActions";

export type LibraryStoryProps = {
    work: WorkDetail;
};

export function LibraryStory({ work }: LibraryStoryProps) {
    const { user } = useAuth();
    const { languages } = useLanguages();
    const author = authorName(work.author);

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
            </nav>

            <article aria-labelledby="story-title" className={styles.card}>
                <span aria-hidden="true" className={styles.margin} />
                <div className={styles.details}>
                    <p className={styles.filed}>
                        Filed under {work.categories.map(category => category.name).join(" and ")}
                    </p>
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
                        {work.characters.length > 0 && (
                            <>
                                <dt>Characters</dt>
                                <dd>
                                    <CharacterLine characters={work.characters} />
                                </dd>
                            </>
                        )}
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
                        <StoryActions work={work} isAuthor={user !== null && user.id === work.author.id} />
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
                    {work.chapters.length === 0 ? (
                        <p>This story has no chapters yet.</p>
                    ) : (
                        <ContentsList workId={work.id} chapters={work.chapters} progress={work.reading_progress} />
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
                        </dl>
                    </section>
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
