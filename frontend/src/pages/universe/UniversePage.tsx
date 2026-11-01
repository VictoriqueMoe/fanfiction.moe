import { Link, Outlet, useParams } from "react-router";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { CategoryWorks } from "../../components/CategoryWorks/CategoryWorks";
import { SectionNav } from "../../components/SectionNav/SectionNav";
import { countFormat } from "../../domain/works";
import { useSampleUniverse } from "../../hooks/useSampleArchive";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./UniversePage.module.css";

export function UniversePage() {
    const { universeId } = useParams();
    const sample = useSampleUniverse(universeId);

    if (sample === null) {
        return <NotFoundPage />;
    }

    const { universe, characters, works } = sample;
    const base = `/universes/${universe.id}`;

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
                    <p className={styles.tagline} dir="auto">
                        {universe.tagline}
                    </p>
                    <p className={styles.owner}>
                        Created by <Link to={`/users/${universe.owner}`}>{universe.owner}</Link>.{" "}
                        {universe.open_to_fan_works
                            ? "Anyone may write in this universe and use its characters."
                            : "Only its creator writes here."}
                    </p>
                </div>
                {universe.open_to_fan_works && (
                    <ButtonLink to={`/stories/new?category=${universe.id}`} variant="primary">
                        Write in {universe.name}
                    </ButtonLink>
                )}
            </header>
            <SectionNav
                label={`${universe.name} sections`}
                links={[
                    { to: base, label: "Overview", end: true },
                    { to: `${base}/lore`, label: `Lore (${universe.lore.length})` },
                    { to: `${base}/characters`, label: `Characters (${characters.length})` },
                    { to: `${base}/stories`, label: `Stories (${countFormat.format(works.length)})` },
                ]}
            />
            <Outlet />
        </div>
    );
}

export function UniverseOverview() {
    const { universeId } = useParams();
    const sample = useSampleUniverse(universeId);

    if (sample === null) {
        return null;
    }

    return (
        <div className={styles.prose}>
            {sample.universe.overview.map(paragraph => (
                <p key={paragraph} dir="auto">
                    {paragraph}
                </p>
            ))}
        </div>
    );
}

export function UniverseLore() {
    const { universeId } = useParams();
    const sample = useSampleUniverse(universeId);

    if (sample === null) {
        return null;
    }

    if (sample.universe.lore.length === 0) {
        return <p className={styles.empty}>No lore pages yet.</p>;
    }

    return (
        <div className={styles.lore}>
            <nav aria-label="Lore pages" className={styles.loreIndex}>
                <ul>
                    {sample.universe.lore.map(page => (
                        <li key={page.id}>
                            <a href={`#${page.id}`}>{page.title}</a>
                        </li>
                    ))}
                </ul>
            </nav>
            <div className={styles.lorePages}>
                {sample.universe.lore.map(page => (
                    <article key={page.id} id={page.id} aria-labelledby={`${page.id}-title`} className={styles.prose}>
                        <h2 id={`${page.id}-title`} dir="auto">
                            {page.title}
                        </h2>
                        {page.paragraphs.map(paragraph => (
                            <p key={paragraph} dir="auto">
                                {paragraph}
                            </p>
                        ))}
                    </article>
                ))}
            </div>
        </div>
    );
}

export function UniverseCharacters() {
    const { universeId } = useParams();
    const sample = useSampleUniverse(universeId);

    if (sample === null) {
        return null;
    }

    return (
        <ul className={styles.characters}>
            {sample.characters.map(character => (
                <li key={character.id} className={styles.character}>
                    <span className={styles.portrait} aria-hidden="true">
                        {character.name.charAt(0)}
                    </span>
                    <div className={styles.characterText}>
                        <Link to={`/characters/${character.id}`} className={styles.characterName} dir="auto">
                            {character.name}
                        </Link>
                        {character.summary !== "" && (
                            <p className={styles.characterSummary} dir="auto">
                                {character.summary}
                            </p>
                        )}
                    </div>
                </li>
            ))}
        </ul>
    );
}

export function UniverseWorks() {
    const { universeId } = useParams();
    const sample = useSampleUniverse(universeId);

    if (sample === null) {
        return null;
    }

    return (
        <CategoryWorks
            categoryId={sample.category.id}
            characters={sample.characters}
            basePath={`/universes/${sample.universe.id}/stories`}
        />
    );
}
