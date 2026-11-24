import { Fragment, useId, useState } from "react";
import { Link, useSearchParams } from "react-router";
import { AuthorLink } from "../../components/AuthorLink/AuthorLink";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { Choice, ChoiceGroup } from "../../components/Choice/Choice";
import { Combobox } from "../../components/Combobox/Combobox";
import { type SelectOption, SelectField, TextField } from "../../components/FormField/controls";
import { RequestSlip, RequestSlipList } from "../../components/library/RequestSlip/RequestSlip";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { ToggleGroup } from "../../components/ToggleGroup/ToggleGroup";
import { counted, formatDate } from "../../domain/works";
import { useWrangleActions } from "../../hooks/mutations/wrangling";
import { useSiteSearch } from "../../hooks/queries/search";
import { useBrowse, useCharacters } from "../../hooks/queries/works";
import { useWranglingCategories, useWranglingCharacters } from "../../hooks/queries/wrangling";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useTableView } from "../../hooks/useTableView";
import type { SearchResult, WranglingCategory, WranglingCharacter, WranglingSimilar } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AdminWranglingPage.module.css";

type Panel = "approve" | "fix" | "reject" | null;

type CategoryFix = "rename" | "media" | "stories" | "merge";

type CharacterFix = "rename" | "move" | "merge";

type CharacterKind = "source" | "fan" | "own";

const FANDOM_RESULTS = 8;

type FandomPickerProps = {
    label: string;
    hint: string;
    excludeId: string;
    onPick: (fandom: SearchResult) => void;
};

function FandomPicker({ label, hint, excludeId, onPick }: FandomPickerProps) {
    const [query, setQuery] = useState("");
    const found = useSiteSearch(query, "fandom", "", FANDOM_RESULTS, 0);

    return (
        <Combobox
            label={label}
            hint={hint}
            placeholder="Search fandoms"
            search={() => found.results.filter(fandom => fandom.id !== excludeId)}
            onQueryChange={setQuery}
            describe={fandom => ({ id: fandom.id, label: fandom.title, hint: fandom.parent_title ?? undefined })}
            onSelect={onPick}
        />
    );
}

type CloseToProps = {
    similar: readonly WranglingSimilar[];
    href: (id: string) => string;
};

function CloseTo({ similar, href }: CloseToProps) {
    if (similar.length === 0) {
        return null;
    }

    return (
        <p className={styles.meta}>
            Close to{" "}
            {similar.map((other, index) => (
                <Fragment key={other.id}>
                    {index > 0 && (index === similar.length - 1 ? " and " : ", ")}
                    <Link to={href(other.id)} dir="auto">
                        {other.name}
                    </Link>
                </Fragment>
            ))}
            .
        </p>
    );
}

type ClosePicksProps = {
    similar: readonly WranglingSimilar[];
    onPick: (other: WranglingSimilar) => void;
};

function ClosePicks({ similar, onPick }: ClosePicksProps) {
    if (similar.length === 0) {
        return null;
    }

    return (
        <div className={styles.actions} role="group" aria-label="Close to">
            <span className={styles.pickLabel} aria-hidden="true">
                Close to
            </span>
            {similar.map(other => (
                <Button
                    key={other.id}
                    size="small"
                    onClick={() => {
                        onPick(other);
                    }}
                >
                    {other.name}
                </Button>
            ))}
        </div>
    );
}

function CategorySlip({ category }: { category: WranglingCategory }) {
    const actions = useWrangleActions();
    const { browse } = useBrowse();
    const [panel, setPanel] = useState<Panel>(null);
    const [fix, setFix] = useState<CategoryFix>("rename");
    const [name, setName] = useState(category.name);
    const [target, setTarget] = useState<{ id: string; name: string } | null>(null);
    const mediaTypes = browse?.media_types ?? [];
    const mediaOptions: readonly SelectOption[] = mediaTypes.map(mediaType => ({
        value: mediaType.slug,
        label: mediaType.name,
    }));
    const mediaName = mediaTypes.find(mediaType => mediaType.slug === category.media_type)?.name ?? category.media_type;
    const failure =
        actions.approveCategory.error ??
        actions.renameCategory.error ??
        actions.setMediaType.error ??
        actions.mergeCategory.error ??
        actions.rejectCategory.error;
    const waiting = category.status === "unreviewed";
    const rejecting = panel === "reject";
    const open = (next: Panel) => {
        setPanel(panel === next ? null : next);
        setTarget(null);
    };
    const targetStep =
        target === null ? (
            <>
                <ClosePicks
                    similar={category.similar}
                    onPick={other => {
                        setTarget({ id: other.id, name: other.name });
                    }}
                />
                <FandomPicker
                    label={rejecting ? "Move its stories to" : "Merge into"}
                    hint={
                        rejecting
                            ? "Its stories and characters move over and its name is dropped. Their authors are told."
                            : "Its stories and characters move over and its name becomes an alias of the other fandom."
                    }
                    excludeId={category.id}
                    onPick={fandom => {
                        setTarget({ id: fandom.id, name: fandom.title });
                    }}
                />
            </>
        ) : (
            <div className={styles.confirm}>
                <p dir="auto">
                    {rejecting
                        ? `Reject ${category.name} and move ${counted(category.story_count, "story", "stories")} to ${target.name}?`
                        : `Merge ${category.name} into ${target.name}?`}
                </p>
                <div className={styles.actions}>
                    <Button
                        size="small"
                        variant={rejecting ? "danger" : "primary"}
                        onClick={() => {
                            const run = rejecting ? actions.rejectCategory : actions.mergeCategory;
                            run.mutate({ id: category.id, targetId: target.id });
                        }}
                    >
                        {rejecting ? "Reject and move" : "Merge"}
                    </Button>
                    <Button
                        size="small"
                        variant="ghost"
                        onClick={() => {
                            setTarget(null);
                        }}
                    >
                        Pick another
                    </Button>
                </div>
            </div>
        );

    return (
        <RequestSlip stamp={waiting ? "to review" : "filed"}>
            <h3 className={styles.name} dir="auto">
                <Link to={`/categories/${category.id}`}>{category.name}</Link>
            </h3>
            <p className={styles.meta}>
                {mediaName}.{" "}
                {!waiting && category.created_by === "" ? (
                    `Added on ${formatDate(category.created_at)}`
                ) : (
                    <>
                        Added by{" "}
                        {category.created_by === "" ? (
                            "a member who left"
                        ) : (
                            <AuthorLink author={{ username: category.created_by, display_name: "" }} />
                        )}{" "}
                        on {formatDate(category.created_at)}
                    </>
                )}
                . {counted(category.story_count, "story", "stories")}.
            </p>
            <CloseTo similar={category.similar} href={id => `/categories/${id}`} />
            <div className={styles.actions}>
                {waiting && (
                    <Button
                        variant="primary"
                        size="small"
                        disabled={actions.approveCategory.isPending}
                        onClick={() => {
                            actions.approveCategory.mutate(category.id);
                        }}
                    >
                        Approve
                    </Button>
                )}
                <Button
                    size="small"
                    aria-expanded={panel === "fix"}
                    onClick={() => {
                        open("fix");
                    }}
                >
                    Fix…
                </Button>
                {waiting && (
                    <Button
                        size="small"
                        variant="danger"
                        className={styles.reject}
                        aria-expanded={rejecting}
                        onClick={() => {
                            open("reject");
                        }}
                    >
                        Reject…
                    </Button>
                )}
            </div>
            {panel === "fix" && (
                <div className={styles.panel}>
                    <ToggleGroup
                        label="What to fix"
                        value={fix}
                        options={[
                            { value: "rename", label: "Rename" },
                            { value: "media", label: "Media type" },
                            { value: "stories", label: "Move some stories" },
                            { value: "merge", label: "Merge into another fandom" },
                        ]}
                        onChange={next => {
                            setFix(next);
                            setTarget(null);
                        }}
                    />
                    {fix === "rename" && (
                        <form
                            className={styles.step}
                            onSubmit={event => {
                                event.preventDefault();
                                actions.renameCategory.mutate(
                                    { id: category.id, name },
                                    { onSuccess: () => setPanel(null) },
                                );
                            }}
                        >
                            <TextField
                                label="New name"
                                hint="The old name stays as an alias, so links and searches still find it."
                                maxLength={100}
                                value={name}
                                onChange={event => {
                                    setName(event.target.value);
                                }}
                            />
                            <div className={styles.actions}>
                                <Button type="submit" size="small" variant="primary" disabled={name.trim() === ""}>
                                    Rename
                                </Button>
                            </div>
                        </form>
                    )}
                    {fix === "media" && (
                        <SelectField
                            label="Media type"
                            options={mediaOptions}
                            value={category.media_type}
                            onChange={event => {
                                actions.setMediaType.mutate(
                                    { id: category.id, mediaType: event.target.value },
                                    { onSuccess: () => setPanel(null) },
                                );
                            }}
                        />
                    )}
                    {fix === "stories" && (
                        <div className={styles.step}>
                            <p className={styles.muted}>
                                Pick which of its stories belong in another fandom, and where their characters go.
                            </p>
                            <div className={styles.actions}>
                                <ButtonLink size="small" to={`/admin/wrangling/fandoms/${category.id}/move`}>
                                    Choose the stories
                                </ButtonLink>
                            </div>
                        </div>
                    )}
                    {fix === "merge" && targetStep}
                </div>
            )}
            {rejecting && <div className={styles.panel}>{targetStep}</div>}
            {failure !== null && <Banner tone="danger">{errorMessage(failure, "That did not work.")}</Banner>}
        </RequestSlip>
    );
}

function CharacterSlip({ character }: { character: WranglingCharacter }) {
    const actions = useWrangleActions();
    const kindName = useId();
    const [panel, setPanel] = useState<Panel>(null);
    const [fix, setFix] = useState<CharacterFix>("rename");
    const [kind, setKind] = useState<CharacterKind | null>(null);
    const [name, setName] = useState(character.name);
    const [mergeTarget, setMergeTarget] = useState("");
    const [fandom, setFandom] = useState<{ id: string; name: string } | null>(null);
    const merging = panel === "fix" && fix === "merge";
    const { characters: cast } = useCharacters(merging ? [character.category_id] : []);
    const castOptions: readonly SelectOption[] = [
        { value: "", label: "Pick a character" },
        ...cast
            .filter(other => other.id !== character.id && !other.is_original)
            .map(other => ({ value: other.id, label: other.name })),
    ];
    const approvals = { source: actions.approveCharacter, fan: actions.approveFanMade, own: actions.makeOriginal };
    const approving =
        actions.approveCharacter.isPending || actions.approveFanMade.isPending || actions.makeOriginal.isPending;
    const failure =
        actions.approveCharacter.error ??
        actions.approveFanMade.error ??
        actions.makeOriginal.error ??
        actions.renameCharacter.error ??
        actions.moveCharacter.error ??
        actions.mergeCharacter.error ??
        actions.rejectCharacter.error;
    const open = (next: Panel) => {
        setPanel(panel === next ? null : next);
        setFandom(null);
    };

    return (
        <RequestSlip stamp="to review">
            <h3 className={styles.name} dir="auto">
                <Link to={`/characters/${character.id}`}>{character.name}</Link>
            </h3>
            <p className={styles.meta}>
                From <Link to={`/categories/${character.category_id}`}>{character.category_name}</Link>. Added by{" "}
                {character.created_by === "" ? (
                    "a member who left"
                ) : (
                    <AuthorLink author={{ username: character.created_by, display_name: "" }} />
                )}{" "}
                on {formatDate(character.created_at)}. {counted(character.story_count, "story", "stories")}.
            </p>
            <CloseTo similar={character.similar} href={id => `/characters/${id}`} />
            <div className={styles.actions}>
                <Button
                    variant="primary"
                    size="small"
                    aria-expanded={panel === "approve"}
                    onClick={() => {
                        open("approve");
                    }}
                >
                    Approve as…
                </Button>
                <Button
                    size="small"
                    aria-expanded={panel === "fix"}
                    onClick={() => {
                        open("fix");
                    }}
                >
                    Fix…
                </Button>
                <Button
                    size="small"
                    variant="danger"
                    className={styles.reject}
                    aria-expanded={panel === "reject"}
                    onClick={() => {
                        open("reject");
                    }}
                >
                    Reject…
                </Button>
            </div>
            {panel === "approve" && (
                <form
                    className={styles.panel}
                    onSubmit={event => {
                        event.preventDefault();
                        if (kind !== null) {
                            approvals[kind].mutate(character.id);
                        }
                    }}
                >
                    <ChoiceGroup legend={`What kind of character is ${character.name}?`}>
                        <Choice
                            type="radio"
                            name={kindName}
                            label={`From ${character.category_name}`}
                            hint={`Part of ${character.category_name} itself. Anyone can put them in a story.`}
                            checked={kind === "source"}
                            onChange={() => {
                                setKind("source");
                            }}
                        />
                        <Choice
                            type="radio"
                            name={kindName}
                            label="Fan-made"
                            hint={`Made up by fans, not in ${character.category_name}. Anyone can put them in a story.`}
                            checked={kind === "fan"}
                            onChange={() => {
                                setKind("fan");
                            }}
                        />
                        {character.created_by !== "" && (
                            <Choice
                                type="radio"
                                name={kindName}
                                label={`${character.created_by}'s own character`}
                                hint={`Becomes ${character.created_by}'s original character, which only they can edit.`}
                                checked={kind === "own"}
                                onChange={() => {
                                    setKind("own");
                                }}
                            />
                        )}
                    </ChoiceGroup>
                    <div className={styles.actions}>
                        <Button type="submit" size="small" variant="primary" disabled={kind === null || approving}>
                            Approve
                        </Button>
                    </div>
                </form>
            )}
            {panel === "fix" && (
                <div className={styles.panel}>
                    <ToggleGroup
                        label="What to fix"
                        value={fix}
                        options={[
                            { value: "rename", label: "Rename" },
                            { value: "move", label: "Move to another fandom" },
                            { value: "merge", label: "Merge into another character" },
                        ]}
                        onChange={next => {
                            setFix(next);
                            setFandom(null);
                        }}
                    />
                    {fix === "rename" && (
                        <form
                            className={styles.step}
                            onSubmit={event => {
                                event.preventDefault();
                                actions.renameCharacter.mutate(
                                    { id: character.id, name },
                                    { onSuccess: () => setPanel(null) },
                                );
                            }}
                        >
                            <TextField
                                label="New name"
                                hint="The old name stays as an alias."
                                maxLength={100}
                                value={name}
                                onChange={event => {
                                    setName(event.target.value);
                                }}
                            />
                            <div className={styles.actions}>
                                <Button type="submit" size="small" variant="primary" disabled={name.trim() === ""}>
                                    Rename
                                </Button>
                            </div>
                        </form>
                    )}
                    {fix === "move" &&
                        (fandom === null ? (
                            <FandomPicker
                                label="Move to"
                                hint="The character keeps its place on every story that names it."
                                excludeId={character.category_id}
                                onPick={picked => {
                                    setFandom({ id: picked.id, name: picked.title });
                                }}
                            />
                        ) : (
                            <div className={styles.confirm}>
                                <p dir="auto">{`Move ${character.name} to ${fandom.name}?`}</p>
                                <div className={styles.actions}>
                                    <Button
                                        size="small"
                                        variant="primary"
                                        onClick={() => {
                                            actions.moveCharacter.mutate({ id: character.id, targetId: fandom.id });
                                        }}
                                    >
                                        Move
                                    </Button>
                                    <Button
                                        size="small"
                                        variant="ghost"
                                        onClick={() => {
                                            setFandom(null);
                                        }}
                                    >
                                        Pick another
                                    </Button>
                                </div>
                            </div>
                        ))}
                    {merging && (
                        <div className={styles.step}>
                            <ClosePicks
                                similar={character.similar}
                                onPick={other => {
                                    setMergeTarget(other.id);
                                }}
                            />
                            <SelectField
                                label={`Merge into another ${character.category_name} character`}
                                hint="Its stories move over and its name becomes an alias."
                                options={castOptions}
                                value={mergeTarget}
                                onChange={event => {
                                    setMergeTarget(event.target.value);
                                }}
                            />
                            <div className={styles.actions}>
                                <Button
                                    size="small"
                                    variant="primary"
                                    disabled={mergeTarget === ""}
                                    onClick={() => {
                                        actions.mergeCharacter.mutate({ id: character.id, targetId: mergeTarget });
                                    }}
                                >
                                    Merge
                                </Button>
                            </div>
                        </div>
                    )}
                </div>
            )}
            {panel === "reject" && (
                <div className={styles.confirm}>
                    <p dir="auto">
                        {`Reject ${character.name}? It comes off ${counted(character.story_count, "story", "stories")} and their authors are told.`}
                    </p>
                    <div className={styles.actions}>
                        <Button
                            size="small"
                            variant="danger"
                            onClick={() => {
                                actions.rejectCharacter.mutate(character.id);
                            }}
                        >
                            Reject
                        </Button>
                    </div>
                </div>
            )}
            {failure !== null && <Banner tone="danger">{errorMessage(failure, "That did not work.")}</Banner>}
        </RequestSlip>
    );
}

export function AdminWranglingPage() {
    usePageTitle("Back office: Wrangling");
    const [params] = useSearchParams();
    const table = usePagedList();
    const view = useTableView();
    const list = params.get("list") === "characters" ? "characters" : "fandoms";
    const fandoms = useWranglingCategories(table.query, list === "fandoms");
    const characters = useWranglingCharacters(table.query, list === "characters");
    const current = list === "fandoms" ? fandoms : characters;

    return (
        <section className={styles.section} aria-labelledby="wrangling-title">
            <h2 id="wrangling-title">Wrangling</h2>
            <p className={styles.muted}>
                Fandoms and characters that writers added while posting wait here. Approve the right ones, fix names,
                fold duplicates into the fandom or character they meant, or reject them.
            </p>
            <ToggleGroup
                label="What to review"
                value={list}
                options={[
                    { value: "fandoms", label: "Fandoms" },
                    { value: "characters", label: "Characters" },
                ]}
                onChange={next => {
                    table.setFilter("list", next === "characters" ? next : null);
                }}
            />
            {current.error !== null && (
                <Banner tone="danger">{errorMessage(current.error, "The queue could not be loaded.")}</Banner>
            )}
            {current.loading && <p role="status">Loading…</p>}
            <PaginatedTable
                label="The queue"
                table={table}
                total={current.list?.total ?? null}
                view={view}
                searchLabel={
                    list === "fandoms"
                        ? "Search the waiting fandoms, or any fandom by name"
                        : "Search the waiting characters by their name or their fandom's"
                }
                empty="Nothing waiting. Every name is filed."
            >
                {list === "fandoms" && fandoms.list !== null && fandoms.list.categories.length > 0 && (
                    <RequestSlipList view={view.mode}>
                        {fandoms.list.categories.map(category => (
                            <CategorySlip key={category.id} category={category} />
                        ))}
                    </RequestSlipList>
                )}
                {list === "characters" && characters.list !== null && characters.list.characters.length > 0 && (
                    <RequestSlipList view={view.mode}>
                        {characters.list.characters.map(character => (
                            <CharacterSlip key={character.id} character={character} />
                        ))}
                    </RequestSlipList>
                )}
            </PaginatedTable>
        </section>
    );
}
