import type { ImportResult } from "../../types/api";
import { apiPostFormData } from "../client";

export type ImportUpload = {
    file: File;
    categoryIds: readonly string[];
    newUniverse: { name: string } | null;
    noFandom: boolean;
};

export function importStories({ file, categoryIds, newUniverse, noFandom }: ImportUpload): Promise<ImportResult> {
    const form = new FormData();
    form.append("file", file);
    form.append("category_ids", categoryIds.join(","));
    if (newUniverse !== null) {
        form.append("new_universe", JSON.stringify(newUniverse));
    }
    if (noFandom) {
        form.append("no_fandom", "true");
    }

    return apiPostFormData<ImportResult>("/imports", form);
}
