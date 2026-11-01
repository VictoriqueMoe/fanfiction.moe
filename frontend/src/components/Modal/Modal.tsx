import { type PropsWithChildren, type ReactNode, useEffect, useId, useRef } from "react";
import { createPortal } from "react-dom";
import { Button } from "../Button/Button";
import styles from "./Modal.module.css";

type ModalProps = {
    isOpen: boolean;
    onClose: () => void;
    title: string;
    footer?: ReactNode;
    closeOnOverlayClick?: boolean;
};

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

export function Modal({
    isOpen,
    onClose,
    title,
    footer,
    closeOnOverlayClick = true,
    children,
}: PropsWithChildren<ModalProps>) {
    const panelRef = useRef<HTMLDivElement>(null);
    const titleId = useId();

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
    }, [isOpen, onClose]);

    useEffect(() => {
        if (!isOpen) {
            return;
        }

        const previous = document.activeElement as HTMLElement | null;

        panelRef.current?.focus();

        return () => {
            previous?.focus();
        };
    }, [isOpen]);

    if (!isOpen) {
        return null;
    }

    return createPortal(
        <div className={styles.overlay} onClick={closeOnOverlayClick ? onClose : undefined}>
            <div
                ref={panelRef}
                className={styles.modal}
                role="dialog"
                aria-modal="true"
                aria-labelledby={titleId}
                tabIndex={-1}
                onClick={e => e.stopPropagation()}
            >
                <div className={styles.header}>
                    <h2 id={titleId} className={styles.title} dir="auto">
                        {title}
                    </h2>
                    <Button variant="ghost" size="small" aria-label="Close" onClick={onClose}>
                        {"✕"}
                    </Button>
                </div>
                <div className={styles.body}>{children}</div>
                {footer && <div className={styles.footer}>{footer}</div>}
            </div>
        </div>,
        document.body,
    );
}
