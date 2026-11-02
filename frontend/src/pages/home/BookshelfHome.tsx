import { Link } from "react-router";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { BookCover } from "../../components/bookshelf/BookCover/BookCover";
import { ContinueCard } from "../../components/bookshelf/ContinueCard/ContinueCard";
import { Shelf } from "../../components/bookshelf/Shelf/Shelf";
import { LOOK_COPY } from "../../domain/look";
import { storyHref } from "../../domain/works";
import type { MediaType, ReadingItem, WorkSummary } from "../../types/api";
import styles from "./BookshelfHome.module.css";

export type BookshelfHomeProps = {
    description: string;
    reader: string | null;
    works: readonly WorkSummary[];
    loaded: boolean;
    mediaTypes: readonly MediaType[];
    universes: MediaType | null;
    reading: readonly ReadingItem[];
};

export function BookshelfHome({
    description,
    reader,
    works,
    loaded,
    mediaTypes,
    universes,
    reading,
}: BookshelfHomeProps) {
    const copy = LOOK_COPY.bookshelf;
    const shelves = universes === null ? mediaTypes : [...mediaTypes, universes];

    return (
        <div className={styles.page}>
            <section aria-labelledby="home-title" className={styles.hello}>
                <h1 id="home-title" className={styles.title} dir="auto">
                    {description === "" ? "Stories, shelved by fandom" : description}
                </h1>
                <p className={styles.lede}>Read and post fanfiction that is never scraped, sold or used to train AI.</p>
                <nav aria-label="Shelves" className={styles.labels}>
                    {shelves.map(shelf => (
                        <Link
                            key={shelf.slug}
                            to={shelf.slug === universes?.slug ? "/browse" : `/browse/${shelf.slug}`}
                        >
                            {shelf.name}
                        </Link>
                    ))}
                </nav>
            </section>

            {reader !== null && reading.length > 0 && (
                <section aria-labelledby="continue-title" className={styles.section}>
                    <div className={styles.head}>
                        <h2 id="continue-title" className={styles.sectionTitle}>
                            {copy.continueReading}
                        </h2>
                        <span className={styles.note}>Pick up where you stopped.</span>
                    </div>
                    <ul className={styles.continue}>
                        {reading.map(item => (
                            <li key={item.fanfic.id}>
                                <ContinueCard item={item} />
                            </li>
                        ))}
                    </ul>
                </section>
            )}

            <Shelf
                id="new-shelf"
                title={copy.recentlyUpdated}
                note="Newest first, across every fandom"
                more={{ to: "/search", label: "The whole shelf" }}
            >
                {works.map(work => (
                    <li key={work.id}>
                        <Link to={storyHref(work.id)} aria-label={work.title}>
                            <BookCover work={work} size="shelf" />
                        </Link>
                    </li>
                ))}
            </Shelf>
            {loaded && works.length === 0 && (
                <p className={styles.note}>The shelves are empty. Post the first story.</p>
            )}

            {reader === null && (
                <div className={styles.join}>
                    <ButtonLink to="/register" variant="primary" size="large">
                        Make an account
                    </ButtonLink>
                    <span className={styles.note}>Accounts keep your place in every story you read.</span>
                </div>
            )}
        </div>
    );
}
