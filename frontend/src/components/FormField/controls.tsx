import type { ComponentProps, ReactNode } from "react";
import { FormField } from "./FormField";
import styles from "./FormField.module.css";

type FieldFrame = {
    label: ReactNode;
    labelHidden?: boolean;
    hint?: ReactNode;
    error?: string | null;
};

export type TextFieldProps = FieldFrame & Omit<ComponentProps<"input">, "id">;

export type TextAreaFieldProps = FieldFrame & Omit<ComponentProps<"textarea">, "id">;

export type ColourFieldProps = FieldFrame & Omit<ComponentProps<"input">, "id" | "type">;

export type SelectOption = {
    value: string;
    label: string;
};

export type SelectFieldProps = FieldFrame &
    Omit<ComponentProps<"select">, "id" | "children"> & {
        options: readonly SelectOption[];
    };

export function TextField({ label, labelHidden, hint, error, className, ...input }: TextFieldProps) {
    return (
        <FormField label={label} labelHidden={labelHidden} hint={hint} error={error}>
            {control => (
                <input className={[styles.control, className].filter(Boolean).join(" ")} {...control} {...input} />
            )}
        </FormField>
    );
}

export function ColourField({ label, labelHidden, hint, error, className, ...input }: ColourFieldProps) {
    return (
        <FormField label={label} labelHidden={labelHidden} hint={hint} error={error}>
            {control => (
                <input
                    type="color"
                    className={[styles.colour, className].filter(Boolean).join(" ")}
                    {...control}
                    {...input}
                />
            )}
        </FormField>
    );
}

export function TextAreaField({ label, labelHidden, hint, error, className, ...textarea }: TextAreaFieldProps) {
    return (
        <FormField label={label} labelHidden={labelHidden} hint={hint} error={error}>
            {control => (
                <textarea
                    className={[styles.control, styles.textarea, className].filter(Boolean).join(" ")}
                    {...control}
                    {...textarea}
                />
            )}
        </FormField>
    );
}

export function SelectField({ label, labelHidden, hint, error, options, className, ...select }: SelectFieldProps) {
    return (
        <FormField label={label} labelHidden={labelHidden} hint={hint} error={error}>
            {control => (
                <select
                    className={[styles.control, styles.select, className].filter(Boolean).join(" ")}
                    {...control}
                    {...select}
                >
                    {options.map(option => (
                        <option key={option.value} value={option.value}>
                            {option.label}
                        </option>
                    ))}
                </select>
            )}
        </FormField>
    );
}
