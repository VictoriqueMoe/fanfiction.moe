import { useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { TextField } from "../../components/FormField/controls";
import { CardShelf } from "../../components/library/CardShelf/CardShelf";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { SlipLayout } from "../../components/library/SlipLayout/SlipLayout";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { ReadLimitNotice } from "../../components/ReadLimitNotice/ReadLimitNotice";
import { FACET_KEYS, type FacetKey, facetGroups, narrowBy, toApiQuery } from "../../domain/filters";
import { searchResultHint } from "../../domain/search";
import { countFormat, languageName } from "../../domain/works";
import { useSiteSearch } from "../../hooks/queries/search";
import { useLanguages, useWorkList } from "../../hooks/queries/works";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useTableView } from "../../hooks/useTableView";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./SearchPage.module.css";

const PLACE_TYPES = "fandom,universe,character,announcement";
const PLACE_LIMIT = 8;

function hrefWith(params: URLSearchParams, key: string, value: string | null): string {
    const next = new URLSearchParams(params);

    if (value === null) {
        next.delete(key);
    } else {
        next.set(key, value);
    }

    return `/search?${next.toString()}`;
}

export function SearchPage() {
    const [params] = useSearchParams();
    const navigate = useNavigate();
    const query = params.get("q") ?? "";
    const tag = params.get("tag") ?? "";
    usePageTitle(query === "" ? "Search" : `Search: ${query}`);
    const narrow = new Map<FacetKey, string>(
        FACET_KEYS.flatMap((key): [FacetKey, string][] => {
            const value = params.get(key);
            return value === null ? [] : [[key, value]];
        }),
    );
    const [draft, setDraft] = useState(query);
    const [now] = useState(() => new Date());
    const table = usePagedList();
    const view = useTableView("search");
    const { languages } = useLanguages();
    const narrowing = narrowBy(narrow);
    const { list, loading, error } = useWorkList(
        toApiQuery({ ...narrowing, query, tag, page: table.page, pageSize: table.pageSize, facets: true }),
    );
    const { results: places } = useSiteSearch(query, PLACE_TYPES, "", PLACE_LIMIT, 0);
    const shown = list?.fanfics ?? [];
    const total = list?.total ?? 0;
    const capped = list?.total_capped ?? false;
    const groups =
        list?.facets === undefined
            ? []
            : facetGroups(list.facets, {
                  category: id => list.facets?.category_names[id] ?? id,
                  language: code => languageName(code, languages),
              }).filter(group => group.facets.length > 0);

    return (
        <div className={styles.page}>
            <PageTitle
                title={query === "" ? "Search the library" : `“${query}”`}
                lede={
                    loading
                        ? "Titles, summaries, fandoms and characters, in any language."
                        : `${countFormat.format(total)}${capped ? "+" : ""} ${total === 1 && !capped ? "story" : "stories"} ${query === "" && tag === "" ? "in the library" : "found"}`
                }
            />

            <SlipLayout
                list="search"
                title="Request slip"
                toggleLabel={narrow.size > 0 ? `Search and narrow (${narrow.size})` : "Search and narrow"}
                slip={
                    <>
                        <form
                            role="search"
                            className={styles.form}
                            onSubmit={event => {
                                event.preventDefault();
                                navigate(
                                    `/search?${table.keepTable(new URLSearchParams({ q: draft.trim() })).toString()}`,
                                );
                            }}
                        >
                            <TextField
                                label="Looking for"
                                type="search"
                                hint="Words, a phrase in quotes, or -word to leave it out."
                                value={draft}
                                onChange={event => {
                                    setDraft(event.target.value);
                                }}
                            />
                            <div className={styles.formActions}>
                                <Button type="submit" variant="primary">
                                    Search
                                </Button>
                            </div>
                        </form>
                        {tag !== "" && (
                            <p className={styles.tag}>
                                Tagged “{tag}” <Link to={hrefWith(params, "tag", null)}>Remove</Link>
                            </p>
                        )}
                        {groups.length > 0 && (
                            <div className={styles.groups}>
                                <h3 className={styles.narrowTitle}>Narrow results</h3>
                                {capped && <p>Counted from the first {countFormat.format(total)} matches.</p>}
                                {groups.map(group => {
                                    const active = narrow.get(group.key);

                                    return (
                                        <section key={group.key} aria-label={group.label} className={styles.group}>
                                            <h4 className={styles.groupTitle}>{group.label}</h4>
                                            <ul className={styles.facets}>
                                                {group.facets.map(facet => (
                                                    <li key={facet.value}>
                                                        {active === facet.value ? (
                                                            <Link
                                                                to={hrefWith(params, group.key, null)}
                                                                className={`${styles.facet} ${styles.active}`}
                                                                aria-label={`Remove ${facet.label}`}
                                                            >
                                                                <span dir="auto">{facet.label}</span>
                                                                <span aria-hidden="true">✕</span>
                                                            </Link>
                                                        ) : (
                                                            <Link
                                                                to={hrefWith(params, group.key, facet.value)}
                                                                className={styles.facet}
                                                            >
                                                                <span dir="auto">{facet.label}</span>
                                                                <span className={styles.facetCount}>
                                                                    {countFormat.format(facet.count)}
                                                                </span>
                                                            </Link>
                                                        )}
                                                    </li>
                                                ))}
                                            </ul>
                                        </section>
                                    );
                                })}
                            </div>
                        )}
                    </>
                }
            >
                {loading && (
                    <p className={styles.status} role="status">
                        Searching…
                    </p>
                )}
                {!loading && capped && query !== "" && (
                    <p className={styles.status}>
                        Showing the first {countFormat.format(total)} matches. Add more words to your search to find
                        others.
                    </p>
                )}
                {error !== null && (
                    <ReadLimitNotice error={error}>
                        <Banner tone="danger">{errorMessage(error, "The search could not be run.")}</Banner>
                    </ReadLimitNotice>
                )}
                {places.length > 0 && (
                    <nav aria-labelledby="places-title" className={styles.places}>
                        <h2 id="places-title" className={styles.placesTitle}>
                            See also
                        </h2>
                        <ul className={styles.placeList}>
                            {places.map(place => (
                                <li key={`${place.type}-${place.id}`}>
                                    <Link to={place.url} className={styles.place}>
                                        <span dir="auto" className={styles.placeName}>
                                            {place.title}
                                        </span>
                                        <span className={styles.placeHint}>{searchResultHint(place)}</span>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    </nav>
                )}
                {list !== null && shown.length === 0 && (
                    <p className={styles.empty}>No stories match. Try fewer words or remove a filter.</p>
                )}
                <PaginatedTable
                    label="Results"
                    table={table}
                    total={list?.total ?? null}
                    totalCapped={capped}
                    view={view}
                >
                    <CardShelf works={shown} now={now} view={view.mode} />
                </PaginatedTable>
            </SlipLayout>
        </div>
    );
}
