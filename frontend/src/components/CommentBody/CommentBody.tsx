import { useCallback, useState } from "react";
import { bodySegments, previewLinks } from "../../domain/commentBody";
import type { MediaItem } from "../../types/api";
import { AuthorLink } from "../AuthorLink/AuthorLink";
import { Button } from "../Button/Button";
import { Lightbox } from "../Lightbox/Lightbox";
import { LinkPreviewCard } from "../LinkPreviewCard/LinkPreviewCard";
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
    const segments = bodySegments(body);
    const previews = previewLinks(segments);

    return (
        <div className={styles.body}>
            <p className={styles.text} dir="auto">
                {segments.map((segment, position) => {
                    if (segment.kind === "text") {
                        return <span key={position}>{segment.text}</span>;
                    }

                    if (segment.kind === "mention") {
                        return (
                            <span key={position} className={styles.mention}>
                                @<AuthorLink author={{ username: segment.username, display_name: "" }} />
                            </span>
                        );
                    }

                    if (segment.kind === "gif") {
                        return <img key={position} src={segment.url} alt="GIF" loading="lazy" className={styles.gif} />;
                    }

                    return (
                        <a key={position} href={segment.url} target="_blank" rel="noopener noreferrer nofollow ugc">
                            {segment.url}
                        </a>
                    );
                })}
            </p>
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
