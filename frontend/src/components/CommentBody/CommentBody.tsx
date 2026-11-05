import { bodySegments, previewLinks } from "../../domain/commentBody";
import type { MediaItem } from "../../types/api";
import { LinkPreviewCard } from "../LinkPreviewCard/LinkPreviewCard";
import styles from "./CommentBody.module.css";

export type CommentBodyProps = {
    body: string;
    media: readonly MediaItem[];
};

export function CommentBody({ body, media }: CommentBodyProps) {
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
                                @{segment.username}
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
                            {item.media_type.startsWith("video") ? (
                                <video src={item.media_url} controls preload="metadata" className={styles.attachment}>
                                    <a href={item.media_url}>Open the video</a>
                                </video>
                            ) : (
                                <a href={item.media_url} target="_blank" rel="noopener noreferrer">
                                    <img
                                        src={item.thumbnail_url ?? item.media_url}
                                        alt={item.filename ?? "Attached picture"}
                                        loading="lazy"
                                        className={styles.attachment}
                                    />
                                </a>
                            )}
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}
