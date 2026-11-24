import type {
    CategoryKind,
    NewFandom,
    PairingKind,
    ReviewStatus,
    SearchResult,
    UserResponse,
    WorkCharacter,
    WorkCharacterChoice,
    WorkPairing,
    WorkPairingChoice,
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
    fanMade: boolean;
    categoryId: string;
    isNew: boolean;
};

export type PickedPairing = {
    kind: PairingKind;
    side: boolean;
    members: string[];
    editing: boolean;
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

export type CoverChoice = { kind: "keep" } | { kind: "replace"; file: File } | { kind: "remove" };

export function coverErrorFrom(state: unknown): string | null {
    return typeof state === "object" && state !== null && "coverError" in state && typeof state.coverError === "string"
        ? state.coverError
        : null;
}

export async function applyCover(
    cover: CoverChoice,
    upload: (file: File) => Promise<unknown>,
    remove: () => Promise<unknown>,
): Promise<void> {
    if (cover.kind === "replace") {
        await upload(cover.file);
    }

    if (cover.kind === "remove") {
        await remove();
    }
}

export type CategoryLike = {
    id: string;
    name: string;
    kind: CategoryKind;
    media_type: string | null;
    status: ReviewStatus;
    owner?: Pick<UserResponse, "id" | "username">;
};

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
        fanMade: false,
        categoryId,
        isNew: !isOriginal,
    };
}

export type CarriedCharacters = {
    characters: PickedCharacter[];
    pairings: PickedPairing[];
    carried: string[];
};

export function carryCharacters(
    characters: readonly PickedCharacter[],
    pairings: readonly PickedPairing[],
    homes: readonly PickedCategory[],
): CarriedCharacters {
    const ids = new Set(homes.map(home => home.id));
    const home = homes.at(0);
    const kept: PickedCharacter[] = [];
    const carried: string[] = [];
    const renamed = new Map<string, string>();

    for (const character of characters) {
        if (character.categoryId === "" || ids.has(character.categoryId) || home === undefined) {
            kept.push(character);
            continue;
        }

        const moved = newCharacter(character.name, home.id, character.isOriginal);
        renamed.set(character.id, moved.id);
        if (!kept.some(other => other.id === moved.id)) {
            kept.push(moved);
            carried.push(character.name);
        }
    }

    const carriedPairings = pairings.map(pairing => ({
        ...pairing,
        members: [...new Set(pairing.members.map(member => renamed.get(member) ?? member))],
    }));

    return { characters: kept, pairings: carriedPairings, carried };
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

export function pairingProblems(pairings: readonly PickedPairing[]): string[] {
    const seen = new Map<string, number>();

    return pairings.flatMap((pairing, index) => {
        const number = index + 1;
        const problems: string[] = [];

        if (pairing.members.length < 2) {
            problems.push(`Relationship ${number} needs a second character.`);
        } else {
            const key = `${pairing.kind}:${pairing.members.toSorted().join(",")}`;
            const first = seen.get(key);
            if (first === undefined) {
                seen.set(key, number);
            } else {
                problems.push(`Relationship ${number} is the same as relationship ${first}.`);
            }
        }

        if (pairing.editing) {
            problems.push(`Click Done on relationship ${number} to keep it.`);
        }

        return problems;
    });
}

export function withoutCharacter(pairings: readonly PickedPairing[], id: string): PickedPairing[] {
    return pairings.map(pairing => ({ ...pairing, members: pairing.members.filter(member => member !== id) }));
}

export function toWorkCharacters(characters: readonly PickedCharacter[]): WorkCharacter[] {
    return characters.map(character => ({
        id: character.id,
        name: character.name,
        is_original: character.isOriginal,
        fan_made: character.fanMade,
        category_id: character.categoryId === "" ? null : character.categoryId,
    }));
}

export function toWorkPairings(pairings: readonly PickedPairing[]): WorkPairing[] {
    return pairings.map(pairing => ({ kind: pairing.kind, side: pairing.side, character_ids: pairing.members }));
}

export function toPairingChoices(
    pairings: readonly PickedPairing[],
    characters: readonly PickedCharacter[],
): WorkPairingChoice[] {
    const ids = characters.map(character => character.id);

    return pairings.map(pairing => ({
        kind: pairing.kind,
        side: pairing.side,
        members: pairing.members.map(member => ids.indexOf(member)).filter(index => index !== -1),
    }));
}

export function toCharacterChoices(
    characters: readonly PickedCharacter[],
    newFandoms: readonly PickedCategory[],
): WorkCharacterChoice[] {
    const newFandomIds = newFandoms.map(fandom => fandom.id);

    return characters.map(character => {
        if (!isNewCharacter(character)) {
            return { id: character.id };
        }

        const fandom = newFandomIds.indexOf(character.categoryId);

        return {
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
        fanMade: character.fan_made,
        categoryId: character.category_id ?? "",
        isNew: false,
    }));
}

export function pickedPairingsFromWork(work: WorkSummary): PickedPairing[] {
    return work.pairings.map(pairing => ({
        kind: pairing.kind,
        side: pairing.side,
        members: pairing.character_ids,
        editing: false,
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

export function withTags(current: readonly string[], raw: string): string[] {
    const seen = new Set(current.map(tag => tag.toLocaleLowerCase("en-GB")));

    return [...current, ...parseTags(raw).filter(tag => !seen.has(tag.toLocaleLowerCase("en-GB")))];
}
