import type { ImportResult, NewFandom } from "../../types/api";
import { apiPostFormData, type UploadProgress } from "../client";

export type ImportUpload = {
    file: File;
    categoryIds: readonly string[];
    newFandoms: readonly NewFandom[];
    newUniverse: { name: string } | null;
    noFandom: boolean;
    onProgress: UploadProgress;
};

export function importStories({
    file,
    categoryIds,
    newFandoms,
    newUniverse,
    noFandom,
    onProgress,
}: ImportUpload): Promise<ImportResult> {
    const form = new FormData();
    form.append("file", file);
    form.append("category_ids", categoryIds.join(","));
    if (newFandoms.length > 0) {
        form.append("new_fandoms", JSON.stringify(newFandoms));
    }
    if (newUniverse !== null) {
        form.append("new_universe", JSON.stringify(newUniverse));
    }
    if (noFandom) {
        form.append("no_fandom", "true");
    }

    return apiPostFormData<ImportResult>("/imports", form, onProgress);
}
