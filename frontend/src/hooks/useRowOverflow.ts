import { type RefObject, useLayoutEffect, useRef, useState } from "react";

export type RowOverflow = {
    hidden: number;
    height: number | null;
};

const NOTHING_HIDDEN: RowOverflow = { hidden: 0, height: null };

export function useRowOverflow<T extends HTMLElement>(content: string): [RefObject<T | null>, RowOverflow] {
    const ref = useRef<T>(null);
    const [row, setRow] = useState<RowOverflow>(NOTHING_HIDDEN);

    useLayoutEffect(() => {
        const element = ref.current;
        if (element === null) {
            return;
        }

        const measure = () => {
            const items = Array.from(element.children).filter(child => child instanceof HTMLElement);
            const first = items[0];
            if (first === undefined) {
                setRow(NOTHING_HIDDEN);
                return;
            }

            const nextRow = first.offsetTop + first.offsetHeight;
            const firstRow = items.filter(item => item.offsetTop < nextRow);
            const hidden = items.length - firstRow.length;
            const height = Math.max(...firstRow.map(item => item.offsetTop + item.offsetHeight)) - first.offsetTop;

            setRow(previous =>
                previous.hidden === hidden && previous.height === height ? previous : { hidden, height },
            );
        };

        const resizes = new ResizeObserver(measure);
        resizes.observe(element);
        measure();

        return () => {
            resizes.disconnect();
        };
    }, [content]);

    return [ref, row];
}
