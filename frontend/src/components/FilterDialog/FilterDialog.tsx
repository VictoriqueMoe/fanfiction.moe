import {
    DEFAULT_FILTERS,
    LENGTH_OPTIONS,
    pickOption,
    RATING_RANGE_OPTIONS,
    SORT_OPTIONS,
    STATUS_OPTIONS,
    TIME_OPTIONS,
    type CharacterSlots,
    type WorkFilters,
} from "../../domain/filters";
import { countFormat } from "../../domain/works";
import type { Character, Language } from "../../types/api";
import { Button } from "../Button/Button";
import { Choice } from "../Choice/Choice";
import { type SelectOption, SelectField } from "../FormField/controls";
import { Modal } from "../Modal/Modal";
import styles from "./FilterDialog.module.css";

export type FilterDialogProps = {
    value: WorkFilters;
    characters: readonly Character[];
    languages: readonly Language[];
    genres: readonly string[];
    count: number | null;
    onChange: (filters: WorkFilters) => void;
    onApply: () => void;
    onClose: () => void;
};

const SLOT_NAMES: readonly string[] = ["A", "B", "C", "D"];

export function FilterDialog({
    value: draft,
    characters,
    languages,
    genres,
    count,
    onChange,
    onApply,
    onClose,
}: FilterDialogProps) {
    const update = (change: Partial<WorkFilters>) => {
        onChange({ ...draft, ...change });
    };

    const setSlot = (index: number, id: string) => {
        const next = [...draft.characters];
        next[index] = id;
        const slots: CharacterSlots = [next[0], next[1], next[2], next[3]];
        update({ characters: slots });
    };

    const genreOptions: readonly SelectOption[] = [
        { value: "", label: "Any genre" },
        ...genres.map(genre => ({ value: genre, label: genre })),
    ];
    const characterOptions: readonly SelectOption[] = [
        { value: "", label: "Any character" },
        ...characters
            .toSorted((a, b) => a.name.localeCompare(b.name))
            .map(character => ({
                value: character.id,
                label: character.is_original ? `${character.name} (OC)` : character.name,
            })),
    ];
    const languageOptions: readonly SelectOption[] = [
        { value: "", label: "Any language" },
        ...languages.map(language => ({ value: language.code, label: language.name })),
    ];
    return (
        <Modal
            isOpen
            title="Filter stories"
            onClose={onClose}
            footer={
                <>
                    <Button
                        variant="ghost"
                        className={styles.reset}
                        onClick={() => {
                            onChange({ ...DEFAULT_FILTERS, sort: draft.sort });
                        }}
                    >
                        Reset
                    </Button>
                    <p className={styles.count} role="status">
                        {count === null
                            ? "Counting…"
                            : `${countFormat.format(count)} ${count === 1 ? "story" : "stories"}`}
                    </p>
                    <Button onClick={onClose}>Cancel</Button>
                    <Button variant="primary" onClick={onApply}>
                        Show stories
                    </Button>
                </>
            }
        >
            <form
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                    onApply();
                }}
            >
                <fieldset className={styles.section}>
                    <legend className={styles.legend}>Show stories with</legend>
                    <div className={styles.grid}>
                        <SelectField
                            label="Sort by"
                            options={SORT_OPTIONS}
                            value={draft.sort}
                            onChange={event => {
                                update({ sort: pickOption(SORT_OPTIONS, event.target.value, DEFAULT_FILTERS.sort) });
                            }}
                        />
                        <SelectField
                            label="Updated"
                            options={TIME_OPTIONS}
                            value={draft.time}
                            onChange={event => {
                                update({ time: pickOption(TIME_OPTIONS, event.target.value, DEFAULT_FILTERS.time) });
                            }}
                        />
                        <SelectField
                            label="Genre"
                            options={genreOptions}
                            value={draft.genreA}
                            onChange={event => {
                                update({ genreA: event.target.value });
                            }}
                        />
                        <SelectField
                            label="And genre"
                            options={genreOptions}
                            value={draft.genreB}
                            onChange={event => {
                                update({ genreB: event.target.value });
                            }}
                        />
                        <SelectField
                            label="Rating"
                            options={RATING_RANGE_OPTIONS}
                            value={draft.rating}
                            onChange={event => {
                                update({
                                    rating: pickOption(
                                        RATING_RANGE_OPTIONS,
                                        event.target.value,
                                        DEFAULT_FILTERS.rating,
                                    ),
                                });
                            }}
                        />
                        <SelectField
                            label="Language"
                            options={languageOptions}
                            value={draft.language}
                            onChange={event => {
                                update({ language: event.target.value });
                            }}
                        />
                        <SelectField
                            label="Length"
                            options={LENGTH_OPTIONS}
                            value={draft.length}
                            onChange={event => {
                                update({
                                    length: pickOption(LENGTH_OPTIONS, event.target.value, DEFAULT_FILTERS.length),
                                });
                            }}
                        />
                        <SelectField
                            label="Status"
                            options={STATUS_OPTIONS}
                            value={draft.status}
                            onChange={event => {
                                update({
                                    status: pickOption(STATUS_OPTIONS, event.target.value, DEFAULT_FILTERS.status),
                                });
                            }}
                        />
                        {SLOT_NAMES.map((slot, index) => (
                            <SelectField
                                key={slot}
                                label={`Character ${slot}`}
                                options={characterOptions}
                                value={draft.characters[index]}
                                onChange={event => {
                                    setSlot(index, event.target.value);
                                }}
                            />
                        ))}
                    </div>
                    <Choice
                        type="checkbox"
                        label="As a pairing"
                        hint="A is paired with B, and C with D."
                        checked={draft.pairing}
                        onChange={event => {
                            update({ pairing: event.target.checked });
                        }}
                    />
                </fieldset>

                <fieldset className={styles.section}>
                    <legend className={styles.legend}>Leave out stories with</legend>
                    <div className={styles.grid}>
                        <SelectField
                            label="Genre"
                            options={genreOptions}
                            value={draft.withoutGenre}
                            onChange={event => {
                                update({ withoutGenre: event.target.value });
                            }}
                        />
                        <SelectField
                            label="Character"
                            options={characterOptions}
                            value={draft.withoutCharacters[0]}
                            onChange={event => {
                                update({ withoutCharacters: [event.target.value, draft.withoutCharacters[1]] });
                            }}
                        />
                        <SelectField
                            label="Or character"
                            options={characterOptions}
                            value={draft.withoutCharacters[1]}
                            onChange={event => {
                                update({ withoutCharacters: [draft.withoutCharacters[0], event.target.value] });
                            }}
                        />
                    </div>
                    <Choice
                        type="checkbox"
                        label="Only when they are a pairing"
                        hint="Keeps stories where both appear but are not paired."
                        checked={draft.withoutPairing}
                        onChange={event => {
                            update({ withoutPairing: event.target.checked });
                        }}
                    />
                </fieldset>
            </form>
        </Modal>
    );
}
