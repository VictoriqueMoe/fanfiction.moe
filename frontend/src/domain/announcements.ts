import { marked } from "marked";
import type { Announcement } from "../types/api";
import { authorName } from "./works";

export function announcementHtml(markdown: string): string {
    return marked.parse(markdown, { async: false, gfm: true });
}

export function announcementHref(id: string): string {
    return `/announcements/${encodeURIComponent(id)}`;
}

export function announcedBy(announcement: Pick<Announcement, "author">): string {
    return announcement.author === null ? "A former member of staff" : authorName(announcement.author);
}

export function wasEdited(announcement: Pick<Announcement, "created_at" | "updated_at">): boolean {
    return new Date(announcement.updated_at).getTime() > new Date(announcement.created_at).getTime();
}

export function isUnseen(latest: Pick<Announcement, "id"> | null, seenId: string | null): boolean {
    return latest !== null && latest.id !== seenId;
}
