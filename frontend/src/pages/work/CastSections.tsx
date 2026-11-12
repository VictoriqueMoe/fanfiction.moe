import { useState } from "react";
import { Button } from "../../components/Button/Button";
import { CharacterLine } from "../../components/CharacterLine/CharacterLine";
import { type CastSection, castSections } from "../../domain/works";
import { useOverflowing } from "../../hooks/useOverflowing";
import type { WorkCharacter, WorkPairing } from "../../types/api";
import styles from "./CastSections.module.css";

export type CastSectionsProps = {
    characters: readonly WorkCharacter[];
    pairings: readonly WorkPairing[];
};

type CastRowProps = {
    section: CastSection;
};

export function CastSections({ characters, pairings }: CastSectionsProps) {
    return castSections(characters, pairings).map(section => <CastRow key={section.label} section={section} />);
}

function CastRow({ section }: CastRowProps) {
    const [lineRef, overflowing] = useOverflowing<HTMLDivElement>(String(section.groups.length));
    const [expanded, setExpanded] = useState(false);

    return (
        <>
            <dt className={styles.label}>{section.label}</dt>
            <dd className={styles.cast}>
                <div ref={lineRef} className={expanded ? styles.line : `${styles.line} ${styles.collapsed}`}>
                    <CharacterLine groups={section.groups} />
                </div>
                {(overflowing || expanded) && (
                    <Button
                        size="small"
                        variant="ghost"
                        aria-expanded={expanded}
                        className={styles.toggle}
                        onClick={() => {
                            setExpanded(!expanded);
                        }}
                    >
                        {expanded ? "Show fewer" : `Show all ${section.groups.length}`}
                        <span className="visually-hidden"> {section.label.toLocaleLowerCase()}</span>
                    </Button>
                )}
            </dd>
        </>
    );
}
