import { useState } from "react";
import { listedTitleOf, newFandom, pickCategory, type PickedCategory, pickSearchResult } from "../../domain/posting";
import { MAX_WORK_CATEGORIES } from "../../domain/works";
import { useCheckCategory, useFandomForTitle, useLinkFandom } from "../../hooks/mutations/works";
import { useSiteSearch } from "../../hooks/queries/search";
import { useMyCategories } from "../../hooks/queries/works";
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

type PickerEntry = { kind: "found"; result: SearchResult } | { kind: "written"; category: Category };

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
    const [existing, setExisting] = useState<Category | null>(null);
    const [adding, setAdding] = useState<string | null>(null);
    const check = useCheckCategory();
    const claim = useFandomForTitle();
    const link = useLinkFandom();
    const found = useSiteSearch(query, "fandom,universe,title", "", PICKER_RESULTS, 0);
    const similarFound = useSiteSearch(draft?.name ?? "", "fandom,title", "", PICKER_RESULTS, 0);
    const { categories: written } = useMyCategories(PICKER_RESULTS);

    const typed = query.trim().toLocaleLowerCase();
    const exists = found.results.some(result => result.exact || result.title.toLocaleLowerCase() === typed);
    const chosen = new Set(value.map(category => category.id));
    const available: PickerEntry[] = found.results
        .filter(result => !chosen.has(result.id))
        .map(result => ({ kind: "found", result }));
    const yours: PickerEntry[] = written
        .filter(category => !chosen.has(category.id))
        .map(category => ({ kind: "written", category }));
    const similar = draft === null ? [] : similarFound.results.filter(result => !chosen.has(result.id));
    const mediaOptions: readonly SelectOption[] = [
        { value: "", label: "Choose a media type" },
        ...mediaTypes.map(mediaType => ({ value: mediaType.slug, label: mediaType.name })),
    ];

    const add = (category: PickedCategory) => {
        onChange([...value, category]);
        setDraft(null);
        setExisting(null);
        check.reset();
        claim.reset();
        link.reset();
    };

    const editDraft = (next: Draft) => {
        setDraft(next);
        setExisting(null);
    };

    const settled = (name: string) => {
        setAdding(name);

        return {
            onSuccess: (fandom: Category) => {
                add(pickCategory(fandom));
            },
            onSettled: () => {
                setAdding(null);
            },
        };
    };

    const chooseResult = (result: SearchResult) => {
        const listed = listedTitleOf(result);
        if (listed === null && result.type !== "fandom") {
            add(pickSearchResult(result));
            return;
        }

        if (listed !== null) {
            claim.mutate(listed, settled(result.title));
            return;
        }

        link.mutate(result.id, settled(result.title));
    };

    const choose = (entry: PickerEntry) => {
        if (entry.kind === "found") {
            chooseResult(entry.result);
            return;
        }

        if (entry.category.kind === "universe") {
            add(pickCategory(entry.category));
            return;
        }

        link.mutate(entry.category.id, settled(entry.category.name));
    };

    const submit = (name: string, mediaType: string, differentWork: boolean) => {
        check.mutate(
            { name, mediaType, differentWork },
            {
                onSuccess: match => {
                    if (match !== undefined) {
                        setExisting(match);
                        return;
                    }

                    const fandom = newFandom(name, mediaType, differentWork);
                    if (chosen.has(fandom.id)) {
                        setDraft(null);
                        return;
                    }

                    add(fandom);
                },
            },
        );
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
                    <p className={styles.draftTitle}>Add a fandom that is not listed</p>
                    <p className={styles.note}>
                        For a real book, show, game or film. For a world of your own, choose “An original story” above
                        instead.
                    </p>
                    <TextField
                        label="Name"
                        hint="The name of the book, show, game or film it comes from."
                        value={draft.name}
                        onChange={event => {
                            editDraft({ ...draft, name: event.target.value });
                        }}
                    />
                    {similar.length > 0 && (
                        <div className={styles.similar}>
                            <p>Did you mean one of these? Using an existing one keeps its stories together.</p>
                            <ul className={styles.similarList}>
                                {similar.map(result => (
                                    <li key={result.id}>
                                        <Button
                                            size="small"
                                            onClick={() => {
                                                chooseResult(result);
                                            }}
                                        >
                                            Use {result.title}
                                        </Button>{" "}
                                        <span className={styles.itemHint}>{describeResult(result, mediaTypes)}</span>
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
                            editDraft({ ...draft, mediaType: event.target.value });
                        }}
                    />
                    {existing !== null && (
                        <p className={styles.taken} role="alert" dir="auto">
                            This is already here as {existing.name} (
                            {describeCategory(pickCategory(existing), mediaTypes)}). Use it so its stories stay
                            together.
                        </p>
                    )}
                    {check.error !== null && errorStatus(check.error) !== 409 && (
                        <Banner tone="danger">{errorMessage(check.error, "The fandom could not be added.")}</Banner>
                    )}
                    {errorStatus(check.error) === 409 && (
                        <p className={styles.taken} role="alert">
                            That fandom already exists. Search for it above and use it instead.
                        </p>
                    )}
                    <p className={styles.note}>It is added to the site when you post the story.</p>
                    <div className={styles.draftActions}>
                        {existing === null ? (
                            <Button
                                variant="primary"
                                disabled={draft.name.trim() === "" || draft.mediaType === "" || check.isPending}
                                onClick={() => {
                                    submit(draft.name.trim(), draft.mediaType, false);
                                }}
                            >
                                Add fandom
                            </Button>
                        ) : (
                            <>
                                <Button
                                    variant="primary"
                                    onClick={() => {
                                        add(pickCategory(existing));
                                    }}
                                >
                                    Use it
                                </Button>
                                <Button
                                    variant="ghost"
                                    disabled={check.isPending}
                                    onClick={() => {
                                        submit(draft.name.trim(), draft.mediaType, true);
                                    }}
                                >
                                    This is a different work
                                </Button>
                            </>
                        )}
                        <Button
                            variant="ghost"
                            onClick={() => {
                                setDraft(null);
                                setExisting(null);
                                check.reset();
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
                            ? "Click to see the fandoms and universes you have written in, or start typing. Universes made on this site are listed too. If a real fandom is not listed, you can add it."
                            : "Add a second fandom or universe if this is a crossover."
                    }
                    search={text => (text === "" ? yours : available)}
                    onQueryChange={setQuery}
                    describe={entry =>
                        entry.kind === "written"
                            ? {
                                  id: entry.category.id,
                                  label: entry.category.name,
                                  hint: `${describeCategory(pickCategory(entry.category), mediaTypes)}, you have written here`,
                              }
                            : {
                                  id: entry.result.id,
                                  label: entry.result.title,
                                  hint: describeResult(entry.result, mediaTypes),
                              }
                    }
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
