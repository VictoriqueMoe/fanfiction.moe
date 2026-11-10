import { Link } from "react-router";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { AnnouncementNote } from "../../components/library/AnnouncementNote/AnnouncementNote";
import { BorrowerCard } from "../../components/library/BorrowerCard/BorrowerCard";
import { CatalogueCabinet } from "../../components/library/CatalogueCabinet/CatalogueCabinet";
import { CardShelf } from "../../components/library/CardShelf/CardShelf";
import { NotePin } from "../../components/library/NotePin/NotePin";
import { WavyUnderline } from "../../components/library/WavyUnderline/WavyUnderline";
import { SITE_COPY } from "../../domain/siteCopy";
import { counted, countFormat } from "../../domain/works";
import type { Announcement, AppNotification, MediaType, ReadingItem, WorkSummary } from "../../types/api";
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
    announcement: Announcement | null;
    onDismissAnnouncement: (id: string) => void;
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
    announcement,
    onDismissAnnouncement,
}: LibraryHomeProps) {
    const drawers = universes === null ? mediaTypes : [...mediaTypes, universes];

    return (
        <div className={styles.page}>
            <section aria-labelledby="home-title" className={styles.hello}>
                <div className={styles.intro}>
                    <h1 id="home-title" className={styles.title} dir="auto">
                        {description === "" ? "The library is open~!" : description}
                    </h1>
                    <p className={styles.lede}>Finally a Fanfiction library that cares about your privacy.</p>
                    <div className={styles.actions}>
                        <ButtonLink to="/browse" variant="primary" size="large">
                            Open the card catalogue
                        </ButtonLink>
                        <ButtonLink to="/stories/new" size="large">
                            {SITE_COPY.post}
                        </ButtonLink>
                    </div>
                    {announcement !== null && (
                        <AnnouncementNote announcement={announcement} onDismiss={onDismissAnnouncement} />
                    )}
                </div>
                {reader !== null && (
                    <div className={styles.desk}>
                        <BorrowerCard title={SITE_COPY.continueReading} borrower={reader} items={reading} />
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
                <CatalogueCabinet
                    drawers={drawers.map(drawer => ({
                        to: drawer.slug === universes?.slug ? "/browse/universes" : `/browse/${drawer.slug}`,
                        name: drawer.name,
                        count:
                            drawer.slug === "other"
                                ? counted(drawer.story_count, "story", "stories")
                                : drawerCount(drawer.category_count, drawer.slug === universes?.slug),
                    }))}
                />
            </section>

            <section aria-labelledby="returned-title" className={styles.section}>
                <div className={styles.sectionHead}>
                    <h2 id="returned-title" className={styles.sectionTitle}>
                        {SITE_COPY.recentlyUpdated}
                        <WavyUnderline tone={3} />
                    </h2>
                    <span className={styles.note}>New and updated stories, newest first</span>
                </div>
                {loaded && works.length === 0 && (
                    <p className={styles.empty}>The shelves are empty. Post the first story.</p>
                )}
                <CardShelf works={works.slice(0, SHOWN_CARDS)} now={now} />
            </section>
        </div>
    );
}
