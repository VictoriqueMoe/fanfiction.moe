import { type ReactNode, useRef } from "react";
import { Button } from "../Button/Button";
import { PageJump } from "../PageJump/PageJump";
import styles from "./MobileBookSpread.module.css";
import { type BookSpreadOptions, type SpreadPlace, useBookSpread } from "./useBookSpread";

export type MobileBookSpreadProps = BookSpreadOptions & {
    children: ReactNode;
    footer: (place: SpreadPlace, pageJump: ReactNode) => ReactNode;
};

type Touch = {
    id: number;
    x: number;
    y: number;
    at: number;
};

const SWIPE_DISTANCE = 10;
const SWIPE_SPEED = 0.3;

export function MobileBookSpread({ children, entrance, onBeforeFirst, onAfterLast, footer }: MobileBookSpreadProps) {
    const book = useBookSpread({ entrance, onBeforeFirst, onAfterLast });
    const touch = useRef<Touch | null>(null);

    return (
        <div className={styles.book}>
            <div
                ref={book.paperRef}
                className={styles.paper}
                onPointerDown={event => {
                    if (event.pointerType === "mouse") {
                        return;
                    }

                    touch.current = { id: event.pointerId, x: event.clientX, y: event.clientY, at: event.timeStamp };
                }}
                onPointerUp={event => {
                    const start = touch.current;
                    touch.current = null;
                    if (start === null || start.id !== event.pointerId) {
                        return;
                    }

                    const across = event.clientX - start.x;
                    const down = event.clientY - start.y;
                    const speed = Math.abs(across) / Math.max(1, event.timeStamp - start.at);
                    if (Math.abs(across) < SWIPE_DISTANCE || Math.abs(across) <= Math.abs(down) || speed < SWIPE_SPEED) {
                        return;
                    }

                    book.turn(across < 0 ? 1 : -1);
                }}
                onPointerCancel={() => {
                    touch.current = null;
                }}
            >
                <div ref={book.viewportRef} className={styles.viewport}>
                    <div
                        ref={book.columnsRef}
                        className={styles.columns}
                        style={{ transform: `translateX(${book.offset}px)` }}
                    >
                        {children}
                    </div>
                </div>
            </div>
            <div className={styles.controls}>
                <Button
                    size="small"
                    className={styles.turn}
                    aria-label={book.shown === 0 ? "Previous chapter" : "Previous page"}
                    disabled={!book.canGoBack}
                    onClick={() => {
                        book.turn(-1);
                    }}
                >
                    <svg aria-hidden="true" viewBox="0 0 14 14">
                        <path d="M9 2L4 7l5 5" />
                    </svg>
                </Button>
                <div className={styles.footer}>
                    {footer(book.place, <PageJump label={book.pageLabel} pages={book.place.pages} onJump={book.goTo} />)}
                </div>
                <Button
                    size="small"
                    className={styles.turn}
                    aria-label={book.shown === book.spreads - 1 ? "Next chapter" : "Next page"}
                    disabled={!book.canGoOn}
                    onClick={() => {
                        book.turn(1);
                    }}
                >
                    <svg aria-hidden="true" viewBox="0 0 14 14">
                        <path d="M5 2l5 5-5 5" />
                    </svg>
                </Button>
            </div>
        </div>
    );
}
