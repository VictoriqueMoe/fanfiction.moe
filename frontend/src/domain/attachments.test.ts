import { describe, expect, it } from "vitest";
import { fittingPictures, formatSize, pastedPictures, pictureTooLarge } from "./attachments";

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

describe("picture sizes", () => {
    it("writes sizes the way people read them", () => {
        // when
        const got = [formatSize(512), formatSize(2048), formatSize(10485760)];

        // then
        expect(got).toEqual(["512 B", "2.0 KB", "10.0 MB"]);
    });

    it("says which picture is too large and what the limit is", () => {
        // given
        const small = new File([new Uint8Array(1024)], "small.png", { type: "image/png" });
        const big = new File([new Uint8Array(4096)], "big.png", { type: "image/png" });

        // when
        const got = [pictureTooLarge(small, 2048), pictureTooLarge(big, 2048)];

        // then
        expect(got).toEqual([null, "big.png is too large (4.0 KB). Pictures can be up to 2.0 KB."]);
    });

    it("keeps the pictures that fit and explains the ones that do not", () => {
        // given
        const small = new File([new Uint8Array(1024)], "small.png", { type: "image/png" });
        const big = new File([new Uint8Array(4096)], "big.png", { type: "image/png" });

        // when
        const got = fittingPictures([small, big], 2048);

        // then
        expect(got.fitting).toEqual([small]);
        expect(got.refusal).toBe("big.png is too large (4.0 KB). Pictures can be up to 2.0 KB.");
    });
});
