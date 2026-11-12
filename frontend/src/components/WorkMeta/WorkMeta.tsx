import type { ReactNode } from "react";
import { characterGroups, WARNING_LABELS } from "../../domain/works";
import type { WorkDetail } from "../../types/api";
import { CategoryLinks } from "../CategoryLinks/CategoryLinks";
import { CharacterLine } from "../CharacterLine/CharacterLine";
import { RatingMark } from "../RatingMark/RatingMark";
import { TagList } from "../TagList/TagList";
import { WorkStats } from "../WorkStats/WorkStats";
import styles from "./WorkMeta.module.css";

export type WorkMetaProps = {
    work: WorkDetail;
};

export function WorkMeta({ work }: WorkMetaProps) {
    const rows: readonly [string, ReactNode][] = [
        [work.categories.length > 1 ? "Fandoms" : "Fandom", <CategoryLinks key="c" categories={work.categories} />],
        ["Characters", <CharacterLine key="ch" groups={characterGroups(work.characters, work.pairings)} />],
        ["Rating", <RatingMark key="r" rating={work.rating} />],
        ["Archive warnings", work.warnings.map(warning => WARNING_LABELS[warning]).join(", ")],
        ["Genres", work.genres.join(", ")],
        ["Tags", <TagList key="t" groups={[{ kind: "freeform", label: "Tag", tags: work.tags }]} />],
        ["Stats", <WorkStats key="s" work={work} />],
    ];

    return (
        <dl className={styles.meta}>
            {rows.map(([label, value]) => (
                <div key={label} className={styles.row}>
                    <dt>{label}</dt>
                    <dd>{value}</dd>
                </div>
            ))}
        </dl>
    );
}
