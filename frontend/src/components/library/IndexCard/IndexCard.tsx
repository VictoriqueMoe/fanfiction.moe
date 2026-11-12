import { Fragment, useState } from "react";
import { Link } from "react-router";
import {
    categoryHref,
    characterGroups,
    hasRealWarnings,
    lengthLine,
    storyHref,
    timeAgo,
    WARNING_LABELS,
} from "../../../domain/works";
import { useOverflowing } from "../../../hooks/useOverflowing";
import type { WorkSummary } from "../../../types/api";
import { AuthorLink } from "../../AuthorLink/AuthorLink";
import { Button } from "../../Button/Button";
import { ButtonLink } from "../../Button/ButtonLink";
import { CharacterLine } from "../../CharacterLine/CharacterLine";
import { Modal } from "../../Modal/Modal";
import { DueStamp } from "../DueStamp/DueStamp";
import { Polaroid } from "../Polaroid/Polaroid";
import { RatingStamp } from "../RatingStamp/RatingStamp";
import { ReadingMark } from "../ReadingMark/ReadingMark";
import styles from "./IndexCard.module.css";

export type IndexCardProps = {
    work: WorkSummary;
    now: Date;
};

export function IndexCard({ work, now }: IndexCardProps) {
    const [summaryRef, clamped] = useOverflowing<HTMLParagraphElement>(work.summary);
    const [reading, setReading] = useState(false);
    const cover = work.cover_thumbnail_url ?? work.cover_image_url;

    const close = () => {
        setReading(false);
    };
    const warnings = hasRealWarnings(work.warnings)
        ? work.warnings.filter(warning => warning !== "none_apply").map(warning => WARNING_LABELS[warning])
        : [];

    return (
        <article className={styles.card} aria-labelledby={`card-${work.id}`}>
            <span aria-hidden="true" className={styles.margin} />
            <div className={styles.head}>
                <div className={styles.heading}>
                    <p className={styles.fandom}>
                        {work.categories.length === 0 ? (
                            <Link to="/browse/other">No fandom</Link>
                        ) : (
                            work.categories.map((category, index) => (
                                <Fragment key={category.id}>
                                    {index > 0 && " and "}
                                    <Link to={categoryHref(category)} dir="auto">
                                        {category.name}
                                    </Link>
                                </Fragment>
                            ))
                        )}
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
                <CharacterLine groups={characterGroups(work.characters, work.pairings)} />
            </div>
            {warnings.length > 0 && (
                <p className={styles.warnings}>
                    <span className="visually-hidden">Warnings: </span>
                    {warnings.join(", ")}
                </p>
            )}
            <div className={styles.blurb}>
                <p ref={summaryRef} className={styles.summary} dir="auto">
                    {work.summary}
                </p>
                {clamped && (
                    <Button
                        size="small"
                        variant="ghost"
                        aria-haspopup="dialog"
                        aria-label={`Full summary of ${work.title}`}
                        className={styles.more}
                        onClick={() => {
                            setReading(true);
                        }}
                    >
                        Full summary
                    </Button>
                )}
            </div>
            {work.genres.length > 0 && (
                <p className={styles.genres}>
                    <span className="visually-hidden">Genres: </span>
                    {work.genres.join(", ")}
                </p>
            )}
            <div className={styles.foot}>
                <span className={styles.length}>{lengthLine(work)}</span>
                <ReadingMark reading={work.viewer_reading} chapterCount={work.chapter_count} />
                <DueStamp>returned {timeAgo(work.updated_at, now)}</DueStamp>
            </div>
            <Modal
                isOpen={reading}
                onClose={close}
                title={work.title}
                footer={
                    <ButtonLink to={storyHref(work.id)} variant="primary">
                        Open the story
                    </ButtonLink>
                }
            >
                <p className={styles.fullSummary} dir="auto">
                    {work.summary}
                </p>
            </Modal>
        </article>
    );
}
