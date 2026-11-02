import { Link } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { countFormat } from "../../domain/works";
import { useBrowse } from "../../hooks/queries/works";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./BrowsePage.module.css";

export function BrowsePage() {
    const { browse, loading, error } = useBrowse();

    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>Browse</h1>
                <p className={styles.lede}>Pick where the story comes from, then the fandom.</p>
            </header>

            {error !== null && <Banner tone="danger">{errorMessage(error, "Browse could not be loaded.")}</Banner>}
            {loading && <p role="status">Loading…</p>}

            {browse !== null && (
                <>
                    <section aria-labelledby="media-title" className={styles.section}>
                        <h2 id="media-title" className="visually-hidden">
                            Fandoms by media type
                        </h2>
                        <ul className={styles.mediaList}>
                            {browse.media_types.map(mediaType => (
                                <li key={mediaType.slug}>
                                    <Link to={`/browse/${mediaType.slug}`} className={styles.mediaLink}>
                                        <span className={styles.mediaName}>{mediaType.name}</span>
                                        <span className={styles.mediaCount}>
                                            {countFormat.format(mediaType.category_count)} fandoms,{" "}
                                            {countFormat.format(mediaType.story_count)} stories
                                        </span>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    </section>

                    <section aria-labelledby="universes-title" className={styles.section}>
                        <div className={styles.sectionHeader}>
                            <h2 id="universes-title">Original universes</h2>
                            <ButtonLink to="/universes/new" size="small">
                                Start a universe
                            </ButtonLink>
                        </div>
                        <p className={styles.lede}>
                            Worlds made here by writers on this site.{" "}
                            {countFormat.format(browse.universes.category_count)} universes,{" "}
                            {countFormat.format(browse.universes.story_count)} stories so far.
                        </p>
                    </section>
                </>
            )}
        </div>
    );
}
