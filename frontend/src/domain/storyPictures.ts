export const STORY_PICTURE_PREFIX = "/uploads/story-images/";
export const WAITING_PICTURE_ATTR = "data-picture-waiting";

export type WaitingPicture = {
    source: string;
    alt: string;
    occurrence: number;
};

export type PictureReplacement = {
    src: string;
    alt: string;
};

const PICTURE_NAME = /^[A-Za-z0-9_-]+\.[A-Za-z0-9]+$/;

export function escapeAttribute(value: string): string {
    return value.replaceAll("&", "&amp;").replaceAll('"', "&quot;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");
}

export function isStoryPicture(src: string): boolean {
    return src.startsWith(STORY_PICTURE_PREFIX) && PICTURE_NAME.test(src.slice(STORY_PICTURE_PREFIX.length));
}

export function webAddress(src: string): string {
    try {
        const parsed = new URL(src);

        return parsed.protocol === "http:" || parsed.protocol === "https:" ? src : "";
    } catch {
        return "";
    }
}

function markersIn(html: string): { doc: Document; markers: HTMLImageElement[] } {
    const doc = new DOMParser().parseFromString(html, "text/html");

    return { doc, markers: [...doc.body.querySelectorAll<HTMLImageElement>(`img[${WAITING_PICTURE_ATTR}]`)] };
}

export function waitingPictures(html: string): WaitingPicture[] {
    if (!html.includes(WAITING_PICTURE_ATTR)) {
        return [];
    }

    const seen = new Map<string, number>();

    return markersIn(html).markers.map(marker => {
        const source = marker.getAttribute(WAITING_PICTURE_ATTR) ?? "";
        const alt = marker.getAttribute("alt") ?? "";
        const key = `${source}\n${alt}`;
        const occurrence = seen.get(key) ?? 0;
        seen.set(key, occurrence + 1);

        return { source, alt, occurrence };
    });
}

export function storyPictureSources(html: string): string[] {
    const doc = new DOMParser().parseFromString(html, "text/html");
    const sources = [...doc.body.querySelectorAll("img")].map(img => img.getAttribute("src") ?? "");

    return [...new Set(sources.filter(isStoryPicture))];
}

export function markPicturesRemoved(html: string, removed: readonly string[]): string {
    const doc = new DOMParser().parseFromString(html, "text/html");
    for (const img of doc.body.querySelectorAll("img")) {
        if (removed.includes(img.getAttribute("src") ?? "")) {
            const marker = doc.createElement("img");
            marker.setAttribute(WAITING_PICTURE_ATTR, "");
            marker.setAttribute("alt", img.getAttribute("alt") ?? "");
            img.replaceWith(marker);
        }
    }

    return doc.body.innerHTML;
}

export function replaceWaitingPicture(html: string, picture: WaitingPicture, text: string | null): string {
    const { doc, markers } = markersIn(html);
    const matching = markers.filter(
        marker =>
            (marker.getAttribute(WAITING_PICTURE_ATTR) ?? "") === picture.source &&
            (marker.getAttribute("alt") ?? "") === picture.alt,
    );
    const target = matching.at(picture.occurrence);
    if (target === undefined) {
        return html;
    }

    if (text === null) {
        target.remove();
    } else {
        target.replaceWith(doc.createTextNode(text));
    }

    return doc.body.innerHTML;
}
