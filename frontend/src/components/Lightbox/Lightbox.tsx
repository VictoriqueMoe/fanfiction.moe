import { useEffect, useRef } from "react";
import { createPortal } from "react-dom";
import { Button } from "../Button/Button";
import styles from "./Lightbox.module.css";

export type LightboxProps = {
    src: string;
    alt: string;
    onClose: () => void;
};

export function Lightbox({ src, alt, onClose }: LightboxProps) {
    const closeRef = useRef<HTMLButtonElement>(null);

    useEffect(() => {
        const previous = document.activeElement as HTMLElement | null;
        const previousOverflow = document.body.style.overflow;

        function onKeyDown(event: KeyboardEvent) {
            if (event.key === "Escape") {
                onClose();
            }
        }

        document.addEventListener("keydown", onKeyDown);
        document.body.style.overflow = "hidden";
        closeRef.current?.focus();

        return () => {
            document.removeEventListener("keydown", onKeyDown);
            document.body.style.overflow = previousOverflow;
            previous?.focus();
        };
    }, [onClose]);

    return createPortal(
        <div className={styles.overlay} role="dialog" aria-modal="true" aria-label={alt} onClick={onClose}>
            <Button
                ref={closeRef}
                variant="secondary"
                size="small"
                className={styles.close}
                aria-label="Close"
                onClick={onClose}
            >
                {"✕"}
            </Button>
            <img
                className={styles.image}
                src={src}
                alt={alt}
                onClick={event => {
                    event.stopPropagation();
                }}
            />
        </div>,
        document.body,
    );
}
