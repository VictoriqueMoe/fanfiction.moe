import { createContext } from "react";
import type { SiteInfo } from "../types/api";

export type SiteInfoContextValue = {
    siteInfo: SiteInfo | null;
    loading: boolean;
    error: Error | null;
    retry: () => Promise<unknown>;
};

export const SiteInfoContext = createContext<SiteInfoContextValue | null>(null);
