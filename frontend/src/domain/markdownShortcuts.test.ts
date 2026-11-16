import { describe, expect, it } from "vitest";
import {
    insertBlock,
    prefixLines,
    replaceParagraphs,
    replaceSelection,
    wrapInline,
    wrapLink,
} from "./markdownShortcuts";

const HEADING_MARKS = /^#{1,6}\s+/;

describe("wrapInline", () => {
    it("wraps the chosen words and keeps them chosen", () => {
        // when
        const edit = wrapInline({ text: "a big day", start: 2, end: 5 }, "**", "bold words");

        // then
        expect(edit).toEqual({ text: "a **big** day", start: 4, end: 7 });
    });

    it("takes the markers off words that already have them", () => {
        // when
        const edit = wrapInline({ text: "a **big** day", start: 4, end: 7 }, "**", "bold words");

        // then
        expect(edit).toEqual({ text: "a big day", start: 2, end: 5 });
    });

    it("makes bold words bold and italic rather than turning them italic", () => {
        // when
        const edit = wrapInline({ text: "a **big** day", start: 4, end: 7 }, "*", "italic words");

        // then
        expect(edit.text).toBe("a ***big*** day");
    });

    it("takes italic off bold italic words and leaves them bold", () => {
        // when
        const edit = wrapInline({ text: "a ***big*** day", start: 5, end: 8 }, "*", "italic words");

        // then
        expect(edit.text).toBe("a **big** day");
    });

    it("puts example words in when nothing is chosen", () => {
        // when
        const edit = wrapInline({ text: "", start: 0, end: 0 }, "*", "italic words");

        // then
        expect(edit).toEqual({ text: "*italic words*", start: 1, end: 13 });
    });
});

describe("wrapLink", () => {
    it("links the chosen words and chooses the address to type over", () => {
        // when
        const edit = wrapLink({ text: "see here now", start: 4, end: 8 }, "link text");

        // then
        expect(edit.text).toBe("see [here](https://) now");
        expect(edit.text.slice(edit.start, edit.end)).toBe("https://");
    });
});

describe("prefixLines", () => {
    it("marks every chosen line", () => {
        // when
        const edit = prefixLines({ text: "one\ntwo\nthree", start: 1, end: 5 }, () => "- ");

        // then
        expect(edit).toEqual({ text: "- one\n- two\nthree", start: 0, end: 11 });
    });

    it("numbers the chosen lines in order", () => {
        // when
        const edit = prefixLines({ text: "one\ntwo", start: 0, end: 7 }, index => `${index + 1}. `);

        // then
        expect(edit.text).toBe("1. one\n2. two");
    });

    it("takes the mark off lines that all have it", () => {
        // when
        const edit = prefixLines({ text: "> one\n> two", start: 0, end: 11 }, () => "> ");

        // then
        expect(edit.text).toBe("one\ntwo");
    });

    it("swaps one heading size for another", () => {
        // when
        const edit = prefixLines({ text: "### Title", start: 5, end: 5 }, () => "## ", HEADING_MARKS);

        // then
        expect(edit.text).toBe("## Title");
    });
});

describe("replaceParagraphs", () => {
    it("hands over the whole paragraph the choice touches, every line of it", () => {
        // when
        const edit = replaceParagraphs({ text: "keep\n\nchange me\nand me\n\nkeep", start: 8, end: 8 }, text =>
            text.toUpperCase(),
        );

        // then
        expect(edit).toEqual({ text: "keep\n\nCHANGE ME\nAND ME\n\nkeep", start: 6, end: 22 });
    });
});

describe("replaceSelection", () => {
    it("hands over example words when nothing is chosen", () => {
        // when
        const edit = replaceSelection({ text: "ab", start: 1, end: 1 }, words => `[${words}]`, "words");

        // then
        expect(edit).toEqual({ text: "a[words]b", start: 1, end: 8 });
    });
});

describe("insertBlock", () => {
    it("puts the block on its own between blank lines", () => {
        // when
        const edit = insertBlock({ text: "before\nafter", start: 6, end: 6 }, "---");

        // then
        expect(edit).toEqual({ text: "before\n\n---\n\nafter", start: 11, end: 11 });
    });

    it("needs no blank lines in an empty chapter", () => {
        // when
        const edit = insertBlock({ text: "", start: 0, end: 0 }, "---");

        // then
        expect(edit).toEqual({ text: "---", start: 3, end: 3 });
    });
});
