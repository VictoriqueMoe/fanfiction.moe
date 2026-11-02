export type ReaderTypeface = "serif" | "sans" | "hand";

export type ReaderSize = "small" | "medium" | "large" | "huge";

export type ReaderMeasure = "narrow" | "medium" | "wide" | "full";

export type ReaderLeading = "compact" | "comfortable" | "airy";

export type ReaderLayout = "pages" | "scroll";

export type ReaderSettings = {
    typeface: ReaderTypeface;
    size: ReaderSize;
    measure: ReaderMeasure;
    leading: ReaderLeading;
    layout: ReaderLayout;
};

export const DEFAULT_READER_SETTINGS: ReaderSettings = {
    typeface: "serif",
    size: "medium",
    measure: "medium",
    leading: "comfortable",
    layout: "pages",
};

const TYPEFACES: readonly ReaderTypeface[] = ["serif", "sans", "hand"];
const SIZES: readonly ReaderSize[] = ["small", "medium", "large", "huge"];
const MEASURES: readonly ReaderMeasure[] = ["narrow", "medium", "wide", "full"];
const LEADINGS: readonly ReaderLeading[] = ["compact", "comfortable", "airy"];
const LAYOUTS: readonly ReaderLayout[] = ["pages", "scroll"];

function pick<T extends string>(allowed: readonly T[], value: unknown, fallback: T): T {
    return allowed.find(candidate => candidate === value) ?? fallback;
}

export function parseReaderSettings(raw: string | null): ReaderSettings {
    if (raw === null) {
        return DEFAULT_READER_SETTINGS;
    }

    let decoded: unknown;
    try {
        decoded = JSON.parse(raw);
    } catch {
        return DEFAULT_READER_SETTINGS;
    }

    if (decoded === null || typeof decoded !== "object") {
        return DEFAULT_READER_SETTINGS;
    }

    const record = decoded as Record<string, unknown>;

    return {
        typeface: pick(TYPEFACES, record.typeface, DEFAULT_READER_SETTINGS.typeface),
        size: pick(SIZES, record.size, DEFAULT_READER_SETTINGS.size),
        measure: pick(MEASURES, record.measure, DEFAULT_READER_SETTINGS.measure),
        leading: pick(LEADINGS, record.leading, DEFAULT_READER_SETTINGS.leading),
        layout: pick(LAYOUTS, record.layout, DEFAULT_READER_SETTINGS.layout),
    };
}
