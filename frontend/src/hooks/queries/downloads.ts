import { backupUrl, type DownloadFormat, storyDownloadUrl } from "../../api/endpoints/export";

export type DownloadLink = {
    format: DownloadFormat | "zip";
    label: string;
    href: string;
};

export function useStoryDownloads(storyId: string): DownloadLink[] {
    return [
        { format: "epub", label: "EPUB", href: storyDownloadUrl(storyId, "epub") },
        { format: "html", label: "HTML", href: storyDownloadUrl(storyId, "html") },
    ];
}

export function useBackupDownload(): DownloadLink {
    return { format: "zip", label: "Download my backup", href: backupUrl() };
}
