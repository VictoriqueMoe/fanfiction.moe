import { Link } from "react-router";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { BorrowerCard } from "../../components/library/BorrowerCard/BorrowerCard";
import { CatalogueDrawer } from "../../components/library/CatalogueDrawer/CatalogueDrawer";
import { IndexCard } from "../../components/library/IndexCard/IndexCard";
import { NotePin } from "../../components/library/NotePin/NotePin";
import { WavyUnderline } from "../../components/library/WavyUnderline/WavyUnderline";
import { LOOK_COPY } from "../../domain/look";
import { countFormat } from "../../domain/works";
import type { AppNotification, MediaType, ReadingItem, WorkSummary } from "../../types/api";
import styles from "./LibraryHome.module.css";

export type LibraryHomeProps = {
    description: string;
    reader: string | null;
    works: readonly WorkSummary[];
    loaded: boolean;
    mediaTypes: readonly MediaType[];
    universes: MediaType | null;
    reading: readonly ReadingItem[];
    notes: readonly AppNotification[];
    now: Date;
};

const SHOWN_CARDS = 12;

function drawerCount(count: number, universes: boolean): string {
    const noun = universes ? "world" : "fandom";

    return `${countFormat.format(count)} ${count === 1 ? noun : `${noun}s`}`;
}

export function LibraryHome({
    description,
    reader,
    works,
    loaded,
    mediaTypes,
    universes,
    reading,
    notes,
    now,
}: LibraryHomeProps) {
    const copy = LOOK_COPY.library;
    const drawers = universes === null ? mediaTypes : [...mediaTypes, universes];

    return (
        <div className={styles.page}>
            <section aria-labelledby="home-title" className={styles.hello}>
                <div className={styles.intro}>
                    <h1 id="home-title" className={styles.title} dir="auto">
                        {description === "" ? "The library is open~!" : description}
                    </h1>
                    <p className={styles.joke}>
                        <s>A fanfiction archive</s> A fanfiction library nobody gets to scrape :)
                    </p>
                    <p className={styles.lede}>
                        Find stories by fandom and character, keep a card of everything you are reading, and leave notes
                        for the people who wrote them.
                    </p>
                    <div className={styles.actions}>
                        <ButtonLink to="/browse" variant="primary" size="large">
                            Open the card catalogue
                        </ButtonLink>
                        <ButtonLink to="/stories/new" size="large">
                            {copy.post}
                        </ButtonLink>
                    </div>
                </div>
                {reader !== null && (
                    <div className={styles.desk}>
                        <BorrowerCard title={copy.continueReading} borrower={reader} items={reading} />
                        {notes.length > 0 && (
                            <section aria-label="Newest notes for you" className={styles.notes}>
                                {notes.map(note => (
                                    <NotePin key={note.id} notification={note} now={now} />
                                ))}
                                <Link to="/notifications" className={styles.allNotes}>
                                    Every note
                                </Link>
                            </section>
                        )}
                    </div>
                )}
            </section>

            <section aria-labelledby="catalogue-title" className={styles.section}>
                <h2 id="catalogue-title" className={styles.sectionTitle}>
                    The card catalogue
                    <WavyUnderline tone={2} />
                </h2>
                <ul className={styles.drawers}>
                    {drawers.map(drawer => (
                        <li key={drawer.slug}>
                            <CatalogueDrawer
                                to={drawer.slug === universes?.slug ? "/browse" : `/browse/${drawer.slug}`}
                                name={drawer.name}
                                count={drawerCount(drawer.category_count, drawer.slug === universes?.slug)}
                            />
                        </li>
                    ))}
                </ul>
            </section>

            <section aria-labelledby="returned-title" className={styles.section}>
                <div className={styles.sectionHead}>
                    <h2 id="returned-title" className={styles.sectionTitle}>
                        {copy.recentlyUpdated}
                        <WavyUnderline tone={3} />
                    </h2>
                    <span className={styles.note}>New and updated stories, newest first</span>
                </div>
                {loaded && works.length === 0 && (
                    <p className={styles.empty}>The shelves are empty. Post the first story.</p>
                )}
                <ol className={styles.cards}>
                    {works.slice(0, SHOWN_CARDS).map(work => (
                        <li key={work.id}>
                            <IndexCard work={work} now={now} />
                        </li>
                    ))}
                </ol>
            </section>
        </div>
    );
}
