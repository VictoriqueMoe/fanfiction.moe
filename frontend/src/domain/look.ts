import type { Look } from "../types/app";

export const LOOKS: readonly Look[] = ["library", "bookshelf"];

export const DEFAULT_LOOK: Look = "library";

export const LOOK_LABELS: Readonly<Record<Look, string>> = {
    library: "Library",
    bookshelf: "Bookshelf",
};

export type LookCopy = {
    home: string;
    browse: string;
    searchLabel: string;
    searchPlaceholder: string;
    searchButton: string;
    advancedSearch: string;
    inbox: string;
    post: string;
    continueReading: string;
    recentlyUpdated: string;
};

export const LOOK_COPY: Readonly<Record<Look, LookCopy>> = {
    library: {
        home: "Library",
        browse: "Card catalogue",
        searchLabel: "Look something up",
        searchPlaceholder: "Look up a story, fandom or character…",
        searchButton: "Look up",
        advancedSearch: "Advanced search",
        inbox: "Notes",
        post: "Post a story",
        continueReading: "Borrower's card",
        recentlyUpdated: "Just returned to the shelves",
    },
    bookshelf: {
        home: "Home",
        browse: "Shelves",
        searchLabel: "Search",
        searchPlaceholder: "Search the shelves: stories, fandoms, characters, tags",
        searchButton: "Search",
        advancedSearch: "Advanced search",
        inbox: "Inbox",
        post: "Post a story",
        continueReading: "Continue reading",
        recentlyUpdated: "Newly updated",
    },
};

export function isLook(value: string): value is Look {
    return LOOKS.some(look => look === value);
}
