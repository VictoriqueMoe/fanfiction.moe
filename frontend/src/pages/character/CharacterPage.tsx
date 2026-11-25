import { useState } from "react";
import { Link, Navigate, useParams } from "react-router";
import { AuthorLink } from "../../components/AuthorLink/AuthorLink";
import { Banner } from "../../components/Banner/Banner";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { ChapterBody } from "../../components/ChapterBody/ChapterBody";
import { CommentsSection } from "../../components/CommentsSection/CommentsSection";
import { FollowButton } from "../../components/FollowButton/FollowButton";
import { CardShelf } from "../../components/library/CardShelf/CardShelf";
import { OtherNames } from "../../components/library/OtherNames/OtherNames";
import { PageTitle, type PageCrumb } from "../../components/library/PageTitle/PageTitle";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { Polaroid } from "../../components/library/Polaroid/Polaroid";
import { ReportButton } from "../../components/ReportButton/ReportButton";
import { SimpleText } from "../../components/SimpleText/SimpleText";
import { DEFAULT_FILTERS, toApiQuery } from "../../domain/filters";
import { categoryHref, counted } from "../../domain/works";
import { useCharacterProfile } from "../../hooks/queries/universes";
import { useCategory, useWorkList } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./CharacterPage.module.css";
import { CharacterPairings } from "./CharacterPairings";
import { MakeCanon } from "./MakeCanon";

export function CharacterPage() {
    const { characterId = "" } = useParams();
    const { user } = useAuth();
    const { character, loading, error } = useCharacterProfile(characterId);
    const { category } = useCategory(character?.category_id ?? "");
    const [now] = useState(() => new Date());
    const stories = useWorkList(
        toApiQuery({
            filters: { ...DEFAULT_FILTERS, rating: "all", characters: [character?.id ?? "", "", "", ""] },
            categoryId: character?.category_id ?? undefined,
            page: 1,
        }),
        character !== null,
    );
    usePageTitle(character?.name);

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

    if (character.id !== characterId) {
        return <Navigate to={`/characters/${character.id}`} replace />;
    }

    if (category?.deleted === true) {
        return <Navigate to={`/universes/${category.id}`} replace />;
    }

    const crumbs: PageCrumb[] = category === null ? [] : [{ to: categoryHref(category), label: category.name }];
    const works = stories.list?.fanfics ?? [];
    const total = stories.list?.total ?? 0;
    const origin = character.fan_made ? (
        "A fan-made character, shared by everyone who writes them"
    ) : !character.is_original ? (
        "A character from the source"
    ) : character.owner === undefined ? (
        "An original character"
    ) : (
        <>
            An original character by <AuthorLink author={character.owner} />
        </>
    );
    const picture = character.image_url !== undefined && character.image_url !== "" ? character.image_url : null;

    return (
        <div className={styles.page}>
            <PageTitle
                crumbs={crumbs}
                title={character.name}
                lede={
                    <>
                        {origin}.{character.is_original && !character.is_open && " Only their creator writes them."}{" "}
                        <OtherNames names={character.aliases} />
                    </>
                }
                actions={
                    user === null ? undefined : (
                        <>
                            <FollowButton target={{ kind: "character", id: character.id }} what="character" />
                            {character.can_edit ? (
                                <ButtonLink to={`/characters/${character.id}/edit`}>Edit the profile</ButtonLink>
                            ) : (
                                <ReportButton target={{ type: "character", id: character.id }} what="character" />
                            )}
                            {character.can_make_canon && (
                                <MakeCanon character={character} fandom={category?.name ?? "the fandom"} />
                            )}
                        </>
                    )
                }
            />

            <div className={styles.profile}>
                <div className={styles.portraitColumn}>
                    {picture !== null ? (
                        <Polaroid src={picture} fastener="tape" caption={character.name} className={styles.polaroid} />
                    ) : character.details_loading ? (
                        <span className={styles.portraitPending} aria-hidden="true" />
                    ) : (
                        <span className={styles.initial} aria-hidden="true">
                            {character.name.charAt(0)}
                        </span>
                    )}
                    {picture !== null && character.image_credit !== undefined && character.image_credit !== "" && (
                        <p className={styles.credit}>
                            Picture:{" "}
                            {character.image_source_url === undefined || character.image_source_url === "" ? (
                                character.image_credit
                            ) : (
                                <a href={character.image_source_url} target="_blank" rel="noopener noreferrer">
                                    {character.image_credit}
                                </a>
                            )}
                            , via Wikimedia Commons
                        </p>
                    )}
                    {character.description !== undefined && character.description !== "" && (
                        <SimpleText html={character.description} className={styles.description} />
                    )}
                </div>
                <div className={styles.sheets}>
                    {character.details_loading && character.backstory === "" && (
                        <PaperSheet labelledBy="backstory-title">
                            <h2 id="backstory-title" className={styles.sheetTitle}>
                                About
                            </h2>
                            <p className={styles.pending} role="status">
                                {user === null
                                    ? `${character.name}'s picture and description are being looked up, and will be here the next time you open this page.`
                                    : `Looking up ${character.name}'s picture and description…`}
                            </p>
                        </PaperSheet>
                    )}
                    {character.backstory !== "" && (
                        <PaperSheet labelledBy="backstory-title" className={styles.backstory}>
                            <h2 id="backstory-title" className={styles.sheetTitle}>
                                {character.is_original ? "Backstory" : "About"}
                            </h2>
                            <ChapterBody html={character.backstory} />
                        </PaperSheet>
                    )}
                    {character.relationships.length > 0 && (
                        <PaperSheet labelledBy="relationships-title">
                            <h2 id="relationships-title" className={styles.sheetTitle}>
                                Relationships
                            </h2>
                            <ul className={styles.relationships}>
                                {character.relationships.map(relationship => (
                                    <li key={`${relationship.direction}:${relationship.id}:${relationship.label}`}>
                                        {relationship.direction === "to" ? (
                                            <>
                                                {relationship.label}{" "}
                                                <Link to={`/characters/${relationship.id}`} dir="auto">
                                                    {relationship.name}
                                                </Link>
                                            </>
                                        ) : (
                                            <>
                                                <Link to={`/characters/${relationship.id}`} dir="auto">
                                                    {relationship.name}
                                                </Link>{" "}
                                                is {relationship.label} {character.name}
                                            </>
                                        )}
                                    </li>
                                ))}
                            </ul>
                        </PaperSheet>
                    )}
                    {user !== null && <CharacterPairings character={character} />}
                    {!character.details_loading &&
                        character.backstory === "" &&
                        character.relationships.length === 0 && (
                            <p className={styles.empty}>
                                {character.can_edit
                                    ? "No profile yet. Add a backstory and relationships."
                                    : "No profile yet."}
                            </p>
                        )}
                </div>
            </div>

            <section aria-labelledby="appears-title" className={styles.appears}>
                <h2 id="appears-title" className={styles.sectionTitle}>
                    Appears in {counted(total, "story", "stories")}
                </h2>
                <CardShelf works={works} now={now} />
            </section>

            <div id="comments">
                <CommentsSection target={{ kind: "character", id: character.id }} blocked={false} />
            </div>
        </div>
    );
}
