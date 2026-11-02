import { reportPlatformError } from "./errorReporter";

export const ADULT_CONSENT_STORAGE_KEY = "ffm-adult-consent";

export function readAdultConsent(): boolean {
    try {
        return sessionStorage.getItem(ADULT_CONSENT_STORAGE_KEY) === "yes";
    } catch (error) {
        reportPlatformError(error, "storage");
        return false;
    }
}

export function writeAdultConsent(): void {
    try {
        sessionStorage.setItem(ADULT_CONSENT_STORAGE_KEY, "yes");
    } catch (error) {
        reportPlatformError(error, "storage");
    }
}
