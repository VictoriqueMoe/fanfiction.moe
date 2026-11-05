import type { ReactNode } from "react";
import { Link } from "react-router";
import { WavyUnderline } from "../WavyUnderline/WavyUnderline";
import styles from "./PageTitle.module.css";

export type PageCrumb = {
    to: string;
    label: string;
};

export type PageTitleProps = {
    title: ReactNode;
    lede?: ReactNode;
    crumbs?: readonly PageCrumb[];
    actions?: ReactNode;
};

export function PageTitle({ title, lede, crumbs = [], actions }: PageTitleProps) {
    return (
        <header className={styles.header}>
            {crumbs.length > 0 && (
                <nav aria-label="Breadcrumb">
                    <ol className={styles.crumbs}>
                        {crumbs.map(crumb => (
                            <li key={crumb.to}>
                                <Link to={crumb.to} dir="auto">
                                    {crumb.label}
                                </Link>
                            </li>
                        ))}
                    </ol>
                </nav>
            )}
            <div className={styles.row}>
                <div className={styles.heading}>
                    <h1 className={styles.title} dir="auto">
                        {title}
                        <WavyUnderline tone={1} />
                    </h1>
                    {lede !== undefined && <p className={styles.lede}>{lede}</p>}
                </div>
                {actions !== undefined && <div className={styles.actions}>{actions}</div>}
            </div>
        </header>
    );
}
