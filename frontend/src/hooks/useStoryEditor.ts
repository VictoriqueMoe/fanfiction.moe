import { useEffect, useRef, useState } from "react";
import {
    applyCover,
    type CoverChoice,
    isNewFandom,
    NEW_UNIVERSE_ID,
    pairingProblems,
    pickedFromWork,
    pickedPairingsFromWork,
    toCharacterChoices,
    toNewFandoms,
    toPairingChoices,
    type WorkKind,
} from "../domain/posting";
import { EMPTY_STORY_FORM, isResumable, parseStoryDraft, type StoryForm } from "../domain/storyDraft";
import { markPicturesRemoved, storyPictureSources } from "../domain/storyPictures";
import { MAX_CHAPTER_NOTES_LENGTH, MAX_TAG_LENGTH, MAX_TAGS, writerName } from "../domain/works";
import { LocalStorage, STORAGE_KEYS } from "../platform/localStore";
import type { CreateWorkInput, WorkDetail, WorkInput, WorkStatus } from "../types/api";
import {
    useCreateUniverse,
    useCreateWork,
    useKeptStoryImages,
    useRemoveCover,
    useUpdateWork,
    useUploadCover,
} from "./mutations/works";

export const MAX_CHAPTER_BYTES = 2 * 1024 * 1024;

export type SavedStory = {
    id: string;
    coverError: unknown;
};

export type StoryEditor = {
    form: StoryForm;
    update: (change: Partial<StoryForm>) => void;
    cover: CoverChoice;
    setCover: (cover: CoverChoice) => void;
    resumable: StoryForm | null;
    resume: () => void;
    restored: number;
    removedPictures: number;
    startFresh: () => void;
    draftSaved: boolean;
    problems: string[];
    bodyBytes: number;
    submit: (status: WorkStatus) => Promise<SavedStory>;
    pending: boolean;
    error: unknown;
};

function kindOf(work: WorkDetail): WorkKind {
    if (work.categories.length === 0) {
        return "none";
    }

    return work.categories.some(category => category.kind === "universe") ? "original" : "fan";
}

function formFromWork(work: WorkDetail): StoryForm {
    const universe = work.categories.find(category => category.kind === "universe");

    return {
        ...EMPTY_STORY_FORM,
        kind: kindOf(work),
        categories: work.categories
            .filter(category => category.kind === "media" || universe === undefined)
            .map(category => ({ ...category, mediaType: null, owner: null, isNew: false })),
        universe: universe === undefined ? null : { ...universe, mediaType: null, owner: null, isNew: false },
        characters: pickedFromWork(work),
        pairings: pickedPairingsFromWork(work),
        title: work.title,
        summary: work.summary,
        notes: work.notes,
        rating: work.rating,
        warnings: work.warnings,
        genres: work.genres,
        tags: work.tags,
        language: work.language,
        status: work.status === "complete" ? "complete" : "in_progress",
        isOneshot: work.is_oneshot,
        visibility: work.visibility,
        allowDownload: work.allow_download,
        anonymous: work.anonymous,
        coverCaption: work.cover_caption ?? "",
        inspiredBy: work.inspired_by.map(inspiration => ({
            id: inspiration.id,
            title: inspiration.title,
            author: writerName(inspiration),
        })),
    };
}

function problemsOf(form: StoryForm, creating: boolean, bodyBytes: number): string[] {
    const problems: string[] = [];
    const homes = form.kind === "fan" ? form.categories : form.universe === null ? [] : [form.universe];

    if (form.kind !== "none" && homes.length === 0) {
        problems.push(form.kind === "fan" ? "Pick the fandom it belongs to." : "Pick or start a universe.");
    }
    if (form.title.trim() === "") {
        problems.push("Give the story a title.");
    }
    if (form.rating === "") {
        problems.push("Choose a rating.");
    }
    if (form.warnings.length === 0) {
        problems.push("Choose the archive warnings that apply.");
    }
    if (form.tags.length > MAX_TAGS) {
        problems.push(`Use ${MAX_TAGS} tags or fewer.`);
    }
    if (form.tags.some(tag => [...tag].length > MAX_TAG_LENGTH)) {
        problems.push(`Keep each tag to ${MAX_TAG_LENGTH} characters or fewer.`);
    }
    if (
        creating &&
        Math.max([...form.chapterNotesBefore.trim()].length, [...form.chapterNotesAfter.trim()].length) >
            MAX_CHAPTER_NOTES_LENGTH
    ) {
        problems.push(`Keep chapter notes to ${MAX_CHAPTER_NOTES_LENGTH} characters or fewer.`);
    }
    if (creating && form.body.replaceAll(/<[^>]*>/g, "").trim() === "") {
        problems.push("Write the first chapter.");
    }
    if (bodyBytes > MAX_CHAPTER_BYTES) {
        problems.push("The chapter is longer than 2 MB. Split it into two chapters.");
    }

    return [...problems, ...pairingProblems(form.pairings)];
}

export function useStoryEditor(existing: WorkDetail | null, preset: Partial<StoryForm>): StoryEditor {
    const creating = existing === null;
    const [form, setForm] = useState<StoryForm>(() =>
        existing === null ? { ...EMPTY_STORY_FORM, ...preset } : formFromWork(existing),
    );
    const [resumable, setResumable] = useState<StoryForm | null>(() => {
        if (!creating) {
            return null;
        }

        const saved = parseStoryDraft(LocalStorage.getString(STORAGE_KEYS.STORY_DRAFT));

        return isResumable(saved) ? saved : null;
    });
    const [draftSaved, setDraftSaved] = useState(true);
    const [restored, setRestored] = useState(0);
    const [removedPictures, setRemovedPictures] = useState(0);
    const [cover, setCover] = useState<CoverChoice>({ kind: "keep" });
    const touched = useRef(false);
    const createWork = useCreateWork();
    const updateWork = useUpdateWork();
    const createUniverse = useCreateUniverse();
    const keptPictures = useKeptStoryImages();
    const uploadCover = useUploadCover();
    const removeCover = useRemoveCover();

    useEffect(() => {
        if (!creating || resumable !== null || !touched.current) {
            return;
        }

        setDraftSaved(LocalStorage.setJSON(STORAGE_KEYS.STORY_DRAFT, form));
    }, [creating, form, resumable]);

    const bodyBytes = new TextEncoder().encode(form.body).length;

    const newFandoms = form.kind === "fan" ? form.categories.filter(isNewFandom) : [];

    const resolveUniverse = async (): Promise<string[]> => {
        if (form.kind === "fan") {
            return form.categories.filter(category => !isNewFandom(category)).map(category => category.id);
        }

        if (form.kind === "none") {
            return [];
        }

        if (form.universe === null) {
            return [];
        }

        if (form.universe.id !== NEW_UNIVERSE_ID) {
            return [form.universe.id];
        }

        const name = form.universe.name.trim() === "" ? form.title.trim() : form.universe.name.trim();
        const created = await createUniverse.mutateAsync({ name, overview: "", cover_caption: "" });

        setForm(current => ({ ...current, universe: { ...created, mediaType: null, owner: null, isNew: false } }));

        return [created.id];
    };

    const input = (categoryIds: string[], status: WorkStatus): WorkInput => ({
        title: form.title.trim(),
        summary: form.summary.trim(),
        notes: form.notes.trim(),
        rating: form.rating === "" ? "not_rated" : form.rating,
        warnings: form.warnings,
        language: form.language,
        status,
        is_oneshot: form.isOneshot,
        visibility: form.visibility,
        allow_download: form.allowDownload,
        anonymous: form.anonymous,
        cover_caption: form.coverCaption,
        category_ids: categoryIds,
        new_fandoms: toNewFandoms(newFandoms),
        characters: toCharacterChoices(form.characters, newFandoms),
        pairings: toPairingChoices(form.pairings, form.characters),
        genres: form.genres,
        tags: form.tags,
        inspired_by_ids: form.inspiredBy.map(inspiration => inspiration.id),
    });

    const saveCover = async (id: string): Promise<SavedStory> => {
        try {
            await applyCover(
                cover,
                file => uploadCover.mutateAsync({ workId: id, file }),
                () => removeCover.mutateAsync(id),
            );
        } catch (error) {
            return { id, coverError: error };
        }

        setCover({ kind: "keep" });

        return { id, coverError: null };
    };

    return {
        form,
        update: change => {
            touched.current = true;
            setForm(current => ({ ...current, ...change }));
        },
        cover,
        setCover,
        resumable,
        resume: () => {
            if (resumable !== null) {
                setForm(resumable);
                setRestored(current => current + 1);
            }
            touched.current = true;
            setResumable(null);

            const pictures = storyPictureSources(resumable?.body ?? "");
            if (pictures.length === 0) {
                return;
            }

            keptPictures.mutate(pictures, {
                onSuccess: ({ urls }) => {
                    const removed = pictures.filter(picture => !urls.includes(picture));
                    if (removed.length === 0) {
                        return;
                    }

                    setForm(current => ({ ...current, body: markPicturesRemoved(current.body, removed) }));
                    setRemovedPictures(removed.length);
                    setRestored(current => current + 1);
                },
            });
        },
        restored,
        removedPictures,
        startFresh: () => {
            LocalStorage.remove(STORAGE_KEYS.STORY_DRAFT);
            setResumable(null);
        },
        draftSaved,
        problems: problemsOf(form, creating, bodyBytes),
        bodyBytes,
        submit: async status => {
            const categoryIds = await resolveUniverse();

            if (existing !== null) {
                await updateWork.mutateAsync({ id: existing.id, input: input(categoryIds, status) });

                return saveCover(existing.id);
            }

            const body: CreateWorkInput = {
                ...input(categoryIds, status),
                body: form.body,
                chapter_title: form.chapterTitle.trim(),
                chapter_notes_before: form.chapterNotesBefore.trim(),
                chapter_notes_after: form.chapterNotesAfter.trim(),
            };
            const created = await createWork.mutateAsync(body);
            LocalStorage.remove(STORAGE_KEYS.STORY_DRAFT);

            return saveCover(created.id);
        },
        pending:
            createWork.isPending ||
            updateWork.isPending ||
            createUniverse.isPending ||
            uploadCover.isPending ||
            removeCover.isPending,
        error: createWork.error ?? updateWork.error ?? createUniverse.error ?? keptPictures.error,
    };
}
