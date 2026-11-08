import { useId, useState } from "react";
import { counted } from "../../../domain/works";
import { Button } from "../../Button/Button";
import styles from "./OtherNames.module.css";

export type OtherNamesProps = {
    names: readonly string[];
};

export function OtherNames({ names }: OtherNamesProps) {
    const [open, setOpen] = useState(false);
    const id = useId();

    if (names.length === 0) {
        return null;
    }

    return (
        <span className={styles.names}>
            <Button
                size="small"
                variant="ghost"
                aria-expanded={open}
                aria-controls={id}
                onClick={() => {
                    setOpen(!open);
                }}
            >
                {open ? "Hide the other names" : `Also known as ${counted(names.length, "other name", "other names")}`}
            </Button>
            <span id={id} className={styles.list} dir="auto" hidden={!open}>
                {names.join(", ")}
            </span>
        </span>
    );
}
