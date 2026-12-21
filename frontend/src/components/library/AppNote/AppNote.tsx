import { useState } from "react";
import { useSiteInfo } from "../../../hooks/useSiteInfo";
import { LocalStorage, STORAGE_KEYS } from "../../../platform/localStore";
import { Button } from "../../Button/Button";
import { ButtonLink } from "../../Button/ButtonLink";
import { TapedNote } from "../TapedNote/TapedNote";
import styles from "./AppNote.module.css";

export function AppNote() {
    const { app_download_url: downloadUrl } = useSiteInfo();
    const [dismissed, setDismissed] = useState(() => LocalStorage.getString(STORAGE_KEYS.APP_NOTE_DISMISSED) !== null);

    if (downloadUrl === "" || dismissed || window.navigator.userAgent.includes("Android")) {
        return null;
    }

    function handleDismiss() {
        LocalStorage.setString(STORAGE_KEYS.APP_NOTE_DISMISSED, "yes");
        setDismissed(true);
    }

    return (
        <TapedNote tone="taro" className={styles.note}>
            <section aria-labelledby="app-note-title" className={styles.body}>
                <h2 id="app-note-title" className={styles.title}>
                    There is an Android app
                </h2>
                <p>
                    Read, write and download stories on your phone, and get told when a story you follow has a new
                    chapter.
                </p>
                <div className={styles.foot}>
                    <ButtonLink to="/app" variant="primary" size="small">
                        See the app
                    </ButtonLink>
                    <Button size="small" variant="ghost" onClick={handleDismiss}>
                        Dismiss
                    </Button>
                </div>
            </section>
        </TapedNote>
    );
}
