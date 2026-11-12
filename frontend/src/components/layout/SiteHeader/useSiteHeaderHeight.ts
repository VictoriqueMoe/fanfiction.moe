import { type RefObject, useLayoutEffect } from "react";

export function useSiteHeaderHeight(headerRef: RefObject<HTMLElement | null>) {
    useLayoutEffect(() => {
        const header = headerRef.current;
        if (header === null) {
            return;
        }

        const publish = () => {
            document.documentElement.style.setProperty("--site-header-height", `${header.offsetHeight}px`);
        };

        const resizes = new ResizeObserver(publish);
        resizes.observe(header);
        publish();

        return () => {
            resizes.disconnect();
            document.documentElement.style.removeProperty("--site-header-height");
        };
    }, [headerRef]);
}
