import { useId, useState } from "react";
import { useSearchParams } from "react-router";
import {
    filterChips,
    filtersToParams,
    hiddenReasons,
    parseFilters,
    SORT_OPTIONS,
    toApiQuery,
} from "../../domain/filters";
import { counted, countFormat, languageName } from "../../domain/works";
import { useGenres, useLanguages, useWorkList } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import { usePagedList } from "../../hooks/usePagedList";
import { useReaderFilters } from "../../hooks/useReaderFilters";
import { useReaderLanguages } from "../../hooks/useReaderLanguages";
import { useTableSort } from "../../hooks/useTableSort";
import { useTableView } from "../../hooks/useTableView";
import type { Character } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { FilterPanel } from "../FilterPanel/FilterPanel";
import { CardShelf } from "../library/CardShelf/CardShelf";
import { SlipLayout } from "../library/SlipLayout/SlipLayout";
import { PaginatedTable } from "../PaginatedTable/PaginatedTable";
import { ReadLimitNotice } from "../ReadLimitNotice/ReadLimitNotice";
import styles from "./CategoryWorks.module.css";

export type CategoryWorksProps = {
    categoryId: string | null;
    characters: readonly Character[];
};

export function CategoryWorks({ categoryId, characters }: CategoryWorksProps) {
    const [searchParams, setSearchParams] = useSearchParams();
    const table = usePagedList();
    const sort = useTableSort("fandom-stories", table, SORT_OPTIONS);
    const view = useTableView();
    const { user } = useAuth();
    const defaults = useReaderFilters();
    const reasonId = useId();
    const filters = { ...parseFilters(searchParams, defaults), sort: sort.value, direction: sort.direction };
    const { languages } = useLanguages();
    const { storyLanguages } = useReaderLanguages();
    const { genres } = useGenres();
    const { list, loading, error } = useWorkList(
        toApiQuery({
            filters,
            search: table.search,
            page: table.page,
            pageSize: table.pageSize,
            categoryId: categoryId ?? undefined,
            noFandom: categoryId === null,
            hidden: true,
        }),
    );
    const [now] = useState(() => new Date());

    const characterName = (id: string) => characters.find(character => character.id === id)?.name ?? id;
    const chips = filterChips(filters, characterName, code => languageName(code, languages), defaults);
    const total = list?.total ?? 0;
    const capped = list?.total_capped ?? false;
    const shownTotal = capped ? `${countFormat.format(total)}+ stories` : counted(total, "story", "stories");
    const hidden = list?.hidden_count ?? 0;
    const hiddenTotal =
        list?.hidden_capped === true
            ? `more than ${countFormat.format(hidden)} hidden stories`
            : `${countFormat.format(hidden)} hidden ${hidden === 1 ? "story" : "stories"}`;
    const reasons = hiddenReasons(
        user,
        filters,
        defaults,
        storyLanguages.map(code => languageName(code, languages)),
    );

    return (
        <SlipLayout
            list="fandom-stories"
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
                            setSearchParams(table.keepTable(filtersToParams(next, defaults)), { replace: true });
                        }}
                    />
                    <div className={styles.reset}>
                        <Button
                            variant="ghost"
                            disabled={chips.length === 0}
                            onClick={() => {
                                setSearchParams(
                                    table.keepTable(
                                        filtersToParams(
                                            {
                                                ...defaults,
                                                sort: filters.sort,
                                                direction: filters.direction,
                                            },
                                            defaults,
                                        ),
                                    ),
                                );
                            }}
                        >
                            Reset filters
                        </Button>
                    </div>
                </>
            }
        >
            {(loading || list !== null) && (
                <p className={styles.count} role="status">
                    {loading
                        ? "Loading stories…"
                        : `${shownTotal}${chips.length > 0 || table.search !== "" ? " match" : ""}`}
                </p>
            )}

            {chips.length > 0 && (
                <ul className={styles.chips} aria-label="Active filters">
                    {chips.map(chip => (
                        <li key={chip.key}>
                            <Button
                                size="small"
                                aria-label={`Remove filter: ${chip.label}`}
                                onClick={() => {
                                    setSearchParams(table.keepTable(filtersToParams(chip.without, defaults)));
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

            {list !== null && list.fanfics.length === 0 && table.search === "" && (
                <p className={styles.empty}>
                    {chips.length > 0 && "No stories match this slip. Remove a filter to see more."}
                    {chips.length === 0 && hidden > 0 && "No stories to show here."}
                    {chips.length === 0 && hidden === 0 && "No stories here yet. Be the first to post one."}
                </p>
            )}

            <PaginatedTable
                label="Stories"
                table={table}
                total={list?.total ?? null}
                totalCapped={capped}
                sort={sort}
                view={view}
                searchLabel="Search these stories"
            >
                {list !== null && <CardShelf works={list.fanfics} now={now} view={view.mode} />}
            </PaginatedTable>

            {hidden > 0 && (
                <p className={styles.hidden}>
                    <span
                        tabIndex={0}
                        className={styles.hiddenCount}
                        aria-describedby={reasons.length > 0 ? reasonId : undefined}
                    >
                        + {hiddenTotal}
                    </span>
                    {reasons.length > 0 && (
                        <span id={reasonId} role="tooltip" className={styles.why}>
                            {reasons.join(" ")}
                        </span>
                    )}
                </p>
            )}
        </SlipLayout>
    );
}
