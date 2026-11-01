import { renderHook } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { providerWrapper } from "../test-utils/render";
import { useSiteInfo, useSiteInfoState } from "./useSiteInfo";

describe("useSiteInfo", () => {
    it("returns the loaded site info", () => {
        // given
        const wrapper = providerWrapper({ siteInfo: { site_name: "fanfiction.moe" } });

        // when
        const { result } = renderHook(() => useSiteInfo(), { wrapper });

        // then
        expect(result.current.site_name).toBe("fanfiction.moe");
    });

    it("refuses to answer before the site info has loaded", () => {
        // given
        const wrapper = providerWrapper({ siteInfoContext: { siteInfo: null, loading: true } });

        // when
        const read = () => renderHook(() => useSiteInfo(), { wrapper });

        // then
        expect(read).toThrow("useSiteInfo was called before the site info loaded");
    });

    it("exposes the load state for a gate to read", () => {
        // given
        const error = new Error("server down");
        const wrapper = providerWrapper({ siteInfoContext: { siteInfo: null, loading: false, error } });

        // when
        const { result } = renderHook(() => useSiteInfoState(), { wrapper });

        // then
        expect(result.current).toMatchObject({ siteInfo: null, loading: false, error });
    });

    it("refuses to run outside the provider", () => {
        // when
        const read = () => renderHook(() => useSiteInfoState());

        // then
        expect(read).toThrow("useSiteInfo must be used within a SiteInfoProvider");
    });
});
