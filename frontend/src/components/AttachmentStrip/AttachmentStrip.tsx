import { useEffect, useMemo } from "react";
import { Button } from "../Button/Button";
import styles from "./AttachmentStrip.module.css";

export type AttachmentStripProps = {
    files: readonly File[];
    onRemove: (file: File) => void;
};

export function AttachmentStrip({ files, onRemove }: AttachmentStripProps) {
    const previews = useMemo(() => files.map(file => URL.createObjectURL(file)), [files]);

    useEffect(
        () => () => {
            for (const url of previews) {
                URL.revokeObjectURL(url);
            }
        },
        [previews],
    );

    if (files.length === 0) {
        return null;
    }

    return (
        <ul className={styles.strip} aria-label="Pictures to attach">
            {files.map((file, position) => (
                <li key={previews[position]} className={styles.thumb}>
                    <img className={styles.image} src={previews[position]} alt={file.name} />
                    <Button
                        variant="secondary"
                        size="small"
                        className={styles.remove}
                        aria-label={`Remove ${file.name}`}
                        onClick={() => {
                            onRemove(file);
                        }}
                    >
                        {"✕"}
                    </Button>
                </li>
            ))}
        </ul>
    );
}
