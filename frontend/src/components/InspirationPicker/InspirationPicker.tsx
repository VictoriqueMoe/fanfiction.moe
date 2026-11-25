import { useState } from "react";
import type { PickedInspiration } from "../../domain/posting";
import { resultWriter } from "../../domain/search";
import { MAX_INSPIRATIONS } from "../../domain/works";
import { useSiteSearch } from "../../hooks/queries/search";
import { Button } from "../Button/Button";
import { Combobox } from "../Combobox/Combobox";
import styles from "./InspirationPicker.module.css";

const PICKER_RESULTS = 8;

export type InspirationPickerProps = {
    value: readonly PickedInspiration[];
    onChange: (next: PickedInspiration[]) => void;
    storyId: string | null;
};

export function InspirationPicker({ value, onChange, storyId }: InspirationPickerProps) {
    const [query, setQuery] = useState("");
    const found = useSiteSearch(query, "fanfic", "", PICKER_RESULTS, 0);
    const chosen = new Set(value.map(inspiration => inspiration.id));
    const available = found.results.filter(story => story.id !== storyId && !chosen.has(story.id));

    return (
        <div className={styles.picker}>
            {value.length > 0 && (
                <ul className={styles.chosen}>
                    {value.map(inspiration => (
                        <li key={inspiration.id} className={styles.item}>
                            <div className={styles.itemText}>
                                <span className={styles.itemTitle} dir="auto">
                                    {inspiration.title}
                                </span>
                                <span className={styles.itemAuthor}>by {inspiration.author}</span>
                            </div>
                            <Button
                                size="small"
                                variant="ghost"
                                aria-label={`Remove ${inspiration.title}`}
                                onClick={() => {
                                    onChange(value.filter(other => other.id !== inspiration.id));
                                }}
                            >
                                Remove
                            </Button>
                        </li>
                    ))}
                </ul>
            )}
            {value.length < MAX_INSPIRATIONS && (
                <Combobox
                    label="Inspired by (optional)"
                    hint={`A story on this site that led to this one, up to ${MAX_INSPIRATIONS}. Its author is told.`}
                    placeholder="Search story titles"
                    search={() => available}
                    onQueryChange={setQuery}
                    describe={story => ({ id: story.id, label: story.title, hint: `by ${resultWriter(story)}` })}
                    onSelect={story => {
                        onChange([...value, { id: story.id, title: story.title, author: resultWriter(story) }]);
                    }}
                />
            )}
        </div>
    );
}
