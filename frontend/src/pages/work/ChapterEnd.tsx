import { useEffect, useEffectEvent, useRef } from "react";

export type ChapterEndProps = {
    onReach: () => void;
};

function picturesAboveLoaded(chapter: Element, end: Element): boolean {
    return Array.from(chapter.querySelectorAll("img")).every(
        picture => picture.complete || (picture.compareDocumentPosition(end) & Node.DOCUMENT_POSITION_FOLLOWING) === 0,
    );
}

export function ChapterEnd({ onReach }: ChapterEndProps) {
    const endRef = useRef<HTMLDivElement>(null);
    const reach = useEffectEvent(onReach);

    useEffect(() => {
        const end = endRef.current;
        const chapter = end?.parentElement;
        if (end === null || chapter === null || chapter === undefined) {
            return;
        }

        let inView = false;
        const check = () => {
            if (inView && picturesAboveLoaded(chapter, end)) {
                reach();
            }
        };

        const watcher = new IntersectionObserver(entries => {
            inView = entries.some(entry => entry.isIntersecting);
            check();
        });
        watcher.observe(end);
        chapter.addEventListener("load", check, true);
        chapter.addEventListener("error", check, true);

        return () => {
            watcher.disconnect();
            chapter.removeEventListener("load", check, true);
            chapter.removeEventListener("error", check, true);
        };
    }, []);

    return <div ref={endRef} aria-hidden="true" />;
}
