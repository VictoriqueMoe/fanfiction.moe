import { useState } from "react";
import { useSearchParams } from "react-router";
import {
    DEFAULT_FILTERS,
    filterChips,
    filtersToParams,
    isFiltered,
    PAGE_SIZE,
    pageFrom,
    parseFilters,
    toApiQuery,
    type WorkFilters,
} from "../../domain/filters";
import { countFormat, languageName } from "../../domain/works";
import { useGenres, useLanguages, useWorkList } from "../../hooks/queries/works";
import type { Character } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { FilterDialog } from "../FilterDialog/FilterDialog";
import { Pagination } from "../Pagination/Pagination";
import { ReadLimitNotice } from "../ReadLimitNotice/ReadLimitNotice";
import { WorkBlurb } from "../WorkBlurb/WorkBlurb";
import styles from "./CategoryWorks.module.css";

export type CategoryWorksProps = {
    categoryId: string;
    characters: readonly Character[];
    basePath: string;
};

export function CategoryWorks({ categoryId, characters, basePath }: CategoryWorksProps) {
    const [searchParams, setSearchParams] = useSearchParams();
    const filters = parseFilters(searchParams);
    const page = pageFrom(searchParams);
    const [draft, setDraft] = useState<WorkFilters | null>(null);
    const { languages } = useLanguages();
    const { genres } = useGenres();
    const { list, loading, error } = useWorkList(toApiQuery({ filters, page, categoryId }));
    const draftList = useWorkList(toApiQuery({ filters: draft ?? filters, page: 1, categoryId }), draft !== null);

    const characterName = (id: string) => characters.find(character => character.id === id)?.name ?? id;
    const chips = filterChips(filters, characterName, code => languageName(code, languages));
    const filtered = isFiltered(filters);
    const total = list?.total ?? 0;
    const apply = (next: WorkFilters) => {
        setSearchParams(filtersToParams(next));
    };

    const pageParams = (target: number) => {
        const next = filtersToParams(filters);
        if (target > 1) {
            next.set("page", String(target));
        }

        const query = next.toString();

        return query === "" ? basePath : `${basePath}?${query}`;
    };

    return (
        <section aria-label="Stories" className={styles.works}>
            <div className={styles.toolbar}>
                <p className={styles.count} role="status">
                    {loading
                        ? "Loading stories…"
                        : `${countFormat.format(total)} ${total === 1 ? "story" : "stories"}${filtered ? " match" : ""}`}
                </p>
                <Button
                    variant="primary"
                    onClick={() => {
                        setDraft(filters);
                    }}
                >
                    Filter stories
                </Button>
            </div>

            {chips.length > 0 && (
                <ul className={styles.chips} aria-label="Active filters">
                    {chips.map(chip => (
                        <li key={chip.key}>
                            <Button
                                size="small"
                                aria-label={`Remove filter: ${chip.label}`}
                                onClick={() => {
                                    apply(chip.without);
                                }}
                            >
                                {chip.label} <span aria-hidden="true">✕</span>
                            </Button>
                        </li>
                    ))}
                    <li>
                        <Button
                            size="small"
                            variant="ghost"
                            onClick={() => {
                                apply({ ...DEFAULT_FILTERS, sort: filters.sort });
                            }}
                        >
                            Clear all
                        </Button>
                    </li>
                </ul>
            )}

            {error !== null && (
                <ReadLimitNotice error={error}>
                    <Banner tone="danger">{errorMessage(error, "The stories could not be loaded.")}</Banner>
                </ReadLimitNotice>
            )}

            {list !== null && list.fanfics.length === 0 && (
                <p className={styles.empty}>
                    {filtered
                        ? "No stories match these filters. Remove a filter above to see more."
                        : "No stories here yet. Be the first to post one."}
                </p>
            )}

            {list !== null && list.fanfics.length > 0 && (
                <ol className={styles.list}>
                    {list.fanfics.map(work => (
                        <li key={work.id}>
                            <WorkBlurb work={work} />
                        </li>
                    ))}
                </ol>
            )}

            <Pagination
                label="Pages of stories"
                page={page}
                pageCount={Math.max(1, Math.ceil(total / PAGE_SIZE))}
                hrefFor={pageParams}
            />

            {draft !== null && (
                <FilterDialog
                    value={draft}
                    characters={characters}
                    languages={languages}
                    genres={genres}
                    count={draftList.fetching ? null : (draftList.list?.total ?? 0)}
                    onChange={setDraft}
                    onApply={() => {
                        apply(draft);
                        setDraft(null);
                    }}
                    onClose={() => {
                        setDraft(null);
                    }}
                />
            )}
        </section>
    );
}
