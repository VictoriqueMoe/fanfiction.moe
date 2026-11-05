import { useLinkPreview } from "../../hooks/queries/giphy";
import styles from "./LinkPreviewCard.module.css";

export type LinkPreviewCardProps = {
    url: string;
};

const LINK_REL = "noopener noreferrer nofollow ugc";

export function LinkPreviewCard({ url }: LinkPreviewCardProps) {
    const { preview } = useLinkPreview(url);

    if (preview === null || preview.type === "") {
        return null;
    }

    if (preview.type === "youtube" && preview.video_id !== undefined) {
        return (
            <div className={styles.video}>
                <iframe
                    src={`https://www.youtube-nocookie.com/embed/${encodeURIComponent(preview.video_id)}`}
                    title="YouTube video"
                    loading="lazy"
                    allow="encrypted-media; picture-in-picture"
                    allowFullScreen
                />
            </div>
        );
    }

    if (preview.type === "image") {
        return (
            <a href={url} target="_blank" rel={LINK_REL} className={styles.image}>
                <img src={url} alt="" loading="lazy" />
            </a>
        );
    }

    if (preview.type === "video") {
        return (
            <video className={styles.media} src={url} controls preload="metadata">
                <a href={url}>Open the video</a>
            </video>
        );
    }

    return (
        <a href={url} target="_blank" rel={LINK_REL} className={styles.card}>
            {preview.image !== undefined && <img src={preview.image} alt="" loading="lazy" className={styles.thumb} />}
            <span className={styles.text}>
                {preview.site_name !== undefined && <span className={styles.site}>{preview.site_name}</span>}
                {preview.title !== undefined && (
                    <span className={styles.title} dir="auto">
                        {preview.title}
                    </span>
                )}
                {preview.description !== undefined && (
                    <span className={styles.description} dir="auto">
                        {preview.description}
                    </span>
                )}
            </span>
        </a>
    );
}
