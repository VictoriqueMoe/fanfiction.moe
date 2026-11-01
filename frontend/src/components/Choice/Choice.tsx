import type { ComponentProps, ReactNode } from "react";
import styles from "./Choice.module.css";

export type ChoiceProps = Omit<ComponentProps<"input">, "type"> & {
    type: "checkbox" | "radio";
    label: ReactNode;
    hint?: ReactNode;
};

export type ChoiceGroupProps = {
    legend: ReactNode;
    hint?: ReactNode;
    children: ReactNode;
};

export function Choice({ type, label, hint, className, ...input }: ChoiceProps) {
    return (
        <label className={[styles.choice, className].filter(Boolean).join(" ")}>
            <input type={type} className={styles.box} {...input} />
            <span className={styles.text}>
                <span>{label}</span>
                {hint && <span className={styles.hint}>{hint}</span>}
            </span>
        </label>
    );
}

export function ChoiceGroup({ legend, hint, children }: ChoiceGroupProps) {
    return (
        <fieldset className={styles.group}>
            <legend className={styles.legend}>{legend}</legend>
            {hint && <p className={styles.hint}>{hint}</p>}
            <div className={styles.options}>{children}</div>
        </fieldset>
    );
}
