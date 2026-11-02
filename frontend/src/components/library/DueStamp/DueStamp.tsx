import type { PropsWithChildren } from "react";
import styles from "./DueStamp.module.css";

export function DueStamp({ children }: PropsWithChildren) {
    return <span className={styles.due}>{children}</span>;
}
