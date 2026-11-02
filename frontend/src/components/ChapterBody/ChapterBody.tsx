import DOMPurify from "dompurify";
import { useMemo } from "react";
import styles from "./ChapterBody.module.css";

export type ChapterBodyProps = {
    html: string;
};

export function ChapterBody({ html }: ChapterBodyProps) {
    const safe = useMemo(() => DOMPurify.sanitize(html, { ADD_ATTR: ["target"] }), [html]);

    return <div className={styles.body} dir="auto" dangerouslySetInnerHTML={{ __html: safe }} />;
}
