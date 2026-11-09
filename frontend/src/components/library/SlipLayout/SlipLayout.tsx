import { type ReactNode, useId, useState } from "react";
import { LocalStorage, STORAGE_KEYS } from "../../../platform/localStore";
import { Button } from "../../Button/Button";
import styles from "./SlipLayout.module.css";

export type SlipLayoutProps = {
    list: string;
    title: string;
    toggleLabel: string;
    slip: ReactNode;
    children: ReactNode;
};

export function SlipLayout({ list, title, toggleLabel, slip, children }: SlipLayoutProps) {
    const [open, setOpen] = useState(false);
    const [collapsed, setCollapsed] = useState(
        () => LocalStorage.getJSON<boolean>(STORAGE_KEYS.SLIP_COLLAPSED(list)) === true,
    );
    const id = useId();

    return (
        <div data-collapsed={collapsed} className={styles.layout}>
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
                    <span className={styles.collapse}>
                        <Button
                            size="small"
                            variant="ghost"
                            className={styles.collapseButton}
                            aria-expanded={!collapsed}
                            aria-controls={id}
                            onClick={() => {
                                setCollapsed(!collapsed);
                                LocalStorage.setJSON(STORAGE_KEYS.SLIP_COLLAPSED(list), !collapsed);
                            }}
                        >
                            {collapsed ? toggleLabel : "Collapse"}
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
