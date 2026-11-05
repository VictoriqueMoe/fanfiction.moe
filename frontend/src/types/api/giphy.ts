export type GifImage = {
    url: string;
    width: string;
    height: string;
};

export type Gif = {
    id: string;
    title: string;
    url: string;
    images: Partial<Record<string, GifImage>>;
};

export type GifList = {
    data: Gif[] | null;
    pagination: {
        total_count: number;
        count: number;
        offset: number;
    };
};

export type GifFavourite = {
    giphy_id: string;
    url: string;
    title: string;
    preview_url: string;
    width: number;
    height: number;
};

export type GifFavouriteList = {
    data: GifFavourite[] | null;
    total: number;
};

export type LinkPreview = {
    url: string;
    type: "" | "link" | "youtube" | "image" | "video";
    title?: string;
    description?: string;
    image?: string;
    site_name?: string;
    video_id?: string;
};

export type BannedGif = {
    kind: "gif" | "user";
    value: string;
    reason: string;
    created_at: string;
    created_by?: string;
};

export type BannedGifList = {
    entries: BannedGif[] | null;
};

export type BannedGifCreate = {
    input: string;
    reason: string;
};
