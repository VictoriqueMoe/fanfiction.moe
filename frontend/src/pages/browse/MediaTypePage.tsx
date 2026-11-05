import { useState } from "react";
import { Link, useParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { TextField } from "../../components/FormField/controls";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { firstLetter } from "../../domain/lookup";
import { counted, countFormat } from "../../domain/works";
import { useSiteSearch } from "../../hooks/queries/search";
import { useMediaTypeCategories } from "../../hooks/queries/works";
import type { CategorySummary } from "../../types/api";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./MediaTypePage.module.css";

const FANDOM_MATCHES = 100;

function byLetter(categories: readonly CategorySummary[]): [string, CategorySummary[]][] {
    const groups = new Map<string, CategorySummary[]>();

    for (const category of categories) {
        const letter = firstLetter(category.name);
        groups.set(letter, [...(groups.get(letter) ?? []), category]);
    }

    return [...groups.entries()].sort(([a], [b]) => a.localeCompare(b));
}

export function MediaTypePage() {
    const { mediaType: slug = "" } = useParams();
    const { listing, loading, error } = useMediaTypeCategories(slug);
    const [query, setQuery] = useState("");
    const { results: matches } = useSiteSearch(query, "fandom", slug, FANDOM_MATCHES, 0);

    if (errorStatus(error) === 404) {
        return <NotFoundPage />;
    }

    if (listing === null) {
        return (
            <div className={styles.page}>
                {error !== null && (
                    <Banner tone="danger">{errorMessage(error, "The fandoms could not be loaded.")}</Banner>
                )}
                {loading && <p role="status">Loading…</p>}
            </div>
        );
    }

    const { media_type: mediaType, categories } = listing;
    const byId = new Map(categories.map(category => [category.id, category]));
    const shown = query.trim() === "" ? categories : matches.flatMap(match => byId.get(match.id) ?? []);
    const groups = byLetter(shown);

    return (
        <div className={styles.page}>
            <PageTitle
                crumbs={[{ to: "/browse", label: "Card catalogue" }]}
                title={mediaType.name}
                lede={`${counted(mediaType.category_count, "fandom", "fandoms")}, ${counted(mediaType.story_count, "story", "stories")}`}
            />

            <div className={styles.tools}>
                <div className={styles.find}>
                    <TextField
                        label="Find a fandom"
                        type="search"
                        hint="Searches names and other names, such as Gosick or ゴシック."
                        value={query}
                        onChange={event => {
                            setQuery(event.target.value);
                        }}
                    />
                </div>
                {groups.length > 1 && (
                    <nav aria-label="Jump to letter">
                        <ul className={styles.tabs}>
                            {groups.map(([letter]) => (
                                <li key={letter}>
                                    <a href={`#letter-${letter}`} className={styles.tab}>
                                        {letter}
                                    </a>
                                </li>
                            ))}
                        </ul>
                    </nav>
                )}
            </div>

            {groups.length === 0 ? (
                <p className={styles.empty}>
                    {query.trim() === "" ? "No fandoms here yet." : `No fandom matches “${query}”.`} You can add it when
                    you <Link to="/stories/new">post a story</Link>.
                </p>
            ) : (
                <div className={styles.drawer}>
                    {groups.map(([letter, members]) => (
                        <section key={letter} aria-labelledby={`letter-${letter}`} className={styles.divider}>
                            <h2 id={`letter-${letter}`} className={styles.letter}>
                                {letter}
                            </h2>
                            <ul className={styles.list}>
                                {members.map(category => (
                                    <li key={category.id} className={styles.item}>
                                        <Link to={`/categories/${category.id}`} dir="auto" className={styles.name}>
                                            {category.name}
                                        </Link>
                                        {category.status === "unreviewed" && <span className={styles.new}>new</span>}
                                        <span className={styles.count}>
                                            <span className="visually-hidden">, </span>
                                            {countFormat.format(category.story_count)}
                                            <span className="visually-hidden">
                                                {category.story_count === 1 ? " story" : " stories"}
                                            </span>
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        </section>
                    ))}
                </div>
            )}
        </div>
    );
}
