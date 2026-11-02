import { Link } from "react-router";
import styles from "./CatalogueDrawer.module.css";

export type CatalogueDrawerProps = {
    to: string;
    name: string;
    count: string;
};

export function CatalogueDrawer({ to, name, count }: CatalogueDrawerProps) {
    return (
        <Link to={to} className={styles.drawer}>
            <span className={styles.label}>{name}</span>
            <span aria-hidden="true" className={styles.handle} />
            <span className={styles.count}>{count}</span>
        </Link>
    );
}
