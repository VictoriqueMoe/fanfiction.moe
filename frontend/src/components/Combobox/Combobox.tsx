import { type KeyboardEvent, type ReactNode, useId, useState } from "react";
import { TextField } from "../FormField/controls";
import styles from "./Combobox.module.css";

export type ComboOption = {
    id: string;
    label: string;
    hint?: string;
    group?: string;
};

export type ComboCreate = {
    label: (query: string) => string;
    onCreate: (query: string) => void;
};

export type ComboboxProps<T> = {
    label: ReactNode;
    labelHidden?: boolean;
    hint?: ReactNode;
    placeholder?: string;
    disabled?: boolean;
    search: (query: string) => readonly T[];
    describe: (item: T) => ComboOption;
    onSelect: (item: T) => void;
    onQueryChange?: (query: string) => void;
    create?: ComboCreate;
};

type Entry<T> = { option: ComboOption; item: T | null };

type Section<T> = { group: string | undefined; entries: { entry: Entry<T>; index: number }[] };

function sectionsOf<T>(entries: readonly Entry<T>[]): Section<T>[] {
    const sections: Section<T>[] = [];
    for (const [index, entry] of entries.entries()) {
        const last = sections.at(-1);
        if (last !== undefined && last.group === entry.option.group) {
            last.entries.push({ entry, index });
        } else {
            sections.push({ group: entry.option.group, entries: [{ entry, index }] });
        }
    }

    return sections;
}

export function Combobox<T>({
    label,
    labelHidden,
    hint,
    placeholder,
    disabled,
    search,
    describe,
    onSelect,
    onQueryChange,
    create,
}: ComboboxProps<T>) {
    const listId = useId();
    const [query, setQuery] = useState("");
    const [open, setOpen] = useState(false);
    const [active, setActive] = useState(0);

    const trimmed = query.trim();
    const found: Entry<T>[] = search(trimmed).map(item => ({ option: describe(item), item }));
    const entries: Entry<T>[] =
        create && trimmed !== ""
            ? [...found, { option: { id: `${listId}-create`, label: create.label(trimmed) }, item: null }]
            : found;
    const expanded = open && entries.length > 0;
    const activeIndex = Math.min(active, entries.length - 1);

    const choose = (entry: Entry<T>) => {
        if (entry.item === null) {
            create?.onCreate(trimmed);
        } else {
            onSelect(entry.item);
        }

        setQuery("");
        onQueryChange?.("");
        setOpen(false);
        setActive(0);
    };

    const onKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
        if (event.key === "ArrowDown") {
            event.preventDefault();
            setOpen(true);
            setActive(Math.min(activeIndex + 1, entries.length - 1));
            return;
        }

        if (event.key === "ArrowUp") {
            event.preventDefault();
            setActive(Math.max(activeIndex - 1, 0));
            return;
        }

        if (event.key === "Enter" && expanded) {
            event.preventDefault();
            choose(entries[activeIndex]);
            return;
        }

        if (event.key === "Escape" && expanded) {
            event.preventDefault();
            event.stopPropagation();
            setOpen(false);
        }
    };

    return (
        <div className={styles.combobox}>
            <TextField
                label={label}
                labelHidden={labelHidden}
                hint={hint}
                placeholder={placeholder}
                disabled={disabled}
                role="combobox"
                autoComplete="off"
                aria-autocomplete="list"
                aria-expanded={expanded}
                aria-controls={listId}
                aria-activedescendant={expanded ? `${listId}-${activeIndex}` : undefined}
                value={query}
                onChange={event => {
                    setQuery(event.target.value);
                    onQueryChange?.(event.target.value);
                    setOpen(true);
                    setActive(0);
                }}
                onFocus={() => {
                    setOpen(true);
                }}
                onBlur={() => {
                    setOpen(false);
                }}
                onKeyDown={onKeyDown}
            />
            <div id={listId} role="listbox" className={styles.list} hidden={!expanded}>
                {sectionsOf(entries).map(section => {
                    const headingId = `${listId}-group-${section.entries[0].index}`;

                    return (
                        <ul
                            key={headingId}
                            role={section.group === undefined ? "presentation" : "group"}
                            aria-labelledby={section.group === undefined ? undefined : headingId}
                            className={styles.section}
                        >
                            {section.group !== undefined && (
                                <li id={headingId} role="presentation" className={styles.groupLabel}>
                                    {section.group}
                                </li>
                            )}
                            {section.entries.map(({ entry, index }) => (
                                <li
                                    key={entry.option.id}
                                    id={`${listId}-${index}`}
                                    role="option"
                                    aria-selected={index === activeIndex}
                                    className={[
                                        styles.option,
                                        index === activeIndex ? styles.active : undefined,
                                        entry.item === null ? styles.create : undefined,
                                    ]
                                        .filter(Boolean)
                                        .join(" ")}
                                    onMouseDown={event => {
                                        event.preventDefault();
                                    }}
                                    onMouseEnter={() => {
                                        setActive(index);
                                    }}
                                    onClick={() => {
                                        choose(entry);
                                    }}
                                >
                                    <span dir="auto">{entry.option.label}</span>
                                    {entry.option.hint && <span className={styles.hint}>{entry.option.hint}</span>}
                                </li>
                            ))}
                        </ul>
                    );
                })}
            </div>
        </div>
    );
}
