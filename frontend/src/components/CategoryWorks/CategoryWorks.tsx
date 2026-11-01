import { useState } from "react";
import { useSearchParams } from "react-router";
import { DEFAULT_FILTERS, filterChips, filtersToParams, parseFilters, type WorkFilters } from "../../domain/filters";
import { countFormat } from "../../domain/works";
import { useSampleCategoryWorks } from "../../hooks/useSampleArchive";
import type { Character } from "../../types/api";
import { Button } from "../Button/Button";
import { FilterDialog } from "../FilterDialog/FilterDialog";
import { Pagination } from "../Pagination/Pagination";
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
    const [draft, setDraft] = useState<WorkFilters | null>(null);
    const { works, count, total, filtered } = useSampleCategoryWorks(categoryId, filters);
    const draftCount = useSampleCategoryWorks(categoryId, draft ?? filters).count;

    const characterName = (id: string) => characters.find(character => character.id === id)?.name ?? id;
    const chips = filterChips(filters, characterName);
    const apply = (next: WorkFilters) => {
        setSearchParams(filtersToParams(next));
    };

    return (
        <section aria-label="Stories" className={styles.works}>
            <div className={styles.toolbar}>
                <p className={styles.count} role="status">
                    {filtered
                        ? `${countFormat.format(count)} of ${countFormat.format(total)} stories match`
                        : `${countFormat.format(total)} ${total === 1 ? "story" : "stories"}`}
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

            {works.length === 0 ? (
                <p className={styles.empty}>
                    {filtered
                        ? "No stories match these filters. Remove a filter above to see more."
                        : "No stories here yet. Be the first to post one."}
                </p>
            ) : (
                <ol className={styles.list}>
                    {works.map(work => (
                        <li key={work.id}>
                            <WorkBlurb work={work} />
                        </li>
                    ))}
                </ol>
            )}

            <Pagination
                label="Pages of stories"
                page={1}
                pageCount={Math.max(1, Math.ceil(count / 20))}
                hrefFor={page => `${basePath}?page=${page}`}
            />

            {draft !== null && (
                <FilterDialog
                    value={draft}
                    characters={characters}
                    count={draftCount}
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
