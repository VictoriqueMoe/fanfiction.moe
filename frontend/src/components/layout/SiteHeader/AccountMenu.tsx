import { useEffect, useId, useRef, useState } from "react";
import { useLocation } from "react-router";
import { AppearanceSettings } from "../../AppearanceSettings/AppearanceSettings";
import { Button } from "../../Button/Button";
import { AccountLinks } from "./AccountLinks";
import styles from "./AccountMenu.module.css";
import { CountBadge } from "./CountBadge";
import panelStyles from "./HeaderPanel.module.css";
import { useDropdown } from "./useDropdown";

export type AccountMenuProps = {
    name: string;
    username: string;
    notes: number;
    letters: number;
    admin: boolean;
};

export function AccountMenu({ name, username, notes, letters, admin }: AccountMenuProps) {
    const menuId = useId();
    const [open, setOpen] = useState(false);
    const wrapperRef = useRef<HTMLDivElement>(null);
    const triggerRef = useRef<HTMLButtonElement>(null);
    const location = useLocation();
    const [shownPath, setShownPath] = useState(location.pathname);
    const waiting = notes + letters;
    const { open: themeOpen, setOpen: setThemeOpen, wrapperRef: themeRef } = useDropdown();

    if (shownPath !== location.pathname) {
        setShownPath(location.pathname);
        setOpen(false);
    }

    useEffect(() => {
        if (!open) {
            return;
        }

        const onPointer = (event: PointerEvent) => {
            if (event.target instanceof Node && !wrapperRef.current?.contains(event.target)) {
                setOpen(false);
            }
        };

        const onKey = (event: KeyboardEvent) => {
            if (event.key === "Escape") {
                setOpen(false);
                triggerRef.current?.focus();
            }
        };

        document.addEventListener("pointerdown", onPointer);
        document.addEventListener("keydown", onKey);

        return () => {
            document.removeEventListener("pointerdown", onPointer);
            document.removeEventListener("keydown", onKey);
        };
    }, [open]);

    return (
        <div ref={wrapperRef} className={styles.wrapper}>
            <Button
                ref={triggerRef}
                size="small"
                variant="ghost"
                aria-expanded={open}
                aria-controls={menuId}
                aria-label={waiting === 0 ? `${name}, your menu` : `${name}, your menu, ${waiting} new`}
                onClick={() => {
                    setOpen(!open);
                }}
            >
                <span dir="auto">{name}</span>
                {waiting > 0 && <CountBadge count={waiting} />}
                <span className={styles.caret} aria-hidden="true">
                    ▾
                </span>
            </Button>
            {open && (
                <AccountLinks
                    id={menuId}
                    className={styles.menu}
                    username={username}
                    notes={notes}
                    letters={letters}
                    admin={admin}
                    onTheme={() => {
                        setOpen(false);
                        setThemeOpen(true);
                    }}
                />
            )}
            {themeOpen && (
                <div ref={themeRef} className={panelStyles.panel}>
                    <AppearanceSettings />
                </div>
            )}
        </div>
    );
}
