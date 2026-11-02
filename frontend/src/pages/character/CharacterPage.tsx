import { Link, useParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { WorkBlurb } from "../../components/WorkBlurb/WorkBlurb";
import { DEFAULT_FILTERS, toApiQuery } from "../../domain/filters";
import { categoryHref } from "../../domain/works";
import { useCategory, useCharacter, useWorkList } from "../../hooks/queries/works";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./CharacterPage.module.css";

export function CharacterPage() {
    const { characterId = "" } = useParams();
    const { character, loading, error } = useCharacter(characterId);
    const { category } = useCategory(character?.category_id ?? "");
    const stories = useWorkList(
        toApiQuery({
            filters: { ...DEFAULT_FILTERS, rating: "all", characters: [character?.id ?? "", "", "", ""] },
            categoryId: character?.category_id,
            page: 1,
        }),
        character !== null,
    );

    if (errorStatus(error) === 404 || errorStatus(error) === 400) {
        return <NotFoundPage />;
    }

    if (character === null) {
        return (
            <div className={styles.page}>
                {error !== null && (
                    <Banner tone="danger">{errorMessage(error, "The character could not be loaded.")}</Banner>
                )}
                {loading && <p role="status">Loading…</p>}
            </div>
        );
    }

    const home = category === null ? null : <Link to={categoryHref(category)}>{category.name}</Link>;
    const works = stories.list?.fanfics ?? [];
    const total = stories.list?.total ?? 0;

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
                                An original character by {character.owner?.username ?? "a writer"}
                                {home && <>, from {home}</>}
                            </>
                        ) : (
                            home && <>From {home}</>
                        )}
                    </p>
                    {character.aliases.length > 0 && (
                        <p className={styles.aliases}>Also called {character.aliases.join(", ")}</p>
                    )}
                </div>
            </header>

            <section aria-labelledby="appears-title" className={styles.appears}>
                <h2 id="appears-title">Appears in {total === 1 ? "1 story" : `${total} stories`}</h2>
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
