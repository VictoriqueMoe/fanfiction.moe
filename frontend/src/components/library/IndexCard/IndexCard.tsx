import { Fragment, type ReactNode, type RefObject, useRef, useState } from "react";
import { Link } from "react-router";
import {
    categoryHref,
    characterGroups,
    hasRealWarnings,
    languageName,
    lengthLine,
    storyHref,
    timeAgo,
    WARNING_LABELS,
} from "../../../domain/works";
import { useLanguages } from "../../../hooks/queries/works";
import { useOverflowing } from "../../../hooks/useOverflowing";
import { useRowOverflow } from "../../../hooks/useRowOverflow";
import type { WorkSummary } from "../../../types/api";
import { WriterLink } from "../../WriterLink/WriterLink";
import { Button } from "../../Button/Button";
import { ButtonLink } from "../../Button/ButtonLink";
import { CharacterLine } from "../../CharacterLine/CharacterLine";
import { GenreLinks } from "../../GenreLinks/GenreLinks";
import { SimpleText } from "../../SimpleText/SimpleText";
import { DueStamp } from "../DueStamp/DueStamp";
import { Polaroid } from "../Polaroid/Polaroid";
import { RatingStamp } from "../RatingStamp/RatingStamp";
import { ReadingMark } from "../ReadingMark/ReadingMark";
import styles from "./IndexCard.module.css";
import { LiftedCard } from "./LiftedCard";

export type IndexCardProps = {
    work: WorkSummary;
    now: Date;
};

type CardFaceProps = IndexCardProps & {
    idPrefix: string;
    full: boolean;
    summaryRef?: RefObject<HTMLDivElement | null>;
    more?: ReactNode;
};

function CardFace({ work, now, idPrefix, full, summaryRef, more }: CardFaceProps) {
    const version = `${work.id}:${work.edited_at}`;
    const [fandomRef, fandomRow] = useRowOverflow<HTMLParagraphElement>(version);
    const [castRef, castRow] = useRowOverflow<HTMLUListElement>(version);
    const [allFandoms, setAllFandoms] = useState(false);
    const [wholeCast, setWholeCast] = useState(false);
    const { languages } = useLanguages();
    const groups = characterGroups(work.characters, work.pairings);
    const cover = work.cover_thumbnail_url ?? work.cover_image_url;
    const fandomsCut = !full && !allFandoms && fandomRow.hidden > 0;
    const castCut = !full && !wholeCast && castRow.hidden > 0;
    const warnings = hasRealWarnings(work.warnings)
        ? work.warnings.filter(warning => warning !== "none_apply").map(warning => WARNING_LABELS[warning])
        : [];

    return (
        <>
            <span aria-hidden="true" className={styles.margin} />
            <div className={styles.head}>
                <div className={styles.heading}>
                    <div className={styles.fandoms}>
                        <p
                            ref={fandomRef}
                            className={styles.fandom}
                            style={
                                fandomsCut && fandomRow.height !== null ? { maxHeight: fandomRow.height } : undefined
                            }
                        >
                            {work.categories.length === 0 ? (
                                <Link to="/browse/no-fandom">No fandom</Link>
                            ) : (
                                work.categories.map((category, index) => (
                                    <Fragment key={category.id}>
                                        {index > 0 && " "}
                                        <span
                                            className={styles.fandomName}
                                            inert={fandomsCut && index >= work.categories.length - fandomRow.hidden}
                                        >
                                            {index > 0 && "and "}
                                            <Link to={categoryHref(category)} dir="auto">
                                                {category.name}
                                            </Link>
                                        </span>
                                    </Fragment>
                                ))
                            )}
                        </p>
                        {!full && fandomRow.hidden > 0 && (
                            <Button
                                size="small"
                                variant="ghost"
                                className={styles.more}
                                aria-expanded={allFandoms}
                                onClick={() => {
                                    setAllFandoms(!allFandoms);
                                }}
                            >
                                {allFandoms
                                    ? "Show fewer"
                                    : `and ${fandomRow.hidden} more ${fandomRow.hidden === 1 ? "fandom" : "fandoms"}`}
                                {allFandoms && (
                                    <>
                                        {" "}
                                        <span className="visually-hidden">fandoms</span>
                                    </>
                                )}
                            </Button>
                        )}
                    </div>
                    <h3 id={`${idPrefix}-${work.id}`} className={styles.title}>
                        <Link to={storyHref(work.id)} dir="auto">
                            {work.title}
                        </Link>
                    </h3>
                    <p>
                        by <WriterLink story={work} />
                    </p>
                    {work.status === "draft" && (
                        <p className={styles.draft}>
                            <DueStamp>draft, only you can see it</DueStamp>
                        </p>
                    )}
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
                <div
                    className={styles.castLine}
                    style={castCut && castRow.height !== null ? { maxHeight: castRow.height } : undefined}
                >
                    <CharacterLine
                        ref={castRef}
                        groups={groups}
                        shown={castCut ? groups.length - castRow.hidden : groups.length}
                    />
                </div>
                {!full && castRow.hidden > 0 && (
                    <Button
                        size="small"
                        variant="ghost"
                        className={styles.more}
                        aria-expanded={wholeCast}
                        onClick={() => {
                            setWholeCast(!wholeCast);
                        }}
                    >
                        {wholeCast ? "Show fewer" : `+${castRow.hidden} more`}{" "}
                        <span className="visually-hidden">characters and relationships</span>
                    </Button>
                )}
            </div>
            {warnings.length > 0 && (
                <p className={styles.warnings}>
                    <span className="visually-hidden">Warnings: </span>
                    {warnings.join(", ")}
                </p>
            )}
            <div className={styles.blurb}>
                <SimpleText ref={summaryRef} html={work.summary} className={styles.summary} />
                {more}
            </div>
            {work.genres.length > 0 && (
                <p className={styles.genres}>
                    <span className="visually-hidden">Genres: </span>
                    <GenreLinks genres={work.genres} />
                </p>
            )}
            <div className={styles.foot}>
                <span className={styles.length}>
                    {lengthLine(work)}, in{" "}
                    {languageName(work.language, languages)}
                </span>
                <ReadingMark reading={work.viewer_reading} chapterCount={work.chapter_count} />
                <DueStamp>returned {timeAgo(work.updated_at, now)}</DueStamp>
            </div>
        </>
    );
}

export function IndexCard({ work, now }: IndexCardProps) {
    const cardRef = useRef<HTMLElement>(null);
    const [summaryRef, clamped] = useOverflowing<HTMLDivElement>(work.summary);
    const [lifted, setLifted] = useState(false);
    const cardClass = [styles.card, work.status === "draft" && styles.draftCard].filter(Boolean).join(" ");

    return (
        <article ref={cardRef} className={cardClass} aria-labelledby={`card-${work.id}`}>
            <CardFace
                work={work}
                now={now}
                idPrefix="card"
                full={false}
                summaryRef={summaryRef}
                more={
                    clamped && (
                        <Button
                            size="small"
                            variant="ghost"
                            aria-haspopup="dialog"
                            aria-expanded={lifted}
                            aria-label={`Full summary of ${work.title}`}
                            className={styles.more}
                            onClick={() => {
                                setLifted(true);
                            }}
                        >
                            Full summary
                        </Button>
                    )
                }
            />
            {lifted && (
                <LiftedCard
                    anchor={cardRef}
                    labelledBy={`lifted-${work.id}`}
                    onClose={() => {
                        setLifted(false);
                    }}
                    footer={
                        <ButtonLink to={storyHref(work.id)} variant="primary" size="small">
                            Open the story
                        </ButtonLink>
                    }
                >
                    <article className={`${cardClass} ${styles.full}`}>
                        <CardFace work={work} now={now} idPrefix="lifted" full />
                    </article>
                </LiftedCard>
            )}
        </article>
    );
}
