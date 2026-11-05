import type { ReactNode } from "react";
import { Tape } from "../library/Tape/Tape";
import styles from "./StatusPage.module.css";

export type StatusPageProps = {
    title: string;
    standalone?: boolean;
    children: ReactNode;
    actions?: ReactNode;
};

export function StatusPage({ title, standalone = false, children, actions }: StatusPageProps) {
    const Wrapper = standalone ? "main" : "div";

    return (
        <Wrapper className={standalone ? `${styles.page} ${styles.standalone}` : styles.page}>
            <div className={styles.card}>
                <Tape />
                <h1 className={styles.title}>{title}</h1>
                <div className={styles.body}>{children}</div>
                {actions && <div className={styles.actions}>{actions}</div>}
            </div>
        </Wrapper>
    );
}
