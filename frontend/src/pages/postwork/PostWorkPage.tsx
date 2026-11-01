import { useState } from "react";
import { useSearchParams } from "react-router";
import { Button } from "../../components/Button/Button";
import { CategoryPicker } from "../../components/CategoryPicker/CategoryPicker";
import { CharacterPicker } from "../../components/CharacterPicker/CharacterPicker";
import { Choice, ChoiceGroup } from "../../components/Choice/Choice";
import { Combobox } from "../../components/Combobox/Combobox";
import { type SelectOption, SelectField, TextAreaField, TextField } from "../../components/FormField/controls";
import { UniverseChooser } from "../../components/UniverseChooser/UniverseChooser";
import {
    parseTags,
    pickCategory,
    type PickedCategory,
    type PickedCharacter,
    type WorkKind,
    workKindFor,
} from "../../domain/posting";
import { GENRES, MAX_TAGS, RATING_LABELS, RATINGS, WARNING_LABELS, WARNINGS } from "../../domain/works";
import {
    SAMPLE_CURRENT_USER,
    useSampleCategory,
    useSampleLookup,
    useSampleUniverses,
} from "../../hooks/useSampleArchive";
import type { WorkRef } from "../../types/api";
import styles from "./PostWorkPage.module.css";

const RATING_OPTIONS: readonly SelectOption[] = [
    { value: "", label: "Choose a rating" },
    ...RATINGS.map(rating => ({ value: rating, label: RATING_LABELS[rating] })),
];

const GENRE_OPTIONS: readonly SelectOption[] = [
    { value: "", label: "No genre" },
    ...GENRES.map(genre => ({ value: genre, label: genre })),
];

const LANGUAGE_OPTIONS: readonly SelectOption[] = [
    { value: "English", label: "English" },
    { value: "Español", label: "Español" },
    { value: "Français", label: "Français" },
    { value: "Deutsch", label: "Deutsch" },
    { value: "日本語", label: "日本語" },
    { value: "Bahasa Indonesia", label: "Bahasa Indonesia" },
];

export function PostWorkPage() {
    const [searchParams] = useSearchParams();
    const lookup = useSampleLookup();
    const preset = useSampleCategory(searchParams.get("category") ?? undefined)?.category ?? null;
    const ownUniverses = useSampleUniverses(SAMPLE_CURRENT_USER);
    const presetKind = workKindFor(preset, SAMPLE_CURRENT_USER);
    const [kind, setKind] = useState<WorkKind>(presetKind);
    const [categories, setCategories] = useState<PickedCategory[]>(() =>
        preset !== null && presetKind === "fan" ? [pickCategory(preset)] : [],
    );
    const [universe, setUniverse] = useState<PickedCategory | null>(() =>
        preset !== null && presetKind === "original" ? pickCategory(preset) : null,
    );
    const [characters, setCharacters] = useState<PickedCharacter[]>([]);
    const [tags, setTags] = useState("");
    const [inspiredBy, setInspiredBy] = useState<WorkRef | null>(null);

    const homes = kind === "fan" ? categories : universe === null ? [] : [universe];
    const tagCount = parseTags(tags).length;
    const keepCharactersIn = (next: readonly PickedCategory[]) => {
        const ids = new Set(next.map(category => category.id));
        setCharacters(characters.filter(character => ids.has(character.categoryId)));
    };

    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>Post a story</h1>
                <p className={styles.lede}>
                    Fields marked required must be filled in before you post. You can save a draft at any point.
                </p>
            </header>
            <form
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                }}
            >
                <section className={styles.section} aria-labelledby="where-title">
                    <h2 id="where-title" className={styles.sectionTitle}>
                        Where it belongs
                    </h2>
                    <ChoiceGroup legend="What are you posting?">
                        <Choice
                            type="radio"
                            name="work-kind"
                            value="fan"
                            label="Fanfiction"
                            hint="Based on a book, show, game or other story, including universes other writers made here."
                            checked={kind === "fan"}
                            onChange={() => {
                                setKind("fan");
                                setCharacters([]);
                            }}
                        />
                        <Choice
                            type="radio"
                            name="work-kind"
                            value="original"
                            label="An original story"
                            hint="Set in a world of your own."
                            checked={kind === "original"}
                            onChange={() => {
                                setKind("original");
                                setCharacters([]);
                            }}
                        />
                    </ChoiceGroup>
                    {kind === "fan" ? (
                        <CategoryPicker
                            value={categories}
                            onChange={next => {
                                setCategories(next);
                                keepCharactersIn(next);
                            }}
                            search={lookup.categories}
                            mediaTypes={lookup.mediaTypes}
                        />
                    ) : (
                        <UniverseChooser
                            universes={ownUniverses}
                            value={universe}
                            onChange={next => {
                                setUniverse(next);
                                keepCharactersIn(next === null ? [] : [next]);
                            }}
                            currentUser={SAMPLE_CURRENT_USER}
                        />
                    )}
                </section>

                <section className={styles.section} aria-labelledby="characters-title">
                    <h2 id="characters-title" className={styles.sectionTitle}>
                        Characters
                    </h2>
                    <CharacterPicker
                        categories={homes}
                        value={characters}
                        onChange={setCharacters}
                        search={lookup.characters}
                    />
                </section>

                <section className={styles.section} aria-labelledby="rating-title">
                    <h2 id="rating-title" className={styles.sectionTitle}>
                        Rating and warnings
                    </h2>
                    <SelectField label="Rating (required)" options={RATING_OPTIONS} defaultValue="" required />
                    <ChoiceGroup legend="Archive warnings (required)" hint="Choose every warning that applies.">
                        {WARNINGS.map(warning => (
                            <Choice key={warning} type="checkbox" label={WARNING_LABELS[warning]} />
                        ))}
                    </ChoiceGroup>
                </section>

                <section className={styles.section} aria-labelledby="genre-title">
                    <h2 id="genre-title" className={styles.sectionTitle}>
                        Genres and tags
                    </h2>
                    <div className={styles.pair}>
                        <SelectField label="Genre" options={GENRE_OPTIONS} defaultValue="" />
                        <SelectField label="Second genre" options={GENRE_OPTIONS} defaultValue="" />
                    </div>
                    <TextField
                        label="Tags"
                        hint={`Anything else readers might look for, separated by commas. Up to ${MAX_TAGS}; ${tagCount} so far.`}
                        placeholder="Slow burn, Found family"
                        value={tags}
                        error={tagCount > MAX_TAGS ? `Use ${MAX_TAGS} tags or fewer.` : null}
                        onChange={event => {
                            setTags(event.target.value);
                        }}
                    />
                </section>

                <section className={styles.section} aria-labelledby="preface-title">
                    <h2 id="preface-title" className={styles.sectionTitle}>
                        Preface
                    </h2>
                    <TextField label="Title (required)" required maxLength={255} />
                    <TextAreaField label="Summary" hint="Up to 1,250 characters." rows={4} maxLength={1250} />
                    <TextAreaField label="Notes" hint="Shown before the first chapter." rows={3} />
                    <SelectField label="Language" options={LANGUAGE_OPTIONS} defaultValue="English" />
                    {inspiredBy === null ? (
                        <Combobox
                            label="Inspired by (optional)"
                            hint="Another story on this site that this one grew from. Its author will be told."
                            search={lookup.works}
                            describe={work => ({ id: work.id, label: work.title, hint: `by ${work.author}` })}
                            onSelect={work => {
                                setInspiredBy({ id: work.id, title: work.title, author: work.author });
                            }}
                        />
                    ) : (
                        <div className={styles.inspired}>
                            <p>
                                Inspired by <strong>{inspiredBy.title}</strong> by {inspiredBy.author}
                            </p>
                            <Button
                                size="small"
                                variant="ghost"
                                onClick={() => {
                                    setInspiredBy(null);
                                }}
                            >
                                Remove
                            </Button>
                        </div>
                    )}
                </section>

                <section className={styles.section} aria-labelledby="access-title">
                    <h2 id="access-title" className={styles.sectionTitle}>
                        Who can read it
                    </h2>
                    <ChoiceGroup legend="Visibility">
                        <Choice
                            type="radio"
                            name="visibility"
                            value="public"
                            defaultChecked
                            label="Everyone"
                            hint="Search engines can list it. AI crawlers are always blocked."
                        />
                        <Choice
                            type="radio"
                            name="visibility"
                            value="registered"
                            label="Members only"
                            hint="Only people signed in to an account can read it. Search engines will not list it."
                        />
                    </ChoiceGroup>
                    <Choice
                        type="checkbox"
                        label="Let readers download this story as EPUB or HTML"
                        hint="Off unless you turn it on. Readers can always read it here."
                    />
                </section>

                <section className={styles.section} aria-labelledby="text-title">
                    <h2 id="text-title" className={styles.sectionTitle}>
                        Story text
                    </h2>
                    <div className={styles.chapterCount}>
                        <TextField label="Chapter title" />
                        <TextField
                            label="Planned chapters"
                            hint="Leave empty if you do not know yet."
                            inputMode="numeric"
                            placeholder="?"
                        />
                    </div>
                    <TextAreaField label="Chapter text (required)" rows={16} required className={styles.workText} />
                </section>

                <div className={styles.actions}>
                    <Button type="submit" variant="primary" size="large">
                        Post story
                    </Button>
                    <Button size="large">Preview</Button>
                    <Button variant="ghost" size="large">
                        Save draft
                    </Button>
                </div>
            </form>
        </div>
    );
}
