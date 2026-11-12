import { useEffect, useState } from "react";
import { useIsMobile } from "../../hooks/useIsMobile";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import { reportPlatformError } from "../../platform/errorReporter";
import { clearInstallPrompt, getInstallPrompt, subscribeInstallPrompt } from "../../platform/installPrompt";
import { LocalStorage, STORAGE_KEYS } from "../../platform/localStore";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import styles from "./InstallPrompt.module.css";

type PromptMode = "none" | "event" | "ios";

function alreadyInstalled(): boolean {
    if (window.matchMedia("(display-mode: standalone)").matches) {
        return true;
    }

    return (window.navigator as Navigator & { standalone?: boolean }).standalone ?? false;
}

function isIosSafari(): boolean {
    const ua = window.navigator.userAgent;
    const ios = /iPad|iPhone|iPod/.test(ua) || (/Macintosh/.test(ua) && window.navigator.maxTouchPoints > 1);

    if (!ios) {
        return false;
    }

    return !/CriOS|FxiOS|EdgiOS|OPiOS/.test(ua);
}

function initialMode(): PromptMode {
    if (alreadyInstalled() || LocalStorage.getString(STORAGE_KEYS.INSTALL_DISMISSED) !== null) {
        return "none";
    }

    return isIosSafari() ? "ios" : "event";
}

export function InstallPrompt() {
    const { site_name: siteName } = useSiteInfo();
    const isMobile = useIsMobile();
    const [mode, setMode] = useState(initialMode);
    const [deferred, setDeferred] = useState(getInstallPrompt);

    useEffect(() => {
        if (mode !== "event") {
            return;
        }

        return subscribeInstallPrompt(setDeferred);
    }, [mode]);

    if (mode === "none" || (mode === "event" && deferred === null)) {
        return null;
    }

    function handleInstall() {
        if (deferred === null) {
            return;
        }

        deferred.prompt().catch((error: unknown) => {
            reportPlatformError(error, "install");
        });
        clearInstallPrompt();
    }

    function handleDismiss() {
        LocalStorage.setString(STORAGE_KEYS.INSTALL_DISMISSED, "yes");
        setMode("none");
    }

    let howTo = "Install it and it opens in its own window like an app, without the browser bars.";

    if (mode === "ios") {
        howTo = "Tap Share, then Add to Home Screen, and it opens like an app, full screen without the browser bars.";
    } else if (isMobile) {
        howTo = "Add it to your home screen and it opens like an app, full screen without the browser bars.";
    }

    return (
        <div className={styles.banner}>
            <Banner tone="info" title={`Install ${siteName}`}>
                <p>{howTo}</p>
                <div className={styles.actions}>
                    {mode === "event" && (
                        <Button variant="primary" size="small" onClick={handleInstall}>
                            Install
                        </Button>
                    )}
                    <Button size="small" onClick={handleDismiss}>
                        No thanks
                    </Button>
                </div>
            </Banner>
        </div>
    );
}
