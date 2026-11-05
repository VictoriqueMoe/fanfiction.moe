import { type ReactNode, useId, useState } from "react";
import { Button } from "../../Button/Button";
import styles from "./SlipLayout.module.css";

export type SlipLayoutProps = {
    title: string;
    toggleLabel: string;
    slip: ReactNode;
    children: ReactNode;
};

export function SlipLayout({ title, toggleLabel, slip, children }: SlipLayoutProps) {
    const [open, setOpen] = useState(false);
    const id = useId();

    return (
        <div className={styles.layout}>
            <aside aria-labelledby={`${id}-title`} className={styles.slip}>
                <div className={styles.head}>
                    <h2 id={`${id}-title`} className={styles.title}>
                        {title}
                    </h2>
                    <span className={styles.toggle}>
                        <Button
                            size="small"
                            variant="ghost"
                            aria-expanded={open}
                            aria-controls={id}
                            onClick={() => {
                                setOpen(!open);
                            }}
                        >
                            {open ? "Hide" : toggleLabel}
                        </Button>
                    </span>
                </div>
                <div id={id} data-open={open} className={styles.body}>
                    {slip}
                </div>
            </aside>
            <div className={styles.main}>{children}</div>
        </div>
    );
}
