import { Link } from "react-router";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { countFormat } from "../../domain/works";
import { useSampleMediaTypes, useSampleUniverses } from "../../hooks/useSampleArchive";
import styles from "./BrowsePage.module.css";

export function BrowsePage() {
    const mediaTypes = useSampleMediaTypes();
    const universes = useSampleUniverses();

    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>Browse</h1>
                <p className={styles.lede}>Pick where the story comes from, then the fandom.</p>
            </header>

            <section aria-labelledby="media-title" className={styles.section}>
                <h2 id="media-title" className="visually-hidden">
                    Fandoms by media type
                </h2>
                <ul className={styles.mediaList}>
                    {mediaTypes.map(mediaType => (
                        <li key={mediaType.slug}>
                            <Link to={`/browse/${mediaType.slug}`} className={styles.mediaLink}>
                                <span className={styles.mediaName}>{mediaType.name}</span>
                                <span className={styles.mediaCount}>
                                    {countFormat.format(mediaType.category_count)} fandoms,{" "}
                                    {countFormat.format(mediaType.work_count)} stories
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
                    Worlds made here by writers on this site, with their own characters and lore. Some are open for
                    anyone to write in.
                </p>
                <ul className={styles.universeList}>
                    {universes.map(universe => (
                        <li key={universe.id}>
                            <Link to={`/universes/${universe.id}`} className={styles.mediaLink}>
                                <span className={styles.mediaName}>{universe.name}</span>
                                <span className={styles.mediaCount}>
                                    by {universe.owner}, {countFormat.format(universe.work_count)} stories
                                </span>
                            </Link>
                        </li>
                    ))}
                </ul>
            </section>
        </div>
    );
}
