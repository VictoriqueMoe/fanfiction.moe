import { Link } from "react-router";
import { characterGroups, PAIRING_JOINERS } from "../../domain/works";
import type { WorkCharacter, WorkPairing } from "../../types/api";
import styles from "./CharacterLine.module.css";

export type CharacterLineProps = {
    characters: readonly WorkCharacter[];
    pairings: readonly WorkPairing[];
    linked?: boolean;
};

const PAIRING_NAMES = {
    romantic: "Romantic pairing",
    platonic: "Platonic pairing",
} as const;

export function CharacterLine({ characters, pairings, linked = true }: CharacterLineProps) {
    const groups = characterGroups(characters, pairings);

    if (groups.length === 0) {
        return null;
    }

    return (
        <ul className={styles.line}>
            {groups.map((group, groupIndex) => (
                <li
                    key={`${group.pairing ?? "single"}:${groupIndex}`}
                    className={[styles.group, group.pairing !== null && styles.pairing, group.side && styles.side]
                        .filter(Boolean)
                        .join(" ")}
                >
                    {group.pairing !== null && (
                        <span className="visually-hidden">
                            {group.side
                                ? `Side ${PAIRING_NAMES[group.pairing].toLocaleLowerCase()}`
                                : PAIRING_NAMES[group.pairing]}
                            :{" "}
                        </span>
                    )}
                    {group.characters.map((character, index) => (
                        <span key={character.id} className={styles.character}>
                            {index > 0 && (
                                <span className={styles.joiner}>
                                    {group.pairing === null ? ", " : PAIRING_JOINERS[group.pairing]}
                                </span>
                            )}
                            {linked ? (
                                <Link to={`/characters/${character.id}`} dir="auto">
                                    {character.name}
                                </Link>
                            ) : (
                                <span dir="auto">{character.name}</span>
                            )}
                            {character.is_original && (
                                <abbr title="Original character" className={styles.oc}>
                                    OC
                                </abbr>
                            )}
                        </span>
                    ))}
                    {group.side && (
                        <span className={styles.sideMark} aria-hidden="true">
                            side
                        </span>
                    )}
                </li>
            ))}
        </ul>
    );
}
