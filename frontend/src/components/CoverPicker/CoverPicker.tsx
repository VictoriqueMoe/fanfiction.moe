import { useEffect, useId, useMemo, useRef } from "react";
import { PICTURE_TYPES } from "../../domain/attachments";
import type { CoverChoice } from "../../domain/posting";
import { Button } from "../Button/Button";
import { Polaroid } from "../library/Polaroid/Polaroid";
import styles from "./CoverPicker.module.css";

export type CoverPickerProps = {
    current: string | null;
    value: CoverChoice;
    onChange: (cover: CoverChoice) => void;
};

export function CoverPicker({ current, value, onChange }: CoverPickerProps) {
    const picker = useRef<HTMLInputElement>(null);
    const pickerId = useId();
    const chosen = value.kind === "replace" ? value.file : null;
    const preview = useMemo(() => (chosen === null ? null : URL.createObjectURL(chosen)), [chosen]);

    useEffect(
        () => () => {
            if (preview !== null) {
                URL.revokeObjectURL(preview);
            }
        },
        [preview],
    );

    const shown = value.kind === "remove" ? null : (preview ?? current);

    return (
        <div className={styles.picker}>
            <p className={styles.hint}>
                Shown on the story&apos;s page, on its cards and in link previews when it is shared. PNG, JPEG, GIF or
                WebP. Tall pictures fit best.
            </p>
            {shown === null ? (
                <p className={styles.hint}>
                    {value.kind === "remove" ? "The cover is taken off when you save the story." : "No cover yet."}
                </p>
            ) : (
                <Polaroid src={shown} fastener="tape" className={styles.polaroid} />
            )}
            {chosen !== null && (
                <p className={styles.hint}>{chosen.name} becomes the cover when you post or save the story.</p>
            )}
            <div className={styles.actions}>
                <Button
                    aria-controls={pickerId}
                    onClick={() => {
                        picker.current?.click();
                    }}
                >
                    {shown === null ? "Add a cover" : "Change the cover"}
                </Button>
                {shown !== null && (
                    <Button
                        variant="ghost"
                        onClick={() => {
                            onChange(current === null ? { kind: "keep" } : { kind: "remove" });
                        }}
                    >
                        Remove the cover
                    </Button>
                )}
                {value.kind !== "keep" && current !== null && (
                    <Button
                        variant="ghost"
                        onClick={() => {
                            onChange({ kind: "keep" });
                        }}
                    >
                        {value.kind === "remove" ? "Keep the cover" : "Keep the old cover"}
                    </Button>
                )}
                <input
                    ref={picker}
                    id={pickerId}
                    type="file"
                    accept={PICTURE_TYPES.join(",")}
                    hidden
                    onChange={event => {
                        const file = event.target.files?.[0];
                        event.target.value = "";
                        if (file !== undefined) {
                            onChange({ kind: "replace", file });
                        }
                    }}
                />
            </div>
        </div>
    );
}
