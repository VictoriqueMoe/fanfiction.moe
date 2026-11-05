import type { WranglingCategoryList, WranglingCharacterList } from "../../types/api";
import { apiFetch, apiPost, apiPut, buildQueryString } from "../client";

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

export function listWranglingCategories(offset: number, limit: number): Promise<WranglingCategoryList> {
    return apiFetch<WranglingCategoryList>(`/wrangling/categories${buildQueryString({ offset, limit })}`);
}

export function listWranglingCharacters(offset: number, limit: number): Promise<WranglingCharacterList> {
    return apiFetch<WranglingCharacterList>(`/wrangling/characters${buildQueryString({ offset, limit })}`);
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
