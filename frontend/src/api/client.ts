import { readerLanguages } from "./readerLanguages";
import { isUserSessionHeld, markSessionLost } from "./sessionLost";
import { apiUrl } from "./origin";

const CLIENT_HEADERS: Readonly<Record<string, string>> = { "X-FFM-Client": "web" };

const ZERO_MEANS_UNSET_KEYS = new Set(["offset", "page"]);

const BODYLESS_STATUSES = new Set([204, 205, 304]);

export type UploadProgress = (sent: number, total: number) => void;

function isRecord(value: unknown): value is Record<string, unknown> {
    return value !== null && typeof value === "object" && !Array.isArray(value);
}

function readCode(body: unknown): string | null {
    if (!isRecord(body)) {
        return null;
    }

    return typeof body.code === "string" ? body.code : null;
}

export class ApiError extends Error {
    status: number;
    code: string | null;
    body: unknown;

    constructor(status: number, message: string, body: unknown) {
        super(message);
        this.name = "ApiError";
        this.status = status;
        this.code = readCode(body);
        this.body = body;
    }
}

async function readErrorBody(response: Response): Promise<unknown> {
    const text = await response.text();

    if (text === "") {
        return null;
    }

    try {
        const decoded: unknown = JSON.parse(text);

        return isRecord(decoded) ? decoded : text;
    } catch {
        return text;
    }
}

async function failIfNotOk(response: Response): Promise<void> {
    if (response.ok) {
        return;
    }

    if (response.status === 401 && isUserSessionHeld()) {
        markSessionLost();
    }

    const body = await readErrorBody(response);
    const message = isRecord(body) && typeof body.error === "string" ? body.error : `API error: ${response.status}`;

    throw new ApiError(response.status, message, body);
}

async function handleResponse<T>(response: Response): Promise<T> {
    await failIfNotOk(response);

    if (response.status === 204 || response.headers.get("content-length") === "0") {
        return undefined as T;
    }

    return (await response.json()) as T;
}

async function handleTextResponse(response: Response): Promise<string> {
    await failIfNotOk(response);

    return response.text();
}

function jsonInit(method: string, body: unknown): RequestInit {
    return {
        method,
        headers: { ...CLIENT_HEADERS, "Content-Type": "application/json" },
        body: JSON.stringify(body),
        credentials: "include",
    };
}

function readHeaders(): Record<string, string> {
    const languages = readerLanguages();

    return languages === "" ? { ...CLIENT_HEADERS } : { ...CLIENT_HEADERS, "X-FFM-Languages": languages };
}

export async function apiFetch<T>(path: string): Promise<T> {
    const response = await fetch(apiUrl(path), {
        credentials: "include",
        headers: readHeaders(),
    });

    return handleResponse<T>(response);
}

export async function apiFetchText(path: string): Promise<string> {
    const response = await fetch(apiUrl(path), {
        credentials: "include",
        headers: { ...CLIENT_HEADERS },
    });

    return handleTextResponse(response);
}

export async function apiPost<T, B = unknown>(path: string, body: B): Promise<T> {
    const response = await fetch(apiUrl(path), jsonInit("POST", body));

    return handleResponse<T>(response);
}

export async function apiPut<T, B = unknown>(path: string, body: B): Promise<T> {
    const response = await fetch(apiUrl(path), jsonInit("PUT", body));

    return handleResponse<T>(response);
}

export async function apiPatch<T, B = unknown>(path: string, body: B): Promise<T> {
    const response = await fetch(apiUrl(path), jsonInit("PATCH", body));

    return handleResponse<T>(response);
}

export async function apiDelete<T>(path: string): Promise<T> {
    const response = await fetch(apiUrl(path), {
        method: "DELETE",
        credentials: "include",
        headers: { ...CLIENT_HEADERS },
    });

    return handleResponse<T>(response);
}

export async function apiDeleteWithBody<T, B = unknown>(path: string, body: B): Promise<T> {
    const response = await fetch(apiUrl(path), jsonInit("DELETE", body));

    return handleResponse<T>(response);
}

function parseResponseHeaders(raw: string): Headers {
    const headers = new Headers();

    for (const line of raw.trim().split(/[\r\n]+/)) {
        const separator = line.indexOf(":");
        if (separator <= 0) {
            continue;
        }

        headers.append(line.slice(0, separator).trim(), line.slice(separator + 1).trim());
    }

    return headers;
}

function sendWithProgress(path: string, formData: FormData, onProgress: UploadProgress): Promise<Response> {
    return new Promise((resolve, reject) => {
        const xhr = new XMLHttpRequest();
        xhr.open("POST", apiUrl(path));
        xhr.withCredentials = true;

        for (const [name, value] of Object.entries(CLIENT_HEADERS)) {
            xhr.setRequestHeader(name, value);
        }

        xhr.upload.onprogress = event => {
            if (event.lengthComputable) {
                onProgress(event.loaded, event.total);
            }
        };
        xhr.onload = () => {
            const body = BODYLESS_STATUSES.has(xhr.status) ? null : xhr.responseText;

            resolve(
                new Response(body, { status: xhr.status, headers: parseResponseHeaders(xhr.getAllResponseHeaders()) }),
            );
        };
        xhr.onerror = () => {
            reject(new TypeError("Network request failed"));
        };

        xhr.send(formData);
    });
}

export async function apiPostFormData<T>(path: string, formData: FormData, onProgress?: UploadProgress): Promise<T> {
    if (onProgress !== undefined) {
        return handleResponse<T>(await sendWithProgress(path, formData, onProgress));
    }

    const response = await fetch(apiUrl(path), {
        method: "POST",
        body: formData,
        credentials: "include",
        headers: { ...CLIENT_HEADERS },
    });

    return handleResponse<T>(response);
}

export function buildQueryString(params: Record<string, string | number | undefined>): string {
    const search = new URLSearchParams();

    for (const [key, value] of Object.entries(params)) {
        if (value === undefined || value === "") {
            continue;
        }

        if (value === 0 && ZERO_MEANS_UNSET_KEYS.has(key)) {
            continue;
        }

        search.set(key, String(value));
    }

    const qs = search.toString();

    return qs ? `?${qs}` : "";
}
