import type { SearchEntityType, SearchResult } from "../types/api";
import { ANONYMOUS_WRITER } from "./works";

export const SEARCH_GROUP_LABELS: Readonly<Record<SearchEntityType, string>> = {
    fanfic: "Stories",
    fandom: "Fandoms",
    universe: "Universes",
    character: "Characters",
    user: "Members",
    title: "Titles",
    announcement: "Announcements",
};

export function groupedByType(results: readonly SearchResult[], order: readonly SearchEntityType[]): SearchResult[] {
    return results.toSorted((a, b) => order.indexOf(a.type) - order.indexOf(b.type));
}

export function resultWriter(result: SearchResult): string {
    return result.author.display_name || result.author.username || ANONYMOUS_WRITER;
}

export function searchResultHint(result: SearchResult): string {
    const author = resultWriter(result);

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

    if (result.type === "user") {
        return `Member, @${result.author.username}`;
    }

    return result.parent_title === null ? "Fandom" : `Fandom, ${result.parent_title}`;
}
