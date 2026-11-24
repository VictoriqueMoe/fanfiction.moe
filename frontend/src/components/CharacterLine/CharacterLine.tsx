import type { Ref } from "react";
import { Link } from "react-router";
import { type CharacterGroup, PAIRING_JOINERS } from "../../domain/works";
import styles from "./CharacterLine.module.css";

export type CharacterLineProps = {
    groups: readonly CharacterGroup[];
    linked?: boolean;
    ref?: Ref<HTMLUListElement>;
    shown?: number;
};

const PAIRING_NAMES = {
    romantic: "Romantic relationship",
    platonic: "Platonic relationship",
    other: "Other relationship",
} as const;

export function CharacterLine({ groups, linked = true, ref, shown = groups.length }: CharacterLineProps) {
    if (groups.length === 0) {
        return null;
    }

    return (
        <ul ref={ref} className={styles.line}>
            {groups.map((group, groupIndex) => (
                <li
                    key={`${group.pairing ?? "single"}:${groupIndex}`}
                    className={[styles.group, group.pairing !== null && styles.pairing, group.side && styles.side]
                        .filter(Boolean)
                        .join(" ")}
                    inert={groupIndex >= shown}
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
                                <abbr title="Original character" className={styles.kindMark}>
                                    OC
                                </abbr>
                            )}
                            {character.fan_made && <span className={styles.kindMark}>fan-made</span>}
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
