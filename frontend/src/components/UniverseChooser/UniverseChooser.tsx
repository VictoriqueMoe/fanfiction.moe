import { pickCategory, type PickedCategory } from "../../domain/posting";
import type { Category } from "../../types/api";
import { Choice, ChoiceGroup } from "../Choice/Choice";
import { TextField } from "../FormField/controls";
import { TextLink } from "../TextLink/TextLink";
import styles from "./UniverseChooser.module.css";

export type UniverseChooserProps = {
    universes: readonly Category[];
    value: PickedCategory | null;
    onChange: (next: PickedCategory | null) => void;
    currentUser: string;
};

const NEW_UNIVERSE_ID = "new-universe";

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
                        hint={`${universe.work_count} ${universe.work_count === 1 ? "story" : "stories"} so far`}
                        checked={value?.id === universe.id}
                        onChange={() => {
                            onChange(pickCategory(universe));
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
