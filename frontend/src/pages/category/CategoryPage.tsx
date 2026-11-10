import { Link, Navigate, useParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { CategoryWorks } from "../../components/CategoryWorks/CategoryWorks";
import { FollowButton } from "../../components/FollowButton/FollowButton";
import { OtherNames } from "../../components/library/OtherNames/OtherNames";
import { PageTitle, type PageCrumb } from "../../components/library/PageTitle/PageTitle";
import { categoryHref, counted } from "../../domain/works";
import { useBrowse, useCategory, useCharacters } from "../../hooks/queries/works";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./CategoryPage.module.css";

export function CategoryPage() {
    const { categoryId = "" } = useParams();
    const { category, loading, error } = useCategory(categoryId);
    const { characters } = useCharacters(category === null ? [] : [category.id]);
    const { browse } = useBrowse();
    usePageTitle(category?.name);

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
    const crumbs: PageCrumb[] = [{ to: "/browse", label: "Card catalogue" }];
    if (mediaType !== null) {
        crumbs.push({ to: `/browse/${mediaType.slug}`, label: mediaType.name });
    }

    return (
        <div className={styles.page}>
            <PageTitle
                crumbs={crumbs}
                title={category.name}
                lede={
                    <>
                        <Link to={`/categories/${category.id}/characters`}>
                            {counted(characters.length, "character", "characters")}
                        </Link>
                        . <OtherNames names={category.aliases} />
                    </>
                }
                actions={
                    <>
                        <ButtonLink to={`/stories/new?category=${category.id}`} variant="primary">
                            Post to {category.name}
                        </ButtonLink>
                        <FollowButton target={{ kind: "fandom", id: category.id }} what="fandom" />
                    </>
                }
            />
            {category.status === "unreviewed" && (
                <Banner tone="info">New fandom, added by a writer and not yet reviewed. Its name may change.</Banner>
            )}
            <CategoryWorks categoryId={category.id} characters={characters} />
        </div>
    );
}
