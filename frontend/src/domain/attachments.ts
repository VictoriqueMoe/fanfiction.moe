export const PICTURE_TYPES = ["image/png", "image/jpeg", "image/gif", "image/webp"];

export function pastedPictures(files: Iterable<File>): File[] {
    return [...files].filter(file => file.size > 0 && PICTURE_TYPES.includes(file.type));
}

export function formatSize(bytes: number): string {
    if (bytes < 1024) {
        return `${bytes} B`;
    }

    if (bytes < 1024 * 1024) {
        return `${(bytes / 1024).toFixed(1)} KB`;
    }

    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

export function pictureTooLarge(file: File, maxImageSize: number): string | null {
    if (file.size <= maxImageSize) {
        return null;
    }

    return `${file.name} is too large (${formatSize(file.size)}). Pictures can be up to ${formatSize(maxImageSize)}.`;
}

export function fittingPictures(
    files: readonly File[],
    maxImageSize: number,
): { fitting: File[]; refusal: string | null } {
    const refusals = files.flatMap(file => {
        const problem = pictureTooLarge(file, maxImageSize);

        return problem === null ? [] : [problem];
    });

    return {
        fitting: files.filter(file => pictureTooLarge(file, maxImageSize) === null),
        refusal: refusals.length === 0 ? null : refusals.join(" "),
    };
}
