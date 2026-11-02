import styles from "./ProgressBar.module.css";

export type ProgressBarProps = {
    percent: number;
    label: string;
};

export function ProgressBar({ percent, label }: ProgressBarProps) {
    return <progress className={styles.bar} max={100} value={percent} aria-label={label} />;
}
