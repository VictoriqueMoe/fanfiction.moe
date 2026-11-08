import { useSubscribe, useUnsubscribe } from "../../hooks/mutations/shelf";
import { useSubscriptionState } from "../../hooks/queries/shelf";
import { useAuth } from "../../hooks/useAuth";
import type { SubscriptionKind } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { Button } from "../Button/Button";
import styles from "./FollowButton.module.css";

export type FollowButtonProps = {
    target: { kind: SubscriptionKind; id: string };
    what: string;
};

export function FollowButton({ target, what }: FollowButtonProps) {
    const { user } = useAuth();
    const signedIn = user !== null;
    const { subscribed } = useSubscriptionState(target, signedIn);
    const subscribe = useSubscribe();
    const unsubscribe = useUnsubscribe();
    const failure = subscribe.error ?? unsubscribe.error;

    if (!signedIn) {
        return null;
    }

    return (
        <span className={styles.follow}>
            <Button
                aria-pressed={subscribed}
                aria-label={subscribed ? `Following this ${what}` : `Follow this ${what}`}
                disabled={subscribe.isPending || unsubscribe.isPending}
                onClick={() => {
                    if (subscribed) {
                        unsubscribe.mutate(target);
                        return;
                    }

                    subscribe.mutate(target);
                }}
            >
                {subscribed ? "Following" : "Follow"}
            </Button>
            {failure !== null && (
                <span className={styles.failure} role="alert">
                    {errorMessage(failure, "That could not be changed.")}
                </span>
            )}
        </span>
    );
}
