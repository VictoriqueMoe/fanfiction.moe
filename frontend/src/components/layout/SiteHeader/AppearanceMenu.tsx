import { useId } from "react";
import { useReaderLanguages } from "../../../hooks/useReaderLanguages";
import { AppearanceSettings } from "../../AppearanceSettings/AppearanceSettings";
import { Button } from "../../Button/Button";
import { LanguageSettings } from "../../LanguageSettings/LanguageSettings";
import styles from "./HeaderPanel.module.css";
import { useDropdown } from "./useDropdown";

export function AppearanceMenu() {
    const panelId = useId();
    const { open, setOpen, wrapperRef, triggerRef } = useDropdown();
    const { defaultLanguage, storyLanguages, chooseOnDevice } = useReaderLanguages();

    return (
        <div ref={wrapperRef}>
            <Button
                ref={triggerRef}
                size="small"
                variant="ghost"
                aria-expanded={open}
                aria-controls={panelId}
                aria-label="Theme: light or dark, font, text size and languages"
                onClick={() => {
                    setOpen(!open);
                }}
            >
                Theme
                <span className={styles.caret} aria-hidden="true">
                    ▾
                </span>
            </Button>
            {open && (
                <div id={panelId} className={styles.panel}>
                    <AppearanceSettings />
                    <section aria-label="Languages" className={styles.languages}>
                        <LanguageSettings value={{ defaultLanguage, storyLanguages }} onChange={chooseOnDevice} />
                    </section>
                </div>
            )}
        </div>
    );
}
