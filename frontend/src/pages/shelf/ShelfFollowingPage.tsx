import { Link, useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { ToggleGroup } from "../../components/ToggleGroup/ToggleGroup";
import { profileHref } from "../../domain/profile";
import { storyHref } from "../../domain/works";
import { useUnsubscribe } from "../../hooks/mutations/shelf";
import { useSubscriptions } from "../../hooks/queries/shelf";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import type { Subscription, SubscriptionKind } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./Shelf.module.css";

type Kind = {
    kind: SubscriptionKind;
    title: string;
    told: string;
};

const KINDS: readonly Kind[] = [
    { kind: "fanfic", title: "Stories", told: "You are told about new chapters of the stories you follow." },
    { kind: "user", title: "Writers", told: "You are told when a writer you follow posts a new story." },
    { kind: "series", title: "Series", told: "You are told when a series you follow gets a new part." },
    {
        kind: "fandom",
        title: "Fandoms",
        told: "You are told here, not by email, when a fandom you follow gets a new story.",
    },
    {
        kind: "universe",
        title: "Universes",
        told: "You are told when a universe you follow gets a new story, lore page or character.",
    },
    {
        kind: "character",
        title: "Characters",
        told: "You are told here, not by email, when a story with a character you follow is posted.",
    },
    {
        kind: "pairing",
        title: "Relationships",
        told: "You are told here, not by email, when a story with a relationship you follow is posted.",
    },
];

function kindFrom(raw: string | null): Kind {
    return KINDS.find(candidate => candidate.kind === raw) ?? KINDS[0];
}

function hrefFor(subscription: Subscription): string | null {
    switch (subscription.kind) {
        case "fanfic":
            return storyHref(subscription.id);
        case "series":
            return `/series/${subscription.id}`;
        case "fandom":
            return `/categories/${subscription.id}`;
        case "universe":
            return `/universes/${subscription.id}`;
        case "character":
            return `/characters/${subscription.id}`;
        case "pairing":
            return null;
        case "user":
            return subscription.username === undefined ? null : profileHref(subscription.username);
    }
}

export function ShelfFollowingPage() {
    usePageTitle("Your shelf: Following");
    const [params] = useSearchParams();
    const table = usePagedList();
    const chosen = kindFrom(params.get("kind"));
    const { list, loading, error } = useSubscriptions(chosen.kind, table.query);
    const unsubscribe = useUnsubscribe();
    const subscriptions = list?.subscriptions ?? [];

    return (
        <section aria-label="Following" className={styles.section}>
            <PaperSheet label="What you follow">
                <ToggleGroup
                    label="What kind"
                    value={chosen.kind}
                    options={KINDS.map(kind => ({
                        value: kind.kind,
                        label: list === null ? kind.title : `${kind.title} (${list.counts[kind.kind] ?? 0})`,
                    }))}
                    onChange={next => {
                        table.setFilter("kind", next === KINDS[0].kind ? null : next);
                    }}
                />
                <p className={styles.reach}>{chosen.told}</p>

                {error !== null && (
                    <Banner tone="danger">{errorMessage(error, "What you follow could not be loaded.")}</Banner>
                )}
                {unsubscribe.error !== null && (
                    <Banner tone="danger">{errorMessage(unsubscribe.error, "That could not be unfollowed.")}</Banner>
                )}
                {loading && <p role="status">Loading…</p>}

                <PaginatedTable
                    label={chosen.title}
                    table={table}
                    total={list?.total ?? null}
                    hidden={list?.hidden_count}
                    searchLabel={`Search your ${chosen.title.toLowerCase()}`}
                    empty={`You follow no ${chosen.title.toLowerCase()} yet.`}
                >
                    <ul className={styles.follows} aria-label={chosen.title}>
                        {subscriptions.map(subscription => {
                            const href = hrefFor(subscription);

                            return (
                                <li key={subscription.id} className={styles.follow}>
                                    {href === null ? (
                                        <span dir="auto">{subscription.title}</span>
                                    ) : (
                                        <Link to={href} dir="auto">
                                            {subscription.title}
                                        </Link>
                                    )}
                                    <Button
                                        size="small"
                                        variant="ghost"
                                        aria-label={`Unfollow ${subscription.title}`}
                                        disabled={unsubscribe.isPending}
                                        onClick={() => {
                                            unsubscribe.mutate({ kind: subscription.kind, id: subscription.id });
                                        }}
                                    >
                                        Unfollow
                                    </Button>
                                </li>
                            );
                        })}
                    </ul>
                </PaginatedTable>
            </PaperSheet>
        </section>
    );
}
