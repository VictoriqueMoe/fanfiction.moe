import { Link } from "react-router";
import { counted, countedWithHidden } from "../../../domain/works";
import type { TableViewMode } from "../../../hooks/useTableView";
import type { UniverseSummary } from "../../../types/api";
import { AuthorLink } from "../../AuthorLink/AuthorLink";
import { ViewList } from "../ViewList/ViewList";
import styles from "./UniverseShelf.module.css";

export type UniverseShelfProps = {
    universes: readonly UniverseSummary[];
    showOwner: boolean;
    view: TableViewMode;
};

export function UniverseShelf({ universes, showOwner, view }: UniverseShelfProps) {
    if (universes.length === 0) {
        return null;
    }

    return (
        <ViewList view={view} cardsClassName={styles.grid}>
            {universes.map(universe => (
                <li key={universe.id} className={styles.card}>
                    {universe.cover_image_url === undefined ? (
                        <span aria-hidden="true" className={styles.globe} />
                    ) : (
                        <img src={universe.cover_image_url} alt="" loading="lazy" className={styles.cover} />
                    )}
                    <Link to={`/universes/${universe.id}`} className={styles.name} dir="auto">
                        {universe.name}
                    </Link>
                    {universe.tagline !== "" && (
                        <p className={styles.tagline} dir="auto">
                            {universe.tagline}
                        </p>
                    )}
                    <p className={styles.meta}>
                        {showOwner && (
                            <>
                                by <AuthorLink author={universe.owner} />.{" "}
                            </>
                        )}
                        {countedWithHidden(universe.story_count, universe.hidden_count, "story", "stories")},{" "}
                        {counted(universe.character_count, "character", "characters")}
                    </p>
                </li>
            ))}
        </ViewList>
    );
}
