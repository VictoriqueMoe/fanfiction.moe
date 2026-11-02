import type { ReactNode } from "react";
import { Link } from "react-router";
import styles from "./TextLink.module.css";

export type TextLinkTone = "default" | "muted";

export type TextLinkProps = {
    to: string;
    state?: unknown;
    tone?: TextLinkTone;
    children: ReactNode;
};

export function TextLink({ to, state, tone = "default", children }: TextLinkProps) {
    return (
        <Link to={to} state={state} className={tone === "muted" ? `${styles.link} ${styles.muted}` : styles.link}>
            {children}
        </Link>
    );
}
