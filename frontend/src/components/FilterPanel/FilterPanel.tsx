import {
    DEFAULT_FILTERS,
    LENGTH_OPTIONS,
    PAIRING_KIND_OPTIONS,
    pickOption,
    RATING_RANGE_OPTIONS,
    STATUS_OPTIONS,
    TIME_OPTIONS,
    type CharacterSlots,
    type WorkFilters,
} from "../../domain/filters";
import type { Character, Language } from "../../types/api";
import { Choice } from "../Choice/Choice";
import { type SelectOption, SelectField } from "../FormField/controls";
import styles from "./FilterPanel.module.css";

export type FilterPanelProps = {
    value: WorkFilters;
    characters: readonly Character[];
    languages: readonly Language[];
    genres: readonly string[];
    onChange: (filters: WorkFilters) => void;
};

const SLOT_NAMES: readonly string[] = ["A", "B", "C", "D"];

export function FilterPanel({ value: filters, characters, languages, genres, onChange }: FilterPanelProps) {
    const update = (change: Partial<WorkFilters>) => {
        onChange({ ...filters, ...change });
    };

    const setSlot = (index: number, id: string) => {
        const next = [...filters.characters];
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
                label: character.is_original
                    ? `${character.name} (OC)`
                    : character.fan_made
                      ? `${character.name} (fan-made)`
                      : character.name,
            })),
    ];
    const languageOptions: readonly SelectOption[] = [
        { value: "", label: "Any language" },
        ...languages.map(language => ({ value: language.code, label: language.name })),
    ];

    return (
        <div className={styles.panel}>
            <fieldset className={styles.section}>
                <legend className={styles.legend}>Show stories with</legend>
                <div className={styles.grid}>
                    <SelectField
                        label="Updated"
                        options={TIME_OPTIONS}
                        value={filters.time}
                        onChange={event => {
                            update({ time: pickOption(TIME_OPTIONS, event.target.value, DEFAULT_FILTERS.time) });
                        }}
                    />
                    <SelectField
                        label="Rating"
                        options={RATING_RANGE_OPTIONS}
                        value={filters.rating}
                        onChange={event => {
                            update({
                                rating: pickOption(RATING_RANGE_OPTIONS, event.target.value, DEFAULT_FILTERS.rating),
                            });
                        }}
                    />
                    <SelectField
                        label="Language"
                        options={languageOptions}
                        value={filters.language}
                        onChange={event => {
                            update({ language: event.target.value });
                        }}
                    />
                    <SelectField
                        label="Genre"
                        options={genreOptions}
                        value={filters.genreA}
                        onChange={event => {
                            update({ genreA: event.target.value });
                        }}
                    />
                    <SelectField
                        label="And genre"
                        options={genreOptions}
                        value={filters.genreB}
                        onChange={event => {
                            update({ genreB: event.target.value });
                        }}
                    />
                    <SelectField
                        label="Length"
                        options={LENGTH_OPTIONS}
                        value={filters.length}
                        onChange={event => {
                            update({ length: pickOption(LENGTH_OPTIONS, event.target.value, DEFAULT_FILTERS.length) });
                        }}
                    />
                    <SelectField
                        label="Status"
                        options={STATUS_OPTIONS}
                        value={filters.status}
                        onChange={event => {
                            update({ status: pickOption(STATUS_OPTIONS, event.target.value, DEFAULT_FILTERS.status) });
                        }}
                    />
                    {SLOT_NAMES.map((slot, index) => (
                        <SelectField
                            key={slot}
                            label={`Character ${slot}`}
                            options={characterOptions}
                            value={filters.characters[index]}
                            onChange={event => {
                                setSlot(index, event.target.value);
                            }}
                        />
                    ))}
                </div>
                <Choice
                    type="checkbox"
                    label="In a relationship"
                    hint="A is in a relationship with B, and C with D."
                    checked={filters.pairing}
                    onChange={event => {
                        update({ pairing: event.target.checked, pairingKind: "", mainPairing: false });
                    }}
                />
                {filters.pairing && (
                    <div className={styles.grid}>
                        <SelectField
                            label="Kind of relationship"
                            options={PAIRING_KIND_OPTIONS}
                            value={filters.pairingKind}
                            onChange={event => {
                                update({
                                    pairingKind: pickOption(
                                        PAIRING_KIND_OPTIONS,
                                        event.target.value,
                                        DEFAULT_FILTERS.pairingKind,
                                    ),
                                });
                            }}
                        />
                        <Choice
                            type="checkbox"
                            label="Main relationship only"
                            hint="Leaves out stories where theirs is a side relationship."
                            checked={filters.mainPairing}
                            onChange={event => {
                                update({ mainPairing: event.target.checked });
                            }}
                        />
                    </div>
                )}
            </fieldset>

            <fieldset className={styles.section}>
                <legend className={styles.legend}>Leave out stories with</legend>
                <div className={styles.grid}>
                    <SelectField
                        label="Genre"
                        options={genreOptions}
                        value={filters.withoutGenre}
                        onChange={event => {
                            update({ withoutGenre: event.target.value });
                        }}
                    />
                    <SelectField
                        label="Character"
                        options={characterOptions}
                        value={filters.withoutCharacters[0]}
                        onChange={event => {
                            update({ withoutCharacters: [event.target.value, filters.withoutCharacters[1]] });
                        }}
                    />
                    <SelectField
                        label="Or character"
                        options={characterOptions}
                        value={filters.withoutCharacters[1]}
                        onChange={event => {
                            update({ withoutCharacters: [filters.withoutCharacters[0], event.target.value] });
                        }}
                    />
                </div>
                <Choice
                    type="checkbox"
                    label="Only when they are in a relationship"
                    hint="Keeps stories where both appear but are not in a relationship."
                    checked={filters.withoutPairing}
                    onChange={event => {
                        update({ withoutPairing: event.target.checked });
                    }}
                />
            </fieldset>
        </div>
    );
}
