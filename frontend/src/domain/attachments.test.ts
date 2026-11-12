import { describe, expect, it } from "vitest";
import { pastedPictures } from "./attachments";

describe("pastedPictures", () => {
    it("keeps the pictures the site takes and drops everything else", () => {
        // given
        const screenshot = new File(["png"], "image.png", { type: "image/png" });
        const photo = new File(["jpg"], "photo.jpg", { type: "image/jpeg" });
        const document = new File(["pdf"], "notes.pdf", { type: "application/pdf" });
        const svg = new File(["svg"], "logo.svg", { type: "image/svg+xml" });
        const empty = new File([], "blank.png", { type: "image/png" });

        // when
        const got = pastedPictures([screenshot, document, photo, svg, empty]);

        // then
        expect(got).toEqual([screenshot, photo]);
    });

    it("finds nothing in a paste of plain text", () => {
        // when
        const got = pastedPictures([]);

        // then
        expect(got).toEqual([]);
    });
});
