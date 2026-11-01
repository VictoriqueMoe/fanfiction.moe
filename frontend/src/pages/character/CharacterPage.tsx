import { Link, useParams } from "react-router";
import { WorkBlurb } from "../../components/WorkBlurb/WorkBlurb";
import { categoryHref } from "../../domain/works";
import { useSampleCharacter } from "../../hooks/useSampleArchive";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./CharacterPage.module.css";

export function CharacterPage() {
    const { characterId } = useParams();
    const sample = useSampleCharacter(characterId);

    if (sample === null) {
        return <NotFoundPage />;
    }

    const { character, category, works } = sample;
    const home = <Link to={categoryHref(category)}>{category.name}</Link>;

    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <span className={styles.portrait} aria-hidden="true">
                    {character.name.charAt(0)}
                </span>
                <div className={styles.heading}>
                    <h1 dir="auto">{character.name}</h1>
                    <p className={styles.origin}>
                        {character.is_original ? (
                            <>
                                An original character by{" "}
                                <Link to={`/users/${character.owner ?? ""}`}>{character.owner}</Link>, from {home}
                            </>
                        ) : (
                            <>From {home}</>
                        )}
                    </p>
                    {character.aliases.length > 0 && (
                        <p className={styles.aliases}>Also called {character.aliases.join(", ")}</p>
                    )}
                </div>
            </header>

            {character.summary !== "" && (
                <p className={styles.summary} dir="auto">
                    {character.summary}
                </p>
            )}

            {character.backstory.length > 0 && (
                <section aria-labelledby="backstory-title" className={styles.backstory}>
                    <h2 id="backstory-title">Backstory</h2>
                    {character.backstory.map(paragraph => (
                        <p key={paragraph} dir="auto">
                            {paragraph}
                        </p>
                    ))}
                </section>
            )}

            <section aria-labelledby="appears-title" className={styles.appears}>
                <h2 id="appears-title">Appears in {works.length === 1 ? "1 story" : `${works.length} stories`}</h2>
                <ol className={styles.list}>
                    {works.map(work => (
                        <li key={work.id}>
                            <WorkBlurb work={work} />
                        </li>
                    ))}
                </ol>
            </section>
        </div>
    );
}
