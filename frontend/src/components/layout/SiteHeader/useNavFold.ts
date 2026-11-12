import { type RefObject, useLayoutEffect, useState } from "react";
import { useTheme } from "../../../hooks/useTheme";

export function useNavFold(
    headerRef: RefObject<HTMLElement | null>,
    total: number,
    onOverflow: (needed: number) => void,
): number {
    const { font, textSize } = useTheme();
    const [shown, setShown] = useState(total);
    const [resized, setResized] = useState(0);
    const [measuredFor, setMeasuredFor] = useState(`${font}:${textSize}`);

    if (measuredFor !== `${font}:${textSize}`) {
        setMeasuredFor(`${font}:${textSize}`);
        setShown(total);
    }

    useLayoutEffect(() => {
        const header = headerRef.current;
        if (header === null) {
            return;
        }

        const fold = () => {
            if (header.scrollWidth <= header.clientWidth) {
                return;
            }

            if (shown > 1) {
                setShown(shown - 1);
                return;
            }

            onOverflow(header.scrollWidth);
        };

        fold();
    }, [headerRef, shown, resized, measuredFor, onOverflow]);

    useLayoutEffect(() => {
        const header = headerRef.current;
        if (header === null) {
            return;
        }

        const resizes = new ResizeObserver(() => {
            setShown(total);
            setResized(count => count + 1);
        });
        resizes.observe(header);

        return () => {
            resizes.disconnect();
        };
    }, [headerRef, total]);

    return shown;
}
