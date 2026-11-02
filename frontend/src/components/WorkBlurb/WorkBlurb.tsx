import { Link } from "react-router";
import { authorName, hasRealWarnings, storyHref, WARNING_LABELS, workState } from "../../domain/works";
import type { WorkSummary } from "../../types/api";
import { CategoryLinks } from "../CategoryLinks/CategoryLinks";
import { CharacterLine } from "../CharacterLine/CharacterLine";
import { RatingMark } from "../RatingMark/RatingMark";
import { TagList } from "../TagList/TagList";
import { WorkStats } from "../WorkStats/WorkStats";
import styles from "./WorkBlurb.module.css";

export type WorkBlurbProps = {
    work: WorkSummary;
};

export function WorkBlurb({ work }: WorkBlurbProps) {
    const warnings = hasRealWarnings(work.warnings)
        ? work.warnings.filter(warning => warning !== "none_apply").map(warning => WARNING_LABELS[warning])
        : [];

    return (
        <article className={styles.blurb} aria-labelledby={`work-${work.id}`}>
            <header className={styles.header}>
                <div className={styles.heading}>
                    <h3 id={`work-${work.id}`} className={styles.title}>
                        <Link to={storyHref(work.id)} dir="auto">
                            {work.title}
                        </Link>
                    </h3>
                    <p className={styles.byline}>
                        by{" "}
                        <span className={styles.author} dir="auto">
                            {authorName(work.author)}
                        </span>
                    </p>
                </div>
                <div className={styles.marks}>
                    <RatingMark rating={work.rating} filled className={styles.ribbon} />
                    <p className={styles.state}>
                        {workState(work)}
                        {work.visibility === "registered" && <span className={styles.members}>Members only</span>}
                    </p>
                </div>
            </header>

            <CategoryLinks categories={work.categories} />

            <CharacterLine characters={work.characters} />

            {warnings.length > 0 && (
                <TagList compact groups={[{ kind: "warning", label: "Warning", tags: warnings }]} />
            )}

            <p className={styles.summary} dir="auto">
                {work.summary}
            </p>

            <div className={styles.footer}>
                <p className={styles.genres}>
                    <span className="visually-hidden">Genres: </span>
                    {work.genres.join(", ")}
                </p>
                <TagList compact groups={[{ kind: "freeform", label: "Tag", tags: work.tags }]} />
            </div>

            <WorkStats work={work} />
        </article>
    );
}
