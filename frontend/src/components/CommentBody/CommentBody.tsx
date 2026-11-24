import { useCallback, useMemo, useState } from "react";
import { simpleTextLinks } from "../../domain/simpleText";
import type { MediaItem } from "../../types/api";
import { Button } from "../Button/Button";
import { Lightbox } from "../Lightbox/Lightbox";
import { LinkPreviewCard } from "../LinkPreviewCard/LinkPreviewCard";
import { SimpleText } from "../SimpleText/SimpleText";
import styles from "./CommentBody.module.css";

export type CommentBodyProps = {
    body: string;
    media: readonly MediaItem[];
};

export function CommentBody({ body, media }: CommentBodyProps) {
    const [opened, setOpened] = useState<MediaItem | null>(null);
    const closeLightbox = useCallback(() => {
        setOpened(null);
    }, []);
    const previews = useMemo(() => simpleTextLinks(body), [body]);

    return (
        <div className={styles.body}>
            {body !== "" && <SimpleText html={body} />}
            {previews.length > 0 && (
                <div className={styles.previews}>
                    {previews.map(url => (
                        <LinkPreviewCard key={url} url={url} />
                    ))}
                </div>
            )}
            {media.length > 0 && (
                <ul className={styles.media} aria-label="Attachments">
                    {media.map(item => (
                        <li key={item.id}>
                            <Button
                                variant="ghost"
                                className={styles.open}
                                aria-label={`Open ${item.filename ?? "attached picture"}`}
                                onClick={() => {
                                    setOpened(item);
                                }}
                            >
                                <img
                                    src={item.media_url}
                                    alt={item.filename ?? "Attached picture"}
                                    loading="lazy"
                                    className={styles.attachment}
                                />
                            </Button>
                        </li>
                    ))}
                </ul>
            )}
            {opened !== null && (
                <Lightbox src={opened.media_url} alt={opened.filename ?? "Attached picture"} onClose={closeLightbox} />
            )}
        </div>
    );
}
