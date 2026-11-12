export const PICTURE_TYPES = ["image/png", "image/jpeg", "image/gif", "image/webp"];

export function pastedPictures(files: Iterable<File>): File[] {
    return [...files].filter(file => file.size > 0 && PICTURE_TYPES.includes(file.type));
}
