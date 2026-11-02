import styles from "./LibraryLogo.module.css";

export function LibraryLogo() {
    return (
        <svg aria-hidden="true" className={styles.logo} viewBox="0 0 34 34" fill="none">
            <path className={styles.pageA} d="M5 9c4-2 8-2 12 1v19c-4-3-8-3-12-1z" />
            <path className={styles.pageB} d="M17 10c4-3 8-3 12-1v19c-4-2-8-2-12 1z" />
            <path className={styles.pen} d="M24 3l5 5-9 9-6 1 1-6z" />
        </svg>
    );
}
