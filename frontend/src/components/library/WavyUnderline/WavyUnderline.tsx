import styles from "./WavyUnderline.module.css";

export type WavyUnderlineProps = {
    tone: 1 | 2 | 3;
};

const TONES = {
    1: styles.tone1,
    2: styles.tone2,
    3: styles.tone3,
} as const;

export function WavyUnderline({ tone }: WavyUnderlineProps) {
    return (
        <svg
            aria-hidden="true"
            className={`${styles.wave} ${TONES[tone]}`}
            viewBox="0 0 60 8"
            preserveAspectRatio="none"
        >
            <path d="M1 5 Q 8 1 15 5 T 30 5 T 45 5 T 59 5" />
        </svg>
    );
}
