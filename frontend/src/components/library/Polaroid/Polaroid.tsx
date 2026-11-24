import type { ReactNode } from "react";
import { Tape } from "../Tape/Tape";
import styles from "./Polaroid.module.css";

export type PolaroidProps = {
    src: string;
    fastener: "clip" | "tape";
    caption?: ReactNode;
    className?: string;
};

export function Polaroid({ src, fastener, caption, className }: PolaroidProps) {
    return (
        <span
            className={[styles.polaroid, caption === undefined ? undefined : styles.captioned, className]
                .filter(Boolean)
                .join(" ")}
        >
            {fastener === "tape" ? (
                <Tape />
            ) : (
                <svg aria-hidden="true" className={styles.clip} viewBox="0 0 14 34">
                    <path d="M4 30V7a3 3 0 0 1 6 0v19a5 5 0 0 1-10 0V9" />
                </svg>
            )}
            <img src={src} alt="" loading="lazy" />
            {caption !== undefined && <span className={styles.caption}>{caption}</span>}
        </span>
    );
}
