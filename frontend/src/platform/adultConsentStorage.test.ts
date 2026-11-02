import { afterEach, describe, expect, it, vi } from "vitest";
import { ADULT_CONSENT_STORAGE_KEY, readAdultConsent, writeAdultConsent } from "./adultConsentStorage";
import { setPlatformErrorReporter } from "./errorReporter";

afterEach(() => {
    vi.restoreAllMocks();
    sessionStorage.removeItem(ADULT_CONSENT_STORAGE_KEY);
});

describe("readAdultConsent", () => {
    it("finds no consent when nothing has been stored", () => {
        // when
        const consent = readAdultConsent();

        // then
        expect(consent).toBe(false);
    });

    it("reads back a consent given earlier in the session", () => {
        // given
        writeAdultConsent();

        // when
        const consent = readAdultConsent();

        // then
        expect(consent).toBe(true);
    });

    it("reports a storage read that throws and treats it as no consent", () => {
        // given
        const report = vi.fn();
        setPlatformErrorReporter(report);
        const failure = new DOMException("site data is disabled", "SecurityError");
        vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
            throw failure;
        });

        // when
        const consent = readAdultConsent();

        // then
        expect(consent).toBe(false);
        expect(report).toHaveBeenCalledWith(failure, { source: "storage" });
    });
});

describe("writeAdultConsent", () => {
    it("reports a storage write that throws and carries on", () => {
        // given
        const report = vi.fn();
        setPlatformErrorReporter(report);
        const failure = new DOMException("the quota is exhausted", "QuotaExceededError");
        vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
            throw failure;
        });

        // when
        const attempt = writeAdultConsent;

        // then
        expect(attempt).not.toThrow();
        expect(report).toHaveBeenCalledWith(failure, { source: "storage" });
    });
});
