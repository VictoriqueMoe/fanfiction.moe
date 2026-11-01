import styles from "./Button.module.css";

export type ButtonVariant = "primary" | "secondary" | "danger" | "ghost";

export type ButtonSize = "small" | "medium" | "large";

export type ButtonLookProps = {
    variant?: ButtonVariant;
    size?: ButtonSize;
};

export function buttonClassName(variant: ButtonVariant, size: ButtonSize, ...extra: (string | undefined)[]): string {
    const parts = [styles.button, styles[variant]];

    if (size !== "medium") {
        parts.push(styles[size]);
    }

    return [...parts, ...extra].filter(Boolean).join(" ");
}

export const pressedClassName = styles.pressed;
