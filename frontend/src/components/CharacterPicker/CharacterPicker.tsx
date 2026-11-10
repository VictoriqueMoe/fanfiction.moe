import { useState } from "react";
import {
    isNewFandom,
    newCharacter,
    PAIRING_GROUPS,
    pairingProblems,
    type PickedCategory,
    type PickedCharacter,
    toWorkCharacters,
} from "../../domain/posting";
import { MAX_WORK_CHARACTERS } from "../../domain/works";
import { useSiteSearch } from "../../hooks/queries/search";
import { useCategories, useCharacters, useMyCharactersWithoutFandom } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { CharacterLine } from "../CharacterLine/CharacterLine";
import { Choice } from "../Choice/Choice";
import { Combobox } from "../Combobox/Combobox";
import { type SelectOption, SelectField, TextField } from "../FormField/controls";
import styles from "./CharacterPicker.module.css";

export type CharacterPickerProps = {
    categories: readonly PickedCategory[];
    noFandom: boolean;
    value: readonly PickedCharacter[];
    onChange: (next: PickedCharacter[]) => void;
};

type Draft = {
    name: string;
    categoryId: string;
    original: boolean;
};

const PICKER_RESULTS = 8;

const PAIRING_OPTIONS: readonly SelectOption[] = [
    { value: "", label: "Not paired" },
    ...PAIRING_GROUPS.map(group => ({ value: String(group), label: `Pairing ${group}` })),
];

export function CharacterPicker({ categories, noFandom, value, onChange }: CharacterPickerProps) {
    const [draft, setDraft] = useState<Draft | null>(null);
    const [query, setQuery] = useState("");
    const { user } = useAuth();
    const categoryIds = categories.filter(category => !isNewFandom(category)).map(category => category.id);
    const { characters: fandomCast } = useCharacters(categoryIds);
    const { characters: ownCast } = useMyCharactersWithoutFandom(noFandom);
    const cast = noFandom ? ownCast : fandomCast;
    const { categories: details } = useCategories(categoryIds);
    const { results: matches } = useSiteSearch(
        noFandom ? "" : query,
        "character",
        categoryIds.join(","),
        PICKER_RESULTS,
        0,
    );
    const similarFound = useSiteSearch(
        draft === null || noFandom ? "" : draft.name,
        "character",
        draft?.categoryId ?? "",
        PICKER_RESULTS,
        0,
    );
    const listed = new Set(details.filter(category => category.external === "ready").map(category => category.id));
    const loading = details.filter(category => category.external === "loading").map(category => category.name);
    const loadingKey = loading.join("\n");
    const [seenLoading, setSeenLoading] = useState(loadingKey);
    const [arrived, setArrived] = useState<string[]>([]);

    if (seenLoading !== loadingKey) {
        const finished = seenLoading === "" ? [] : seenLoading.split("\n").filter(name => !loading.includes(name));
        setSeenLoading(loadingKey);
        if (finished.length > 0) {
            setArrived(finished);
        }
    }

    if (!noFandom && categories.length === 0) {
        return (
            <p className={styles.waiting}>
                Pick a fandom or universe under “Where it belongs” first. Its characters will be listed here.
            </p>
        );
    }

    const chosen = new Set(value.map(character => character.id));
    const search = (text: string) => {
        const open = cast.filter(character => !chosen.has(character.id));
        if (text === "") {
            const mine = open.filter(character => character.is_original && character.owner?.id === user?.id);

            return [...mine, ...open.filter(character => !mine.includes(character))];
        }

        if (noFandom) {
            const typed = text.toLocaleLowerCase();

            return open.filter(character => character.name.toLocaleLowerCase().includes(typed));
        }

        const byId = new Map(open.map(character => [character.id, character]));

        return matches.flatMap(match => byId.get(match.id) ?? []);
    };
    const categoryName = (id: string | null) => categories.find(category => category.id === id)?.name ?? "";
    const problems = pairingProblems(value);
    const categoryOptions: readonly SelectOption[] = categories.map(category => ({
        value: category.id,
        label: category.name,
    }));
    const draftHome = categories.find(category => category.id === draft?.categoryId);
    const draftIsOriginal = draft !== null && (noFandom || draft.original || draftHome?.kind === "universe");
    const draftName = draft?.name.trim().toLocaleLowerCase() ?? "";
    const draftTaken =
        draft !== null &&
        !draftIsOriginal &&
        cast.some(
            character =>
                character.category_id === draft.categoryId &&
                !character.is_original &&
                character.name.toLocaleLowerCase() === draftName,
        );
    const similar =
        draft === null || draftIsOriginal || draftTaken
            ? []
            : similarFound.results.flatMap(
                  result =>
                      cast.find(
                          character =>
                              character.id === result.id &&
                              character.category_id === draft.categoryId &&
                              !character.is_original &&
                              !chosen.has(character.id),
                      ) ?? [],
              );

    const add = (character: PickedCharacter) => {
        onChange([...value, character]);
        setDraft(null);
    };

    const setPairing = (id: string, pairing: number | null) => {
        onChange(value.map(character => (character.id === id ? { ...character, pairing } : character)));
    };

    return (
        <div className={styles.picker}>
            {value.length > 0 && (
                <ul className={styles.chosen}>
                    {value.map(character => (
                        <li key={character.id} className={styles.item}>
                            <div className={styles.itemText}>
                                <span className={styles.itemName} dir="auto">
                                    {character.name}
                                    {character.isOriginal && <abbr title="Original character"> OC</abbr>}
                                </span>
                                <span className={styles.itemHint}>
                                    {categoryName(character.categoryId)}
                                    {character.isNew && ", new"}
                                </span>
                            </div>
                            <div className={styles.pairing}>
                                <SelectField
                                    label={`Pairing for ${character.name}`}
                                    labelHidden
                                    options={PAIRING_OPTIONS}
                                    value={character.pairing === null ? "" : String(character.pairing)}
                                    onChange={event => {
                                        setPairing(
                                            character.id,
                                            event.target.value === "" ? null : Number(event.target.value),
                                        );
                                    }}
                                />
                            </div>
                            <Button
                                size="small"
                                variant="ghost"
                                aria-label={`Remove ${character.name}`}
                                onClick={() => {
                                    onChange(value.filter(other => other.id !== character.id));
                                }}
                            >
                                Remove
                            </Button>
                        </li>
                    ))}
                </ul>
            )}

            {problems.length > 0 && (
                <p className={styles.problem} role="status">
                    {problems.join(" ")}
                </p>
            )}

            {loading.length > 0 && (
                <Banner tone="info">
                    {cast.length === 0
                        ? `Getting the characters for ${loading.join(" and ")}. You can type a name while you wait.`
                        : `Checking the rest of ${loading.join(" and ")} for more characters. Pick from the ${cast.length} already here, or type a name.`}
                    <span className={styles.progress} aria-hidden="true" />
                </Banner>
            )}

            {loading.length === 0 && arrived.length > 0 && (
                <Banner tone="success">
                    All the characters for {arrived.join(" and ")} are here: {cast.length} to pick from.
                </Banner>
            )}

            {value.length > 0 && (
                <div className={styles.preview}>
                    <span className={styles.previewLabel}>Readers will see</span>
                    <CharacterLine characters={toWorkCharacters(value)} linked={false} />
                </div>
            )}

            {draft !== null && (
                <div className={styles.draft} role="group" aria-label="New character">
                    <p className={styles.draftTitle}>Add a new character</p>
                    <TextField
                        label="Name"
                        value={draft.name}
                        onChange={event => {
                            setDraft({ ...draft, name: event.target.value });
                        }}
                    />
                    {categories.length > 1 && (
                        <SelectField
                            label="Belongs to"
                            options={categoryOptions}
                            value={draft.categoryId}
                            onChange={event => {
                                setDraft({ ...draft, categoryId: event.target.value });
                            }}
                        />
                    )}
                    {noFandom && (
                        <p className={styles.waiting}>
                            A story with no fandom has your own original characters (OCs), each with its own page for a
                            backstory, and you can use them again in your other stories with no fandom.
                        </p>
                    )}
                    {!noFandom && listed.has(draft.categoryId) && !draft.original && (
                        <p className={styles.waiting}>
                            This fandom&apos;s characters come from its official list. If someone from the canon is
                            missing, add them here: they join the fandom&apos;s cast for every writer, marked new until
                            they are checked.
                        </p>
                    )}
                    {similar.length > 0 && (
                        <div className={styles.similar}>
                            <p>Did you mean one of these? Picking the one already here keeps their stories together.</p>
                            <ul className={styles.similarList}>
                                {similar.map(character => (
                                    <li key={character.id}>
                                        <Button
                                            size="small"
                                            onClick={() => {
                                                add({
                                                    id: character.id,
                                                    name: character.name,
                                                    isOriginal: false,
                                                    categoryId: character.category_id ?? "",
                                                    pairing: null,
                                                    isNew: false,
                                                });
                                            }}
                                        >
                                            Pick {character.name}
                                        </Button>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}
                    {!noFandom && (
                        <Choice
                            type="checkbox"
                            label="This is my own original character (OC)"
                            hint="It gets its own page, where you can write a backstory."
                            checked={draft.original}
                            onChange={event => {
                                setDraft({ ...draft, original: event.target.checked });
                            }}
                        />
                    )}
                    {draftTaken && (
                        <p className={styles.problem} role="alert">
                            {draft.name.trim()} is already listed. Pick them from the list instead.
                        </p>
                    )}
                    <p className={styles.waiting}>They are added to the site when you post the story.</p>
                    <div className={styles.draftActions}>
                        <Button
                            variant="primary"
                            disabled={draft.name.trim() === "" || draftTaken}
                            onClick={() => {
                                const character = newCharacter(draft.name.trim(), draft.categoryId, draftIsOriginal);
                                if (chosen.has(character.id)) {
                                    setDraft(null);
                                    return;
                                }

                                add(character);
                            }}
                        >
                            Add character
                        </Button>
                        <Button
                            variant="ghost"
                            onClick={() => {
                                setDraft(null);
                            }}
                        >
                            Cancel
                        </Button>
                    </div>
                </div>
            )}

            {draft === null && value.length < MAX_WORK_CHARACTERS && (
                <Combobox
                    label="Add a character"
                    hint={
                        noFandom && ownCast.length === 0
                            ? `You have no characters of your own without a fandom yet. Type a name to make one. Up to ${MAX_WORK_CHARACTERS}; give two characters the same pairing number to pair them.`
                            : `Click to see the cast, your own characters first, or type to search. Up to ${MAX_WORK_CHARACTERS}; give two characters the same pairing number to pair them.`
                    }
                    search={search}
                    onQueryChange={setQuery}
                    describe={character => ({
                        id: character.id,
                        label: character.name,
                        hint: character.is_original
                            ? [`OC by ${character.owner?.username ?? "someone"}`, categoryName(character.category_id)]
                                  .filter(Boolean)
                                  .join(", ")
                            : categoryName(character.category_id),
                    })}
                    onSelect={character => {
                        add({
                            id: character.id,
                            name: character.name,
                            isOriginal: character.is_original,
                            categoryId: character.category_id ?? "",
                            pairing: null,
                            isNew: false,
                        });
                    }}
                    create={{
                        label: query =>
                            noFandom
                                ? `Add “${query}” as your own original character`
                                : `Add “${query}” as a new character`,
                        onCreate: query => {
                            if (noFandom) {
                                setDraft({ name: query, categoryId: "", original: true });
                                return;
                            }

                            const home = categories[0];
                            setDraft({ name: query, categoryId: home.id, original: home.kind === "universe" });
                        },
                    }}
                />
            )}
        </div>
    );
}
