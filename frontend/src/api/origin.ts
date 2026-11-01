export const API_PREFIX = "/api/v1";

export function apiUrl(path: string): string {
    return `${API_PREFIX}${path}`;
}
