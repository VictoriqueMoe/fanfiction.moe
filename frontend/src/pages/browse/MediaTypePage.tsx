import { useState } from "react";
import { Link, useParams } from "react-router";
import { TextField } from "../../components/FormField/controls";
import { firstLetter, matchByName } from "../../domain/lookup";
import { countFormat } from "../../domain/works";
import { useSampleMediaType } from "../../hooks/useSampleArchive";
import type { Category } from "../../types/api";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./MediaTypePage.module.css";

function byLetter(categories: readonly Category[]): [string, Category[]][] {
    const groups = new Map<string, Category[]>();

    for (const category of categories) {
        const letter = firstLetter(category.name);
        groups.set(letter, [...(groups.get(letter) ?? []), category]);
    }

    return [...groups.entries()].sort(([a], [b]) => a.localeCompare(b));
}

export function MediaTypePage() {
    const { mediaType: slug } = useParams();
    const sample = useSampleMediaType(slug);
    const [query, setQuery] = useState("");

    if (sample === null) {
        return <NotFoundPage />;
    }

    const { mediaType, categories } = sample;
    const shown = query.trim() === "" ? categories : matchByName(query, categories, categories.length);
    const groups = byLetter(shown);

    return (
        <div className={styles.page}>
            <nav aria-label="Breadcrumb" className={styles.crumbs}>
                <Link to="/browse">Browse</Link>
            </nav>
            <header className={styles.header}>
                <h1>{mediaType.name}</h1>
                <p className={styles.lede}>
                    {countFormat.format(mediaType.category_count)} fandoms, {countFormat.format(mediaType.work_count)}{" "}
                    stories
                </p>
            </header>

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
                <nav aria-label="Jump to letter" className={styles.letters}>
                    {groups.map(([letter]) => (
                        <a key={letter} href={`#letter-${letter}`} className={styles.letter}>
                            {letter}
                        </a>
                    ))}
                </nav>
            )}

            {groups.length === 0 ? (
                <p className={styles.empty}>
                    No fandom matches “{query}”. You can add it when you <Link to="/stories/new">post a story</Link>.
                </p>
            ) : (
                <div className={styles.groups}>
                    {groups.map(([letter, members]) => (
                        <section key={letter} aria-labelledby={`letter-${letter}`} className={styles.group}>
                            <h2 id={`letter-${letter}`} className={styles.groupTitle}>
                                {letter}
                            </h2>
                            <ul className={styles.list}>
                                {members.map(category => (
                                    <li key={category.id} className={styles.item}>
                                        <Link to={`/categories/${category.id}`} dir="auto">
                                            {category.name}
                                        </Link>
                                        <span className={styles.count}>{countFormat.format(category.work_count)}</span>
                                        {category.status === "unreviewed" && <span className={styles.new}>New</span>}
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
