import { Link } from "react-router";
import { counted } from "../../../domain/works";
import type { UniverseSummary } from "../../../types/api";
import { AuthorLink } from "../../AuthorLink/AuthorLink";
import styles from "./UniverseShelf.module.css";

export type UniverseShelfProps = {
    universes: readonly UniverseSummary[];
    showOwner: boolean;
};

export function UniverseShelf({ universes, showOwner }: UniverseShelfProps) {
    if (universes.length === 0) {
        return null;
    }

    return (
        <ul className={styles.grid}>
            {universes.map(universe => (
                <li key={universe.id} className={styles.card}>
                    <span aria-hidden="true" className={styles.globe} />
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
                        {counted(universe.story_count, "story", "stories")},{" "}
                        {counted(universe.character_count, "character", "characters")}
                    </p>
                </li>
            ))}
        </ul>
    );
}
