import {
    type CSSProperties,
    type PropsWithChildren,
    type ReactNode,
    type RefObject,
    useEffect,
    useEffectEvent,
    useLayoutEffect,
    useRef,
    useState,
} from "react";
import { createPortal } from "react-dom";
import { Button } from "../../Button/Button";
import styles from "./LiftedCard.module.css";

export type LiftedCardProps = PropsWithChildren<{
    anchor: RefObject<HTMLElement | null>;
    labelledBy: string;
    footer: ReactNode;
    onClose: () => void;
}>;

function placeOver(card: HTMLElement): CSSProperties {
    const rect = card.getBoundingClientRect();

    return {
        top: rect.top + window.scrollY,
        left: rect.left + window.scrollX,
        width: `calc(${rect.width}px + 2 * var(--space-2))`,
        minHeight: `calc(${rect.height}px + 2 * var(--space-2))`,
        maxHeight: `calc(100dvh - ${rect.top}px - var(--space-4))`,
    };
}

export function LiftedCard({ anchor, labelledBy, footer, onClose, children }: LiftedCardProps) {
    const panelRef = useRef<HTMLDivElement>(null);
    const closeRef = useRef<HTMLButtonElement>(null);
    const returnTo = useRef<HTMLElement | null>(null);
    const [place, setPlace] = useState<CSSProperties | null>(null);
    const close = useEffectEvent(onClose);
    const placed = place !== null;

    const putBack = () => {
        onClose();
        returnTo.current?.focus();
    };
    const putBackEvent = useEffectEvent(putBack);

    useLayoutEffect(() => {
        const card = anchor.current;
        if (card === null) {
            return;
        }

        if (card.getBoundingClientRect().bottom > window.innerHeight) {
            card.scrollIntoView({ block: "nearest" });
        }

        const measure = () => {
            setPlace(placeOver(card));
        };

        measure();
        window.addEventListener("resize", measure);

        return () => {
            window.removeEventListener("resize", measure);
        };
    }, [anchor]);

    useEffect(() => {
        returnTo.current = document.activeElement instanceof HTMLElement ? document.activeElement : null;

        const onKeyDown = (event: KeyboardEvent) => {
            if (event.key === "Escape") {
                putBackEvent();
            }
        };
        const onPointerDown = (event: PointerEvent) => {
            if (event.target instanceof Node && panelRef.current?.contains(event.target)) {
                return;
            }

            close();
        };

        document.addEventListener("keydown", onKeyDown);
        document.addEventListener("pointerdown", onPointerDown);

        return () => {
            document.removeEventListener("keydown", onKeyDown);
            document.removeEventListener("pointerdown", onPointerDown);
        };
    }, []);

    useEffect(() => {
        if (placed) {
            closeRef.current?.focus({ preventScroll: true });
        }
    }, [placed]);

    return createPortal(
        <div
            ref={panelRef}
            role="dialog"
            aria-labelledby={labelledBy}
            className={styles.lifted}
            style={place ?? { visibility: "hidden" }}
        >
            {children}
            <div className={styles.actions}>
                {footer}
                <Button ref={closeRef} size="small" onClick={putBack}>
                    Close
                </Button>
            </div>
        </div>,
        document.body,
    );
}
