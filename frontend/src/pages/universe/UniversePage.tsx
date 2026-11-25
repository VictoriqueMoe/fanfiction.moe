import { useState } from "react";
import { Link, useLocation } from "react-router";
import { HeldOutlet } from "../../components/HeldOutlet/HeldOutlet";
import { AuthorLink } from "../../components/AuthorLink/AuthorLink";
import { Banner } from "../../components/Banner/Banner";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { CategoryWorks } from "../../components/CategoryWorks/CategoryWorks";
import { CommentsSection } from "../../components/CommentsSection/CommentsSection";
import { FollowButton } from "../../components/FollowButton/FollowButton";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { CoverCaption } from "../../components/CoverCaption/CoverCaption";
import { Polaroid } from "../../components/library/Polaroid/Polaroid";
import { ReportButton } from "../../components/ReportButton/ReportButton";
import { type SectionLink, SectionNav } from "../../components/SectionNav/SectionNav";
import { SimpleText } from "../../components/SimpleText/SimpleText";
import { coverErrorFrom } from "../../domain/posting";
import { useCharacters } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useUniverse } from "../../hooks/useUniverse";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./UniversePage.module.css";
import { UniverseRemoval } from "./UniverseRemoval";
import { UniverseSettingsForm } from "./UniverseSettingsForm";

export function UniversePage() {
    const { universe, loading, error, missing, isOwner } = useUniverse();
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

    const crumbs = [
        { to: "/browse", label: "Card catalogue" },
        { to: "/browse/universes", label: "Original universes" },
    ];

    if (universe.deleted) {
        return (
            <div className={styles.page}>
                <PageTitle
                    crumbs={crumbs}
                    title={universe.name}
                    lede="This universe was deleted by its creator. Stories other writers set here are still listed below."
                />
                <CategoryWorks categoryId={universe.id} characters={[]} />
            </div>
        );
    }

    const base = `/universes/${universe.id}`;
    const links: SectionLink[] = [
        { to: base, label: "Overview", end: true },
        { to: `${base}/lore`, label: "Lore" },
        { to: `${base}/characters`, label: "Characters" },
        { to: `${base}/stories`, label: "Stories" },
    ];
    if (isOwner) {
        links.push({ to: `${base}/settings`, label: "Settings" });
    }

    return (
        <div className={styles.page}>
            <PageTitle
                crumbs={crumbs}
                title={universe.name}
                lede={
                    <>
                        {universe.tagline !== undefined && universe.tagline !== "" && (
                            <span className={styles.tagline}>{universe.tagline} </span>
                        )}
                        {universe.owner === undefined ? (
                            "A world on this site."
                        ) : (
                            <>
                                A world by <AuthorLink author={universe.owner} />.
                            </>
                        )}
                        {!universe.is_open && " Only its owner writes here."}
                    </>
                }
                actions={
                    user === null ? undefined : (
                        <>
                            {(isOwner || universe.is_open) && (
                                <ButtonLink to={`/stories/new?category=${universe.id}`} variant="primary">
                                    {isOwner ? "Write a story here" : `Write in ${universe.name}`}
                                </ButtonLink>
                            )}
                            {!isOwner && (
                                <FollowButton target={{ kind: "universe", id: universe.id }} what="universe" />
                            )}
                            {!isOwner && (
                                <ReportButton target={{ type: "universe", id: universe.id }} what="universe" />
                            )}
                        </>
                    )
                }
            />
            <SectionNav label={`${universe.name} sections`} links={links} />
            <HeldOutlet />
        </div>
    );
}

export function UniverseOverview() {
    const { universe, isOwner } = useUniverse();
    usePageTitle(universe?.name);

    if (universe === null) {
        return null;
    }

    const overview = universe.overview ?? "";

    return (
        <div className={styles.columns}>
            <PaperSheet label="Overview" className={styles.overview}>
                <div className={styles.intro}>
                    {universe.cover_image_url !== undefined && (
                        <Polaroid
                            src={universe.cover_image_url}
                            fastener="tape"
                            caption={<CoverCaption caption={universe.cover_caption} title={universe.name} />}
                            className={styles.cover}
                        />
                    )}
                    {overview === "" ? (
                        <p className={styles.empty}>
                            {isOwner ? "No overview yet. Write one in Settings." : "No overview yet."}
                        </p>
                    ) : (
                        <SimpleText html={overview} className={styles.overviewText} />
                    )}
                </div>
            </PaperSheet>
            <div id="comments" className={styles.comments}>
                <CommentsSection target={{ kind: "universe", id: universe.id }} blocked={false} />
            </div>
        </div>
    );
}

export function UniverseCharacters() {
    const { universe, isOwner } = useUniverse();
    const { characters, loading } = useCharacters(universe === null ? [] : [universe.id]);
    usePageTitle(universe === null ? undefined : `${universe.name}: Characters`);

    if (universe === null || loading) {
        return null;
    }

    if (characters.length === 0) {
        return (
            <p className={styles.empty}>
                {isOwner
                    ? "No characters yet. Add them when you post a story here."
                    : "No characters yet. They are added when a story names them."}
            </p>
        );
    }

    return (
        <ul className={styles.characters}>
            {characters.map(character => (
                <li key={character.id} className={styles.character}>
                    {character.image_thumbnail_url !== undefined && character.image_thumbnail_url !== "" ? (
                        <Polaroid src={character.image_thumbnail_url} fastener="clip" className={styles.photo} />
                    ) : (
                        <span className={styles.initial} aria-hidden="true">
                            {character.name.charAt(0)}
                        </span>
                    )}
                    <div className={styles.characterText}>
                        <Link to={`/characters/${character.id}`} className={styles.characterName} dir="auto">
                            {character.name}
                        </Link>
                        {character.description !== undefined && character.description !== "" && (
                            <SimpleText html={character.description} className={styles.description} />
                        )}
                    </div>
                </li>
            ))}
        </ul>
    );
}

export function UniverseWorks() {
    const { universe } = useUniverse();
    const { characters } = useCharacters(universe === null ? [] : [universe.id]);
    usePageTitle(universe === null ? undefined : `${universe.name}: Stories`);

    if (universe === null) {
        return null;
    }

    return <CategoryWorks categoryId={universe.id} characters={characters} />;
}

export function UniverseSettings() {
    const { universe } = useUniverse();
    const [saved, setSaved] = useState(false);
    const coverError = coverErrorFrom(useLocation().state);
    usePageTitle(universe === null ? undefined : `${universe.name}: Settings`);

    if (universe === null) {
        return null;
    }

    return (
        <>
            {coverError !== null && (
                <Banner tone="danger" takeFocus>
                    The universe was created, but its cover was not ({coverError}). Choose it again below.
                </Banner>
            )}
            <UniverseSettingsForm
                key={`${universe.name}:${universe.tagline ?? ""}:${universe.overview ?? ""}:${universe.is_open}`}
                universe={universe}
                saved={saved}
                onSaved={() => {
                    setSaved(true);
                }}
            />
            {universe.owner !== undefined && (
                <div className={styles.removal}>
                    <UniverseRemoval universe={universe} ownerUsername={universe.owner.username} />
                </div>
            )}
        </>
    );
}
