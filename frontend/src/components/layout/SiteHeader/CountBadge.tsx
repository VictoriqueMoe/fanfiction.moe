import styles from "./CountBadge.module.css";

export type CountBadgeProps = {
    count: number;
};

export function CountBadge({ count }: CountBadgeProps) {
    return (
        <span className={styles.badge} aria-hidden="true">
            {count > 99 ? "99+" : String(count)}
        </span>
    );
}
