import { useState } from "react";
import { Link, Navigate, useParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { TextField } from "../../components/FormField/controls";
import { PageTitle, type PageCrumb } from "../../components/library/PageTitle/PageTitle";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { categoryHref, counted } from "../../domain/works";
import { useBrowse, useCategory, useCharacters } from "../../hooks/queries/works";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./CategoryCastPage.module.css";

export function CategoryCastPage() {
    const { categoryId = "" } = useParams();
    const { category, loading, error } = useCategory(categoryId);
    const { characters } = useCharacters(category === null ? [] : [category.id]);
    const { browse } = useBrowse();
    const [filter, setFilter] = useState("");
    usePageTitle(category === null ? undefined : `The cast of ${category.name}`);

    if (errorStatus(error) === 404 || errorStatus(error) === 400) {
        return <NotFoundPage />;
    }

    if (category === null) {
        return (
            <div className={styles.page}>
                {error !== null && (
                    <Banner tone="danger">{errorMessage(error, "The fandom could not be loaded.")}</Banner>
                )}
                {loading && <p role="status">Loading…</p>}
            </div>
        );
    }

    if (category.merged_into !== undefined) {
        return <Navigate to={`/categories/${category.merged_into}/characters`} replace />;
    }

    const mediaType = browse?.media_types.find(candidate => candidate.slug === category.media_type) ?? null;
    const crumbs: PageCrumb[] = [{ to: "/browse", label: "Card catalogue" }];
    if (mediaType !== null) {
        crumbs.push({ to: `/browse/${mediaType.slug}`, label: mediaType.name });
    }
    crumbs.push({ to: categoryHref(category), label: category.name });

    const wanted = filter.trim().toLocaleLowerCase();
    const shown =
        wanted === ""
            ? characters
            : characters.filter(
                  character =>
                      character.name.toLocaleLowerCase().includes(wanted) ||
                      character.aliases.some(alias => alias.toLocaleLowerCase().includes(wanted)),
              );

    return (
        <div className={styles.page}>
            <PageTitle
                crumbs={crumbs}
                title={`The cast of ${category.name}`}
                lede={`${counted(characters.length, "character", "characters")}. Each one lists the stories they appear in.`}
            />
            <PaperSheet labelledBy="cast-title">
                <h2 id="cast-title" className="visually-hidden">
                    Characters
                </h2>
                <TextField
                    label="Find a character"
                    value={filter}
                    onChange={event => {
                        setFilter(event.target.value);
                    }}
                />
                {shown.length === 0 ? (
                    <p className={styles.empty}>
                        {characters.length === 0 ? "No characters here yet." : "No character goes by that name."}
                    </p>
                ) : (
                    <ul className={styles.cast} aria-labelledby="cast-title">
                        {shown.map(character => (
                            <li key={character.id}>
                                <Link to={`/characters/${character.id}`} dir="auto">
                                    {character.name}
                                </Link>
                            </li>
                        ))}
                    </ul>
                )}
            </PaperSheet>
        </div>
    );
}
