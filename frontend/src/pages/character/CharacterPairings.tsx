import { Link } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { countedWithHidden, PAIRING_JOINERS } from "../../domain/works";
import { useFollowPairing, useUnsubscribe } from "../../hooks/mutations/shelf";
import { useCharacterPairings } from "../../hooks/queries/shelf";
import { usePagedList } from "../../hooks/usePagedList";
import type { CharacterPairing, CharacterProfile } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./CharacterPage.module.css";

export type CharacterPairingsProps = {
    character: CharacterProfile;
};

export function CharacterPairings({ character }: CharacterPairingsProps) {
    const table = usePagedList("pairings-");
    const { list, error } = useCharacterPairings(character.id, table.query, true);
    const follow = useFollowPairing();
    const unfollow = useUnsubscribe();
    const failure = follow.error ?? unfollow.error;
    const pairings = list?.pairings ?? [];

    if (error !== null) {
        return (
            <Banner tone="danger">{errorMessage(error, "This character's relationships could not be loaded.")}</Banner>
        );
    }

    if (list === null || (list.total === 0 && table.search === "")) {
        return null;
    }

    const toggle = (pairing: CharacterPairing) => {
        if (pairing.following && pairing.pairing_id !== undefined) {
            unfollow.mutate({ kind: "pairing", id: pairing.pairing_id });
            return;
        }

        follow.mutate({ characterIds: [character.id, pairing.partner_id], kind: pairing.kind });
    };

    return (
        <PaperSheet labelledBy="pairings-title">
            <h2 id="pairings-title" className={styles.sheetTitle}>
                Relationships in stories
            </h2>
            <p className={styles.note}>
                Who {character.name} is in a relationship with in stories. Follow a relationship to be told here when a
                new story puts them together.
            </p>
            <PaginatedTable
                label="Relationships in stories"
                table={table}
                total={list.total}
                searchLabel={`Search who ${character.name} is in a relationship with`}
            >
                <ul className={styles.pairings}>
                    {pairings.map(pairing => {
                        const joiner = PAIRING_JOINERS[pairing.kind];
                        const name = `${character.name}${joiner}${pairing.partner_name}`;

                        return (
                            <li key={`${pairing.partner_id}:${pairing.kind}`} className={styles.pairing}>
                                <span className={styles.pairingName}>
                                    <span dir="auto">
                                        {character.name}
                                        {joiner}
                                        <Link to={`/characters/${pairing.partner_id}`} dir="auto">
                                            {pairing.partner_name}
                                        </Link>
                                    </span>
                                    <span className={styles.pairingCount}>
                                        {countedWithHidden(
                                            pairing.story_count,
                                            pairing.hidden_count,
                                            "story",
                                            "stories",
                                        )}
                                    </span>
                                </span>
                                <Button
                                    size="small"
                                    aria-pressed={pairing.following}
                                    aria-label={pairing.following ? `Following ${name}` : `Follow ${name}`}
                                    disabled={follow.isPending || unfollow.isPending}
                                    onClick={() => {
                                        toggle(pairing);
                                    }}
                                >
                                    {pairing.following ? "Following" : "Follow"}
                                </Button>
                            </li>
                        );
                    })}
                </ul>
            </PaginatedTable>
            {failure !== null && (
                <p className={styles.failure} role="alert">
                    {errorMessage(failure, "That could not be changed.")}
                </p>
            )}
        </PaperSheet>
    );
}
