import { useState } from "react";
import { listedTitleOf, pickCategory, type PickedCategory, pickSearchResult } from "../../domain/posting";
import { MAX_WORK_CATEGORIES } from "../../domain/works";
import { useCreateCategory, useFandomForTitle, useLinkFandom } from "../../hooks/mutations/works";
import { useSiteSearch } from "../../hooks/queries/search";
import type { Category, MediaType, SearchResult } from "../../types/api";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { Combobox } from "../Combobox/Combobox";
import { type SelectOption, SelectField, TextField } from "../FormField/controls";
import styles from "./CategoryPicker.module.css";

export type CategoryPickerProps = {
    value: readonly PickedCategory[];
    onChange: (next: PickedCategory[]) => void;
    mediaTypes: readonly MediaType[];
};

type Draft = {
    name: string;
    mediaType: string;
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
    const [draft, setDraft] = useState<Draft | null>(null);
    const [adding, setAdding] = useState<string | null>(null);
    const create = useCreateCategory();
    const claim = useFandomForTitle();
    const link = useLinkFandom();
    const found = useSiteSearch(query, "fandom,universe,title", "", PICKER_RESULTS, 0);
    const typed = query.trim().toLocaleLowerCase();
    const exists = found.results.some(result => result.title.toLocaleLowerCase() === typed);
    const similarFound = useSiteSearch(draft?.name ?? "", "fandom", "", PICKER_RESULTS, 0);

    const chosen = new Set(value.map(category => category.id));
    const available = found.results.filter(category => !chosen.has(category.id));
    const mediaOptions: readonly SelectOption[] = [
        { value: "", label: "Choose a media type" },
        ...mediaTypes.map(mediaType => ({ value: mediaType.slug, label: mediaType.name })),
    ];
    const similar = draft === null ? [] : similarFound.results.filter(category => !chosen.has(category.id));
    const draftName = draft?.name.trim().toLocaleLowerCase() ?? "";
    const taken = similar.find(
        category => category.title.toLocaleLowerCase() === draftName && category.parent_id === draft?.mediaType,
    );

    const add = (category: PickedCategory) => {
        onChange([...value, category]);
        setDraft(null);
        create.reset();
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

            {draft !== null && (
                <div className={styles.draft} role="group" aria-label="New fandom">
                    <p className={styles.draftTitle}>Add a new fandom</p>
                    <TextField
                        label="Name"
                        hint="The name of the book, show, game or film it comes from."
                        value={draft.name}
                        onChange={event => {
                            setDraft({ ...draft, name: event.target.value });
                        }}
                    />
                    {similar.length > 0 && (
                        <div className={styles.similar}>
                            <p>Did you mean one of these? Using an existing one keeps its stories together.</p>
                            <ul className={styles.similarList}>
                                {similar.map(category => (
                                    <li key={category.id}>
                                        <Button
                                            size="small"
                                            onClick={() => {
                                                add(pickSearchResult(category));
                                            }}
                                        >
                                            Use {category.title}
                                        </Button>{" "}
                                        <span className={styles.itemHint}>
                                            {describeCategory(pickSearchResult(category), mediaTypes)}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}
                    <SelectField
                        label="Media type"
                        options={mediaOptions}
                        value={draft.mediaType}
                        onChange={event => {
                            setDraft({ ...draft, mediaType: event.target.value });
                        }}
                    />
                    {taken && (
                        <p className={styles.taken} role="alert">
                            “{taken.title}” already exists. Use it instead so its stories stay together.
                        </p>
                    )}
                    {create.error !== null && errorStatus(create.error) !== 409 && (
                        <Banner tone="danger">{errorMessage(create.error, "The fandom could not be added.")}</Banner>
                    )}
                    {errorStatus(create.error) === 409 && (
                        <p className={styles.taken} role="alert">
                            That fandom already exists. Search for it above and use it instead.
                        </p>
                    )}
                    <p className={styles.note}>You can use a new fandom straight away.</p>
                    <div className={styles.draftActions}>
                        <Button
                            variant="primary"
                            disabled={
                                draft.name.trim() === "" ||
                                draft.mediaType === "" ||
                                taken !== undefined ||
                                create.isPending
                            }
                            onClick={() => {
                                create.mutate(
                                    { name: draft.name.trim(), mediaType: draft.mediaType },
                                    {
                                        onSuccess: created => {
                                            add(pickCategory(created));
                                        },
                                    },
                                );
                            }}
                        >
                            Add fandom
                        </Button>
                        <Button
                            variant="ghost"
                            onClick={() => {
                                setDraft(null);
                                create.reset();
                            }}
                        >
                            Cancel
                        </Button>
                    </div>
                </div>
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

            {draft === null && adding === null && value.length < MAX_WORK_CATEGORIES && (
                <Combobox
                    label={value.length === 0 ? "Fandom" : "Crossover with (optional)"}
                    hint={
                        value.length === 0
                            ? "Start typing. Universes made on this site are listed too. If a fandom is not here yet, you can add it."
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
                    create={
                        exists
                            ? undefined
                            : {
                                  label: text => `Add “${text}” as a new fandom`,
                                  onCreate: text => {
                                      setDraft({ name: text, mediaType: "" });
                                  },
                              }
                    }
                />
            )}
        </div>
    );
}
