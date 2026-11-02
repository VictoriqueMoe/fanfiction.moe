export function firstLetter(name: string): string {
    const letter = name.normalize("NFKD").charAt(0).toLocaleUpperCase("en-GB");

    return /^[A-Z]$/.test(letter) ? letter : "#";
}
