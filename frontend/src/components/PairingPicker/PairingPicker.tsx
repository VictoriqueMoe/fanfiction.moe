import type { PickedCharacter, PickedPairing } from "../../domain/posting";
import { PAIRING_JOINERS } from "../../domain/works";
import type { PairingKind } from "../../types/api";
import { Button } from "../Button/Button";
import { Choice } from "../Choice/Choice";
import { type ToggleOption, ToggleGroup } from "../ToggleGroup/ToggleGroup";
import styles from "./PairingPicker.module.css";

export type PairingPickerProps = {
    characters: readonly PickedCharacter[];
    value: readonly PickedPairing[];
    onChange: (next: PickedPairing[]) => void;
};

const KIND_OPTIONS: readonly ToggleOption<PairingKind>[] = [
    { value: "romantic", label: "Romantic (×)" },
    { value: "platonic", label: "Platonic (&)" },
    { value: "other", label: "Other (+)" },
];

export function PairingPicker({ characters, value, onChange }: PairingPickerProps) {
    const change = (index: number, next: Partial<PickedPairing>) => {
        onChange(value.map((pairing, at) => (at === index ? { ...pairing, ...next } : pairing)));
    };

    const openOnly = (index: number, pairings: readonly PickedPairing[]) => {
        onChange(pairings.map((pairing, at) => ({ ...pairing, editing: at === index })));
    };

    return (
        <div className={styles.pairings} role="group" aria-labelledby="pairings-title">
            <p id="pairings-title" className={styles.title}>
                Relationships
            </p>
            <p className={styles.hint}>
                Romantic relationships show as A × B, friendships and family as A & B, and anything else (rivals,
                hookups, queerplatonic) as A + B. A character can be in as many relationships as the story has.
            </p>
            {value.length > 0 && (
                <ol className={styles.list}>
                    {value.map((pairing, index) => {
                        const number = index + 1;
                        const names = pairing.members.flatMap(
                            id => characters.find(character => character.id === id)?.name ?? [],
                        );
                        const editing = pairing.editing;

                        return (
                            <li key={index} className={editing ? `${styles.pairing} ${styles.open}` : styles.pairing}>
                                <div className={styles.row}>
                                    <span className={styles.summary}>
                                        <span className={styles.names} dir="auto">
                                            {names.length > 0
                                                ? names.join(PAIRING_JOINERS[pairing.kind])
                                                : `Relationship ${number}`}
                                        </span>
                                        <span className={styles.kind}>
                                            {pairing.kind}
                                            {pairing.side && ", side"}
                                        </span>
                                    </span>
                                    <span className={styles.actions}>
                                        <Button
                                            size="small"
                                            variant="ghost"
                                            aria-expanded={editing}
                                            aria-label={
                                                editing
                                                    ? `Done with relationship ${number}`
                                                    : `Edit relationship ${number}`
                                            }
                                            onClick={() => {
                                                if (editing) {
                                                    change(index, { editing: false });
                                                    return;
                                                }

                                                openOnly(index, value);
                                            }}
                                        >
                                            {editing ? "Done" : "Edit"}
                                        </Button>
                                        <Button
                                            size="small"
                                            variant="ghost"
                                            aria-label={`Remove relationship ${number}`}
                                            onClick={() => {
                                                onChange(value.filter((_, at) => at !== index));
                                            }}
                                        >
                                            Remove
                                        </Button>
                                    </span>
                                </div>
                                {editing && (
                                    <div className={styles.editor}>
                                        <div
                                            role="group"
                                            aria-label={`Who is in relationship ${number}`}
                                            className={styles.members}
                                        >
                                            {characters.map(character => {
                                                const inPairing = pairing.members.includes(character.id);

                                                return (
                                                    <Button
                                                        key={character.id}
                                                        size="small"
                                                        aria-pressed={inPairing}
                                                        onClick={() => {
                                                            change(index, {
                                                                members: inPairing
                                                                    ? pairing.members.filter(
                                                                          member => member !== character.id,
                                                                      )
                                                                    : [...pairing.members, character.id],
                                                            });
                                                        }}
                                                    >
                                                        <span dir="auto">{character.name}</span>
                                                    </Button>
                                                );
                                            })}
                                        </div>
                                        <div className={styles.settings}>
                                            <ToggleGroup
                                                label={`Kind of relationship ${number}`}
                                                options={KIND_OPTIONS}
                                                value={pairing.kind}
                                                onChange={kind => {
                                                    change(index, { kind });
                                                }}
                                            />
                                            <Choice
                                                type="checkbox"
                                                label="Side relationship, in the background"
                                                checked={pairing.side}
                                                onChange={event => {
                                                    change(index, { side: event.target.checked });
                                                }}
                                            />
                                        </div>
                                    </div>
                                )}
                            </li>
                        );
                    })}
                </ol>
            )}
            <div>
                <Button
                    size="small"
                    disabled={characters.length < 2}
                    onClick={() => {
                        openOnly(value.length, [
                            ...value,
                            { kind: "romantic", side: false, members: [], editing: true },
                        ]);
                    }}
                >
                    Add a relationship
                </Button>
            </div>
        </div>
    );
}
