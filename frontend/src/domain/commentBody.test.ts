import { describe, expect, it } from "vitest";
import { bodySegments, insertMention, isGifUrl, mentionQuery, previewLinks } from "./commentBody";

describe("bodySegments", () => {
    it("splits text, links, GIFs and mentions in order", () => {
        // when
        const got = bodySegments(
            "Loved it @lanternlight! See https://example.com/review. https://media2.giphy.com/media/abc123/giphy.gif",
        );

        // then
        expect(got).toEqual([
            { kind: "text", text: "Loved it " },
            { kind: "mention", username: "lanternlight" },
            { kind: "text", text: "! See " },
            { kind: "link", url: "https://example.com/review" },
            { kind: "text", text: ". " },
            { kind: "gif", url: "https://media2.giphy.com/media/abc123/giphy.gif" },
        ]);
    });

    it("does not read an email address as a mention", () => {
        // when
        const got = bodySegments("write to me@example.com");

        // then
        expect(got).toEqual([{ kind: "text", text: "write to me@example.com" }]);
    });

    it("keeps a closing bracket out of the link", () => {
        // when
        const got = bodySegments("(see https://example.com/a)");

        // then
        expect(got).toEqual([
            { kind: "text", text: "(see " },
            { kind: "link", url: "https://example.com/a" },
            { kind: "text", text: ")" },
        ]);
    });
});

describe("isGifUrl", () => {
    it("accepts Giphy media and i.giphy.com addresses only", () => {
        // when
        const got = [
            isGifUrl("https://media.giphy.com/media/abc/giphy.gif"),
            isGifUrl("https://i.giphy.com/abc.gif"),
            isGifUrl("https://giphy.com/gifs/cat-abc"),
            isGifUrl("https://media.giphy.com.evil.test/media/abc.gif"),
            isGifUrl("not a url"),
        ];

        // then
        expect(got).toEqual([true, true, false, false, false]);
    });
});

describe("previewLinks", () => {
    it("lists each plain link once, up to three", () => {
        // given
        const segments = bodySegments(
            "https://a.test https://a.test https://b.test https://c.test https://d.test https://i.giphy.com/x.gif",
        );

        // when
        const got = previewLinks(segments);

        // then
        expect(got).toEqual(["https://a.test", "https://b.test", "https://c.test"]);
    });
});

describe("mentions while typing", () => {
    it("finds the name being typed before the caret", () => {
        // when
        const got = [mentionQuery("hi @lan", 7), mentionQuery("hi @l", 5), mentionQuery("mail@lan", 8)];

        // then
        expect(got).toEqual(["lan", null, null]);
    });

    it("replaces the typed name with the chosen one and moves the caret after it", () => {
        // when
        const got = insertMention("hi @lan and more", 7, "lanternlight");

        // then
        expect(got).toEqual({ text: "hi @lanternlight  and more", caret: 17 });
    });
});
