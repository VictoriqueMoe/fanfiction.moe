import type { UserResponse as UserSummary } from "./user";
import type { PairingKind, WorkSummary } from "./works";

export type Bookmark = {
    notes: string;
    is_private: boolean;
    is_rec: boolean;
    created_at: string;
    updated_at: string;
};

export type BookmarkInput = {
    notes: string;
    is_private: boolean;
    is_rec: boolean;
};

export type BookmarkItem = {
    fanfic: WorkSummary;
    bookmark: Bookmark;
};

export type BookmarkList = {
    bookmarks: BookmarkItem[];
    total: number;
    hidden_count: number;
    limit: number;
    offset: number;
};

export type SubscriptionKind = "fanfic" | "user" | "series" | "fandom" | "universe" | "character" | "pairing";

export type Subscription = {
    kind: SubscriptionKind;
    id: string;
    title: string;
    username?: string;
    created_at: string;
};

export type SubscriptionList = {
    subscriptions: Subscription[];
    counts: Partial<Record<SubscriptionKind, number>>;
    total: number;
    hidden_count: number;
    limit: number;
    offset: number;
};

export type SubscriptionState = {
    subscribed: boolean;
};

export type CharacterPairing = {
    partner_id: string;
    partner_name: string;
    kind: PairingKind;
    story_count: number;
    hidden_count: number;
    pairing_id?: string;
    following: boolean;
};

export type CharacterPairingList = {
    pairings: CharacterPairing[];
    total: number;
    limit: number;
    offset: number;
};

export type FanficSeries = {
    id: string;
    title: string;
    position: number;
    part_count: number;
};

export type SeriesInput = {
    title: string;
    summary: string;
    cover_caption: string;
    is_complete: boolean;
};

export type Series = {
    id: string;
    author: UserSummary;
    title: string;
    summary: string;
    cover_image_url?: string;
    cover_caption?: string;
    is_complete: boolean;
    story_count: number;
    hidden_count: number;
    stories?: WorkSummary[];
    created_at: string;
    updated_at: string;
};

export type SeriesList = {
    series: Series[];
    total: number;
    limit: number;
    offset: number;
};
