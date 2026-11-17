import { Link } from "react-router";
import { AuthorLink } from "../../components/AuthorLink/AuthorLink";
import { storyHref } from "../../domain/works";
import type { WorkDetail } from "../../types/api";
import styles from "./LibraryStory.module.css";

export type RelatedStoriesProps = {
    work: WorkDetail;
};

export function RelatedStories({ work }: RelatedStoriesProps) {
    if (work.inspired_by.length === 0) {
        return null;
    }

    return (
        <section aria-labelledby="inspired-title" className={styles.bookCard}>
            <h2 id="inspired-title" className={styles.heading}>
                Related stories
            </h2>
            <ul className={styles.seriesList}>
                {work.inspired_by.map(inspiration => (
                    <li key={inspiration.id}>
                        Inspired by{" "}
                        <Link to={storyHref(inspiration.id)} dir="auto">
                            {inspiration.title}
                        </Link>{" "}
                        by <AuthorLink author={inspiration.author} />
                    </li>
                ))}
            </ul>
        </section>
    );
}
