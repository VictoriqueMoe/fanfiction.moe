import type {
    CharacterProfile,
    CharacterProfileInput,
    CharacterRelationshipInput,
    CreatedId,
    LorePage,
    LorePageInput,
    LorePageList,
    PageQuery,
    UniverseInput,
    UniverseList,
} from "../../types/api";
import { apiDelete, apiFetch, apiPost, apiPostFormData, apiPut, buildQueryString } from "../client";

export type UniverseUpdate = {
    id: string;
    input: UniverseInput;
};

export type LorePageCreate = {
    universeId: string;
    input: LorePageInput;
};

export type LorePageUpdate = {
    pageId: string;
    input: LorePageInput;
};

export type LoreOrder = {
    universeId: string;
    pageIds: string[];
};

export type CharacterProfileUpdate = {
    characterId: string;
    input: CharacterProfileInput;
};

export type CharacterImage = {
    characterId: string;
    file: File;
};

export type UniverseCover = {
    universeId: string;
    file: File;
};

export type CharacterRelationships = {
    characterId: string;
    relationships: CharacterRelationshipInput[];
};

export function listUniverses(query: PageQuery): Promise<UniverseList> {
    return apiFetch<UniverseList>(`/universes${buildQueryString(query)}`);
}

export function updateUniverse({ id, input }: UniverseUpdate): Promise<void> {
    return apiPut<void>(`/universes/${id}`, input);
}

export function deleteUniverse(id: string): Promise<void> {
    return apiDelete<void>(`/universes/${id}`);
}

export function listLore(universeId: string): Promise<LorePageList> {
    return apiFetch<LorePageList>(`/universes/${universeId}/lore`);
}

export function getLorePage(pageId: string): Promise<LorePage> {
    return apiFetch<LorePage>(`/lore/${pageId}`);
}

export function createLorePage({ universeId, input }: LorePageCreate): Promise<CreatedId> {
    return apiPost<CreatedId>(`/universes/${universeId}/lore`, input);
}

export function updateLorePage({ pageId, input }: LorePageUpdate): Promise<void> {
    return apiPut<void>(`/lore/${pageId}`, input);
}

export function deleteLorePage(pageId: string): Promise<void> {
    return apiDelete<void>(`/lore/${pageId}`);
}

export function reorderLore({ universeId, pageIds }: LoreOrder): Promise<void> {
    return apiPut<void>(`/universes/${universeId}/lore/order`, { page_ids: pageIds });
}

export function getCharacterProfile(characterId: string): Promise<CharacterProfile> {
    return apiFetch<CharacterProfile>(`/characters/${characterId}`);
}

export function updateCharacterProfile({ characterId, input }: CharacterProfileUpdate): Promise<void> {
    return apiPut<void>(`/characters/${characterId}`, input);
}

export function deleteCharacter(characterId: string): Promise<void> {
    return apiDelete<void>(`/characters/${characterId}`);
}

export function uploadUniverseCover({ universeId, file }: UniverseCover): Promise<{ image_url: string }> {
    const form = new FormData();
    form.append("image", file);

    return apiPostFormData<{ image_url: string }>(`/universes/${universeId}/cover`, form);
}

export function removeUniverseCover(universeId: string): Promise<void> {
    return apiDelete<void>(`/universes/${universeId}/cover`);
}

export function uploadCharacterImage({ characterId, file }: CharacterImage): Promise<{ image_url: string }> {
    const form = new FormData();
    form.append("image", file);

    return apiPostFormData<{ image_url: string }>(`/characters/${characterId}/image`, form);
}

export function setCharacterRelationships({ characterId, relationships }: CharacterRelationships): Promise<void> {
    return apiPut<void>(`/characters/${characterId}/relationships`, { relationships });
}

export function makeCharacterCanon(characterId: string): Promise<CreatedId> {
    return apiPost<CreatedId>(`/characters/${characterId}/canon`, {});
}
