import type {
    CategoryKind,
    NewFandom,
    ReviewStatus,
    SearchResult,
    UserResponse,
    WorkCharacter,
    WorkCharacterChoice,
    WorkSummary,
} from "../types/api";

export type WorkKind = "fan" | "original" | "none";

export type PickedCategory = {
    id: string;
    name: string;
    kind: CategoryKind;
    mediaType: string | null;
    owner: string | null;
    isNew: boolean;
    differentWork?: boolean;
};

export type PickedCharacter = {
    id: string;
    name: string;
    isOriginal: boolean;
    categoryId: string;
    pairing: number | null;
    isNew: boolean;
};

export type ListedTitleRef = {
    kind: string;
    externalId: string;
};

export type PickedInspiration = {
    id: string;
    title: string;
    author: string;
};

export type CategoryLike = {
    id: string;
    name: string;
    kind: CategoryKind;
    media_type: string | null;
    status: ReviewStatus;
    owner?: Pick<UserResponse, "id" | "username">;
};

export const PAIRING_GROUPS: readonly number[] = [1, 2];

export const NEW_UNIVERSE_ID = "new-universe";

const NEW_FANDOM_PREFIX = "new-fandom:";

const NEW_CHARACTER_PREFIX = "new-character:";

export function isNewFandom(category: PickedCategory): boolean {
    return category.id.startsWith(NEW_FANDOM_PREFIX);
}

export function isNewCharacter(character: PickedCharacter): boolean {
    return character.id.startsWith(NEW_CHARACTER_PREFIX);
}

export function newFandom(name: string, mediaType: string, differentWork: boolean): PickedCategory {
    return {
        id: `${NEW_FANDOM_PREFIX}${mediaType}:${name.toLocaleLowerCase()}`,
        name,
        kind: "media",
        mediaType,
        owner: null,
        isNew: true,
        differentWork,
    };
}

export function toNewFandoms(fandoms: readonly PickedCategory[]): NewFandom[] {
    return fandoms.map(fandom => ({
        name: fandom.name,
        media_type: fandom.mediaType ?? "",
        different_work: fandom.differentWork === true,
    }));
}

export function newCharacter(name: string, categoryId: string, isOriginal: boolean): PickedCharacter {
    return {
        id: `${NEW_CHARACTER_PREFIX}${categoryId}:${name.toLocaleLowerCase()}`,
        name,
        isOriginal,
        categoryId,
        pairing: null,
        isNew: !isOriginal,
    };
}

export type CarriedCharacters = {
    characters: PickedCharacter[];
    carried: string[];
};

export function carryCharacters(
    characters: readonly PickedCharacter[],
    homes: readonly PickedCategory[],
): CarriedCharacters {
    const ids = new Set(homes.map(home => home.id));
    const home = homes.at(0);
    const kept: PickedCharacter[] = [];
    const carried: string[] = [];

    for (const character of characters) {
        if (character.categoryId === "" || ids.has(character.categoryId) || home === undefined) {
            kept.push(character);
            continue;
        }

        const moved = { ...newCharacter(character.name, home.id, character.isOriginal), pairing: character.pairing };
        if (!kept.some(other => other.id === moved.id)) {
            kept.push(moved);
            carried.push(character.name);
        }
    }

    return { characters: kept, carried };
}

export function pickSearchResult(result: SearchResult): PickedCategory {
    return {
        id: result.id,
        name: result.title,
        kind: result.type === "universe" ? "universe" : "media",
        mediaType: result.type === "fandom" ? result.parent_id : null,
        owner: result.type === "universe" ? result.author.username : null,
        isNew: false,
    };
}

export function listedTitleOf(result: SearchResult): ListedTitleRef | null {
    if (result.type !== "title") {
        return null;
    }

    const separator = result.id.indexOf(":");
    if (separator <= 0) {
        return null;
    }

    return { kind: result.id.slice(0, separator), externalId: result.id.slice(separator + 1) };
}

export function pickCategory(category: CategoryLike): PickedCategory {
    return {
        id: category.id,
        name: category.name,
        kind: category.kind,
        mediaType: category.media_type,
        owner: category.owner?.username ?? null,
        isNew: category.status === "unreviewed",
    };
}

export function workKindFor(category: CategoryLike | null, currentUserId: string | null): WorkKind {
    return category?.kind === "universe" && currentUserId !== null && category.owner?.id === currentUserId
        ? "original"
        : "fan";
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
        category_id: character.categoryId === "" ? null : character.categoryId,
        pairing_group: character.pairing,
    }));
}

export function toCharacterChoices(
    characters: readonly PickedCharacter[],
    newFandoms: readonly PickedCategory[],
): WorkCharacterChoice[] {
    const newFandomIds = newFandoms.map(fandom => fandom.id);

    return characters.map(character => {
        const pairingGroup = character.pairing === null ? null : character.pairing - 1;
        if (!isNewCharacter(character)) {
            return { id: character.id, pairing_group: pairingGroup };
        }

        const fandom = newFandomIds.indexOf(character.categoryId);

        return {
            pairing_group: pairingGroup,
            new: {
                name: character.name,
                is_original: character.isOriginal,
                category_id: fandom !== -1 || character.categoryId === "" ? null : character.categoryId,
                new_fandom: fandom === -1 ? null : fandom,
            },
        };
    });
}

export function pickedFromWork(work: WorkSummary): PickedCharacter[] {
    return work.characters.map(character => ({
        id: character.id,
        name: character.name,
        isOriginal: character.is_original,
        categoryId: character.category_id ?? "",
        pairing: character.pairing_group === null ? null : character.pairing_group + 1,
        isNew: false,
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
