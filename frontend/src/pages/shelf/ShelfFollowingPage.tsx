import { Link } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { profileHref } from "../../domain/profile";
import { storyHref } from "../../domain/works";
import { useUnsubscribe } from "../../hooks/mutations/shelf";
import { useSubscriptions } from "../../hooks/queries/shelf";
import type { Subscription, SubscriptionKind } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./Shelf.module.css";

type Group = {
    kind: SubscriptionKind;
    title: string;
    empty: string;
};

const GROUPS: readonly Group[] = [
    { kind: "fanfic", title: "Stories", empty: "You are told about new chapters of the stories you follow." },
    { kind: "user", title: "Writers", empty: "You are told when a writer you follow posts a new story." },
    { kind: "series", title: "Series", empty: "You are told when a series you follow gets a new part." },
];

function hrefFor(subscription: Subscription): string | null {
    if (subscription.kind === "fanfic") {
        return storyHref(subscription.id);
    }

    if (subscription.kind === "series") {
        return `/series/${subscription.id}`;
    }

    return subscription.username === undefined ? null : profileHref(subscription.username);
}

export function ShelfFollowingPage() {
    const { subscriptions, loading, error } = useSubscriptions();
    const unsubscribe = useUnsubscribe();

    return (
        <section aria-label="Following" className={styles.section}>
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "What you follow could not be loaded.")}</Banner>
            )}
            {unsubscribe.error !== null && (
                <Banner tone="danger">{errorMessage(unsubscribe.error, "That could not be unfollowed.")}</Banner>
            )}
            {loading && <p role="status">Loading…</p>}
            <div className={styles.groups}>
                {GROUPS.map(group => {
                    const members = subscriptions.filter(subscription => subscription.kind === group.kind);

                    return (
                        <PaperSheet key={group.kind} labelledBy={`following-${group.kind}`}>
                            <h2 id={`following-${group.kind}`} className={styles.sheetTitle}>
                                {group.title}
                            </h2>
                            {members.length === 0 ? (
                                <p className={styles.reach}>{group.empty}</p>
                            ) : (
                                <ul className={styles.list}>
                                    {members.map(subscription => {
                                        const href = hrefFor(subscription);

                                        return (
                                            <li key={subscription.id} className={styles.row}>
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
                                                    disabled={unsubscribe.isPending}
                                                    onClick={() => {
                                                        unsubscribe.mutate({
                                                            kind: subscription.kind,
                                                            id: subscription.id,
                                                        });
                                                    }}
                                                >
                                                    Unfollow
                                                </Button>
                                            </li>
                                        );
                                    })}
                                </ul>
                            )}
                        </PaperSheet>
                    );
                })}
            </div>
        </section>
    );
}
