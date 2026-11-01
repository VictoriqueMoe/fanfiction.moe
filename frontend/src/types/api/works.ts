export type Rating = "general" | "teen" | "mature" | "explicit" | "not_rated";

export type ArchiveWarning =
    | "none_apply"
    | "choose_not_to_use"
    | "graphic_violence"
    | "major_character_death"
    | "non_con"
    | "underage";

export type WorkVisibility = "public" | "registered";

export type CategoryKind = "media" | "universe";

export type ReviewStatus = "reviewed" | "unreviewed";

export type MediaType = {
    slug: string;
    name: string;
    category_count: number;
    work_count: number;
};

export type CategoryRef = {
    id: string;
    name: string;
    kind: CategoryKind;
};

export type Category = CategoryRef & {
    media_type: string | null;
    owner: string | null;
    aliases: string[];
    work_count: number;
    status: ReviewStatus;
};

export type CharacterRef = {
    id: string;
    name: string;
    is_original: boolean;
};

export type Character = CharacterRef & {
    category_id: string;
    owner: string | null;
    aliases: string[];
    summary: string;
    backstory: string[];
};

export type WorkCharacter = CharacterRef & {
    pairing_group: number | null;
};

export type WorkRef = {
    id: string;
    title: string;
    author: string;
};

export type WorkSummary = {
    id: string;
    title: string;
    author: string;
    categories: CategoryRef[];
    characters: WorkCharacter[];
    genres: string[];
    tags: string[];
    rating: Rating;
    warnings: ArchiveWarning[];
    summary: string;
    language: string;
    words: number;
    chapters_published: number;
    chapters_expected: number | null;
    kudos: number;
    bookmarks: number;
    hits: number;
    comments: number;
    published_at: string;
    updated_at: string;
    visibility: WorkVisibility;
    inspired_by: WorkRef | null;
};

export type ChapterSummary = {
    number: number;
    title: string;
};

export type Chapter = ChapterSummary & {
    paragraphs: string[];
};

export type WorkComment = {
    id: string;
    author: string;
    chapter: number | null;
    posted_at: string;
    body: string;
};

export type WorkDetail = WorkSummary & {
    notes: string;
    allow_download: boolean;
    chapters: ChapterSummary[];
};

export type LorePage = {
    id: string;
    title: string;
    paragraphs: string[];
};

export type Universe = {
    id: string;
    category_id: string;
    name: string;
    owner: string;
    tagline: string;
    overview: string[];
    open_to_fan_works: boolean;
    lore: LorePage[];
};
