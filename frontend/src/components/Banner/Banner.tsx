import { type ReactNode, useEffect, useRef } from "react";
import styles from "./Banner.module.css";

export type BannerTone = "info" | "success" | "warning" | "danger";

export type BannerProps = {
    tone: BannerTone;
    title?: ReactNode;
    children: ReactNode;
    takeFocus?: boolean;
};

export function Banner({ tone, title, children, takeFocus = false }: BannerProps) {
    const ref = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (takeFocus) {
            ref.current?.focus();
        }
    }, [takeFocus, children]);

    return (
        <div
            ref={ref}
            className={`${styles.banner} ${styles[tone]}`}
            role={tone === "danger" ? "alert" : "status"}
            tabIndex={takeFocus ? -1 : undefined}
        >
            {title && <p className={styles.title}>{title}</p>}
            <div dir="auto">{children}</div>
        </div>
    );
}
