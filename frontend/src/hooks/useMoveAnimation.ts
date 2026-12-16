import { useEffect, useLayoutEffect, useRef } from "react";

const MOVE_MS = 350;
const MOVE_EASING = "cubic-bezier(0.2, 0.8, 0.2, 1)";
const FLASH_MS = 1200;

type Pending = {
    key: string;
    placed: boolean;
    rects: Map<string, DOMRect>;
};

type Returning = {
    key: string;
    element: Element | null;
};

export type MoveAnimation<T extends HTMLElement> = {
    track: (key: string) => (element: T | null) => void;
    remember: (key: string, placed?: boolean) => void;
    forget: () => void;
};

function focusable(element: Element | null | undefined): element is HTMLElement {
    return element instanceof HTMLElement && element.isConnected && !element.matches(":disabled");
}

export function useMoveAnimation<T extends HTMLElement>(order: readonly string[], busy: boolean): MoveAnimation<T> {
    const items = useRef(new Map<string, T>());
    const pending = useRef<Pending | null>(null);
    const returning = useRef<Returning | null>(null);
    const shown = order.join(",");

    useLayoutEffect(() => {
        const move = pending.current;
        if (move === null) {
            return;
        }

        pending.current = null;

        if (matchMedia("(prefers-reduced-motion: reduce)").matches) {
            return;
        }

        for (const [key, element] of items.current) {
            const from = move.rects.get(key);
            if (from === undefined || (move.placed && key === move.key)) {
                continue;
            }

            const to = element.getBoundingClientRect();
            const dx = from.left - to.left;
            const dy = from.top - to.top;
            if (dx !== 0 || dy !== 0) {
                element.animate([{ transform: `translate(${dx}px, ${dy}px)` }, { transform: "none" }], {
                    duration: MOVE_MS,
                    easing: MOVE_EASING,
                });
            }
        }

        const moved = items.current.get(move.key);
        if (moved !== undefined) {
            const accent = getComputedStyle(moved).getPropertyValue("--colour-accent");
            moved.animate(
                [
                    { boxShadow: `0 0 0 0.2em ${accent}` },
                    { boxShadow: `0 0 0 0.2em ${accent}`, offset: 0.6 },
                    { boxShadow: "0 0 0 0.2em transparent" },
                ],
                { duration: FLASH_MS, easing: MOVE_EASING },
            );
        }
    }, [shown]);

    useEffect(() => {
        const target = returning.current;
        if (busy || target === null) {
            return;
        }

        returning.current = null;

        const story = items.current.get(target.key);
        const next = focusable(target.element)
            ? target.element
            : (story?.querySelector<HTMLElement>("button:not(:disabled)") ?? story);
        next?.focus();
    }, [busy, shown]);

    return {
        track: key => element => {
            if (element === null) {
                items.current.delete(key);
                return;
            }

            items.current.set(key, element);
        },
        remember: (key, placed = false) => {
            const rects = new Map<string, DOMRect>();
            for (const [item, element] of items.current) {
                rects.set(item, element.getBoundingClientRect());
            }

            pending.current = { key, placed, rects };
            returning.current = { key, element: document.activeElement };
        },
        forget: () => {
            pending.current = null;
        },
    };
}
