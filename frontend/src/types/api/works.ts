import type { PageQuery, SortDirection } from "./paging";
import type { Bookmark, FanficSeries } from "./shelf";
import type { UserResponse as UserSummary } from "./user";

export type Rating = "general" | "teen" | "mature" | "explicit" | "not_rated";

export type ArchiveWarning =
    | "none_apply"
    | "choose_not_to_use"
    | "graphic_violence"
    | "major_character_death"
    | "non_con"
    | "underage";

export type WorkVisibility = "public" | "registered" | "unlisted";

export type WorkStatus = "draft" | "in_progress" | "complete";

export type CategoryKind = "media" | "universe";

export type ReviewStatus = "reviewed" | "unreviewed";

export type MediaType = {
    slug: string;
    name: string;
    category_count: number;
    story_count: number;
    hidden_count: number;
};

export type BrowseResponse = {
    media_types: MediaType[];
    universes: MediaType;
    no_fandom: MediaType;
};

export type CategoryRef = {
    id: string;
    name: string;
    kind: CategoryKind;
};

export type CategorySummary = {
    id: string;
    name: string;
    status: ReviewStatus;
    aliases: string[];
    story_count: number;
    hidden_count: number;
    follower_count: number;
};

export type MediaTypeCategories = {
    media_type: MediaType;
    categories: CategorySummary[];
    total: number;
    limit: number;
    offset: number;
};

export type CategorySort = "popular" | "followers" | "name" | "created";

export type MediaTypeCategoriesQuery = PageQuery & {
    letter: string;
    sort: CategorySort;
    direction: SortDirection;
};

export type AuthorSort = "profile" | "updated";

export type AuthorWorksQuery = PageQuery & {
    sort: AuthorSort;
    direction: SortDirection;
};

export type Category = CategoryRef & {
    media_type: string | null;
    universe_id?: string;
    owner?: UserSummary;
    aliases: string[];
    status: ReviewStatus;
    merged_into?: string;
    overview?: string;
    tagline?: string;
    cover_image_url?: string;
    cover_caption?: string;
    is_open: boolean;
    deleted: boolean;
    can_edit: boolean;
    external?: ExternalListState;
    already_existed?: boolean;
};

export type ExternalListState = "loading" | "ready";

export type PendingCharacters = {
    names: string[];
};

export type CharacterRef = {
    id: string;
    name: string;
    is_original: boolean;
};

export type Character = CharacterRef & {
    fan_made: boolean;
    category_id: string | null;
    owner?: UserSummary;
    aliases: string[];
    status: ReviewStatus;
    description?: string;
    image_url?: string;
    image_thumbnail_url?: string;
    is_open: boolean;
};

export type WorkCharacter = CharacterRef & {
    fan_made: boolean;
    category_id: string | null;
};

export type PairingKind = "romantic" | "platonic" | "other";

export type WorkPairing = {
    kind: PairingKind;
    side: boolean;
    character_ids: string[];
};

export type WorkSummary = {
    id: string;
    author?: UserSummary;
    anonymous: boolean;
    title: string;
    summary: string;
    rating: Rating;
    warnings: ArchiveWarning[];
    language: string;
    status: WorkStatus;
    is_oneshot: boolean;
    visibility: WorkVisibility;
    cover_image_url?: string;
    cover_thumbnail_url?: string;
    cover_caption?: string;
    categories: CategoryRef[];
    characters: WorkCharacter[];
    pairings: WorkPairing[];
    genres: string[];
    tags: string[];
    word_count: number;
    chapter_count: number;
    view_count: number;
    comment_count: number;
    kudos_count: number;
    bookmark_count: number;
    published_at?: string;
    created_at: string;
    updated_at: string;
    edited_at: string;
    viewer_reading?: ReadingState;
};

export type ReadingState = {
    chapter_number: number;
    read_through: number;
};

export type TagSuggestion = {
    tag: string;
    story_count: number;
    hidden_count: number;
};

export type ReadingShelf = "in-progress" | "finished";

export type ChapterSummary = {
    id: string;
    chapter_number: number;
    title: string;
    word_count: number;
    comment_count: number;
    waiting_pictures: number;
};

export type ChapterRef = {
    fanfic_id: string;
    chapter_number: number;
};

export type Chapter = Omit<ChapterSummary, "waiting_pictures"> & {
    body: string;
    notes_before: string;
    notes_after: string;
    has_prev: boolean;
    has_next: boolean;
    created_at: string;
    updated_at: string;
};

export type WorkDetail = WorkSummary & {
    notes: string;
    allow_download: boolean;
    allow_kudos: boolean;
    chapters: ChapterSummary[];
    reading_progress: number;
    read_through: number;
    viewer_blocked: boolean;
    viewer_kudos: boolean;
    viewer_bookmark?: Bookmark;
    viewer_subscribed: boolean;
    series: FanficSeries[];
    inspired_by: Inspiration[];
    can_edit: boolean;
    can_add_chapter: boolean;
};

export type Inspiration = {
    id: string;
    title: string;
    author?: UserSummary;
    anonymous: boolean;
};

export type InspirationList = {
    stories: Inspiration[];
    total: number;
    hidden_count: number;
    limit: number;
    offset: number;
};

export type WorkFacets = {
    language: Record<string, number>;
    rating: Record<string, number>;
    status: Record<string, number>;
    genre: Record<string, number>;
    category: Record<string, number>;
    category_names: Record<string, string>;
    length: Record<string, number>;
};

export type WorkList = {
    fanfics: WorkSummary[];
    total: number;
    total_capped?: boolean;
    hidden_count?: number;
    hidden_capped?: boolean;
    limit: number;
    offset: number;
    facets?: WorkFacets;
};

export type Language = {
    code: string;
    name: string;
};

export type NewWorkCharacter = {
    name: string;
    is_original: boolean;
    category_id: string | null;
    new_fandom: number | null;
};

export type WorkCharacterChoice = {
    id?: string;
    new?: NewWorkCharacter;
};

export type WorkPairingChoice = {
    kind: PairingKind;
    side: boolean;
    members: number[];
};

export type NewFandom = {
    name: string;
    media_type: string;
    different_work: boolean;
};

export type WorkInput = {
    title: string;
    summary: string;
    notes: string;
    rating: Rating;
    warnings: ArchiveWarning[];
    language: string;
    status: WorkStatus;
    is_oneshot: boolean;
    visibility: WorkVisibility;
    allow_download: boolean;
    anonymous: boolean;
    cover_caption: string;
    category_ids: string[];
    new_fandoms: NewFandom[];
    characters: WorkCharacterChoice[];
    pairings: WorkPairingChoice[];
    genres: string[];
    tags: string[];
    inspired_by_ids: string[];
};

export type CreateWorkInput = WorkInput & {
    body: string;
    chapter_title: string;
    chapter_notes_before: string;
    chapter_notes_after: string;
};

export type ChapterInput = {
    title: string;
    body: string;
    notes_before: string;
    notes_after: string;
};

export type UpdateChapterInput = ChapterInput & {
    show_as_update: boolean;
};

export type MediaItem = {
    id: number;
    media_url: string;
    filename?: string;
    sort_order: number;
    width?: number;
    height?: number;
    is_spoiler?: boolean;
};

export type WorkComment = {
    id: string;
    parent_id?: string;
    author?: UserSummary;
    body: string;
    media: MediaItem[];
    like_count: number;
    user_liked: boolean;
    is_author: boolean;
    replies?: WorkComment[];
    created_at: string;
    updated_at?: string;
};

export type CommentLikerList = {
    likers: UserSummary[];
    total: number;
    limit: number;
    offset: number;
};

export type CommentList = {
    comments: WorkComment[];
    total: number;
    limit: number;
    offset: number;
};

export type ReadingItem = {
    fanfic: WorkSummary;
    chapter_number: number;
    read_through: number;
    updated_at: string;
};

export type CreatedId = {
    id: string;
};
