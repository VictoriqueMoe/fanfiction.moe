import { type RefObject, useEffect } from "react";

const focusableSelector = 'a[href], button, input, select, textarea, [tabindex]:not([tabindex="-1"])';

function focusableWithin(dialog: HTMLElement): HTMLElement[] {
    return Array.from(dialog.querySelectorAll<HTMLElement>(focusableSelector)).filter(
        el => !el.hasAttribute("disabled") && el.getAttribute("aria-hidden") !== "true",
    );
}

function trapTab(dialog: HTMLElement, e: KeyboardEvent) {
    if (e.key !== "Tab") {
        return;
    }

    const focusable = focusableWithin(dialog);

    if (focusable.length === 0) {
        e.preventDefault();
        return;
    }

    const first = focusable[0];
    const last = focusable[focusable.length - 1];
    const active = document.activeElement;
    const outside = !dialog.contains(active);

    if (e.shiftKey && (outside || active === first)) {
        e.preventDefault();
        last.focus();
        return;
    }

    if (!e.shiftKey && (outside || active === last)) {
        e.preventDefault();
        first.focus();
    }
}

export function useDialogFocus(panelRef: RefObject<HTMLElement | null>, isOpen: boolean, onClose: () => void) {
    useEffect(() => {
        if (!isOpen) {
            return;
        }

        function onKeyDown(e: KeyboardEvent) {
            if (e.key === "Escape") {
                onClose();
                return;
            }

            if (panelRef.current !== null) {
                trapTab(panelRef.current, e);
            }
        }

        document.addEventListener("keydown", onKeyDown);

        return () => {
            document.removeEventListener("keydown", onKeyDown);
        };
    }, [isOpen, onClose, panelRef]);

    useEffect(() => {
        if (!isOpen) {
            return;
        }

        const previous = document.activeElement as HTMLElement | null;

        panelRef.current?.focus();

        return () => {
            previous?.focus();
        };
    }, [isOpen, panelRef]);
}
