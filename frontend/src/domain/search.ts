import type { SearchResult } from "../types/api";

export function searchResultHint(result: SearchResult): string {
    const author = result.author.display_name || result.author.username;

    if (result.type === "fanfic") {
        return `Story by ${author}`;
    }

    if (result.type === "universe") {
        return `Universe by ${author}`;
    }

    if (result.type === "character") {
        return result.parent_title === null ? "Character" : `Character in ${result.parent_title}`;
    }

    if (result.type === "announcement") {
        return "Announcement";
    }

    return result.parent_title === null ? "Fandom" : `Fandom, ${result.parent_title}`;
}
