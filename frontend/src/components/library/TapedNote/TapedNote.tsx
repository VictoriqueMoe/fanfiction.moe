import type { ReactNode } from "react";
import { Tape } from "../Tape/Tape";
import styles from "./TapedNote.module.css";

export type TapedNoteProps = {
    tone: "butter" | "mint" | "taro";
    children: ReactNode;
    className?: string;
};

export function TapedNote({ tone, children, className }: TapedNoteProps) {
    return (
        <div className={[styles.note, styles[tone], className].filter(Boolean).join(" ")}>
            <Tape />
            {children}
        </div>
    );
}
