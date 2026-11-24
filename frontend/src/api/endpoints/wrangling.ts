import type {
    MovedStories,
    PageQuery,
    StoryCharacterList,
    StorySelection,
    WranglingCategoryList,
    WranglingCharacterList,
    WranglingStoryList,
} from "../../types/api";
import { apiFetch, apiPost, apiPut, buildQueryString } from "../client";

export type StoryMove = {
    categoryId: string;
    selection: StorySelection;
    targetId: string;
    characters: { id: string; into_id: string | null }[];
};

export type WrangleRename = {
    id: string;
    name: string;
};

export type WrangleMediaType = {
    id: string;
    mediaType: string;
};

export type WrangleInto = {
    id: string;
    targetId: string;
};

export function listWranglingCategories(query: PageQuery): Promise<WranglingCategoryList> {
    return apiFetch<WranglingCategoryList>(`/wrangling/categories${buildQueryString(query)}`);
}

export function listWranglingCharacters(query: PageQuery): Promise<WranglingCharacterList> {
    return apiFetch<WranglingCharacterList>(`/wrangling/characters${buildQueryString(query)}`);
}

export function approveCategory(id: string): Promise<void> {
    return apiPost<void>(`/categories/${id}/approve`, {});
}

export function renameCategory({ id, name }: WrangleRename): Promise<void> {
    return apiPut<void>(`/categories/${id}/name`, { name });
}

export function setCategoryMediaType({ id, mediaType }: WrangleMediaType): Promise<void> {
    return apiPut<void>(`/categories/${id}/media-type`, { media_type: mediaType });
}

export function mergeCategory({ id, targetId }: WrangleInto): Promise<void> {
    return apiPost<void>(`/categories/${id}/merge`, { into_id: targetId });
}

export function rejectCategory({ id, targetId }: WrangleInto): Promise<void> {
    return apiPost<void>(`/categories/${id}/reject`, { move_to_id: targetId });
}

export function approveCharacter(id: string): Promise<void> {
    return apiPost<void>(`/characters/${id}/approve`, {});
}

export function approveFanMadeCharacter(id: string): Promise<void> {
    return apiPost<void>(`/characters/${id}/approve-fan-made`, {});
}

export function makeCharacterOriginal(id: string): Promise<void> {
    return apiPost<void>(`/characters/${id}/make-original`, {});
}

export function renameCharacter({ id, name }: WrangleRename): Promise<void> {
    return apiPut<void>(`/characters/${id}/name`, { name });
}

export function moveCharacter({ id, targetId }: WrangleInto): Promise<void> {
    return apiPut<void>(`/characters/${id}/category`, { category_id: targetId });
}

export function mergeCharacter({ id, targetId }: WrangleInto): Promise<void> {
    return apiPost<void>(`/characters/${id}/merge`, { into_id: targetId });
}

export function rejectCharacter(id: string): Promise<void> {
    return apiPost<void>(`/characters/${id}/reject`, {});
}

export function listWranglingStories(
    categoryId: string,
    query: PageQuery,
    author: string,
): Promise<WranglingStoryList> {
    return apiFetch<WranglingStoryList>(
        `/wrangling/categories/${categoryId}/stories${buildQueryString({ ...query, author })}`,
    );
}

export function listStoryCharacters(
    categoryId: string,
    selection: StorySelection,
    targetId: string,
): Promise<StoryCharacterList> {
    return apiPost<StoryCharacterList>(`/wrangling/categories/${categoryId}/story-characters`, {
        selection,
        target_id: targetId,
    });
}

export function moveStories({ categoryId, selection, targetId, characters }: StoryMove): Promise<MovedStories> {
    return apiPost<MovedStories>(`/categories/${categoryId}/move-stories`, {
        selection,
        target_id: targetId,
        characters,
    });
}
