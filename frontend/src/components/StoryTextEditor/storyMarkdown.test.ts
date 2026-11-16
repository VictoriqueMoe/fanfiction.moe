import { describe, expect, it } from "vitest";
import {
    alignedHtml,
    checkHtmlImport,
    colouredHtml,
    htmlToMarkdown,
    importHtml,
    markdownToHtml,
} from "./storyMarkdown";

const CHAPTER = [
    "<h2>Chapter one</h2>",
    '<p>Plain words with <strong>bold</strong>, <em>italic</em>, <s>struck</s> and <a target="_blank" rel="noopener noreferrer nofollow" href="https://example.com">a link</a>.</p>',
    "<h3>A smaller heading</h3>",
    "<blockquote><p>A quote.</p></blockquote>",
    "<ul><li><p>one</p></li><li><p>two</p></li></ul>",
    "<ol><li><p>first</p></li><li><p>second</p></li></ol>",
    "<hr>",
    '<img src="/uploads/story-images/abc_1.webp" alt="A drawing">',
    '<p style="text-align: center;">Centred with <strong>bold</strong> inside</p>',
    '<p>Some <span style="color: rgb(163, 48, 90);">red <strong>and bold</strong></span> words</p>',
    '<h2 style="text-align: right;">A right heading</h2>',
    "<p>Costs $5 &amp; more</p>",
].join("");

describe("htmlToMarkdown and markdownToHtml", () => {
    it("keep everything the rich editor can hold when flipping both ways", () => {
        // when
        const back = markdownToHtml(htmlToMarkdown(CHAPTER));

        // then
        expect(back).toBe(CHAPTER);
    });

    it("write plain formatting as markdown and colour or alignment as HTML", () => {
        // when
        const written = htmlToMarkdown(CHAPTER);

        // then
        expect(written).toContain("## Chapter one");
        expect(written).toContain("**bold**");
        expect(written).toContain("![A drawing](/uploads/story-images/abc_1.webp)");
        expect(written).toContain('<p style="text-align: center;">Centred with <strong>bold</strong> inside</p>');
        expect(written).toContain('<span style="color: rgb(163, 48, 90);">red <strong>and bold</strong></span>');
        expect(written).toContain("Costs $5");
    });

    it("keeps the size a writer gave a picture", () => {
        // given
        const resized =
            '<p>Before</p><img src="/uploads/story-images/abc_1.webp" alt="A drawing" width="300" height="200"><p>After</p>';

        // when
        const back = markdownToHtml(htmlToMarkdown(resized));

        // then
        expect(back).toBe(resized);
    });

    it("keeps alignment inside quotes and lists", () => {
        // given
        const nested =
            '<blockquote><p style="text-align: center;">Centred quote</p></blockquote><ul><li><p style="text-align: right;">Right item</p></li></ul>';

        // when
        const back = markdownToHtml(htmlToMarkdown(nested));

        // then
        expect(back).toBe(nested);
    });

    it("keeps blank paragraphs used for spacing", () => {
        // given
        const spaced = "<p>Before</p><p></p><p></p><p>After</p>";

        // when
        const back = markdownToHtml(htmlToMarkdown(spaced));

        // then
        expect(back).toBe(spaced);
    });

    it("keeps pictures from other sites as pictures to upload, never loading them", () => {
        // when
        const fromMarkdown = markdownToHtml("![x](https://example.com/x.png)\n\n![y](/uploads/story-images/y_2.webp)");
        const fromHtml = htmlToMarkdown(
            '<img src="https://example.com/x.png"><img src="images/in-the-file.jpg" alt="Inside"><p>Text</p>',
        );

        // then
        expect(fromMarkdown).toBe(
            '<img data-picture-waiting="https://example.com/x.png" alt="x"><img src="/uploads/story-images/y_2.webp" alt="y">',
        );
        expect(fromHtml).toBe(
            '<img data-picture-waiting="https://example.com/x.png" alt="">\n\n<img data-picture-waiting="" alt="Inside">\n\nText',
        );
    });

    it("keeps a picture to upload when flipping both ways", () => {
        // given
        const html =
            '<p>Before</p><img data-picture-waiting="https://example.com/x.png" alt="A &quot;map&quot;"><p>After</p>';

        // when
        const back = markdownToHtml(htmlToMarkdown(html));

        // then
        expect(back).toBe(html);
    });

    it("reads the colour and alignment HTML writers type into markdown", () => {
        // when
        const html = markdownToHtml(
            '<p style="text-align: right">Signed</p>\n\nA <span style="color: #12ab34">green</span> word',
        );

        // then
        expect(html).toBe(
            '<p style="text-align: right;">Signed</p><p>A <span style="color: rgb(18, 171, 52);">green</span> word</p>',
        );
    });
});

describe("alignedHtml", () => {
    it("turns the chosen paragraphs into aligned HTML that keeps their formatting", () => {
        // when
        const html = alignedHtml("A **bold** line\n\n## Title", "center");

        // then
        expect(html).toBe(
            '<p style="text-align: center;">A <strong>bold</strong> line</p>\n\n<h2 style="text-align: center;">Title</h2>',
        );
        expect(markdownToHtml(html)).toBe(
            '<p style="text-align: center;">A <strong>bold</strong> line</p><h2 style="text-align: center;">Title</h2>',
        );
    });
});

describe("colouredHtml", () => {
    it("colours each chosen line and keeps its formatting", () => {
        // when
        const html = colouredHtml("red **bold**\nnext", "#ff0000");

        // then
        expect(html).toBe(
            '<span style="color: #ff0000">red <strong>bold</strong></span>\n<span style="color: #ff0000">next</span>',
        );
        expect(markdownToHtml(`Some ${html.split("\n")[0]} words`)).toBe(
            '<p>Some <span style="color: rgb(255, 0, 0);">red <strong>bold</strong></span> words</p>',
        );
    });
});

describe("checkHtmlImport", () => {
    it("names the tags it cannot keep and counts pictures from other sites", () => {
        // when
        const check = checkHtmlImport(
            '<div><h1>Title</h1><font color="red">Old</font><table><tr><td>cell</td></tr></table><p><b>kept</b></p><img src="https://example.com/x.png"><img src="/uploads/story-images/a_1.webp"></div>',
        );

        // then
        expect(check.unsupported).toEqual(["div", "font", "table", "tbody", "tr", "td"]);
        expect(check.outsidePictures).toBe(1);
    });
});

describe("importHtml", () => {
    it("keeps headings of any level as the nearest heading the editor has", () => {
        // when
        const written = importHtml("<h1>Top</h1><h4>Deep</h4><p>Words</p>");

        // then
        expect(written).toBe("## Top\n\n### Deep\n\nWords");
    });

    it("keeps the text of tags it cannot keep", () => {
        // when
        const written = importHtml(
            '<div><font color="red">Old words</font></div><table><tr><td>cell</td></tr></table>',
        );

        // then
        expect(markdownToHtml(written)).toBe("<p>Old words</p><p>cell</p>");
    });
});
