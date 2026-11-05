export type BodySegment =
    | { kind: "text"; text: string }
    | { kind: "link"; url: string }
    | { kind: "gif"; url: string }
    | { kind: "mention"; username: string };

const TOKEN = /https?:\/\/[^\s<>"]+|\B@[a-zA-Z0-9_]+(?:-[a-zA-Z0-9_]+)*/g;

const TRAILING_PUNCTUATION = /[.,;:!?)\]'"]+$/;

export const MAX_LINK_PREVIEWS = 3;

export function isGifUrl(url: string): boolean {
    let parsed: URL;
    try {
        parsed = new URL(url);
    } catch {
        return false;
    }

    const host = parsed.hostname.toLowerCase();

    if (host === "i.giphy.com") {
        return true;
    }

    return /^media\d*\.giphy\.com$/.test(host) && parsed.pathname.startsWith("/media/");
}

function pushText(segments: BodySegment[], text: string) {
    if (text === "") {
        return;
    }

    const last = segments.at(-1);
    if (last?.kind === "text") {
        segments[segments.length - 1] = { kind: "text", text: last.text + text };
        return;
    }

    segments.push({ kind: "text", text });
}

export function bodySegments(body: string): BodySegment[] {
    const segments: BodySegment[] = [];
    let cursor = 0;

    for (const match of body.matchAll(TOKEN)) {
        const start = match.index;
        pushText(segments, body.slice(cursor, start));

        const token = match[0];
        if (token.startsWith("@")) {
            segments.push({ kind: "mention", username: token.slice(1) });
            cursor = start + token.length;
            continue;
        }

        const url = token.replace(TRAILING_PUNCTUATION, "");
        segments.push(isGifUrl(url) ? { kind: "gif", url } : { kind: "link", url });
        cursor = start + url.length;
    }

    pushText(segments, body.slice(cursor));

    return segments;
}

export function previewLinks(segments: readonly BodySegment[]): string[] {
    const links = segments.flatMap(segment => (segment.kind === "link" ? [segment.url] : []));

    return [...new Set(links)].slice(0, MAX_LINK_PREVIEWS);
}

export function mentionQuery(text: string, caret: number): string | null {
    const before = text.slice(0, caret);
    const match = /(?:^|\s)@([a-zA-Z0-9_-]{2,})$/.exec(before);

    return match === null ? null : match[1];
}

export function insertMention(text: string, caret: number, username: string): { text: string; caret: number } {
    const query = mentionQuery(text, caret);
    if (query === null) {
        return { text, caret };
    }

    const start = caret - query.length - 1;
    const inserted = `@${username} `;

    return { text: text.slice(0, start) + inserted + text.slice(caret), caret: start + inserted.length };
}
