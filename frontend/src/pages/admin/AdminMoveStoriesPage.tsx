import { useState } from "react";
import { Link, useParams, useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Choice } from "../../components/Choice/Choice";
import { Combobox } from "../../components/Combobox/Combobox";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { listedTitleOf, pickSearchResult } from "../../domain/posting";
import { counted, countedWithHidden } from "../../domain/works";
import { useWrangleActions } from "../../hooks/mutations/wrangling";
import { useFandomForTitle } from "../../hooks/mutations/works";
import { useSiteSearch } from "../../hooks/queries/search";
import { useBrowse, useCategory, useCharacters } from "../../hooks/queries/works";
import { useStoryCharacters, useWranglingStories } from "../../hooks/queries/wrangling";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import type {
    Character,
    MediaType,
    SearchResult,
    StoryCharacter,
    StorySelection,
    WranglingStory,
} from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AdminMoveStoriesPage.module.css";

const DESTINATION_RESULTS = 8;
const MATCH_RESULTS = 8;
const BRING_OVER = "";

type MatchEntry = {
    member: Character | null;
};

type MatchPickerProps = {
    character: StoryCharacter;
    cast: readonly Character[];
    destinationId: string;
    value: string;
    onChange: (id: string) => void;
};

type Destination = {
    id: string;
    name: string;
    mediaType: string | null;
};

type DestinationPickerProps = {
    excludeId: string;
    mediaTypes: readonly MediaType[];
    onPick: (destination: Destination) => void;
};

function typeName(slug: string | null, mediaTypes: readonly MediaType[]): string {
    return mediaTypes.find(mediaType => mediaType.slug === slug)?.name ?? "Fandom";
}

function describeDestination(result: SearchResult, mediaTypes: readonly MediaType[]): string {
    if (result.type === "title") {
        return `${result.parent_title ?? "Listed"}, nobody has written for it here yet`;
    }

    const type = typeName(pickSearchResult(result).mediaType, mediaTypes);
    if (result.story_count === undefined) {
        return type;
    }

    return `${type}, ${countedWithHidden(result.story_count, result.hidden_count ?? 0, "story", "stories")}`;
}

function describeStory(story: WranglingStory): string {
    const author = story.author_display_name === "" ? story.author_username : story.author_display_name;
    const draft = story.status === "draft" ? ", draft" : "";
    const characters = story.characters.length === 0 ? "" : `. ${story.characters.join(", ")}`;

    return `by ${author}${draft}${characters}`;
}

function describeCharacter(character: StoryCharacter): string {
    const where = counted(character.story_count, "of these stories", "of these stories");
    if (character.official) {
        return `In ${where}, official`;
    }

    return character.status === "unreviewed" ? `In ${where}, typed in by a writer` : `In ${where}`;
}

function MatchPicker({ character, cast, destinationId, value, onChange }: MatchPickerProps) {
    const [query, setQuery] = useState("");
    const { results } = useSiteSearch(query, "character", destinationId, MATCH_RESULTS, 0);

    const byId = new Map(cast.map(member => [member.id, member]));
    const likely = character.likely.flatMap(id => byId.get(id) ?? []);
    const rest = cast.filter(member => !character.likely.includes(member.id));
    const chosen = byId.get(value);

    const search = (text: string): MatchEntry[] => {
        if (text !== "") {
            return results.flatMap(result => byId.get(result.id) ?? []).map(member => ({ member }));
        }

        return [...likely.map(member => ({ member })), { member: null }, ...rest.map(member => ({ member }))];
    };

    return (
        <div className={styles.match}>
            <span className={styles.matchName} dir="auto">
                {character.name}
            </span>
            <span className={styles.muted}>{describeCharacter(character)}</span>
            <span dir="auto">{chosen === undefined ? "Brought over as they are" : `Matched to ${chosen.name}`}</span>
            <Combobox
                label={`Match for ${character.name}`}
                labelHidden
                placeholder="Type to find their match"
                search={search}
                onQueryChange={setQuery}
                describe={entry =>
                    entry.member === null
                        ? { id: `${character.id}-bring`, label: "Bring over as they are" }
                        : {
                              id: entry.member.id,
                              label: entry.member.name,
                              hint: entry.member.id === character.likely[0] ? "Most likely" : undefined,
                          }
                }
                onSelect={entry => {
                    onChange(entry.member === null ? BRING_OVER : entry.member.id);
                }}
            />
        </div>
    );
}

function DestinationPicker({ excludeId, mediaTypes, onPick }: DestinationPickerProps) {
    const [query, setQuery] = useState("");
    const found = useSiteSearch(query, "fandom,title", "", DESTINATION_RESULTS, 0);
    const claim = useFandomForTitle();

    const choose = (result: SearchResult) => {
        const listed = listedTitleOf(result);
        if (listed === null) {
            const fandom = pickSearchResult(result);
            onPick({ id: fandom.id, name: fandom.name, mediaType: fandom.mediaType });
            return;
        }

        claim.mutate(listed, {
            onSuccess: fandom => {
                onPick({ id: fandom.id, name: fandom.name, mediaType: fandom.media_type });
            },
        });
    };

    return (
        <div className={styles.panel}>
            <Combobox
                label="Move them to"
                hint="Any fandom, or a book, film, show, game or anime nobody has written for here yet."
                placeholder="Search fandoms and titles"
                disabled={claim.isPending}
                search={() => found.results.filter(result => result.id !== excludeId)}
                onQueryChange={setQuery}
                describe={result => ({
                    id: result.id,
                    label: result.title,
                    hint: describeDestination(result, mediaTypes),
                })}
                onSelect={choose}
            />
            {claim.error !== null && (
                <Banner tone="danger">
                    {errorMessage(claim.error, "That title could not be made into a fandom.")}
                </Banner>
            )}
        </div>
    );
}

export function AdminMoveStoriesPage() {
    const { categoryId = "" } = useParams();
    const [params] = useSearchParams();
    const author = params.get("author") ?? "";
    const table = usePagedList();
    const { category } = useCategory(categoryId);
    const { browse } = useBrowse();
    const actions = useWrangleActions();
    const stories = useWranglingStories(categoryId, table.query, author);
    const [chosen, setChosen] = useState<ReadonlySet<string>>(new Set());
    const [everything, setEverything] = useState(false);
    const [destination, setDestination] = useState<Destination | null>(null);
    const [matches, setMatches] = useState<Readonly<Record<string, string>>>({});
    const [confirming, setConfirming] = useState(false);
    const [moved, setMoved] = useState<{ count: number; to: string } | null>(null);
    usePageTitle(category === null ? "Back office: Move stories" : `Back office: Move stories out of ${category.name}`);

    const mediaTypes = browse?.media_types ?? [];
    const fandomName = category?.name ?? "this fandom";
    const total = stories.list?.total ?? 0;
    const selection: StorySelection | null = everything
        ? { fanfic_ids: [], everything: true, author, search: table.search }
        : chosen.size > 0
          ? { fanfic_ids: [...chosen], everything: false, author: "", search: "" }
          : null;
    const used = useStoryCharacters(categoryId, selection, destination?.id ?? "");
    const { characters: cast } = useCharacters(destination === null ? [] : [destination.id]);

    const matchFor = (character: StoryCharacter) => matches[character.id] ?? character.likely[0] ?? BRING_OVER;

    const restart = () => {
        setConfirming(false);
        setMoved(null);
    };

    const toggle = (id: string, on: boolean) => {
        const next = new Set(chosen);
        if (on) {
            next.add(id);
        } else {
            next.delete(id);
        }

        setChosen(next);
        restart();
    };

    const clear = () => {
        setChosen(new Set());
        setEverything(false);
        restart();
    };

    const showWriter = (username: string | null) => {
        table.setFilter("author", username);
        setEverything(false);
        restart();
    };

    const move = () => {
        if (selection === null || destination === null || used.list === null) {
            return;
        }

        const characters = used.list.characters.map(character => {
            const into = matchFor(character);

            return { id: character.id, into_id: into === BRING_OVER ? null : into };
        });

        actions.moveStories.mutate(
            { categoryId, selection, targetId: destination.id, characters },
            {
                onSuccess: result => {
                    setMoved({ count: result.moved, to: destination.name });
                    setChosen(new Set());
                    setEverything(false);
                    setMatches({});
                    setConfirming(false);
                },
            },
        );
    };

    return (
        <section className={styles.section} aria-labelledby="move-title">
            <p>
                <Link to="/admin/wrangling">Back to Wrangling</Link>
            </p>
            <h2 id="move-title" dir="auto">
                Move stories out of {fandomName}
            </h2>
            <p className={styles.muted}>
                Choose the stories filed in the wrong fandom, pick the fandom they belong in, and say which character
                each of theirs is there. Their writers are told.
            </p>
            {moved !== null && (
                <Banner tone="success">{`Moved ${counted(moved.count, "story", "stories")} to ${moved.to}.`}</Banner>
            )}

            <h3 className={styles.step}>1. The stories</h3>
            {author !== "" && (
                <p className={styles.filter}>
                    <span>Only stories by {author}.</span>
                    <Button
                        size="small"
                        variant="ghost"
                        onClick={() => {
                            showWriter(null);
                        }}
                    >
                        Show every writer
                    </Button>
                </p>
            )}
            <div className={styles.actions}>
                <Button
                    size="small"
                    disabled={total === 0}
                    onClick={() => {
                        setEverything(true);
                        setChosen(new Set());
                        restart();
                    }}
                >
                    {table.search === "" ? `Choose all ${total}` : `Choose all ${total} that match`}
                </Button>
                <Button size="small" variant="ghost" disabled={selection === null} onClick={clear}>
                    Clear
                </Button>
                <span className={styles.muted} role="status">
                    {`${counted(everything ? total : chosen.size, "story", "stories")} chosen`}
                </span>
            </div>
            {stories.error !== null && (
                <Banner tone="danger">{errorMessage(stories.error, "The stories could not be loaded.")}</Banner>
            )}
            <PaginatedTable
                label={`Stories in ${fandomName}`}
                table={table}
                total={stories.list?.total ?? null}
                searchLabel="Search these stories"
                empty="No stories here match."
            >
                {stories.list !== null && stories.list.stories.length > 0 && (
                    <ul className={styles.stories}>
                        {stories.list.stories.map(story => (
                            <li key={story.id} className={styles.story}>
                                <Choice
                                    type="checkbox"
                                    label={story.title}
                                    hint={describeStory(story)}
                                    checked={everything || chosen.has(story.id)}
                                    disabled={everything}
                                    onChange={event => {
                                        toggle(story.id, event.target.checked);
                                    }}
                                />
                                {author === "" && (
                                    <Button
                                        size="small"
                                        variant="ghost"
                                        onClick={() => {
                                            showWriter(story.author_username);
                                        }}
                                    >
                                        Only {story.author_username}
                                    </Button>
                                )}
                            </li>
                        ))}
                    </ul>
                )}
            </PaginatedTable>

            <h3 className={styles.step}>2. Where they belong</h3>
            {destination === null ? (
                <DestinationPicker
                    excludeId={categoryId}
                    mediaTypes={mediaTypes}
                    onPick={next => {
                        setDestination(next);
                        setMatches({});
                        restart();
                    }}
                />
            ) : (
                <p className={styles.filter}>
                    <span dir="auto">
                        {destination.name}, {typeName(destination.mediaType, mediaTypes)}
                    </span>
                    <Button
                        size="small"
                        variant="ghost"
                        onClick={() => {
                            setDestination(null);
                            setMatches({});
                            restart();
                        }}
                    >
                        Pick another
                    </Button>
                </p>
            )}

            <h3 className={styles.step}>3. Their characters</h3>
            {(selection === null || destination === null) && (
                <p className={styles.muted}>Choose the stories and where they belong first.</p>
            )}
            {selection !== null && destination !== null && used.error !== null && (
                <Banner tone="danger">{errorMessage(used.error, "Their characters could not be loaded.")}</Banner>
            )}
            {selection !== null && destination !== null && used.list === null && used.error === null && (
                <p role="status">Loading…</p>
            )}
            {used.list !== null && used.list.characters.length === 0 && (
                <p className={styles.muted}>These stories list no characters from {fandomName}.</p>
            )}
            {used.list !== null && used.list.characters.length > 0 && (
                <ul className={styles.characters}>
                    {used.list.characters.map(character => (
                        <li key={character.id}>
                            <MatchPicker
                                character={character}
                                cast={cast}
                                destinationId={destination?.id ?? ""}
                                value={matchFor(character)}
                                onChange={id => {
                                    setMatches({ ...matches, [character.id]: id });
                                    restart();
                                }}
                            />
                        </li>
                    ))}
                </ul>
            )}

            {used.list !== null && destination !== null && !confirming && (
                <div className={styles.actions}>
                    <Button
                        variant="primary"
                        onClick={() => {
                            setConfirming(true);
                        }}
                    >
                        {`Move ${counted(used.list.stories, "story", "stories")} to ${destination.name}`}
                    </Button>
                </div>
            )}
            {used.list !== null && destination !== null && confirming && (
                <div className={styles.panel}>
                    <p dir="auto">
                        {`Move ${counted(used.list.stories, "story", "stories")} from ${fandomName} to ${destination.name}? Their writers are told.`}
                    </p>
                    <div className={styles.actions}>
                        <Button variant="primary" disabled={actions.moveStories.isPending} onClick={move}>
                            Move
                        </Button>
                        <Button
                            variant="ghost"
                            onClick={() => {
                                setConfirming(false);
                            }}
                        >
                            Cancel
                        </Button>
                    </div>
                </div>
            )}
            {actions.moveStories.error !== null && (
                <Banner tone="danger">
                    {errorMessage(actions.moveStories.error, "The stories could not be moved.")}
                </Banner>
            )}
        </section>
    );
}
