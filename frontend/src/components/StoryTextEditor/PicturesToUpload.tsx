import { useId, useRef, useState } from "react";
import { PICTURE_TYPES } from "../../domain/attachments";
import type { WaitingPicture } from "../../domain/storyPictures";
import { Button } from "../Button/Button";
import styles from "./StoryTextEditor.module.css";

export type PicturesToUploadProps = {
    pictures: readonly WaitingPicture[];
    onUpload: (picture: WaitingPicture, file: File) => void;
    onLeaveOut: (picture: WaitingPicture) => void;
};

const LINK_REL = "noopener noreferrer nofollow ugc";

function siteOf(source: string): string {
    try {
        return new URL(source).hostname;
    } catch {
        return source;
    }
}

export function PicturesToUpload({ pictures, onUpload, onLeaveOut }: PicturesToUploadProps) {
    const headingId = useId();
    const picker = useRef<HTMLInputElement>(null);
    const [target, setTarget] = useState<WaitingPicture | null>(null);

    return (
        <section className={styles.waiting} aria-labelledby={headingId}>
            <h3 id={headingId} className={styles.waitingTitle}>
                Pictures to upload ({pictures.length})
            </h3>
            <p className={styles.help}>
                These pictures linked to other sites or could not be brought in, so readers do not see them yet. Upload
                each one, or leave it out.
            </p>
            <ol className={styles.waitingList}>
                {pictures.map(picture => (
                    <li key={`${picture.source}\n${picture.alt}\n${picture.occurrence}`} className={styles.waitingItem}>
                        <span className={styles.waitingName} dir="auto">
                            {picture.alt === "" ? "A picture with no description" : picture.alt}
                        </span>
                        {picture.source !== "" && (
                            <a href={picture.source} target="_blank" rel={LINK_REL} className={styles.waitingSource}>
                                See the original on {siteOf(picture.source)}
                            </a>
                        )}
                        <span className={styles.waitingActions}>
                            <Button
                                size="small"
                                onClick={() => {
                                    setTarget(picture);
                                    picker.current?.click();
                                }}
                            >
                                Upload
                            </Button>
                            <Button
                                size="small"
                                variant="ghost"
                                onClick={() => {
                                    onLeaveOut(picture);
                                }}
                            >
                                Leave it out
                            </Button>
                        </span>
                    </li>
                ))}
            </ol>
            <input
                ref={picker}
                type="file"
                accept={PICTURE_TYPES.join(",")}
                hidden
                onChange={event => {
                    const file = event.target.files?.[0];
                    event.target.value = "";
                    if (file !== undefined && target !== null) {
                        onUpload(target, file);
                    }
                    setTarget(null);
                }}
            />
        </section>
    );
}
