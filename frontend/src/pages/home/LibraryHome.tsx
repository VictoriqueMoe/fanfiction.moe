import { Link } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { AnnouncementNote } from "../../components/library/AnnouncementNote/AnnouncementNote";
import { AppNote } from "../../components/library/AppNote/AppNote";
import { BorrowerCard } from "../../components/library/BorrowerCard/BorrowerCard";
import { CatalogueCabinet } from "../../components/library/CatalogueCabinet/CatalogueCabinet";
import { CardShelf } from "../../components/library/CardShelf/CardShelf";
import { NotePin } from "../../components/library/NotePin/NotePin";
import { WavyUnderline } from "../../components/library/WavyUnderline/WavyUnderline";
import { ReadLimitNotice } from "../../components/ReadLimitNotice/ReadLimitNotice";
import { SITE_COPY } from "../../domain/siteCopy";
import type { Announcement, AppNotification, MediaType, ReadingItem, WorkSummary } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { catalogueDrawers } from "./catalogueDrawers";
import styles from "./LibraryHome.module.css";

export type LibraryHomeProps = {
    description: string;
    reader: string | null;
    works: readonly WorkSummary[];
    loaded: boolean;
    worksError: Error | null;
    mediaTypes: readonly MediaType[];
    universes: MediaType | null;
    noFandom: MediaType | null;
    reading: readonly ReadingItem[];
    notes: readonly AppNotification[];
    now: Date;
    announcement: Announcement | null;
    onDismissAnnouncement: (id: string) => void;
};

export const SHOWN_CARDS = 12;

export function LibraryHome({
    description,
    reader,
    works,
    loaded,
    worksError,
    mediaTypes,
    universes,
    noFandom,
    reading,
    notes,
    now,
    announcement,
    onDismissAnnouncement,
}: LibraryHomeProps) {
    return (
        <div className={styles.page}>
            <section aria-labelledby="home-title" className={styles.hello}>
                <div className={styles.intro}>
                    <h1 id="home-title" className={styles.title} dir="auto">
                        {description === "" ? SITE_COPY.homeTitle : description}
                    </h1>
                    <p className={styles.lede}>{SITE_COPY.homeLede}</p>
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
                    <AppNote />
                    {reader !== null && notes.length > 0 && (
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
                {reader !== null && (
                    <div className={styles.desk}>
                        <BorrowerCard title={SITE_COPY.continueReading} borrower={reader} items={reading} />
                    </div>
                )}
            </section>

            <section aria-labelledby="catalogue-title" className={styles.section}>
                <h2 id="catalogue-title" className={styles.sectionTitle}>
                    The card catalogue
                    <WavyUnderline tone={2} />
                </h2>
                <CatalogueCabinet drawers={catalogueDrawers(mediaTypes, universes, noFandom)} />
            </section>

            <section aria-labelledby="returned-title" className={styles.section}>
                <div className={styles.sectionHead}>
                    <h2 id="returned-title" className={styles.sectionTitle}>
                        {SITE_COPY.recentlyUpdated}
                        <WavyUnderline tone={3} />
                    </h2>
                    <span className={styles.note}>New and updated stories, newest first</span>
                </div>
                {worksError !== null && (
                    <ReadLimitNotice error={worksError}>
                        <Banner tone="danger">{errorMessage(worksError, "The stories could not be loaded.")}</Banner>
                    </ReadLimitNotice>
                )}
                {loaded && works.length === 0 && (
                    <p className={styles.empty}>The shelves are empty. Post the first story.</p>
                )}
                <CardShelf works={works.slice(0, SHOWN_CARDS)} now={now} />
            </section>
        </div>
    );
}
