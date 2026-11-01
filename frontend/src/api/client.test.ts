import { beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError, apiDelete, apiFetch, apiPost, buildQueryString } from "./client";
import { clearSessionLost, isSessionLost, setUserSessionHeld } from "./sessionLost";

function stubFetch(response: Response) {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(response);

    vi.stubGlobal("fetch", fetchMock);

    return fetchMock;
}

function jsonResponse(body: unknown, status = 200): Response {
    return new Response(JSON.stringify(body), {
        status,
        headers: { "Content-Type": "application/json" },
    });
}

beforeEach(() => {
    clearSessionLost();
    setUserSessionHeld(false);
});

describe("ApiError", () => {
    it("carries the status, message, code and raw body", () => {
        // given
        const body = { error: "email not verified", code: "email_unverified" };

        // when
        const error = new ApiError(403, "email not verified", body);

        // then
        expect(error).toBeInstanceOf(Error);
        expect(error.name).toBe("ApiError");
        expect(error.status).toBe(403);
        expect(error.code).toBe("email_unverified");
        expect(error.body).toBe(body);
    });

    it("has no code when there is no body to read one from", () => {
        // given
        const bodies: unknown[] = [null, "gateway exploded", ["email_unverified"], { error: "x", code: 7 }];

        // when
        const codes = bodies.map(body => new ApiError(500, "API error: 500", body).code);

        // then
        expect(codes).toEqual([null, null, null, null]);
    });
});

describe("apiFetch", () => {
    it("gets the versioned path with the client header and cookies, and returns the parsed body", async () => {
        // given
        const fetchMock = stubFetch(jsonResponse({ site_name: "fanfiction.moe" }));

        // when
        const result = await apiFetch<{ site_name: string }>("/site-info");

        // then
        expect(fetchMock.mock.lastCall).toStrictEqual([
            "/api/v1/site-info",
            { credentials: "include", headers: { "X-FFM-Client": "web" } },
        ]);
        expect(result).toEqual({ site_name: "fanfiction.moe" });
    });

    it("resolves to undefined for a 204 no content response", async () => {
        // given
        stubFetch(new Response(null, { status: 204 }));

        // when
        const result = await apiFetch("/nothing");

        // then
        expect(result).toBeUndefined();
    });

    it("throws an ApiError with the server's message and code", async () => {
        // given
        stubFetch(jsonResponse({ error: "too many requests, please try again later", code: "rate_limited" }, 429));

        // when
        const failure = apiFetch("/works");

        // then
        await expect(failure).rejects.toMatchObject({
            status: 429,
            message: "too many requests, please try again later",
            code: "rate_limited",
        });
    });

    it("keeps a body that is not JSON as text", async () => {
        // given
        stubFetch(new Response("bad gateway", { status: 502 }));

        // when
        const failure = apiFetch("/works");

        // then
        await expect(failure).rejects.toMatchObject({ status: 502, message: "API error: 502", body: "bad gateway" });
    });
});

describe("session lost", () => {
    it.each([
        { name: "marks the session lost on a 401 while a session is held", held: true, want: true },
        { name: "leaves the flag alone on a 401 when no session was held", held: false, want: false },
    ])("$name", async ({ held, want }) => {
        // given
        setUserSessionHeld(held);
        stubFetch(jsonResponse({ error: "authentication required" }, 401));

        // when
        await apiFetch("/auth/session").catch(() => undefined);

        // then
        expect(isSessionLost()).toBe(want);
    });
});

describe("writes", () => {
    it("posts JSON with the client header", async () => {
        // given
        const fetchMock = stubFetch(jsonResponse({ ok: true }));

        // when
        await apiPost("/works", { title: "A work" });

        // then
        expect(fetchMock.mock.lastCall).toStrictEqual([
            "/api/v1/works",
            {
                method: "POST",
                headers: { "X-FFM-Client": "web", "Content-Type": "application/json" },
                body: JSON.stringify({ title: "A work" }),
                credentials: "include",
            },
        ]);
    });

    it("sends the client header on a bodiless delete, which the server's CSRF check requires", async () => {
        // given
        const fetchMock = stubFetch(new Response(null, { status: 204 }));

        // when
        await apiDelete("/works/w-1/kudos");

        // then
        expect(fetchMock.mock.lastCall).toStrictEqual([
            "/api/v1/works/w-1/kudos",
            { method: "DELETE", credentials: "include", headers: { "X-FFM-Client": "web" } },
        ]);
    });
});

describe("buildQueryString", () => {
    it.each([
        {
            name: "drops empty and undefined values",
            params: { q: "", tag: undefined, sort: "kudos" },
            want: "?sort=kudos",
        },
        { name: "drops a zero offset and page", params: { offset: 0, page: 0, limit: 20 }, want: "?limit=20" },
        { name: "keeps a zero for any other key", params: { words: 0 }, want: "?words=0" },
        { name: "returns nothing when every value is dropped", params: { q: "" }, want: "" },
    ])("$name", ({ params, want }) => {
        // when
        const got = buildQueryString(params);

        // then
        expect(got).toBe(want);
    });
});
