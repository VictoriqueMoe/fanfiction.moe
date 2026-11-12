export type TextEdit = {
    text: string;
    start: number;
    end: number;
};

function lineBounds({ text, start, end }: TextEdit): { from: number; to: number } {
    const from = text.lastIndexOf("\n", start - 1) + 1;
    const next = text.indexOf("\n", end);

    return { from, to: next === -1 ? text.length : next };
}

function paragraphBounds({ text, start, end }: TextEdit): { from: number; to: number } {
    const previous = start === 0 ? -1 : text.lastIndexOf("\n\n", start - 1);
    const next = text.indexOf("\n\n", end);

    return { from: previous === -1 ? 0 : previous + 2, to: next === -1 ? text.length : next };
}

function runLength(text: string, character: string, fromEnd: boolean): number {
    let length = 0;
    while (length < text.length && text.at(fromEnd ? -1 - length : length) === character) {
        length++;
    }

    return length;
}

function isWrapped(before: string, after: string, marker: string): boolean {
    const run = Math.min(runLength(before, marker[0], true), runLength(after, marker[0], false));

    return marker.length === 1 ? run === 1 || run >= 3 : run >= marker.length;
}

export function wrapInline(edit: TextEdit, marker: string, fallback: string): TextEdit {
    const before = edit.text.slice(0, edit.start);
    const selected = edit.text.slice(edit.start, edit.end);
    const after = edit.text.slice(edit.end);

    if (isWrapped(before, after, marker)) {
        return {
            text: before.slice(0, -marker.length) + selected + after.slice(marker.length),
            start: edit.start - marker.length,
            end: edit.end - marker.length,
        };
    }

    const inner = selected === "" ? fallback : selected;
    const start = edit.start + marker.length;

    return { text: before + marker + inner + marker + after, start, end: start + inner.length };
}

export function wrapLink(edit: TextEdit, fallback: string): TextEdit {
    const selected = edit.text.slice(edit.start, edit.end);
    const label = selected === "" ? fallback : selected;
    const address = "https://";
    const link = `[${label}](${address})`;
    const start = edit.start + label.length + 3;

    return {
        text: edit.text.slice(0, edit.start) + link + edit.text.slice(edit.end),
        start,
        end: start + address.length,
    };
}

export function prefixLines(edit: TextEdit, prefix: (index: number) => string, replaces?: RegExp): TextEdit {
    const { from, to } = lineBounds(edit);
    const lines = edit.text.slice(from, to).split("\n");
    const already = lines.every((line, index) => line.startsWith(prefix(index)));
    const changed = lines
        .map((line, index) =>
            already ? line.slice(prefix(index).length) : prefix(index) + (replaces ? line.replace(replaces, "") : line),
        )
        .join("\n");

    return { text: edit.text.slice(0, from) + changed + edit.text.slice(to), start: from, end: from + changed.length };
}

export function replaceParagraphs(edit: TextEdit, change: (paragraphs: string) => string): TextEdit {
    const { from, to } = paragraphBounds(edit);
    const changed = change(edit.text.slice(from, to));

    return { text: edit.text.slice(0, from) + changed + edit.text.slice(to), start: from, end: from + changed.length };
}

export function replaceSelection(edit: TextEdit, change: (selected: string) => string, fallback: string): TextEdit {
    const selected = edit.text.slice(edit.start, edit.end);
    const changed = change(selected === "" ? fallback : selected);

    return {
        text: edit.text.slice(0, edit.start) + changed + edit.text.slice(edit.end),
        start: edit.start,
        end: edit.start + changed.length,
    };
}

export function insertBlock(edit: TextEdit, block: string): TextEdit {
    const before = edit.text.slice(0, edit.start).trimEnd();
    const after = edit.text.slice(edit.end).trimStart();
    const head = before === "" ? "" : `${before}\n\n`;
    const tail = after === "" ? "" : `\n\n${after}`;
    const caret = head.length + block.length;

    return { text: head + block + tail, start: caret, end: caret };
}
