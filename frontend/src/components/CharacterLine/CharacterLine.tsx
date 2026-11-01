import { Link } from "react-router";
import { characterGroups } from "../../domain/works";
import type { WorkCharacter } from "../../types/api";
import styles from "./CharacterLine.module.css";

export type CharacterLineProps = {
    characters: readonly WorkCharacter[];
    linked?: boolean;
};

export function CharacterLine({ characters, linked = true }: CharacterLineProps) {
    const groups = characterGroups(characters);

    if (groups.length === 0) {
        return null;
    }

    return (
        <ul className={styles.line}>
            {groups.map(group => (
                <li
                    key={group.characters.map(character => character.id).join("+")}
                    className={group.pairing ? `${styles.group} ${styles.pairing}` : styles.group}
                >
                    {group.pairing && <span className="visually-hidden">Pairing: </span>}
                    {group.characters.map((character, index) => (
                        <span key={character.id} className={styles.character}>
                            {index > 0 && <span className={styles.joiner}>{group.pairing ? " × " : ", "}</span>}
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
                </li>
            ))}
        </ul>
    );
}
