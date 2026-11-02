import { Link, Outlet, useParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { CategoryWorks } from "../../components/CategoryWorks/CategoryWorks";
import { SectionNav } from "../../components/SectionNav/SectionNav";
import { useCategory, useCharacters } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./UniversePage.module.css";

function useUniverse() {
    const { universeId = "" } = useParams();
    const loaded = useCategory(universeId);
    const universe = loaded.category?.kind === "universe" ? loaded.category : null;

    return {
        ...loaded,
        universe,
        missing: errorStatus(loaded.error) === 404 || (loaded.category !== null && universe === null),
    };
}

export function UniversePage() {
    const { universe, loading, error, missing } = useUniverse();
    const { user } = useAuth();

    if (missing || errorStatus(error) === 400) {
        return <NotFoundPage />;
    }

    if (universe === null) {
        return (
            <div className={styles.page}>
                {error !== null && (
                    <Banner tone="danger">{errorMessage(error, "The universe could not be loaded.")}</Banner>
                )}
                {loading && <p role="status">Loading…</p>}
            </div>
        );
    }

    const base = `/universes/${universe.id}`;
    const owner = universe.owner?.username ?? "";
    const own = user !== null && user.id === universe.owner?.id;

    return (
        <div className={styles.page}>
            <nav aria-label="Breadcrumb" className={styles.crumbs}>
                <Link to="/browse">Browse</Link>
                <span aria-hidden="true"> / </span>
                <span>Original universes</span>
            </nav>
            <header className={styles.header}>
                <div className={styles.heading}>
                    <p className={styles.kind}>Universe</p>
                    <h1 dir="auto">{universe.name}</h1>
                    <p className={styles.owner}>Created by {owner}.</p>
                </div>
                <ButtonLink to={`/stories/new?category=${universe.id}`} variant="primary">
                    {own ? "Write a story here" : `Write in ${universe.name}`}
                </ButtonLink>
            </header>
            <SectionNav
                label={`${universe.name} sections`}
                links={[
                    { to: base, label: "Overview", end: true },
                    { to: `${base}/characters`, label: "Characters" },
                    { to: `${base}/stories`, label: "Stories" },
                ]}
            />
            <Outlet />
        </div>
    );
}

export function UniverseOverview() {
    const { universe } = useUniverse();

    if (universe === null) {
        return null;
    }

    return (
        <div className={styles.prose}>
            {universe.overview === undefined || universe.overview === "" ? (
                <p className={styles.empty}>No overview yet.</p>
            ) : (
                universe.overview.split(/\n{2,}/).map(paragraph => (
                    <p key={paragraph} dir="auto">
                        {paragraph}
                    </p>
                ))
            )}
        </div>
    );
}

export function UniverseCharacters() {
    const { universe } = useUniverse();
    const { characters, loading } = useCharacters(universe === null ? [] : [universe.id]);

    if (universe === null || loading) {
        return null;
    }

    if (characters.length === 0) {
        return <p className={styles.empty}>No characters yet. They are added when a story names them.</p>;
    }

    return (
        <ul className={styles.characters}>
            {characters.map(character => (
                <li key={character.id} className={styles.character}>
                    <span className={styles.portrait} aria-hidden="true">
                        {character.name.charAt(0)}
                    </span>
                    <div className={styles.characterText}>
                        <Link to={`/characters/${character.id}`} className={styles.characterName} dir="auto">
                            {character.name}
                        </Link>
                    </div>
                </li>
            ))}
        </ul>
    );
}

export function UniverseWorks() {
    const { universe } = useUniverse();
    const { characters } = useCharacters(universe === null ? [] : [universe.id]);

    if (universe === null) {
        return null;
    }

    return (
        <CategoryWorks
            categoryId={universe.id}
            characters={characters}
            basePath={`/universes/${universe.id}/stories`}
        />
    );
}
