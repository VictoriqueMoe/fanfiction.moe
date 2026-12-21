import { Link } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { AnnouncementNote } from "../../components/library/AnnouncementNote/AnnouncementNote";
import { AppNote } from "../../components/library/AppNote/AppNote";
import { BorrowerCard } from "../../components/library/BorrowerCard/BorrowerCard";
import { CardShelf } from "../../components/library/CardShelf/CardShelf";
import { CatalogueCabinet } from "../../components/library/CatalogueCabinet/CatalogueCabinet";
import { NotePin } from "../../components/library/NotePin/NotePin";
import { WavyUnderline } from "../../components/library/WavyUnderline/WavyUnderline";
import { ReadLimitNotice } from "../../components/ReadLimitNotice/ReadLimitNotice";
import { SITE_COPY } from "../../domain/siteCopy";
import { errorMessage } from "../../utils/errorMessage";
import { catalogueDrawers } from "./catalogueDrawers";
import { type LibraryHomeProps, SHOWN_CARDS } from "./LibraryHome";
import styles from "./MobileLibraryHome.module.css";

export function MobileLibraryHome({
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
                <h1 id="home-title" className={styles.title} dir="auto">
                    {description === "" ? SITE_COPY.homeTitle : description}
                </h1>
                <p className={styles.lede}>{SITE_COPY.homeLede}</p>
                <div className={styles.actions}>
                    <ButtonLink to="/browse" variant="primary">
                        {SITE_COPY.browse}
                    </ButtonLink>
                    <ButtonLink to="/stories/new">{SITE_COPY.post}</ButtonLink>
                </div>
                {announcement !== null && (
                    <AnnouncementNote announcement={announcement} onDismiss={onDismissAnnouncement} />
                )}
                <AppNote />
            </section>

            {reader !== null && (
                <section aria-label="Your desk" className={styles.desk}>
                    <BorrowerCard title={SITE_COPY.continueReading} borrower={reader} items={reading} />
                    {notes.length > 0 && (
                        <div aria-label="Newest notes for you" role="group" className={styles.notes}>
                            {notes.map(note => (
                                <NotePin key={note.id} notification={note} now={now} />
                            ))}
                            <Link to="/notifications" className={styles.allNotes}>
                                Every note
                            </Link>
                        </div>
                    )}
                </section>
            )}

            <section aria-labelledby="catalogue-title" className={styles.section}>
                <h2 id="catalogue-title" className={styles.sectionTitle}>
                    The card catalogue
                    <WavyUnderline tone={2} />
                </h2>
                <CatalogueCabinet drawers={catalogueDrawers(mediaTypes, universes, noFandom)} />
            </section>

            <section aria-labelledby="returned-title" className={styles.section}>
                <h2 id="returned-title" className={styles.sectionTitle}>
                    {SITE_COPY.recentlyUpdated}
                    <WavyUnderline tone={3} />
                </h2>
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
