let shownLanguages = "";

export function readerLanguages(): string {
    return shownLanguages;
}

export function setReaderLanguages(codes: readonly string[]): void {
    shownLanguages = codes.join(",");
}
