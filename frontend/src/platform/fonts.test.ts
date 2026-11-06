import { describe, expect, it, vi } from "vitest";
import { setPlatformErrorReporter } from "./errorReporter";
import { loadSiteFonts } from "./fonts";

describe("loadSiteFonts", () => {
    it("asks the browser for every site font", () => {
        // given
        const load = vi.fn().mockResolvedValue([]);

        // when
        loadSiteFonts({ load } as unknown as FontFaceSet);

        // then
        expect(load).toHaveBeenCalledWith('400 1em "Yomogi"');
        expect(load).toHaveBeenCalledWith('400 1em "Short Stack"');
        expect(load).toHaveBeenCalledTimes(5);
    });

    it("reports a font that cannot be loaded", async () => {
        // given
        const report = vi.fn();
        setPlatformErrorReporter(report);
        const failure = new Error("network error");
        const load = vi.fn().mockRejectedValue(failure);

        // when
        loadSiteFonts({ load } as unknown as FontFaceSet);

        // then
        await vi.waitFor(() => {
            expect(report).toHaveBeenCalledWith(failure, { source: "fonts" });
        });
    });
});
