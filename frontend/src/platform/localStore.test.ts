import { afterEach, describe, expect, it, vi } from "vitest";
import { setPlatformErrorReporter } from "./errorReporter";
import { LocalStorage, SessionStorage, STORAGE_KEYS } from "./localStore";

afterEach(() => {
    vi.restoreAllMocks();
});

describe("STORAGE_KEYS", () => {
    it("keeps the key a stored preference was saved under", () => {
        // when
        const key = STORAGE_KEYS.THEME;

        // then
        expect(key).toBe("ffm-theme");
    });

    it("gives each list its own sort key", () => {
        // when
        const fandoms = STORAGE_KEYS.TABLE_SORT("fandoms");
        const stories = STORAGE_KEYS.TABLE_SORT("fandom-stories");

        // then
        expect(fandoms).not.toBe(stories);
    });
});

describe.each([
    { name: "LocalStorage", store: LocalStorage },
    { name: "SessionStorage", store: SessionStorage },
])("$name", ({ store }) => {
    it("finds nothing under a key never written", () => {
        // when
        const value = store.getString("missing");

        // then
        expect(value).toBeNull();
    });

    it("reads back a string", () => {
        // given
        const saved = store.setString("key", "value");

        // when
        const value = store.getString("key");

        // then
        expect(saved).toBe(true);
        expect(value).toBe("value");
    });

    it("reads back JSON", () => {
        // given
        const saved = store.setJSON("key", { title: "Margins" });

        // when
        const value = store.getJSON<{ title: string }>("key");

        // then
        expect(saved).toBe(true);
        expect(value).toEqual({ title: "Margins" });
    });

    it("finds no JSON under a key never written", () => {
        // when
        const value = store.getJSON("missing");

        // then
        expect(value).toBeNull();
    });

    it("treats a value that is not JSON as nothing stored", () => {
        // given
        store.setString("key", "not json");

        // when
        const value = store.getJSON("key");

        // then
        expect(value).toBeNull();
    });

    it("forgets a removed key", () => {
        // given
        store.setString("key", "value");

        // when
        store.remove("key");

        // then
        expect(store.getString("key")).toBeNull();
    });

    it("reports a read that throws and finds nothing", () => {
        // given
        const report = vi.fn();
        setPlatformErrorReporter(report);
        const failure = new DOMException("site data is disabled", "SecurityError");
        vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
            throw failure;
        });

        // when
        const value = store.getString("key");

        // then
        expect(value).toBeNull();
        expect(report).toHaveBeenCalledWith(failure, { source: "storage" });
    });

    it("reports a write that throws and says it was not saved", () => {
        // given
        const report = vi.fn();
        setPlatformErrorReporter(report);
        const failure = new DOMException("the quota is exhausted", "QuotaExceededError");
        vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
            throw failure;
        });

        // when
        const saved = store.setJSON("key", { title: "Margins" });

        // then
        expect(saved).toBe(false);
        expect(report).toHaveBeenCalledWith(failure, { source: "storage" });
    });

    it("reports a remove that throws and carries on", () => {
        // given
        const report = vi.fn();
        setPlatformErrorReporter(report);
        const failure = new DOMException("site data is disabled", "SecurityError");
        vi.spyOn(Storage.prototype, "removeItem").mockImplementation(() => {
            throw failure;
        });

        // when
        const attempt = () => {
            store.remove("key");
        };

        // then
        expect(attempt).not.toThrow();
        expect(report).toHaveBeenCalledWith(failure, { source: "storage" });
    });
});

describe("the two stores", () => {
    it("keeps session values out of local storage", () => {
        // when
        SessionStorage.setString("key", "value");

        // then
        expect(LocalStorage.getString("key")).toBeNull();
    });
});
