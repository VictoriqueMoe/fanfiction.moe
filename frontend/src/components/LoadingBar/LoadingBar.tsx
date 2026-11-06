import styles from "./LoadingBar.module.css";

export type LoadingBarProps = {
    active: boolean;
};

export function LoadingBar({ active }: LoadingBarProps) {
    return (
        <div
            role="progressbar"
            aria-label="Loading"
            aria-hidden={!active}
            data-active={active}
            className={styles.bar}
        />
    );
}
