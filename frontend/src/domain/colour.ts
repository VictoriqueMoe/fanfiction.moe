const SHORT_HEX = /^#([0-9a-f])([0-9a-f])([0-9a-f])$/i;
const LONG_HEX = /^#[0-9a-f]{6}$/i;
const RGB = /^rgb\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})\s*\)$/i;

function hexPart(part: string): string | null {
    const value = Number(part);

    return value > 255 ? null : value.toString(16).padStart(2, "0");
}

export function pickerColour(colour: unknown): string | null {
    if (typeof colour !== "string") {
        return null;
    }

    if (LONG_HEX.test(colour)) {
        return colour.toLowerCase();
    }

    const short = SHORT_HEX.exec(colour);
    if (short !== null) {
        return `#${short[1]}${short[1]}${short[2]}${short[2]}${short[3]}${short[3]}`.toLowerCase();
    }

    const rgb = RGB.exec(colour);
    if (rgb === null) {
        return null;
    }

    const parts = [hexPart(rgb[1]), hexPart(rgb[2]), hexPart(rgb[3])];

    return parts.includes(null) ? null : `#${parts.join("")}`;
}
