import type {
    BookmarkInput,
    BookmarkList,
    CharacterPairingList,
    CreatedId,
    PageQuery,
    PairingKind,
    Series,
    SeriesInput,
    SeriesList,
    SubscriptionKind,
    SubscriptionList,
    SubscriptionState,
} from "../../types/api";
import { apiDelete, apiFetch, apiPost, apiPostFormData, apiPut, buildQueryString } from "../client";

export type ShelfTarget = {
    kind: SubscriptionKind;
    id: string;
};

export type PairingTarget = {
    characterIds: readonly [string, string];
    kind: PairingKind;
};

export type BookmarkSave = {
    workId: string;
    input: BookmarkInput;
};

export type SeriesUpdate = {
    id: string;
    input: SeriesInput;
};

export type SeriesStory = {
    seriesId: string;
    workId: string;
};

export type SeriesOrder = {
    seriesId: string;
    workIds: string[];
};

export type SeriesCover = {
    seriesId: string;
    file: File;
};

export function giveKudos(workId: string): Promise<void> {
    return apiPost<void>(`/fanfics/${workId}/kudos`, {});
}

export function takeBackKudos(workId: string): Promise<void> {
    return apiDelete<void>(`/fanfics/${workId}/kudos`);
}

export function saveBookmark({ workId, input }: BookmarkSave): Promise<void> {
    return apiPut<void>(`/fanfics/${workId}/bookmark`, input);
}

export function removeBookmark(workId: string): Promise<void> {
    return apiDelete<void>(`/fanfics/${workId}/bookmark`);
}

export function listBookmarks(username: string, query: PageQuery): Promise<BookmarkList> {
    return apiFetch<BookmarkList>(`/users/${encodeURIComponent(username)}/bookmarks${buildQueryString(query)}`);
}

export function subscribe(target: ShelfTarget): Promise<void> {
    return apiPut<void>(`/subscriptions/${target.kind}/${target.id}`, {});
}

export function unsubscribe(target: ShelfTarget): Promise<void> {
    return apiDelete<void>(`/subscriptions/${target.kind}/${target.id}`);
}

export function subscriptionState(target: ShelfTarget): Promise<SubscriptionState> {
    return apiFetch<SubscriptionState>(`/subscriptions/${target.kind}/${target.id}`);
}

export function listSubscriptions(kind: SubscriptionKind, query: PageQuery): Promise<SubscriptionList> {
    return apiFetch<SubscriptionList>(`/subscriptions${buildQueryString({ kind, ...query })}`);
}

export function followPairing(pairing: PairingTarget): Promise<void> {
    return apiPut<void>(`/pairings/${pairing.characterIds[0]}/${pairing.characterIds[1]}/subscription`, {
        kind: pairing.kind,
    });
}

export function listCharacterPairings(characterId: string, query: PageQuery): Promise<CharacterPairingList> {
    return apiFetch<CharacterPairingList>(`/characters/${characterId}/pairings${buildQueryString(query)}`);
}

export function createSeries(input: SeriesInput): Promise<CreatedId> {
    return apiPost<CreatedId>("/series", input);
}

export function getSeries(id: string): Promise<Series> {
    return apiFetch<Series>(`/series/${id}`);
}

export function updateSeries({ id, input }: SeriesUpdate): Promise<void> {
    return apiPut<void>(`/series/${id}`, input);
}

export function deleteSeries(id: string): Promise<void> {
    return apiDelete<void>(`/series/${id}`);
}

export function uploadSeriesCover({ seriesId, file }: SeriesCover): Promise<{ image_url: string }> {
    const form = new FormData();
    form.append("image", file);

    return apiPostFormData<{ image_url: string }>(`/series/${seriesId}/cover`, form);
}

export function removeSeriesCover(seriesId: string): Promise<void> {
    return apiDelete<void>(`/series/${seriesId}/cover`);
}

export function listUserSeries(username: string, query: PageQuery): Promise<SeriesList> {
    return apiFetch<SeriesList>(`/users/${encodeURIComponent(username)}/series${buildQueryString(query)}`);
}

export function addSeriesStory({ seriesId, workId }: SeriesStory): Promise<void> {
    return apiPost<void>(`/series/${seriesId}/stories`, { fanfic_id: workId });
}

export function removeSeriesStory({ seriesId, workId }: SeriesStory): Promise<void> {
    return apiDelete<void>(`/series/${seriesId}/stories/${workId}`);
}

export function reorderSeries({ seriesId, workIds }: SeriesOrder): Promise<void> {
    return apiPut<void>(`/series/${seriesId}/order`, { fanfic_ids: workIds });
}
