export type WranglingSimilar = {
    id: string;
    name: string;
    media_type?: string;
};

export type WranglingCategory = {
    id: string;
    name: string;
    media_type: string;
    status: "unreviewed" | "reviewed";
    created_by: string;
    created_at: string;
    story_count: number;
    similar: WranglingSimilar[];
};

export type WranglingCategoryList = {
    categories: WranglingCategory[];
    total: number;
    limit: number;
    offset: number;
};

export type WranglingCharacter = {
    id: string;
    name: string;
    category_id: string;
    category_name: string;
    created_by: string;
    created_at: string;
    story_count: number;
    similar: WranglingSimilar[];
};

export type WranglingCharacterList = {
    characters: WranglingCharacter[];
    total: number;
    limit: number;
    offset: number;
};
