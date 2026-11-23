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

export type WranglingStory = {
    id: string;
    title: string;
    status: string;
    created_at: string;
    author_username: string;
    author_display_name: string;
    characters: string[];
};

export type WranglingStoryList = {
    stories: WranglingStory[];
    total: number;
    limit: number;
    offset: number;
};

export type StorySelection = {
    fanfic_ids: string[];
    everything: boolean;
    author: string;
    search: string;
};

export type StoryCharacter = {
    id: string;
    name: string;
    status: "unreviewed" | "reviewed";
    official: boolean;
    story_count: number;
    likely: string[];
};

export type StoryCharacterList = {
    stories: number;
    characters: StoryCharacter[];
};

export type MovedStories = {
    moved: number;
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
