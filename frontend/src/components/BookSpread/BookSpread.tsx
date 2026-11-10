import { type ReactNode, useEffect, useLayoutEffect, useRef, useState } from "react";
import { Button } from "../Button/Button";
import { PageJump } from "../PageJump/PageJump";
import { type PageSnapshot, playPageTurn, snapshotPage, type TurnDirection } from "../PageTurn/pageTurn";
import styles from "./BookSpread.module.css";

export type SpreadPlace = {
    firstPage: number;
    lastPage: number;
    pages: number;
    fraction: number;
};

export type SpreadEntrance = {
    from: PageSnapshot;
    direction: TurnDirection;
};

export type BookSpreadProps = {
    children: ReactNode;
    ending: ReactNode;
    entrance?: SpreadEntrance;
    onBeforeFirst?: (leaving: PageSnapshot) => void;
    onAfterLast?: (leaving: PageSnapshot) => void;
    footer: (place: SpreadPlace, pageJump: ReactNode) => ReactNode;
};

type Measure = {
    step: number;
    perSpread: number;
    pages: number;
};

const SINGLE_PAGE: Measure = { step: 0, perSpread: 1, pages: 1 };

const LAST_SPREAD = Number.MAX_SAFE_INTEGER;

function isTyping(target: EventTarget | null): boolean {
    return (
        target instanceof HTMLElement &&
        (target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(target.tagName))
    );
}

function measureSpread(viewport: HTMLElement, columns: HTMLElement): Measure {
    const style = getComputedStyle(columns);
    const gap = Number.parseFloat(style.columnGap) || 0;
    const perSpread = Number(style.columnCount) || 1;
    const width = viewport.clientWidth;
    const column = (width - gap * (perSpread - 1)) / perSpread;

    const text = document.createRange();
    text.selectNodeContents(columns);
    const used = text.getBoundingClientRect().right - columns.getBoundingClientRect().left;
    const pages = Math.max(1, Math.ceil(used / (column + gap)));

    return { step: width + gap, perSpread, pages };
}

export function BookSpread({ children, ending, entrance, onBeforeFirst, onAfterLast, footer }: BookSpreadProps) {
    const paperRef = useRef<HTMLDivElement>(null);
    const viewportRef = useRef<HTMLDivElement>(null);
    const columnsRef = useRef<HTMLDivElement>(null);
    const pendingTurn = useRef<SpreadEntrance | undefined>(entrance);
    const stopTurn = useRef<(() => void) | null>(null);
    const [measured, setMeasured] = useState<Measure | null>(null);
    const [spread, setSpread] = useState(entrance?.direction === "back" ? LAST_SPREAD : 0);
    const measure = measured ?? SINGLE_PAGE;
    const spreads = Math.max(1, Math.ceil(measure.pages / measure.perSpread));
    const shown = Math.min(spread, spreads - 1);
    const balanced = measured !== null && measured.pages <= measured.perSpread;
    const facingPageEmpty = measured !== null && shown === spreads - 1 && measured.pages % measured.perSpread !== 0;

    useLayoutEffect(() => {
        const viewport = viewportRef.current;
        const columns = columnsRef.current;
        if (viewport === null || columns === null) {
            return;
        }

        const remeasure = () => {
            setMeasured(measureSpread(viewport, columns));
        };

        const resizes = new ResizeObserver(remeasure);
        resizes.observe(viewport);

        const edits = new MutationObserver(remeasure);
        edits.observe(columns, { childList: true, subtree: true, characterData: true, attributes: true });

        document.fonts.ready.then(remeasure).catch(remeasure);
        remeasure();

        return () => {
            resizes.disconnect();
            edits.disconnect();
        };
    }, []);

    useLayoutEffect(() => {
        const pending = pendingTurn.current;
        const paper = paperRef.current;
        const viewport = viewportRef.current;
        if (pending === undefined || measured === null || paper === null || viewport === null) {
            return;
        }

        pendingTurn.current = undefined;
        stopTurn.current?.();
        stopTurn.current = playPageTurn(
            paper,
            viewport,
            pending.from,
            pending.direction,
            measured.perSpread > 1 ? "spread" : "single",
        );
    }, [shown, measured]);

    useEffect(() => {
        return () => {
            stopTurn.current?.();
        };
    }, []);

    const turn = (delta: number) => {
        const paper = paperRef.current;
        const viewport = viewportRef.current;
        if (paper === null || viewport === null) {
            return;
        }

        const next = shown + delta;

        if (next < 0) {
            onBeforeFirst?.(snapshotPage(paper, viewport));
            return;
        }

        if (next >= spreads) {
            onAfterLast?.(snapshotPage(paper, viewport));
            return;
        }

        pendingTurn.current = { from: snapshotPage(paper, viewport), direction: delta > 0 ? "forward" : "back" };
        setSpread(next);
    };

    const goTo = (page: number) => {
        const target = Math.min(spreads - 1, Math.max(0, Math.floor((page - 1) / measure.perSpread)));
        if (target !== shown) {
            turn(target - shown);
        }
    };

    useEffect(() => {
        const onKey = (event: KeyboardEvent) => {
            if (isTyping(event.target) || event.altKey || event.ctrlKey || event.metaKey) {
                return;
            }

            if (event.key === "ArrowRight" || event.key === "PageDown") {
                event.preventDefault();
                turn(1);
            }

            if (event.key === "ArrowLeft" || event.key === "PageUp") {
                event.preventDefault();
                turn(-1);
            }
        };

        window.addEventListener("keydown", onKey);

        return () => {
            window.removeEventListener("keydown", onKey);
        };
    });

    const firstPage = shown * measure.perSpread + 1;
    const lastPage = Math.min(measure.pages, firstPage + measure.perSpread - 1);

    return (
        <div className={styles.book}>
            <div className={styles.spread}>
                <Button
                    className={`${styles.turn} ${styles.previous}`}
                    aria-label={shown === 0 ? "Previous chapter" : "Previous pages"}
                    disabled={shown === 0 && onBeforeFirst === undefined}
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
                            style={{ transform: `translateX(${-shown * measure.step}px)` }}
                        >
                            {children}
                        </div>
                    </div>
                    {facingPageEmpty && <div className={styles.ending}>{ending}</div>}
                </div>
                <Button
                    className={`${styles.turn} ${styles.next}`}
                    aria-label={shown === spreads - 1 ? "Next chapter" : "Next pages"}
                    disabled={shown === spreads - 1 && onAfterLast === undefined}
                    onClick={() => {
                        turn(1);
                    }}
                >
                    <svg aria-hidden="true" viewBox="0 0 14 14">
                        <path d="M5 2l5 5-5 5" />
                    </svg>
                </Button>
            </div>
            {footer(
                { firstPage, lastPage, pages: measure.pages, fraction: lastPage / measure.pages },
                <PageJump
                    label={`${firstPage === lastPage ? `Page ${firstPage}` : `Pages ${firstPage} and ${lastPage}`} of ${measure.pages} in this chapter`}
                    pages={measure.pages}
                    onJump={goTo}
                />,
            )}
        </div>
    );
}
