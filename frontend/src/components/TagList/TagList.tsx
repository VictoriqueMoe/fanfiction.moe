import { Link } from "react-router";
import { tagHref } from "../../domain/works";
import styles from "./TagList.module.css";

export type TagKind = "freeform" | "warning";

export type TagGroup = {
    kind: TagKind;
    label: string;
    tags: readonly string[];
};

export type TagListProps = {
    groups: readonly TagGroup[];
    compact?: boolean;
};

export function TagList({ groups, compact = false }: TagListProps) {
    const filled = groups.filter(group => group.tags.length > 0);

    if (filled.length === 0) {
        return null;
    }

    return (
        <ul className={compact ? `${styles.list} ${styles.compact}` : styles.list}>
            {filled.map(group =>
                group.tags.map(tag => (
                    <li key={`${group.kind}:${tag}`} className={`${styles.tag} ${styles[group.kind]}`}>
                        <span className="visually-hidden">{group.label}: </span>
                        {group.kind === "freeform" ? (
                            <Link to={tagHref(tag)} className={styles.link} dir="auto">
                                {tag}
                            </Link>
                        ) : (
                            <span dir="auto">{tag}</span>
                        )}
                    </li>
                )),
            )}
        </ul>
    );
}
