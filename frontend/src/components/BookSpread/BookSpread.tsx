import type { ReactNode } from "react";
import { Button } from "../Button/Button";
import { PageJump } from "../PageJump/PageJump";
import styles from "./BookSpread.module.css";
import { type BookSpreadOptions, type SpreadPlace, useBookSpread } from "./useBookSpread";

export type { SpreadEntrance, SpreadPlace } from "./useBookSpread";

export type BookSpreadProps = BookSpreadOptions & {
    children: ReactNode;
    ending: ReactNode;
    footer: (place: SpreadPlace, pageJump: ReactNode) => ReactNode;
};

export function BookSpread({ children, ending, entrance, onBeforeFirst, onAfterLast, footer }: BookSpreadProps) {
    const {
        paperRef,
        viewportRef,
        columnsRef,
        shown,
        spreads,
        balanced,
        facingPageEmpty,
        offset,
        place,
        pageLabel,
        canGoBack,
        canGoOn,
        turn,
        goTo,
    } = useBookSpread({ entrance, onBeforeFirst, onAfterLast });

    return (
        <div className={styles.book}>
            <div className={styles.spread}>
                <Button
                    className={`${styles.turn} ${styles.previous}`}
                    aria-label={shown === 0 ? "Previous chapter" : "Previous pages"}
                    disabled={!canGoBack}
                    onClick={() => {
                        turn(-1);
                    }}
                >
                    <svg aria-hidden="true" viewBox="0 0 14 14">
                        <path d="M9 2L4 7l5 5" />
                    </svg>
                </Button>
                <div ref={paperRef} className={styles.paper}>
                    <div ref={viewportRef} className={styles.viewport}>
                        <div
                            ref={columnsRef}
                            className={balanced ? `${styles.columns} ${styles.balanced}` : styles.columns}
                            style={{ transform: `translateX(${offset}px)` }}
                        >
                            {children}
                        </div>
                    </div>
                    {facingPageEmpty && <div className={styles.ending}>{ending}</div>}
                </div>
                <Button
                    className={`${styles.turn} ${styles.next}`}
                    aria-label={shown === spreads - 1 ? "Next chapter" : "Next pages"}
                    disabled={!canGoOn}
                    onClick={() => {
                        turn(1);
                    }}
                >
                    <svg aria-hidden="true" viewBox="0 0 14 14">
                        <path d="M5 2l5 5-5 5" />
                    </svg>
                </Button>
            </div>
            {footer(place, <PageJump label={pageLabel} pages={place.pages} onJump={goTo} />)}
        </div>
    );
}
