import { useState } from "react";
import { listedTitleOf, pickCategory, type PickedCategory, pickSearchResult } from "../../domain/posting";
import { MAX_WORK_CATEGORIES } from "../../domain/works";
import { useFandomForTitle, useLinkFandom } from "../../hooks/mutations/works";
import { useSiteSearch } from "../../hooks/queries/search";
import type { Category, MediaType, SearchResult } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { Combobox } from "../Combobox/Combobox";
import styles from "./CategoryPicker.module.css";

export type CategoryPickerProps = {
    value: readonly PickedCategory[];
    onChange: (next: PickedCategory[]) => void;
    mediaTypes: readonly MediaType[];
};

const PICKER_RESULTS = 8;

function describeCategory(
    category: { kind: string; mediaType: string | null; owner: string | null },
    mediaTypes: readonly MediaType[],
): string {
    if (category.kind === "universe") {
        return category.owner === null ? "Universe" : `Universe by ${category.owner}`;
    }

    return mediaTypes.find(mediaType => mediaType.slug === category.mediaType)?.name ?? "Fandom";
}

function describeResult(result: SearchResult, mediaTypes: readonly MediaType[]): string {
    if (result.type === "title") {
        return `${result.parent_title ?? "Listed"}, nobody has written for it here yet`;
    }

    return describeCategory(pickSearchResult(result), mediaTypes);
}

export function CategoryPicker({ value, onChange, mediaTypes }: CategoryPickerProps) {
    const [query, setQuery] = useState("");
    const [adding, setAdding] = useState<string | null>(null);
    const claim = useFandomForTitle();
    const link = useLinkFandom();
    const found = useSiteSearch(query, "fandom,universe,title", "", PICKER_RESULTS, 0);

    const chosen = new Set(value.map(category => category.id));
    const available = found.results.filter(category => !chosen.has(category.id));

    const add = (category: PickedCategory) => {
        onChange([...value, category]);
        claim.reset();
        link.reset();
    };

    const choose = (result: SearchResult) => {
        const listed = listedTitleOf(result);
        if (listed === null && result.type !== "fandom") {
            add(pickSearchResult(result));
            return;
        }

        const settled = {
            onSuccess: (fandom: Category) => {
                add(pickCategory(fandom));
            },
            onSettled: () => {
                setAdding(null);
            },
        };

        setAdding(result.title);
        if (listed !== null) {
            claim.mutate(listed, settled);
            return;
        }

        link.mutate(result.id, settled);
    };

    return (
        <div className={styles.picker}>
            {value.length > 0 && (
                <ul className={styles.chosen}>
                    {value.map((category, index) => (
                        <li key={category.id} className={styles.item}>
                            <div className={styles.itemText}>
                                <span className={styles.itemName} dir="auto">
                                    {category.name}
                                </span>
                                <span className={styles.itemHint}>
                                    {index > 0 ? "Crossover, " : ""}
                                    {describeCategory(category, mediaTypes)}
                                    {category.isNew && ", new"}
                                </span>
                            </div>
                            <Button
                                size="small"
                                variant="ghost"
                                aria-label={`Remove ${category.name}`}
                                onClick={() => {
                                    onChange(value.filter(other => other.id !== category.id));
                                }}
                            >
                                Remove
                            </Button>
                        </li>
                    ))}
                </ul>
            )}

            {claim.error !== null && (
                <Banner tone="danger">{errorMessage(claim.error, "That fandom could not be added.")}</Banner>
            )}
            {link.error !== null && (
                <Banner tone="danger">{errorMessage(link.error, "That fandom could not be added.")}</Banner>
            )}

            {adding !== null && (
                <p className={styles.note} role="status">
                    Adding “{adding}”…
                </p>
            )}

            {adding === null && value.length < MAX_WORK_CATEGORIES && (
                <Combobox
                    label={value.length === 0 ? "Fandom" : "Crossover with (optional)"}
                    hint={
                        value.length === 0
                            ? "Start typing. Universes made on this site are listed too. A fandom that is not listed cannot be added by hand."
                            : "Add a second fandom or universe if this is a crossover."
                    }
                    search={() => available}
                    onQueryChange={setQuery}
                    describe={result => ({
                        id: result.id,
                        label: result.title,
                        hint: describeResult(result, mediaTypes),
                    })}
                    onSelect={choose}
                />
            )}
        </div>
    );
}
