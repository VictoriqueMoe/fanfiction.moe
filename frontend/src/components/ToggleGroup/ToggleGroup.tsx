import { Button } from "../Button/Button";
import styles from "./ToggleGroup.module.css";

export type ToggleOption<T extends string> = {
    value: T;
    label: string;
};

export type ToggleGroupProps<T extends string> = {
    label: string;
    options: readonly ToggleOption<T>[];
    value: T;
    onChange: (value: T) => void;
};

export function ToggleGroup<T extends string>({ label, options, value, onChange }: ToggleGroupProps<T>) {
    return (
        <div role="group" aria-label={label} className={styles.group}>
            {options.map(option => (
                <Button
                    key={option.value}
                    size="small"
                    aria-pressed={option.value === value}
                    onClick={() => {
                        onChange(option.value);
                    }}
                >
                    {option.label}
                </Button>
            ))}
        </div>
    );
}
