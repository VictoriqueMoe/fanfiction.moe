import { Link } from "react-router";
import { chapterHref, readingPlace } from "../../../domain/works";
import type { ReadingItem } from "../../../types/api";
import { BookCover } from "../BookCover/BookCover";
import { ProgressBar } from "../ProgressBar/ProgressBar";
import styles from "./ContinueCard.module.css";

export type ContinueCardProps = {
    item: ReadingItem;
};

export function ContinueCard({ item }: ContinueCardProps) {
    const place = readingPlace(item.chapter_number, item.fanfic);

    return (
        <Link to={chapterHref(item.fanfic.id, item.chapter_number)} className={styles.card}>
            <BookCover work={item.fanfic} size="thumb" />
            <span className={styles.text}>
                <span className={styles.title} dir="auto">
                    {item.fanfic.title}
                </span>
                <span className={styles.fandom}>
                    {item.fanfic.categories.map(category => category.name).join(" and ")}
                </span>
                <ProgressBar percent={place.percent} label={`Progress through ${item.fanfic.title}`} />
                <span className={styles.place}>
                    <span>{place.label}</span>
                    <span className={styles.resume}>Resume</span>
                </span>
            </span>
        </Link>
    );
}
