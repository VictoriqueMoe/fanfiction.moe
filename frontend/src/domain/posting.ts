import type { Category, CategoryKind, WorkCharacter } from "../types/api";

export type WorkKind = "fan" | "original";

export type PickedCategory = {
    id: string;
    name: string;
    kind: CategoryKind;
    mediaType: string | null;
    owner: string | null;
    isNew: boolean;
};

export type PickedCharacter = {
    id: string;
    name: string;
    isOriginal: boolean;
    categoryId: string;
    pairing: number | null;
    isNew: boolean;
};

export const PAIRING_GROUPS: readonly number[] = [1, 2];

export function pickCategory(category: Category): PickedCategory {
    return {
        id: category.id,
        name: category.name,
        kind: category.kind,
        mediaType: category.media_type,
        owner: category.owner,
        isNew: category.status === "unreviewed",
    };
}

export function workKindFor(category: Category | null, currentUser: string): WorkKind {
    return category?.kind === "universe" && category.owner === currentUser ? "original" : "fan";
}

export function pairingProblems(characters: readonly PickedCharacter[]): string[] {
    return PAIRING_GROUPS.filter(group => characters.filter(character => character.pairing === group).length === 1).map(
        group => `Pairing ${group} needs a second character.`,
    );
}

export function toWorkCharacters(characters: readonly PickedCharacter[]): WorkCharacter[] {
    return characters.map(character => ({
        id: character.id,
        name: character.name,
        is_original: character.isOriginal,
        pairing_group: character.pairing,
    }));
}

export function parseTags(raw: string): string[] {
    const seen = new Set<string>();
    const tags: string[] = [];

    for (const part of raw.split(",")) {
        const tag = part.trim().replaceAll(/\s+/g, " ");
        const key = tag.toLocaleLowerCase("en-GB");

        if (tag !== "" && !seen.has(key)) {
            seen.add(key);
            tags.push(tag);
        }
    }

    return tags;
}
