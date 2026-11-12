import { useEffect, useState } from "react";
import { useTheme } from "../../../hooks/useTheme";

export function useCompactHeader(): [boolean, (needed: number) => void] {
    const { font, textSize } = useTheme();
    const [needed, setNeeded] = useState<number | null>(null);
    const [width, setWidth] = useState(() => document.documentElement.clientWidth);
    const [measuredFor, setMeasuredFor] = useState(`${font}:${textSize}`);

    if (measuredFor !== `${font}:${textSize}`) {
        setMeasuredFor(`${font}:${textSize}`);
        setNeeded(null);
    }

    useEffect(() => {
        const onResize = () => {
            setWidth(document.documentElement.clientWidth);
        };

        window.addEventListener("resize", onResize);

        return () => {
            window.removeEventListener("resize", onResize);
        };
    }, []);

    return [needed !== null && width < needed, setNeeded];
}
