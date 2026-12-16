import { type CommentTarget, commentPath, commentThreadPath } from "../../domain/comments";
import type { ListedTitleRef } from "../../domain/posting";
import { apiDelete, apiFetch, apiPost, apiPostFormData, apiPut, buildQueryString } from "../client";
import type {
    AuthorWorksQuery,
    BrowseResponse,
    Category,
    Chapter,
    ChapterInput,
    ChapterRef,
    Character,
    CommentLikerList,
    CommentList,
    CreatedId,
    CreateWorkInput,
    InspirationList,
    PageQuery,
    PendingCharacters,
    Language,
    MediaTypeCategories,
    MediaTypeCategoriesQuery,
    ReadingItem,
    ReadingShelf,
    ReadingState,
    TagSuggestion,
    UpdateChapterInput,
    WorkDetail,
    WorkInput,
    WorkList,
} from "../../types/api";

export type WorkUpdate = {
    id: string;
    input: WorkInput;
};

export type ChapterCreate = {
    workId: string;
    input: ChapterInput;
};

export type ChapterUpdate = {
    chapterId: string;
    input: UpdateChapterInput;
};

export type ProfileMove = {
    workId: string;
    position: number;
};

export type ReadingChange = {
    workId: string;
    chapterNumber: number;
};

export type CommentCreate = {
    target: CommentTarget;
    body: string;
    parentId: string | null;
    files: readonly File[];
};

export type UniverseCreate = {
    name: string;
    overview: string;
    cover_caption: string;
};

export type CoverUpload = {
    workId: string;
    file: File;
};

export function browse(): Promise<BrowseResponse> {
    return apiFetch<BrowseResponse>("/browse");
}

export function mediaTypeCategories(
    slug: string,
    { direction, ...query }: MediaTypeCategoriesQuery,
): Promise<MediaTypeCategories> {
    return apiFetch<MediaTypeCategories>(
        `/media-types/${encodeURIComponent(slug)}/categories${buildQueryString({ ...query, dir: direction })}`,
    );
}

export function getCategory(id: string): Promise<Category> {
    return apiFetch<Category>(`/categories/${encodeURIComponent(id)}`);
}

export type CategoryCreate = {
    name: string;
    mediaType: string;
    differentWork?: boolean;
};

export function checkCategory(input: CategoryCreate): Promise<Category | undefined> {
    return apiPost<Category | undefined>("/categories/check", {
        name: input.name,
        media_type: input.mediaType,
        different_work: input.differentWork === true,
    });
}

export function fandomForTitle(title: ListedTitleRef): Promise<Category> {
    return apiPost<Category>(
        `/titles/${encodeURIComponent(title.kind)}/${encodeURIComponent(title.externalId)}/fandom`,
        {},
    );
}

export function linkFandom(categoryId: string): Promise<Category> {
    return apiPost<Category>(`/categories/${encodeURIComponent(categoryId)}/listed-title`, {});
}

export function getPendingCharacters(workId: string): Promise<PendingCharacters> {
    return apiFetch<PendingCharacters>(`/stories/${encodeURIComponent(workId)}/pending-characters`);
}

export function dismissPendingCharacters(workId: string): Promise<void> {
    return apiDelete<void>(`/stories/${encodeURIComponent(workId)}/pending-characters`);
}

export function createUniverse(input: UniverseCreate): Promise<Category> {
    return apiPost<Category>("/universes", input);
}

export async function myUniverses(): Promise<Category[]> {
    const result = await apiFetch<{ universes: Category[] }>("/me/universes");

    return result.universes;
}

export async function myCategories(limit: number): Promise<Category[]> {
    const result = await apiFetch<{ categories: Category[] }>(`/me/categories${buildQueryString({ limit })}`);

    return result.categories;
}

export async function myCharactersWithoutFandom(): Promise<Character[]> {
    const result = await apiFetch<{ characters: Character[] }>("/me/characters/without-fandom");

    return result.characters;
}

export async function listReading(): Promise<ReadingItem[]> {
    const result = await apiFetch<{ items: ReadingItem[] }>("/me/reading");

    return result.items;
}

export function listReadingShelf(shelf: ReadingShelf, query: PageQuery): Promise<WorkList> {
    return apiFetch<WorkList>(`/me/reading/${shelf}${buildQueryString(query)}`);
}

export function recordReading(change: ReadingChange): Promise<ReadingState> {
    return apiPut<ReadingState>(`/fanfics/${encodeURIComponent(change.workId)}/reading`, {
        chapter_number: change.chapterNumber,
    });
}

export function markRead(change: ReadingChange): Promise<ReadingState> {
    return apiPut<ReadingState>(`/fanfics/${encodeURIComponent(change.workId)}/read-through`, {
        chapter_number: change.chapterNumber,
    });
}

export function markUnread(change: ReadingChange): Promise<ReadingState> {
    return apiPut<ReadingState>(`/fanfics/${encodeURIComponent(change.workId)}/unread-from`, {
        chapter_number: change.chapterNumber,
    });
}

export function forgetReading(workId: string): Promise<void> {
    return apiDelete<void>(`/fanfics/${encodeURIComponent(workId)}/reading`);
}

export async function listCharacters(categoryIds: readonly string[]): Promise<Character[]> {
    const result = await apiFetch<{ characters: Character[] }>(
        `/characters${buildQueryString({ category_ids: categoryIds.join(",") })}`,
    );

    return result.characters;
}

export function listWorks(query: string): Promise<WorkList> {
    return apiFetch<WorkList>(`/fanfics${query === "" ? "" : `?${query}`}`);
}

export function listAuthorWorks(username: string, { direction, ...query }: AuthorWorksQuery): Promise<WorkList> {
    return apiFetch<WorkList>(
        `/users/${encodeURIComponent(username)}/fanfics${buildQueryString({ ...query, dir: direction })}`,
    );
}

export function moveWorkOnProfile(move: ProfileMove): Promise<void> {
    return apiPut<void>(`/fanfics/${encodeURIComponent(move.workId)}/profile-position`, { position: move.position });
}

export function listInspiredWorks(workId: string, query: PageQuery): Promise<InspirationList> {
    return apiFetch<InspirationList>(`/fanfics/${encodeURIComponent(workId)}/inspired${buildQueryString(query)}`);
}

export function getWork(id: string): Promise<WorkDetail> {
    return apiFetch<WorkDetail>(`/fanfics/${encodeURIComponent(id)}`);
}

export function getChapter(workId: string, chapterNumber: number): Promise<Chapter> {
    return apiFetch<Chapter>(`/fanfics/${encodeURIComponent(workId)}/chapters/${chapterNumber}`);
}

export function createWork(input: CreateWorkInput): Promise<CreatedId> {
    return apiPost<CreatedId>("/fanfics", input);
}

export function updateWork(update: WorkUpdate): Promise<void> {
    return apiPut<void>(`/fanfics/${encodeURIComponent(update.id)}`, update.input);
}

export function deleteWork(id: string): Promise<void> {
    return apiDelete<void>(`/fanfics/${encodeURIComponent(id)}`);
}

export function uploadCover(upload: CoverUpload): Promise<{ image_url: string }> {
    const form = new FormData();
    form.append("image", upload.file);

    return apiPostFormData<{ image_url: string }>(`/fanfics/${encodeURIComponent(upload.workId)}/cover`, form);
}

export function removeCover(workId: string): Promise<void> {
    return apiDelete<void>(`/fanfics/${encodeURIComponent(workId)}/cover`);
}

export function uploadStoryImage(file: File): Promise<{ image_url: string }> {
    const form = new FormData();
    form.append("image", file);

    return apiPostFormData<{ image_url: string }>("/fanfics/images", form);
}

export function keptStoryImages(urls: string[]): Promise<{ urls: string[] }> {
    return apiPost<{ urls: string[] }>("/fanfics/images/kept", { urls });
}

export function createChapter(create: ChapterCreate): Promise<CreatedId> {
    return apiPost<CreatedId>(`/fanfics/${encodeURIComponent(create.workId)}/chapters`, create.input);
}

export function updateChapter(update: ChapterUpdate): Promise<void> {
    return apiPut<void>(`/fanfic-chapters/${encodeURIComponent(update.chapterId)}`, update.input);
}

export function deleteChapter(chapterId: string): Promise<void> {
    return apiDelete<void>(`/fanfic-chapters/${encodeURIComponent(chapterId)}`);
}

export async function listLanguages(): Promise<Language[]> {
    const result = await apiFetch<{ languages: Language[] }>("/fanfic-languages");

    return result.languages;
}

export async function listGenres(): Promise<string[]> {
    const result = await apiFetch<{ genres: string[] }>("/fanfic-genres");

    return result.genres;
}

export async function suggestTags(search: string, limit: number): Promise<TagSuggestion[]> {
    const result = await apiFetch<{ tags: TagSuggestion[] }>(`/fanfic-tags${buildQueryString({ q: search, limit })}`);

    return result.tags;
}

export async function addGenre(name: string): Promise<void> {
    await apiPost<unknown, { name: string }>("/fanfic-genres", { name });
}

export function listComments(target: CommentTarget, offset: number, limit: number): Promise<CommentList> {
    return apiFetch<CommentList>(`${commentThreadPath(target)}${buildQueryString({ offset, limit })}`);
}

export function createComment(create: CommentCreate): Promise<CreatedId> {
    const payload = { body: create.body, parent_id: create.parentId };

    if (create.files.length === 0) {
        return apiPost<CreatedId>(commentThreadPath(create.target), payload);
    }

    const form = new FormData();
    form.append("payload", JSON.stringify(payload));
    for (const file of create.files) {
        form.append("media", file);
    }

    return apiPostFormData<CreatedId>(commentThreadPath(create.target), form);
}

export function updateComment(target: CommentTarget, commentId: string, body: string): Promise<void> {
    return apiPut<void>(commentPath(target, commentId), { body });
}

export function deleteComment(target: CommentTarget, commentId: string): Promise<void> {
    return apiDelete<void>(commentPath(target, commentId));
}

export function likeComment(target: CommentTarget, commentId: string): Promise<void> {
    return apiPost<void>(`${commentPath(target, commentId)}/like`, {});
}

export function unlikeComment(target: CommentTarget, commentId: string): Promise<void> {
    return apiDelete<void>(`${commentPath(target, commentId)}/like`);
}

export function listCommentLikers(
    target: CommentTarget,
    commentId: string,
    query: PageQuery,
): Promise<CommentLikerList> {
    return apiFetch<CommentLikerList>(
        `${commentThreadPath(target)}/${encodeURIComponent(commentId)}/likes${buildQueryString(query)}`,
    );
}

export function getChapterRef(chapterId: string): Promise<ChapterRef> {
    return apiFetch<ChapterRef>(`/fanfic-chapters/${encodeURIComponent(chapterId)}`);
}

export function passReadChallenge(token: string): Promise<void> {
    return apiPost<void>("/reads/challenge", { turnstile_token: token });
}
