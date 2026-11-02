import { useState } from "react";
import { Button } from "../Button/Button";
import { TextField } from "../FormField/controls";
import styles from "./PageJump.module.css";

export type PageJumpProps = {
    label: string;
    pages: number;
    onJump: (page: number) => void;
};

export function PageJump({ label, pages, onJump }: PageJumpProps) {
    const [open, setOpen] = useState(false);
    const [value, setValue] = useState("");
    const [invalid, setInvalid] = useState(false);

    const close = () => {
        setOpen(false);
        setValue("");
        setInvalid(false);
    };

    if (!open) {
        return (
            <Button
                variant="ghost"
                size="small"
                aria-label={`${label}, go to a page`}
                onClick={() => {
                    setOpen(true);
                }}
            >
                {label}
            </Button>
        );
    }

    return (
        <form
            className={styles.form}
            noValidate
            onSubmit={event => {
                event.preventDefault();
                const page = Number(value);

                if (!Number.isInteger(page) || page < 1 || page > pages) {
                    setInvalid(true);
                    return;
                }

                onJump(page);
                close();
            }}
            onKeyDown={event => {
                if (event.key === "Escape") {
                    close();
                }
            }}
        >
            <TextField
                label={`Go to page, 1 to ${pages}`}
                type="number"
                inputMode="numeric"
                min={1}
                max={pages}
                className={styles.number}
                value={value}
                error={invalid ? `Pick a page from 1 to ${pages}.` : null}
                autoFocus
                onChange={event => {
                    setValue(event.target.value);
                    setInvalid(false);
                }}
            />
            <Button type="submit" size="small" variant="primary">
                Go
            </Button>
            <Button size="small" variant="ghost" onClick={close}>
                Cancel
            </Button>
        </form>
    );
}
