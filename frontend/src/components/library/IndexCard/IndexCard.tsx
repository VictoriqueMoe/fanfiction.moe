import { Link } from "react-router";
import { authorName, lengthLine, storyHref, timeAgo } from "../../../domain/works";
import type { WorkSummary } from "../../../types/api";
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

    return (
        <article className={styles.card} aria-labelledby={`card-${work.id}`}>
            <span aria-hidden="true" className={styles.margin} />
            <div className={styles.head}>
                <div className={styles.heading}>
                    <p className={styles.fandom}>{work.categories.map(category => category.name).join(" and ")}</p>
                    <h3 id={`card-${work.id}`} className={styles.title}>
                        <Link to={storyHref(work.id)} dir="auto">
                            {work.title}
                        </Link>
                    </h3>
                    <p>
                        by <span dir="auto">{authorName(work.author)}</span>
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
            <p className={styles.summary} dir="auto">
                {work.summary}
            </p>
            <div className={styles.foot}>
                <span className={styles.length}>{lengthLine(work)}</span>
                <DueStamp>returned {timeAgo(work.updated_at, now)}</DueStamp>
            </div>
        </article>
    );
}
