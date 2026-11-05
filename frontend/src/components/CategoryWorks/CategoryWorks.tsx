import { useState } from "react";
import { useSearchParams } from "react-router";
import {
    DEFAULT_FILTERS,
    filterChips,
    filtersToParams,
    PAGE_SIZE,
    pageFrom,
    parseFilters,
    toApiQuery,
} from "../../domain/filters";
import { counted, languageName } from "../../domain/works";
import { useGenres, useLanguages, useWorkList } from "../../hooks/queries/works";
import type { Character } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { FilterPanel } from "../FilterPanel/FilterPanel";
import { CardShelf } from "../library/CardShelf/CardShelf";
import { SlipLayout } from "../library/SlipLayout/SlipLayout";
import { Pagination } from "../Pagination/Pagination";
import { ReadLimitNotice } from "../ReadLimitNotice/ReadLimitNotice";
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
    const { languages } = useLanguages();
    const { genres } = useGenres();
    const { list, loading, error } = useWorkList(toApiQuery({ filters, page, categoryId }));
    const [now] = useState(() => new Date());

    const characterName = (id: string) => characters.find(character => character.id === id)?.name ?? id;
    const chips = filterChips(filters, characterName, code => languageName(code, languages));
    const total = list?.total ?? 0;

    const pageParams = (target: number) => {
        const next = filtersToParams(filters);
        if (target > 1) {
            next.set("page", String(target));
        }

        const query = next.toString();

        return query === "" ? basePath : `${basePath}?${query}`;
    };

    return (
        <SlipLayout
            title="Request slip"
            toggleLabel={chips.length > 0 ? `Filters (${chips.length})` : "Filters"}
            slip={
                <>
                    <FilterPanel
                        value={filters}
                        characters={characters}
                        languages={languages}
                        genres={genres}
                        onChange={next => {
                            setSearchParams(filtersToParams(next), { replace: true });
                        }}
                    />
                    <div className={styles.reset}>
                        <Button
                            variant="ghost"
                            disabled={chips.length === 0}
                            onClick={() => {
                                setSearchParams(filtersToParams({ ...DEFAULT_FILTERS, sort: filters.sort }));
                            }}
                        >
                            Reset filters
                        </Button>
                    </div>
                </>
            }
        >
            <p className={styles.count} role="status">
                {loading
                    ? "Loading stories…"
                    : `${counted(total, "story", "stories")}${chips.length > 0 ? " match" : ""}`}
            </p>

            {chips.length > 0 && (
                <ul className={styles.chips} aria-label="Active filters">
                    {chips.map(chip => (
                        <li key={chip.key}>
                            <Button
                                size="small"
                                aria-label={`Remove filter: ${chip.label}`}
                                onClick={() => {
                                    setSearchParams(filtersToParams(chip.without));
                                }}
                            >
                                {chip.label} <span aria-hidden="true">✕</span>
                            </Button>
                        </li>
                    ))}
                </ul>
            )}

            {error !== null && (
                <ReadLimitNotice error={error}>
                    <Banner tone="danger">{errorMessage(error, "The stories could not be loaded.")}</Banner>
                </ReadLimitNotice>
            )}

            {list !== null && list.fanfics.length === 0 && (
                <p className={styles.empty}>
                    {chips.length > 0
                        ? "No stories match this slip. Remove a filter to see more."
                        : "No stories here yet. Be the first to post one."}
                </p>
            )}

            {list !== null && <CardShelf works={list.fanfics} now={now} />}

            <Pagination
                label="Pages of stories"
                page={page}
                pageCount={Math.max(1, Math.ceil(total / PAGE_SIZE))}
                hrefFor={pageParams}
            />
        </SlipLayout>
    );
}
