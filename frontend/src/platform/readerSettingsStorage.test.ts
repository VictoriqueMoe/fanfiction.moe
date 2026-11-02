import { afterEach, describe, expect, it, vi } from "vitest";
import { DEFAULT_READER_SETTINGS } from "../domain/readerSettings";
import { setPlatformErrorReporter } from "./errorReporter";
import { READER_SETTINGS_STORAGE_KEY, readReaderSettings, writeReaderSettings } from "./readerSettingsStorage";

afterEach(() => {
    vi.restoreAllMocks();
});

describe("readReaderSettings", () => {
    it("starts from the defaults when nothing has been stored", () => {
        // given
        localStorage.removeItem(READER_SETTINGS_STORAGE_KEY);

        // when
        const settings = readReaderSettings();

        // then
        expect(settings).toEqual(DEFAULT_READER_SETTINGS);
    });

    it("reads back what was written", () => {
        // given
        const chosen = {
            typeface: "sans",
            size: "huge",
            measure: "narrow",
            leading: "airy",
            layout: "scroll",
        } as const;
        writeReaderSettings(chosen);

        // when
        const settings = readReaderSettings();

        // then
        expect(settings).toEqual(chosen);
    });

    it("reports a storage read that throws and starts from the defaults", () => {
        // given
        const report = vi.fn();
        setPlatformErrorReporter(report);
        const failure = new DOMException("site data is disabled", "SecurityError");
        vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
            throw failure;
        });

        // when
        const settings = readReaderSettings();

        // then
        expect(settings).toEqual(DEFAULT_READER_SETTINGS);
        expect(report).toHaveBeenCalledWith(failure, { source: "storage" });
    });
});

describe("writeReaderSettings", () => {
    it("reports a storage write that throws and carries on", () => {
        // given
        const report = vi.fn();
        setPlatformErrorReporter(report);
        const failure = new DOMException("the quota is exhausted", "QuotaExceededError");
        vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
            throw failure;
        });

        // when
        const attempt = () => writeReaderSettings(DEFAULT_READER_SETTINGS);

        // then
        expect(attempt).not.toThrow();
        expect(report).toHaveBeenCalledWith(failure, { source: "storage" });
    });
});
