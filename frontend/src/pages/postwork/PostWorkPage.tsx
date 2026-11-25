import { useState } from "react";
import { useLocation, useNavigate, useParams, useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { CategoryPicker } from "../../components/CategoryPicker/CategoryPicker";
import { CharacterPicker } from "../../components/CharacterPicker/CharacterPicker";
import { CoverPicker } from "../../components/CoverPicker/CoverPicker";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { TapedNote } from "../../components/library/TapedNote/TapedNote";
import { Choice, ChoiceGroup } from "../../components/Choice/Choice";
import { type SelectOption, SelectField, TextField } from "../../components/FormField/controls";
import { InspirationPicker } from "../../components/InspirationPicker/InspirationPicker";
import { Modal } from "../../components/Modal/Modal";
import { SimpleTextEditor } from "../../components/SimpleTextEditor/SimpleTextEditor";
import { StoryTextEditor } from "../../components/StoryTextEditor/StoryTextEditor";
import { TagInput } from "../../components/TagInput/TagInput";
import { UniverseChooser } from "../../components/UniverseChooser/UniverseChooser";
import {
    carryCharacters,
    coverErrorFrom,
    NEW_UNIVERSE_ID,
    pickCategory,
    type PickedCategory,
    workKindFor,
} from "../../domain/posting";
import type { StoryForm } from "../../domain/storyDraft";
import {
    chapterTitle,
    countFormat,
    MAX_CHAPTER_NOTES_LENGTH,
    MAX_TAG_LENGTH,
    MAX_TAGS,
    RATING_LABELS,
    RATINGS,
    storyHref,
    WARNING_LABELS,
    WARNINGS,
} from "../../domain/works";
import { useDismissPendingCharacters } from "../../hooks/mutations/works";
import {
    useBrowse,
    useCategory,
    useGenres,
    usePendingCharacters,
    useLanguages,
    useMyUniverses,
    useWork,
} from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useReaderLanguages } from "../../hooks/useReaderLanguages";
import { MAX_CHAPTER_BYTES, useStoryEditor } from "../../hooks/useStoryEditor";
import type { ArchiveWarning, Category, Rating, WorkDetail, WorkStatus } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./PostWorkPage.module.css";

const RATING_OPTIONS: readonly SelectOption[] = [
    { value: "", label: "Choose a rating" },
    ...RATINGS.map(rating => ({ value: rating, label: RATING_LABELS[rating] })),
];

const STATUS_OPTIONS: readonly SelectOption[] = [
    { value: "in_progress", label: "In progress, more chapters to come" },
    { value: "complete", label: "Complete" },
];

function presetFrom(category: Category | null, userId: string | null, language: string): Partial<StoryForm> {
    if (category === null) {
        return { language };
    }

    const kind = workKindFor(category, userId);
    const picked = pickCategory(category);

    return kind === "fan" ? { language, kind, categories: [picked] } : { language, kind, universe: picked };
}

export function PostWorkPage() {
    const { workId = "" } = useParams();
    const [searchParams] = useSearchParams();
    const { user } = useAuth();
    const editing = workId !== "";
    const existing = useWork(workId);
    const presetCategory = useCategory(editing ? "" : (searchParams.get("category") ?? ""));
    const reading = useReaderLanguages();
    usePageTitle(editing ? (existing.work === null ? undefined : `Edit ${existing.work.title}`) : "Post a story");

    if (editing && existing.loading) {
        return <p role="status">Loading story…</p>;
    }

    if (editing && existing.work === null) {
        return <NotFoundPage />;
    }

    if (!editing && (presetCategory.loading || !reading.ready)) {
        return <p role="status">Loading…</p>;
    }

    return (
        <StoryEditorForm
            key={existing.work?.id ?? "new"}
            existing={existing.work}
            preset={presetFrom(presetCategory.category, user?.id ?? null, reading.defaultLanguage)}
        />
    );
}

type StoryEditorFormProps = {
    existing: WorkDetail | null;
    preset: Partial<StoryForm>;
};

type PendingCharactersNoteProps = {
    workId: string;
};

function PendingCharactersNote({ workId }: PendingCharactersNoteProps) {
    const { names } = usePendingCharacters(workId);
    const dismiss = useDismissPendingCharacters();

    if (names.length === 0) {
        return null;
    }

    return (
        <Banner tone="info">
            <p>
                Still to pick from your import: {names.join(", ")}. Any the fandom&apos;s character list has are added
                by themselves when it arrives. Pick the rest below, then clear this note.
            </p>
            <div className={styles.actions}>
                <Button
                    disabled={dismiss.isPending}
                    onClick={() => {
                        dismiss.mutate(workId);
                    }}
                >
                    Clear this note
                </Button>
            </div>
        </Banner>
    );
}

function StoryEditorForm({ existing, preset }: StoryEditorFormProps) {
    const navigate = useNavigate();
    const coverError = coverErrorFrom(useLocation().state);
    const { user } = useAuth();
    const editor = useStoryEditor(existing, preset);
    const { form, update } = editor;
    const { browse } = useBrowse();
    const { languages } = useLanguages();
    const { genres } = useGenres();
    const { universes } = useMyUniverses(user !== null);
    const creating = existing === null;
    const ownStory = existing === null || existing.author?.id === user?.id;
    const [carried, setCarried] = useState<{ names: string[]; home: string } | null>(null);

    const homes: readonly PickedCategory[] =
        form.kind === "fan"
            ? form.categories
            : form.kind === "original" && form.universe !== null
              ? [form.universe]
              : [];
    const longTag = form.tags.find(tag => [...tag].length > MAX_TAG_LENGTH);
    let tagProblem: string | null = null;
    if (form.tags.length > MAX_TAGS) {
        tagProblem = `Use ${MAX_TAGS} tags or fewer.`;
    } else if (longTag !== undefined) {
        tagProblem = `“${longTag.slice(0, 40)}…” is longer than ${MAX_TAG_LENGTH} characters.`;
    }
    const keepCharactersIn = (next: readonly PickedCategory[]) => {
        const result = carryCharacters(form.characters, form.pairings, next);
        update({ characters: result.characters, pairings: result.pairings });
        setCarried(result.carried.length === 0 ? null : { names: result.carried, home: next[0]?.name ?? "" });
    };
    const languageOptions: readonly SelectOption[] = languages.map(language => ({
        value: language.code,
        label: language.name,
    }));

    const [confirmingAnonymous, setConfirmingAnonymous] = useState<WorkStatus | null>(null);
    const leavingSeries = existing !== null && form.anonymous && !existing.anonymous ? existing.series : [];

    const requestSave = (status: WorkStatus) => {
        if (leavingSeries.length > 0) {
            setConfirmingAnonymous(status);
            return;
        }

        save(status);
    };

    const save = (status: WorkStatus) => {
        editor
            .submit(status)
            .then(saved => {
                if (saved.coverError === null) {
                    navigate(storyHref(saved.id));
                    return;
                }

                navigate(`${storyHref(saved.id)}/edit`, {
                    replace: true,
                    state: { coverError: errorMessage(saved.coverError, "the picture could not be uploaded") },
                });
            })
            .catch(() => undefined);
    };

    const toggleWarning = (warning: ArchiveWarning, on: boolean) => {
        const rest = form.warnings.filter(other => other !== warning);
        if (!on) {
            update({ warnings: rest });
            return;
        }

        if (warning === "none_apply") {
            update({ warnings: ["none_apply"] });
            return;
        }

        update({ warnings: [...rest.filter(other => other !== "none_apply"), warning] });
    };

    return (
        <div className={styles.page}>
            <PageTitle
                crumbs={creating ? [] : [{ to: storyHref(existing.id), label: existing.title }]}
                title={creating ? "Post a story" : "Edit the story"}
                lede="Fields marked required must be filled in before you post. You can save a draft at any point."
                actions={creating ? <ButtonLink to="/stories/import">Import from a file</ButtonLink> : undefined}
            />

            {coverError !== null && (
                <Banner tone="danger" takeFocus>
                    The story was saved, but its cover was not ({coverError}). Choose the cover again under Cover.
                </Banner>
            )}

            {editor.resumable !== null && (
                <Banner tone="info">
                    <p>You have an unfinished story, “{editor.resumable.title}”, saved on this device.</p>
                    <div className={styles.actions}>
                        <Button variant="primary" onClick={editor.resume}>
                            Resume
                        </Button>
                        <Button onClick={editor.startFresh}>Start fresh</Button>
                    </div>
                </Banner>
            )}

            {editor.removedPictures > 0 && (
                <Banner tone="warning">
                    {editor.removedPictures === 1
                        ? "1 image in this story was removed because the story was not saved within a day. It is listed under Pictures to upload, above the writing box, so you can add it again."
                        : `${editor.removedPictures} images in this story were removed because the story was not saved within a day. They are listed under Pictures to upload, above the writing box, so you can add them again.`}
                </Banner>
            )}

            {creating && !editor.draftSaved && (
                <Banner tone="warning">
                    Your writing could not be saved on this device, most likely because it is too long for the browser’s
                    storage. Save it as a draft on the site so nothing is lost.
                </Banner>
            )}

            <form
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                    requestSave(form.status);
                }}
            >
                <div className={styles.main}>
                    <div className={styles.groups}>
                        <div className={styles.group}>
                            <PaperSheet labelledBy="where-title">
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
                                        checked={form.kind === "fan"}
                                        onChange={() => {
                                            update({ kind: "fan", characters: [] });
                                        }}
                                    />
                                    <Choice
                                        type="radio"
                                        name="work-kind"
                                        value="original"
                                        label="An original story"
                                        hint="Set in a world of your own."
                                        checked={form.kind === "original"}
                                        onChange={() => {
                                            update({ kind: "original", characters: [] });
                                        }}
                                    />
                                    <Choice
                                        type="radio"
                                        name="work-kind"
                                        value="none"
                                        label="No fandom"
                                        hint="Original fiction, poetry or other writing not set in any fandom or universe. It is listed under No fandom."
                                        checked={form.kind === "none"}
                                        onChange={() => {
                                            update({ kind: "none", characters: [] });
                                        }}
                                    />
                                </ChoiceGroup>
                                {form.kind === "fan" && (
                                    <CategoryPicker
                                        value={form.categories}
                                        onChange={next => {
                                            update({ categories: next });
                                            keepCharactersIn(next);
                                        }}
                                        mediaTypes={browse?.media_types ?? []}
                                    />
                                )}
                                {form.kind === "original" && (
                                    <UniverseChooser
                                        universes={universes}
                                        value={form.universe}
                                        onChange={next => {
                                            update({ universe: next });
                                            keepCharactersIn(next === null ? [] : [next]);
                                        }}
                                        currentUser={user?.username ?? ""}
                                    />
                                )}
                            </PaperSheet>

                            <PaperSheet labelledBy="characters-title">
                                <h2 id="characters-title" className={styles.sectionTitle}>
                                    Characters
                                </h2>
                                {!creating && ownStory && <PendingCharactersNote workId={existing.id} />}
                                {carried !== null && (
                                    <Banner tone="info">
                                        {new Intl.ListFormat("en-GB").format(carried.names)} moved to {carried.home}.
                                        When you save, any that {carried.home} already lists are linked to them, and the
                                        rest are added to it as new characters.
                                    </Banner>
                                )}
                                <CharacterPicker
                                    categories={homes.filter(home => home.id !== NEW_UNIVERSE_ID)}
                                    noFandom={form.kind === "none"}
                                    value={form.characters}
                                    pairings={form.pairings}
                                    onChange={(characters, pairings) => {
                                        update({ characters, pairings });
                                    }}
                                />
                            </PaperSheet>

                            <PaperSheet labelledBy="preface-title">
                                <h2 id="preface-title" className={styles.sectionTitle}>
                                    Preface
                                </h2>
                                <TextField
                                    label="Title (required)"
                                    maxLength={200}
                                    value={form.title}
                                    onChange={event => {
                                        update({ title: event.target.value });
                                    }}
                                />
                                <SimpleTextEditor
                                    label="Summary"
                                    hint="Up to 1,250 characters."
                                    rows={4}
                                    maxLength={1250}
                                    value={form.summary}
                                    onChange={summary => {
                                        update({ summary });
                                    }}
                                />
                                <SimpleTextEditor
                                    label="Notes"
                                    hint="Shown before the first chapter."
                                    rows={3}
                                    maxLength={5000}
                                    value={form.notes}
                                    onChange={notes => {
                                        update({ notes });
                                    }}
                                />
                                <SelectField
                                    label="Language"
                                    options={languageOptions}
                                    value={form.language}
                                    onChange={event => {
                                        update({ language: event.target.value });
                                    }}
                                />
                                <SelectField
                                    label="Status"
                                    options={STATUS_OPTIONS}
                                    value={form.status}
                                    onChange={event => {
                                        update({
                                            status: event.target.value === "complete" ? "complete" : "in_progress",
                                        });
                                    }}
                                />
                                <Choice
                                    type="checkbox"
                                    label="This is a one-shot"
                                    hint="A complete story in a single chapter."
                                    checked={form.isOneshot}
                                    onChange={event => {
                                        update({ isOneshot: event.target.checked });
                                    }}
                                />
                            </PaperSheet>
                        </div>

                        <div className={styles.group}>
                            <PaperSheet labelledBy="rating-title">
                                <h2 id="rating-title" className={styles.sectionTitle}>
                                    Rating and warnings
                                </h2>
                                <SelectField
                                    label="Rating (required)"
                                    options={RATING_OPTIONS}
                                    value={form.rating}
                                    onChange={event => {
                                        update({ rating: event.target.value as Rating | "" });
                                    }}
                                />
                                <ChoiceGroup
                                    legend="Archive warnings (required)"
                                    hint="Choose every warning that applies."
                                >
                                    {WARNINGS.map(warning => (
                                        <Choice
                                            key={warning}
                                            type="checkbox"
                                            label={WARNING_LABELS[warning]}
                                            checked={form.warnings.includes(warning)}
                                            onChange={event => {
                                                toggleWarning(warning, event.target.checked);
                                            }}
                                        />
                                    ))}
                                </ChoiceGroup>
                            </PaperSheet>

                            <PaperSheet labelledBy="genre-title">
                                <h2 id="genre-title" className={styles.sectionTitle}>
                                    Genres and tags
                                </h2>
                                <ChoiceGroup legend="Genres" hint="Choose every genre that fits.">
                                    <div className={styles.genres}>
                                        {genres.map(genre => (
                                            <Choice
                                                key={genre}
                                                type="checkbox"
                                                label={genre}
                                                checked={form.genres.includes(genre)}
                                                onChange={event => {
                                                    const rest = form.genres.filter(other => other !== genre);
                                                    update({ genres: event.target.checked ? [...rest, genre] : rest });
                                                }}
                                            />
                                        ))}
                                    </div>
                                </ChoiceGroup>
                                <TagInput
                                    value={form.tags}
                                    error={tagProblem}
                                    onChange={next => {
                                        update({ tags: next });
                                    }}
                                />
                                <InspirationPicker
                                    value={form.inspiredBy}
                                    storyId={existing?.id ?? null}
                                    onChange={next => {
                                        update({ inspiredBy: next });
                                    }}
                                />
                            </PaperSheet>

                            <PaperSheet labelledBy="access-title">
                                <h2 id="access-title" className={styles.sectionTitle}>
                                    Who can read it
                                </h2>
                                <ChoiceGroup legend="Visibility">
                                    <Choice
                                        type="radio"
                                        name="visibility"
                                        value="public"
                                        checked={form.visibility === "public"}
                                        label="Everyone"
                                        hint="Search engines can list it. AI crawlers are always blocked."
                                        onChange={() => {
                                            update({ visibility: "public" });
                                        }}
                                    />
                                    <Choice
                                        type="radio"
                                        name="visibility"
                                        value="registered"
                                        checked={form.visibility === "registered"}
                                        label="Members only"
                                        hint="Only people signed in to an account can read it. Search engines will not list it."
                                        onChange={() => {
                                            update({ visibility: "registered" });
                                        }}
                                    />
                                    <Choice
                                        type="radio"
                                        name="visibility"
                                        value="unlisted"
                                        checked={form.visibility === "unlisted"}
                                        label="Only people with the link"
                                        hint="Anyone you give the link to can read it, signed in or not. It is not listed anywhere on the site, nobody is told it was posted, and search engines will not list it."
                                        onChange={() => {
                                            update({ visibility: "unlisted" });
                                        }}
                                    />
                                </ChoiceGroup>
                                {ownStory && (
                                    <Choice
                                        type="checkbox"
                                        label="Post anonymously"
                                        hint="Readers see “Anonymous” instead of your name, on the story, its comments and everywhere it is listed, and it stays off your profile. Staff can still see it is yours. An anonymous story cannot be in a series."
                                        checked={form.anonymous}
                                        onChange={event => {
                                            update({ anonymous: event.target.checked });
                                        }}
                                    />
                                )}
                                {ownStory && (
                                    <Choice
                                        type="checkbox"
                                        label="Let readers download this story as EPUB or HTML"
                                        hint="Off unless you turn it on. Readers can always read it here."
                                        checked={form.allowDownload}
                                        onChange={event => {
                                            update({ allowDownload: event.target.checked });
                                        }}
                                    />
                                )}
                            </PaperSheet>

                            <PaperSheet labelledBy="cover-title">
                                <h2 id="cover-title" className={styles.sectionTitle}>
                                    Cover
                                </h2>
                                <CoverPicker
                                    current={existing?.cover_image_url ?? null}
                                    value={editor.cover}
                                    onChange={editor.setCover}
                                    caption={form.coverCaption}
                                    onCaptionChange={coverCaption => {
                                        update({ coverCaption });
                                    }}
                                    when="when you post or save the story"
                                />
                            </PaperSheet>
                        </div>
                    </div>

                    {creating && (
                        <PaperSheet labelledBy="text-title">
                            <h2 id="text-title" className={styles.sectionTitle}>
                                Story text
                            </h2>
                            <TextField
                                label="Chapter title"
                                value={form.chapterTitle}
                                onChange={event => {
                                    update({ chapterTitle: event.target.value });
                                }}
                            />
                            <SimpleTextEditor
                                label="Chapter notes"
                                hint="Shown above this chapter."
                                rows={3}
                                maxLength={MAX_CHAPTER_NOTES_LENGTH}
                                value={form.chapterNotesBefore}
                                onChange={chapterNotesBefore => {
                                    update({ chapterNotesBefore });
                                }}
                            />
                            <StoryTextEditor
                                key={editor.restored}
                                label="Chapter text (required)"
                                content={form.body}
                                chapter={{
                                    title: chapterTitle({ title: form.chapterTitle.trim(), chapter_number: 1 }),
                                    notesBefore: form.chapterNotesBefore,
                                    notesAfter: form.chapterNotesAfter,
                                }}
                                onChange={html => {
                                    update({ body: html });
                                }}
                            />
                            <SimpleTextEditor
                                label="End notes"
                                hint="Shown below this chapter."
                                rows={3}
                                maxLength={MAX_CHAPTER_NOTES_LENGTH}
                                value={form.chapterNotesAfter}
                                onChange={chapterNotesAfter => {
                                    update({ chapterNotesAfter });
                                }}
                            />
                            <p className={styles.lede}>
                                {countFormat.format(Math.round(editor.bodyBytes / 1024))} KB of{" "}
                                {countFormat.format(MAX_CHAPTER_BYTES / 1024)} KB used for this chapter.
                            </p>
                        </PaperSheet>
                    )}
                </div>

                <aside className={styles.desk} aria-labelledby="desk-title">
                    <TapedNote tone="butter">
                        <div className={styles.deskBody}>
                            <h2 id="desk-title" className={styles.deskTitle}>
                                {editor.problems.length === 0 ? "Ready to post" : "Before you post"}
                            </h2>
                            {editor.problems.length > 0 ? (
                                <ul className={styles.todo} aria-label="Still to do">
                                    {editor.problems.map(problem => (
                                        <li key={problem}>{problem}</li>
                                    ))}
                                </ul>
                            ) : (
                                <p>Everything a story needs is filled in.</p>
                            )}
                            {editor.error !== null && (
                                <Banner tone="danger">
                                    {errorMessage(editor.error, "The story could not be saved.")}
                                </Banner>
                            )}
                            <div className={styles.actions}>
                                <Button
                                    type="submit"
                                    variant="primary"
                                    size="large"
                                    disabled={editor.problems.length > 0 || editor.pending}
                                >
                                    {creating || existing.status === "draft" ? "Post story" : "Save changes"}
                                </Button>
                                {(creating || existing.status === "draft") && (
                                    <Button
                                        size="large"
                                        disabled={editor.pending || form.title.trim() === ""}
                                        onClick={() => {
                                            requestSave("draft");
                                        }}
                                    >
                                        Save as a draft
                                    </Button>
                                )}
                            </div>
                            {creating && editor.draftSaved && (
                                <p className={styles.kept}>
                                    Kept on this device as you type, so nothing is lost if the page closes.
                                </p>
                            )}
                        </div>
                    </TapedNote>
                </aside>
            </form>

            <Modal
                isOpen={confirmingAnonymous !== null}
                onClose={() => {
                    setConfirmingAnonymous(null);
                }}
                title="Make this story anonymous?"
                footer={
                    <>
                        <Button
                            onClick={() => {
                                setConfirmingAnonymous(null);
                            }}
                        >
                            Go back
                        </Button>
                        <Button
                            variant="primary"
                            onClick={() => {
                                if (confirmingAnonymous !== null) {
                                    save(confirmingAnonymous);
                                }
                                setConfirmingAnonymous(null);
                            }}
                        >
                            Make it anonymous
                        </Button>
                    </>
                }
            >
                <p>A series shows who wrote it, so saving takes this story out of:</p>
                <ul className={styles.leaving}>
                    {leavingSeries.map(series => (
                        <li key={series.id} dir="auto">
                            {series.title}
                        </li>
                    ))}
                </ul>
            </Modal>
        </div>
    );
}
