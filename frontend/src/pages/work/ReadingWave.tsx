import styles from "./ReadingWave.module.css";

export type ReadingWaveProps = {
    current: number;
    total: number;
    fraction: number;
};

const WAVE = "M2 5 Q 27 1 52 5 T 102 5 T 152 5 T 202 5 T 252 5 T 302 5 T 352 5 T 398 5";

export function ReadingWave({ current, total, fraction }: ReadingWaveProps) {
    const percent = Math.round(((current - 1 + fraction) / total) * 100);

    return (
        <svg aria-hidden="true" className={styles.wave} viewBox="0 0 400 10" preserveAspectRatio="none">
            <path className={styles.rest} d={WAVE} />
            <path className={styles.done} d={WAVE} pathLength={100} strokeDasharray={`${percent} 100`} />
        </svg>
    );
}
