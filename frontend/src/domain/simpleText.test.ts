import { describe, expect, it } from "vitest";
import { safeLink, simpleTextLinks, simpleTextWords } from "./simpleText";

describe("simpleTextLinks", () => {
    it("previews every web address in order, whether written out or as a link", () => {
        // when
        const got = simpleTextLinks(
            '<p>See https://a.test/one and <a href="https://b.test">this</a>.</p><p><a href="https://c.test/">https://c.test/</a></p><p><a href="mailto:x@y.test">mail</a> https://a.test/one</p>',
        );

        // then
        expect(got).toEqual(["https://a.test/one", "https://b.test", "https://c.test/"]);
    });
});

describe("simpleTextWords", () => {
    it("reads the words out without joining paragraphs or splitting formatted words", () => {
        // when
        const got = simpleTextWords("<p>A <strong>lamp</strong>.</p><p>Second<br>line</p><script>x()</script>");

        // then
        expect(got).toBe("A lamp. Second line");
    });
});

describe("safeLink", () => {
    it("allows only web and email addresses", () => {
        // when
        const got = ["https://a.test", "mailto:a@b.test", "javascript:alert(1)", "data:text/html,x", null].map(
            safeLink,
        );

        // then
        expect(got).toEqual(["https://a.test", "mailto:a@b.test", null, null, null]);
    });
});
