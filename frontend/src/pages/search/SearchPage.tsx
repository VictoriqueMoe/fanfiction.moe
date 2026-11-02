import { useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { TextField } from "../../components/FormField/controls";
import { Pagination } from "../../components/Pagination/Pagination";
import { ReadLimitNotice } from "../../components/ReadLimitNotice/ReadLimitNotice";
import { WorkBlurb } from "../../components/WorkBlurb/WorkBlurb";
import {
    FACET_KEYS,
    type FacetKey,
    facetGroups,
    narrowBy,
    PAGE_SIZE,
    pageFrom,
    toApiQuery,
} from "../../domain/filters";
import { searchResultHint } from "../../domain/search";
import { countFormat, languageName } from "../../domain/works";
import { useSiteSearch } from "../../hooks/queries/search";
import { useLanguages, useWorkList } from "../../hooks/queries/works";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./SearchPage.module.css";

const PLACE_TYPES = "fandom,universe,character";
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
    const narrow = new Map<FacetKey, string>(
        FACET_KEYS.flatMap((key): [FacetKey, string][] => {
            const value = params.get(key);
            return value === null ? [] : [[key, value]];
        }),
    );
    const [draft, setDraft] = useState(query);
    const [narrowOpen, setNarrowOpen] = useState(false);
    const searched = query !== "" || tag !== "";
    const page = pageFrom(params);
    const { languages } = useLanguages();
    const narrowing = narrowBy(narrow);
    const { list, loading, error } = useWorkList(
        toApiQuery({ ...narrowing, query, tag, page, facets: true }),
        searched,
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
              });

    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>Search</h1>
                <form
                    role="search"
                    className={styles.form}
                    onSubmit={event => {
                        event.preventDefault();
                        navigate(`/search?q=${encodeURIComponent(draft.trim())}`);
                    }}
                >
                    <TextField
                        label="Search titles, summaries and fandoms"
                        labelHidden
                        type="search"
                        placeholder="Search titles, summaries and fandoms"
                        value={draft}
                        onChange={event => {
                            setDraft(event.target.value);
                        }}
                    />
                    <Button type="submit" variant="primary">
                        Search
                    </Button>
                </form>
                {tag !== "" && (
                    <p className={styles.tag}>
                        Tagged “{tag}” <Link to={hrefWith(params, "tag", null)}>Remove</Link>
                    </p>
                )}
            </header>

            {!searched ? (
                <p className={styles.empty}>Type a title, a fandom or a phrase from a summary.</p>
            ) : (
                <div className={styles.layout}>
                    <section aria-label="Results" className={styles.results}>
                        <p className={styles.count} role="status">
                            {loading ? "Searching…" : `${countFormat.format(total)}${capped ? "+" : ""} found`}
                        </p>
                        {!loading && capped && (
                            <p className={styles.empty}>
                                Showing the closest matches. Add more words to your search to find others.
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
                                    Fandoms and characters
                                </h2>
                                <ul className={styles.placeList}>
                                    {places.map(place => (
                                        <li key={`${place.type}-${place.id}`}>
                                            <Link to={place.url} dir="auto">
                                                {place.title}
                                            </Link>{" "}
                                            <span className={styles.placeHint}>{searchResultHint(place)}</span>
                                        </li>
                                    ))}
                                </ul>
                            </nav>
                        )}
                        {list !== null && shown.length === 0 && (
                            <p className={styles.empty}>No stories match. Try fewer words or remove a filter.</p>
                        )}
                        {shown.length > 0 && (
                            <ol className={styles.list}>
                                {shown.map(work => (
                                    <li key={work.id}>
                                        <WorkBlurb work={work} />
                                    </li>
                                ))}
                            </ol>
                        )}
                        <Pagination
                            label="Pages of results"
                            page={page}
                            pageCount={Math.max(1, Math.ceil(total / PAGE_SIZE))}
                            hrefFor={target => hrefWith(params, "page", target > 1 ? String(target) : null)}
                        />
                    </section>
                    <aside
                        aria-labelledby="narrow-title"
                        className={narrowOpen ? `${styles.narrow} ${styles.open}` : styles.narrow}
                    >
                        <h2 id="narrow-title" className={styles.narrowTitle}>
                            Narrow results
                        </h2>
                        <Button
                            className={styles.narrowToggle}
                            aria-expanded={narrowOpen}
                            aria-controls="narrow-groups"
                            onClick={() => {
                                setNarrowOpen(!narrowOpen);
                            }}
                        >
                            {narrowOpen ? "Hide" : "Show"} ways to narrow ({narrow.size} chosen)
                        </Button>
                        <div id="narrow-groups" className={styles.groups}>
                            {groups
                                .filter(group => group.facets.length > 0)
                                .map(group => {
                                    const active = narrow.get(group.key);

                                    return (
                                        <section key={group.key} aria-label={group.label} className={styles.group}>
                                            <h3 className={styles.groupTitle}>{group.label}</h3>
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
                    </aside>
                </div>
            )}
        </div>
    );
}
