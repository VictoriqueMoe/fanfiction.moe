import type { ImportResult } from "../../types/api";
import { apiPostFormData } from "../client";

export type ImportUpload = {
    file: File;
    categoryIds: readonly string[];
};

export function importStories({ file, categoryIds }: ImportUpload): Promise<ImportResult> {
    const form = new FormData();
    form.append("file", file);
    form.append("category_ids", categoryIds.join(","));

    return apiPostFormData<ImportResult>("/imports", form);
}
