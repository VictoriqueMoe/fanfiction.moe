import { useState } from "react";
import { parseTags, withTags } from "../../domain/posting";
import { countedWithHidden, MAX_TAG_LENGTH, MAX_TAGS } from "../../domain/works";
import { useTagSuggestions } from "../../hooks/queries/works";
import { Button } from "../Button/Button";
import { Combobox } from "../Combobox/Combobox";
import styles from "./TagInput.module.css";

const TAG_SUGGESTIONS = 8;

type TagChoice = {
    tag: string;
    storyCount: number | null;
    hiddenCount: number;
};

export type TagInputProps = {
    value: readonly string[];
    onChange: (next: string[]) => void;
    error: string | null;
};

function sameTag(a: string, b: string): boolean {
    return a.toLocaleLowerCase("en-GB") === b.toLocaleLowerCase("en-GB");
}

export function TagInput({ value, onChange, error }: TagInputProps) {
    const [query, setQuery] = useState("");
    const { tags: found } = useTagSuggestions(query, TAG_SUGGESTIONS);
    const typed = query.trim();
    const typedTags = parseTags(typed);
    const suggestions: TagChoice[] = found
        .filter(suggestion => !value.some(tag => sameTag(tag, suggestion.tag)))
        .map(suggestion => ({
            tag: suggestion.tag,
            storyCount: suggestion.story_count,
            hiddenCount: suggestion.hidden_count,
        }));
    const exact = suggestions.find(suggestion => sameTag(suggestion.tag, typed));
    const fresh = typedTags.length > 0 && typedTags.some(tag => !value.some(other => sameTag(other, tag)));
    const first: TagChoice[] =
        exact !== undefined ? [exact] : fresh ? [{ tag: typed, storyCount: null, hiddenCount: 0 }] : [];
    const choices = [...first, ...suggestions.filter(suggestion => suggestion !== exact)];

    return (
        <div className={styles.input}>
            {value.length > 0 && (
                <ul className={styles.pills} aria-label="Tags">
                    {value.map(tag => (
                        <li key={tag}>
                            <Button
                                size="small"
                                aria-label={`Remove tag: ${tag}`}
                                onClick={() => {
                                    onChange(value.filter(other => other !== tag));
                                }}
                            >
                                <span dir="auto">{tag}</span> <span aria-hidden="true">✕</span>
                            </Button>
                        </li>
                    ))}
                </ul>
            )}
            {value.length < MAX_TAGS ? (
                <Combobox
                    label="Tags"
                    hint={`Anything else readers might look for. Press Enter to add a tag, or pick one other stories use. Paste a list separated by commas to add several at once. Up to ${MAX_TAGS} tags of up to ${MAX_TAG_LENGTH} characters each; ${value.length} so far.`}
                    placeholder="Slow burn"
                    search={() => choices}
                    onQueryChange={setQuery}
                    describe={choice =>
                        choice.storyCount === null
                            ? {
                                  id: `new:${choice.tag}`,
                                  label:
                                      typedTags.length > 1
                                          ? `Add ${typedTags.length} tags: ${typedTags.join(", ")}`
                                          : `Add “${choice.tag}”`,
                              }
                            : {
                                  id: choice.tag,
                                  label: choice.tag,
                                  hint: countedWithHidden(choice.storyCount, choice.hiddenCount, "story", "stories"),
                              }
                    }
                    onSelect={choice => {
                        onChange(withTags(value, choice.tag));
                    }}
                />
            ) : (
                <p className={styles.full}>{MAX_TAGS} tags, the most a story can have.</p>
            )}
            {error !== null && (
                <p className={styles.error} role="alert">
                    {error}
                </p>
            )}
        </div>
    );
}
