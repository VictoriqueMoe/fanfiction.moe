import { NEW_UNIVERSE_ID, type PickedCategory } from "../../domain/posting";
import type { CategoryRef } from "../../types/api";
import { Choice, ChoiceGroup } from "../Choice/Choice";
import { TextField } from "../FormField/controls";
import { TextLink } from "../TextLink/TextLink";
import styles from "./UniverseChooser.module.css";

export type UniverseChooserProps = {
    universes: readonly CategoryRef[];
    value: PickedCategory | null;
    onChange: (next: PickedCategory | null) => void;
    currentUser: string;
};

function newUniverse(name: string, owner: string): PickedCategory {
    return { id: NEW_UNIVERSE_ID, name, kind: "universe", mediaType: null, owner, isNew: false };
}

export function UniverseChooser({ universes, value, onChange, currentUser }: UniverseChooserProps) {
    const creating = value?.id === NEW_UNIVERSE_ID;

    return (
        <div className={styles.chooser}>
            <ChoiceGroup
                legend="Which universe is it set in?"
                hint="An original story lives in one of your universes, so others can find its world and characters."
            >
                {universes.map(universe => (
                    <Choice
                        key={universe.id}
                        type="radio"
                        name="universe"
                        value={universe.id}
                        label={universe.name}
                        checked={value?.id === universe.id}
                        onChange={() => {
                            onChange({
                                id: universe.id,
                                name: universe.name,
                                kind: "universe",
                                mediaType: null,
                                owner: currentUser,
                                isNew: false,
                            });
                        }}
                    />
                ))}
                <Choice
                    type="radio"
                    name="universe"
                    value={NEW_UNIVERSE_ID}
                    label="Start a new universe for this story"
                    checked={creating}
                    onChange={() => {
                        onChange(newUniverse("", currentUser));
                    }}
                />
            </ChoiceGroup>
            {creating && (
                <TextField
                    label="Universe name"
                    hint="Leave it empty to name it after the story. You can add lore and characters once it exists."
                    value={value?.name ?? ""}
                    onChange={event => {
                        onChange(newUniverse(event.target.value, currentUser));
                    }}
                />
            )}
            <p className={styles.note}>
                Want to build the world first? <TextLink to="/universes/new">Set up a universe in full</TextLink>.
            </p>
        </div>
    );
}
