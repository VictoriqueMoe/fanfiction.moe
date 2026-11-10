import { Link } from "react-router";
import { hasRealWarnings, lengthLine, storyHref, timeAgo, WARNING_LABELS } from "../../../domain/works";
import type { WorkSummary } from "../../../types/api";
import { AuthorLink } from "../../AuthorLink/AuthorLink";
import { CharacterLine } from "../../CharacterLine/CharacterLine";
import { DueStamp } from "../DueStamp/DueStamp";
import { Polaroid } from "../Polaroid/Polaroid";
import { RatingStamp } from "../RatingStamp/RatingStamp";
import styles from "./IndexCard.module.css";

export type IndexCardProps = {
    work: WorkSummary;
    now: Date;
};

export function IndexCard({ work, now }: IndexCardProps) {
    const cover = work.cover_thumbnail_url ?? work.cover_image_url;
    const warnings = hasRealWarnings(work.warnings)
        ? work.warnings.filter(warning => warning !== "none_apply").map(warning => WARNING_LABELS[warning])
        : [];

    return (
        <article className={styles.card} aria-labelledby={`card-${work.id}`}>
            <span aria-hidden="true" className={styles.margin} />
            <div className={styles.head}>
                <div className={styles.heading}>
                    <p className={styles.fandom}>
                        {work.categories.length === 0
                            ? "No fandom"
                            : work.categories.map(category => category.name).join(" and ")}
                    </p>
                    <h3 id={`card-${work.id}`} className={styles.title}>
                        <Link to={storyHref(work.id)} dir="auto">
                            {work.title}
                        </Link>
                    </h3>
                    <p>
                        by <AuthorLink author={work.author} />
                    </p>
                </div>
                <div className={styles.marks}>
                    {cover !== undefined && <Polaroid src={cover} fastener="clip" className={styles.polaroid} />}
                    <RatingStamp
                        rating={work.rating}
                        size="small"
                        className={cover === undefined ? undefined : styles.overPhoto}
                    />
                </div>
            </div>
            <div className={styles.cast}>
                <CharacterLine characters={work.characters} />
            </div>
            {warnings.length > 0 && (
                <p className={styles.warnings}>
                    <span className="visually-hidden">Warnings: </span>
                    {warnings.join(", ")}
                </p>
            )}
            <p className={styles.summary} dir="auto">
                {work.summary}
            </p>
            {work.genres.length > 0 && (
                <p className={styles.genres}>
                    <span className="visually-hidden">Genres: </span>
                    {work.genres.join(", ")}
                </p>
            )}
            <div className={styles.foot}>
                <span className={styles.length}>{lengthLine(work)}</span>
                <DueStamp>returned {timeAgo(work.updated_at, now)}</DueStamp>
            </div>
        </article>
    );
}
