import { type PropsWithChildren, type ReactNode, useId, useRef } from "react";
import { createPortal } from "react-dom";
import { Button } from "../Button/Button";
import styles from "./Modal.module.css";
import { useDialogFocus } from "./useDialogFocus";

type ModalProps = {
    isOpen: boolean;
    onClose: () => void;
    title: string;
    footer?: ReactNode;
    closeOnOverlayClick?: boolean;
};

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
    useDialogFocus(panelRef, isOpen, onClose);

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
