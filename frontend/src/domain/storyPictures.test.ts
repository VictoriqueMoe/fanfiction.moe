import { describe, expect, it } from "vitest";
import { isStoryPicture, replaceWaitingPicture, waitingPictures, webAddress } from "./storyPictures";

const TWO_MAPS =
    '<p>a</p><img data-picture-waiting="https://example.com/map.png" alt="Map"><p>b</p><img data-picture-waiting="https://example.com/map.png" alt="Map">';

describe("isStoryPicture", () => {
    it("takes only pictures uploaded to the site for stories", () => {
        expect(isStoryPicture("/uploads/story-images/abc_1.webp")).toBe(true);
        expect(isStoryPicture("/uploads/avatars/abc_1.webp")).toBe(false);
        expect(isStoryPicture("/uploads/story-images/../avatars/x.webp")).toBe(false);
        expect(isStoryPicture("https://example.com/uploads/story-images/abc_1.webp")).toBe(false);
    });
});

describe("webAddress", () => {
    it("keeps only web addresses", () => {
        expect(webAddress("https://example.com/x.png")).toBe("https://example.com/x.png");
        expect(webAddress("javascript:alert(1)")).toBe("");
        expect(webAddress("images/x.png")).toBe("");
    });
});

describe("waitingPictures", () => {
    it("lists each picture to upload, telling repeats of the same picture apart", () => {
        // when
        const pictures = waitingPictures(TWO_MAPS);

        // then
        expect(pictures).toEqual([
            { source: "https://example.com/map.png", alt: "Map", occurrence: 0 },
            { source: "https://example.com/map.png", alt: "Map", occurrence: 1 },
        ]);
    });

    it("finds nothing in a chapter without any", () => {
        expect(waitingPictures("<p>Just words</p>")).toEqual([]);
    });
});

describe("replaceWaitingPicture", () => {
    it("holds the chosen picture's place with the upload's marker", () => {
        // when
        const html = replaceWaitingPicture(
            TWO_MAPS,
            { source: "https://example.com/map.png", alt: "Map", occurrence: 1 },
            "(Uploading picture 1234abcd…)",
        );

        // then
        expect(html).toBe(
            '<p>a</p><img data-picture-waiting="https://example.com/map.png" alt="Map"><p>b</p>(Uploading picture 1234abcd…)',
        );
    });

    it("leaves a picture out when there is nothing to put in its place", () => {
        // when
        const html = replaceWaitingPicture(TWO_MAPS, { source: "https://example.com/map.png", alt: "Map", occurrence: 0 }, null);

        // then
        expect(html).toBe('<p>a</p><p>b</p><img data-picture-waiting="https://example.com/map.png" alt="Map">');
    });

    it("changes nothing when the picture has already gone", () => {
        // when
        const html = replaceWaitingPicture(TWO_MAPS, { source: "https://example.com/other.png", alt: "", occurrence: 0 }, null);

        // then
        expect(html).toBe(TWO_MAPS);
    });
});
