import { type ReactNode, useId } from "react";
import styles from "./FormField.module.css";

export type FieldControlProps = {
    id: string;
    "aria-describedby"?: string;
    "aria-invalid"?: boolean;
};

export type FormFieldProps = {
    label: ReactNode;
    labelHidden?: boolean;
    hint?: ReactNode;
    error?: string | null;
    children: (control: FieldControlProps) => ReactNode;
};

export function FormField({ label, labelHidden = false, hint, error, children }: FormFieldProps) {
    const id = useId();
    const hintId = `${id}-hint`;
    const errorId = `${id}-error`;
    const described = [hint ? hintId : null, error ? errorId : null].filter(Boolean).join(" ");

    return (
        <div className={styles.field}>
            <label htmlFor={id} className={labelHidden ? "visually-hidden" : styles.label}>
                {label}
            </label>
            {hint && (
                <p id={hintId} className={styles.hint}>
                    {hint}
                </p>
            )}
            {children({
                id,
                "aria-describedby": described === "" ? undefined : described,
                "aria-invalid": error ? true : undefined,
            })}
            {error && (
                <p id={errorId} className={styles.error} role="alert">
                    {error}
                </p>
            )}
        </div>
    );
}
