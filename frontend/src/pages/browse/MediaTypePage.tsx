import { Link, useParams, useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { MAX_OFFSET } from "../../domain/paging";
import { counted, countedWithHidden, countFormat } from "../../domain/works";
import { useMediaTypeCategories } from "../../hooks/queries/works";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import { type TableSortOption, useTableSort } from "../../hooks/useTableSort";
import type { CategorySort } from "../../types/api";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./MediaTypePage.module.css";

const LETTERS: readonly string[] = [..."ABCDEFGHIJKLMNOPQRSTUVWXYZ", "#"];

const SORTS: readonly TableSortOption<CategorySort>[] = [
    { value: "popular", label: "Stories" },
    { value: "followers", label: "Followers" },
    { value: "name", label: "Name", direction: "asc" },
    { value: "created", label: "Date added" },
];

const DESCRIPTIONS: Partial<Record<string, string>> = {
    other: "Fandoms that fit none of the other kinds, such as podcasts, VTubers, myths and religions, and real people.",
};

function letterSearch(params: URLSearchParams, letter: string): string {
    const next = new URLSearchParams(params);
    next.delete("page");

    if (letter === "") {
        next.delete("letter");
    } else {
        next.set("letter", letter);
    }

    const queryString = next.toString();

    return queryString === "" ? "" : `?${queryString}`;
}

export function MediaTypePage() {
    const { mediaType: slug = "" } = useParams();
    const [params] = useSearchParams();
    const table = usePagedList();
    const raw = params.get("letter") ?? "";
    const letter = LETTERS.includes(raw) ? raw : "";
    const sort = useTableSort("fandoms", table, SORTS);
    const { listing, loading, placeholder, error } = useMediaTypeCategories(slug, {
        ...table.query,
        letter,
        sort: sort.value,
        direction: sort.direction,
    });
    usePageTitle(listing?.media_type.name);

    if (errorStatus(error) === 404) {
        return <NotFoundPage />;
    }

    if (listing === null) {
        return (
            <div className={styles.page}>
                {error !== null && (
                    <Banner tone="danger">{errorMessage(error, "The fandoms could not be loaded.")}</Banner>
                )}
                {loading && <p role="status">Loading…</p>}
            </div>
        );
    }

    const { media_type: mediaType, categories, total } = listing;
    const reachable = MAX_OFFSET + table.pageSize;
    const counts = `${counted(mediaType.category_count, "fandom", "fandoms")}, ${countedWithHidden(mediaType.story_count, mediaType.hidden_count, "story", "stories")}`;
    const description = DESCRIPTIONS[mediaType.slug];

    return (
        <div className={styles.page}>
            <PageTitle
                crumbs={[{ to: "/browse", label: "Card catalogue" }]}
                title={mediaType.name}
                lede={description === undefined ? counts : `${description} ${counts}.`}
            />

            {error !== null && <Banner tone="danger">{errorMessage(error, "The fandoms could not be loaded.")}</Banner>}

            <div className={styles.tools}>
                <nav aria-label="Filter by first letter">
                    <ul className={styles.tabs}>
                        {["", ...LETTERS].map(candidate => (
                            <li key={candidate}>
                                <Link
                                    to={{ search: letterSearch(params, candidate) }}
                                    className={styles.tab}
                                    aria-current={candidate === letter ? "true" : undefined}
                                    aria-label={candidate === "#" ? "Names that do not start with A to Z" : undefined}
                                >
                                    {candidate === "" ? "All" : candidate}
                                </Link>
                            </li>
                        ))}
                    </ul>
                </nav>
            </div>

            {total > reachable && (
                <p className={styles.note}>
                    Lists stop at {countFormat.format(reachable)} fandoms. Pick a letter or search to reach the rest.
                </p>
            )}

            <PaginatedTable
                label="Fandoms"
                table={table}
                total={placeholder && total === 0 ? null : total}
                sort={sort}
                searchLabel="Find a fandom by any of its names"
                empty={
                    <>
                        No fandoms here yet. You can add one when you <Link to="/stories/new">post a story</Link>.
                    </>
                }
            >
                <ul className={styles.rows} aria-label="Fandoms">
                    {categories.map(category => (
                        <li key={category.id} className={styles.row}>
                            <Link
                                to={`/categories/${category.id}`}
                                dir="auto"
                                title={category.name}
                                className={styles.name}
                            >
                                {category.name}
                            </Link>
                            {category.status === "unreviewed" && <span className={styles.new}>new</span>}
                            {category.follower_count > 0 && (
                                <span className={styles.followers}>
                                    {counted(category.follower_count, "follower", "followers")}
                                </span>
                            )}
                            <span className={styles.count}>
                                <span className="visually-hidden">, </span>
                                {(category.story_count > 0 || category.hidden_count === 0) && (
                                    <>
                                        {countFormat.format(category.story_count)}
                                        <span className="visually-hidden">
                                            {category.story_count === 1 ? " story" : " stories"}
                                        </span>
                                    </>
                                )}
                                {category.hidden_count > 0 &&
                                    `${category.story_count > 0 ? ", " : ""}${countFormat.format(category.hidden_count)} hidden`}
                            </span>
                        </li>
                    ))}
                </ul>
            </PaginatedTable>
        </div>
    );
}
