export type Named = {
    name: string;
    aliases: readonly string[];
};

export const SIMILARITY_THRESHOLD = 0.3;

function fold(value: string): string {
    return value
        .normalize("NFKC")
        .toLocaleLowerCase("en-GB")
        .replaceAll(/[^\p{L}\p{N}]+/gu, "");
}

function trigrams(folded: string): Set<string> {
    const padded = `  ${folded} `;
    const grams = new Set<string>();

    for (let index = 0; index <= padded.length - 3; index += 1) {
        grams.add(padded.slice(index, index + 3));
    }

    return grams;
}

export function similarity(a: string, b: string): number {
    const left = trigrams(fold(a));
    const right = trigrams(fold(b));
    const shared = [...left].filter(gram => right.has(gram)).length;
    const total = new Set([...left, ...right]).size;

    return total === 0 ? 0 : shared / total;
}

function words(name: string): string[] {
    return name
        .split(/[^\p{L}\p{N}]+/u)
        .map(fold)
        .filter(word => word !== "");
}

function rank(query: string, candidate: Named): number {
    const names = [candidate.name, ...candidate.aliases];
    const folded = names.map(fold);

    if (folded.includes(query)) {
        return 0;
    }

    if (folded.some(name => name.startsWith(query))) {
        return 1;
    }

    if (names.some(name => words(name).some(word => word.startsWith(query)))) {
        return 2;
    }

    if (names.some(name => similarity(query, name) >= SIMILARITY_THRESHOLD)) {
        return 3;
    }

    return -1;
}

export function matchByName<T extends Named>(query: string, candidates: readonly T[], limit = 8): T[] {
    const folded = fold(query);

    if (folded === "") {
        return [];
    }

    return candidates
        .map(candidate => ({ candidate, score: rank(folded, candidate) }))
        .filter(({ score }) => score >= 0)
        .sort((a, b) => a.score - b.score || a.candidate.name.localeCompare(b.candidate.name))
        .slice(0, limit)
        .map(({ candidate }) => candidate);
}

export function exactMatch<T extends Named>(query: string, candidates: readonly T[]): T | undefined {
    const folded = fold(query);

    return candidates.find(candidate => [candidate.name, ...candidate.aliases].some(name => fold(name) === folded));
}

export function firstLetter(name: string): string {
    const letter = name.normalize("NFKD").charAt(0).toLocaleUpperCase("en-GB");

    return /^[A-Z]$/.test(letter) ? letter : "#";
}
