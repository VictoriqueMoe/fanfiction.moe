import { reportPlatformError } from "./errorReporter";

const SITE_FONTS = [
    '400 1em "Short Stack"',
    '400 1em "Darumadrop One"',
    '400 1em "Yomogi"',
    '400 1em "Literata Variable"',
    'italic 400 1em "Literata Variable"',
];

export function loadSiteFonts(fonts: FontFaceSet = document.fonts): void {
    Promise.all(SITE_FONTS.map(font => fonts.load(font))).catch((error: unknown) => {
        reportPlatformError(error, "fonts");
    });
}
