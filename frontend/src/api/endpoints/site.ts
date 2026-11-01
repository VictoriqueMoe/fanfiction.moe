import { apiFetch } from "../client";
import type { SiteInfo } from "../../types/api";

export async function getSiteInfo(): Promise<SiteInfo> {
    return apiFetch<SiteInfo>("/site-info");
}
