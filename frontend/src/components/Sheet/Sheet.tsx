import { type ReactNode, useId, useRef } from "react";
import { createPortal } from "react-dom";
import { Button } from "../Button/Button";
import { useDialogFocus } from "../Modal/useDialogFocus";
import styles from "./Sheet.module.css";

export type SheetProps = {
    isOpen: boolean;
    onClose: () => void;
    title: ReactNode;
    side: "start" | "bottom";
    children: ReactNode;
};

export function Sheet({ isOpen, onClose, title, side, children }: SheetProps) {
    const panelRef = useRef<HTMLDivElement>(null);
    const titleId = useId();
    useDialogFocus(panelRef, isOpen, onClose);

    if (!isOpen) {
        return null;
    }

    return createPortal(
        <div className={styles.overlay} data-side={side} onClick={onClose}>
            <div
                ref={panelRef}
                className={styles.sheet}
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
            </div>
        </div>,
        document.body,
    );
}
