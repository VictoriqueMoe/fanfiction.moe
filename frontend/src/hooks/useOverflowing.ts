import { type RefObject, useLayoutEffect, useRef, useState } from "react";

export function useOverflowing<T extends HTMLElement>(content: string): [RefObject<T | null>, boolean] {
    const ref = useRef<T>(null);
    const [overflowing, setOverflowing] = useState(false);

    useLayoutEffect(() => {
        const element = ref.current;
        if (element === null) {
            return;
        }

        const measure = () => {
            setOverflowing(element.scrollHeight > element.clientHeight || element.scrollWidth > element.clientWidth);
        };

        const resizes = new ResizeObserver(measure);
        resizes.observe(element);
        measure();

        return () => {
            resizes.disconnect();
        };
    }, [content]);

    return [ref, overflowing];
}
