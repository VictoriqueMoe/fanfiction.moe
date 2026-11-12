import { useId } from "react";
import { AppearanceSettings } from "../../AppearanceSettings/AppearanceSettings";
import { Button } from "../../Button/Button";
import styles from "./HeaderPanel.module.css";
import { useDropdown } from "./useDropdown";

export function AppearanceMenu() {
    const panelId = useId();
    const { open, setOpen, wrapperRef, triggerRef } = useDropdown();

    return (
        <div ref={wrapperRef}>
            <Button
                ref={triggerRef}
                size="small"
                variant="ghost"
                aria-expanded={open}
                aria-controls={panelId}
                aria-label="Theme: light or dark, font and text size"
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
                </div>
            )}
        </div>
    );
}
