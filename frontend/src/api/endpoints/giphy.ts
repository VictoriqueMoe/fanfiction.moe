import type { GifFavourite, GifFavouriteList, GifList, LinkPreview } from "../../types/api";
import { apiDelete, apiFetch, apiPost, buildQueryString } from "../client";

export const GIF_PAGE_SIZE = 24;

export function searchGifs(query: string, offset: number): Promise<GifList> {
    return apiFetch<GifList>(`/giphy/search${buildQueryString({ q: query, offset, limit: GIF_PAGE_SIZE })}`);
}

export function trendingGifs(offset: number): Promise<GifList> {
    return apiFetch<GifList>(`/giphy/trending${buildQueryString({ offset, limit: GIF_PAGE_SIZE })}`);
}

export function listGifFavourites(): Promise<GifFavouriteList> {
    return apiFetch<GifFavouriteList>("/giphy/favourites");
}

export function addGifFavourite(favourite: GifFavourite): Promise<void> {
    return apiPost<void>("/giphy/favourites", favourite);
}

export function removeGifFavourite(giphyId: string): Promise<void> {
    return apiDelete<void>(`/giphy/favourites/${encodeURIComponent(giphyId)}`);
}

export function getLinkPreview(url: string): Promise<LinkPreview> {
    return apiFetch<LinkPreview>(`/link-preview${buildQueryString({ url })}`);
}
