import type { UserResponse as UserSummary } from "./user";
import type { Character } from "./works";

export type UniverseSummary = {
    id: string;
    name: string;
    tagline: string;
    cover_image_url?: string;
    owner: UserSummary;
    story_count: number;
    hidden_count: number;
    character_count: number;
};

export type UniverseList = {
    universes: UniverseSummary[];
    total: number;
    limit: number;
    offset: number;
};

export type UniverseInput = {
    name: string;
    tagline: string;
    overview: string;
    cover_caption: string;
    is_open: boolean;
};

export type LorePageSummary = {
    id: string;
    title: string;
    position: number;
    updated_at: string;
};

export type LorePageList = {
    pages: LorePageSummary[];
};

export type LorePage = {
    id: string;
    universe_id: string;
    universe_name: string;
    owner_id: string;
    title: string;
    body: string;
    position: number;
    created_at: string;
    updated_at: string;
    previous?: LorePageSummary;
    next?: LorePageSummary;
};

export type LorePageInput = {
    title: string;
    body: string;
};

export type CharacterRelationship = {
    id: string;
    name: string;
    label: string;
    direction: "to" | "from";
};

export type CharacterProfile = Character & {
    backstory: string;
    image_credit?: string;
    image_source_url?: string;
    relationships: CharacterRelationship[];
    can_edit: boolean;
    can_delete: boolean;
    can_make_canon: boolean;
    details_loading: boolean;
};

export type CharacterProfileInput = {
    name: string;
    description: string;
    backstory: string;
    is_open: boolean;
};

export type CharacterRelationshipInput = {
    related_id: string;
    label: string;
};
