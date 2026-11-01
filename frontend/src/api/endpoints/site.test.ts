import { beforeEach, describe, vi } from "vitest";
import * as api from "./site";
import { fetchMock, resetTransports, runRequestCases, type RequestCase } from "./testHarness";

vi.mock("../client", async importOriginal => {
    const actual = await importOriginal<typeof import("../client")>();
    return {
        ...actual,
        apiFetch: vi.fn(),
        apiFetchText: vi.fn(),
        apiPost: vi.fn(),
        apiPut: vi.fn(),
        apiPatch: vi.fn(),
        apiDelete: vi.fn(),
        apiDeleteWithBody: vi.fn(),
        apiPostFormData: vi.fn(),
    };
});

beforeEach(resetTransports);

describe("site metadata", () => {
    const cases: RequestCase[] = [
        {
            name: "getSiteInfo reads the site info document",
            call: () => api.getSiteInfo(),
            transport: fetchMock,
            request: ["/site-info"],
        },
    ];

    runRequestCases(cases);
});
