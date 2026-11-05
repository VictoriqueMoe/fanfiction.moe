import { API_PREFIX } from "../origin";

export type DownloadFormat = "epub" | "html";

export function storyDownloadUrl(storyId: string, format: DownloadFormat): string {
    return `${API_PREFIX}/fanfics/${encodeURIComponent(storyId)}/download?format=${format}`;
}

export function backupUrl(): string {
    return `${API_PREFIX}/me/backup`;
}
