import { Link, Navigate, useParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { CategoryWorks } from "../../components/CategoryWorks/CategoryWorks";
import { categoryHref, countFormat } from "../../domain/works";
import { useBrowse, useCategory, useCharacters } from "../../hooks/queries/works";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./CategoryPage.module.css";

export function CategoryPage() {
    const { categoryId = "" } = useParams();
    const { category, loading, error } = useCategory(categoryId);
    const { characters } = useCharacters(category === null ? [] : [category.id]);
    const { browse } = useBrowse();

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
        return <Navigate to={`/categories/${category.merged_into}`} replace />;
    }

    if (category.kind === "universe") {
        return <Navigate to={categoryHref(category)} replace />;
    }

    const mediaType = browse?.media_types.find(candidate => candidate.slug === category.media_type) ?? null;

    return (
        <div className={styles.page}>
            <nav aria-label="Breadcrumb" className={styles.crumbs}>
                <Link to="/browse">Browse</Link>
                {mediaType && (
                    <>
                        <span aria-hidden="true"> / </span>
                        <Link to={`/browse/${mediaType.slug}`}>{mediaType.name}</Link>
                    </>
                )}
            </nav>
            <header className={styles.header}>
                <div className={styles.heading}>
                    <h1 dir="auto">{category.name}</h1>
                    <p className={styles.meta}>
                        {countFormat.format(characters.length)} {characters.length === 1 ? "character" : "characters"}
                        {category.aliases.length > 0 && <>. Also known as {category.aliases.join(", ")}</>}
                    </p>
                    {category.status === "unreviewed" && (
                        <p className={styles.unreviewed}>
                            New fandom, added by a writer and not yet reviewed. Its name may change.
                        </p>
                    )}
                </div>
                <ButtonLink to={`/stories/new?category=${category.id}`} variant="secondary">
                    Post to {category.name}
                </ButtonLink>
            </header>
            <CategoryWorks categoryId={category.id} characters={characters} basePath={`/categories/${category.id}`} />
        </div>
    );
}
